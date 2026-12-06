package store

import (
	"context"
	"time"
)

// AddJournalApproval records one pengurus approving a class journal (AKD-13).
func (p *Postgres) AddJournalApproval(ctx context.Context, classroomID string, date time.Time, approverID string) error {
	_, err := p.pool.Exec(ctx, `
		INSERT INTO class_journal_approvals (classroom_id, journal_date, approver_user_id)
		VALUES ($1, $2, $3)
		ON CONFLICT (classroom_id, journal_date, approver_user_id) DO NOTHING
	`, classroomID, date, approverID)
	return err
}

// JournalApprovalCount returns how many distinct pengurus approved a journal.
func (p *Postgres) JournalApprovalCount(ctx context.Context, classroomID string, date time.Time) (int, error) {
	var n int
	err := p.pool.QueryRow(ctx, `
		SELECT count(*) FROM class_journal_approvals
		WHERE classroom_id = $1 AND journal_date = $2
	`, classroomID, date).Scan(&n)
	return n, err
}