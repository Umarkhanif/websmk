package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// NotificationJob is one queued WhatsApp message.
type NotificationJob struct {
	ID       string
	Phone    string
	Message  string
	Attempts int
}

// EnqueueOutgoingNotification stores a PENDING message and returns its ID.
func (p *Postgres) EnqueueOutgoingNotification(ctx context.Context, phone, message string) (string, error) {
	payload, err := json.Marshal(map[string]string{"to": phone, "message": message})
	if err != nil {
		return "", err
	}
	var id string
	if err := p.pool.QueryRow(ctx, `
		INSERT INTO notification_queues (payload, status, next_attempt_at)
		VALUES ($1::jsonb, 'PENDING', now())
		RETURNING id::text
	`, payload).Scan(&id); err != nil {
		return "", fmt.Errorf("enqueue notification: %w", err)
	}
	return id, nil
}

// DueNotificationIDs returns pending IDs plus rows stuck in PROCESSING after a
// crash. The list is only a hint; ClaimNotification makes the decision atomic.
func (p *Postgres) DueNotificationIDs(ctx context.Context, limit int) ([]string, error) {
	rows, err := p.pool.Query(ctx, `
		SELECT id::text FROM notification_queues
		WHERE (status = 'PENDING' AND next_attempt_at <= now())
		   OR (status = 'PROCESSING' AND claimed_at < now() - interval '5 minutes')
		ORDER BY next_attempt_at
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, fmt.Errorf("list due notifications: %w", err)
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// ClaimNotification atomically moves a due job to PROCESSING.
func (p *Postgres) ClaimNotification(ctx context.Context, id string) (NotificationJob, bool, error) {
	var job NotificationJob
	err := p.pool.QueryRow(ctx, `
		UPDATE notification_queues
		SET status = 'PROCESSING', claimed_at = now(), updated_at = now()
		WHERE id = $1 AND (
			(status = 'PENDING' AND next_attempt_at <= now())
			OR (status = 'PROCESSING' AND claimed_at < now() - interval '5 minutes')
		)
		RETURNING id::text, COALESCE(payload->>'to', ''), COALESCE(payload->>'message', ''), attempts
	`, id).Scan(&job.ID, &job.Phone, &job.Message, &job.Attempts)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return NotificationJob{}, false, nil
		}
		return NotificationJob{}, false, fmt.Errorf("claim notification: %w", err)
	}
	return job, true, nil
}

func (p *Postgres) MarkNotificationSent(ctx context.Context, id string) error {
	_, err := p.pool.Exec(ctx, `
		UPDATE notification_queues
		SET status = 'SENT', sent_at = now(), error = '', updated_at = now()
		WHERE id = $1
	`, id)
	return err
}

// RetryNotification schedules another attempt. When maxAttempts is reached the
// row becomes FAILED (dead-letter) and callers should mirror it to Redis.
func (p *Postgres) RetryNotification(ctx context.Context, id, errMessage string, maxAttempts int) (dead bool, err error) {
	var attempts int
	if err := p.pool.QueryRow(ctx, `
		UPDATE notification_queues
		SET attempts = attempts + 1,
		    status = CASE WHEN attempts + 1 >= $2 THEN 'FAILED' ELSE 'PENDING' END,
		    error = $3,
		    next_attempt_at = now() + make_interval(secs => LEAST(600, power(2, attempts + 1)::int * 15)),
		    claimed_at = NULL,
		    updated_at = now()
		WHERE id = $1
		RETURNING attempts
	`, id, maxAttempts, errMessage).Scan(&attempts); err != nil {
		return false, fmt.Errorf("retry notification: %w", err)
	}
	return attempts >= maxAttempts, nil
}

func (p *Postgres) NotificationStatus(ctx context.Context, id string) (string, int, string, error) {
	var status, errMessage string
	var attempts int
	err := p.pool.QueryRow(ctx, `
		SELECT status, attempts, error FROM notification_queues WHERE id = $1
	`, id).Scan(&status, &attempts, &errMessage)
	return status, attempts, errMessage, err
}

// NotificationEntry is one inbox row for a phone (FR-OPS-04).
type NotificationEntry struct {
	Message   string
	Status    string
	CreatedAt string
}

// ListNotificationsByPhone returns recent notifications sent to a phone.
func (p *Postgres) ListNotificationsByPhone(ctx context.Context, phone string, limit int) ([]NotificationEntry, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	rows, err := p.pool.Query(ctx, `
		SELECT COALESCE(payload->>'message', ''), status,
		       to_char(created_at AT TIME ZONE 'Asia/Jakarta', 'YYYY-MM-DD HH24:MI')
		FROM notification_queues
		WHERE payload->>'phone' = $1
		ORDER BY created_at DESC
		LIMIT $2
	`, phone, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]NotificationEntry, 0)
	for rows.Next() {
		var e NotificationEntry
		if err := rows.Scan(&e.Message, &e.Status, &e.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}
