package store

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"wesmk/internal/model"
)

// WAContact is the consent and verification state of one WhatsApp number.
type WAContact struct {
	UserID         string
	Phone          string
	Verified       bool
	OptedOut       bool
	ConsentVersion string
	VerifiedAt     *time.Time
}

// WAAllowed reports whether a non-emergency message may be sent.
func (c WAContact) WAAllowed() bool { return c.Verified && !c.OptedOut }

func handshakePINHash(userID, pin string) string {
	sum := sha256.Sum256([]byte("wesmk:wa-handshake:" + userID + ":" + strings.TrimSpace(pin)))
	return hex.EncodeToString(sum[:])
}

func (p *Postgres) WAContact(ctx context.Context, userID string) (WAContact, bool, error) {
	var contact WAContact
	err := p.pool.QueryRow(ctx, `
		SELECT COALESCE(user_id, ''), phone_wa, verified, opted_out, consent_version, verified_at
		FROM whatsapp_handshake_contacts WHERE user_id = $1 LIMIT 1
	`, userID).Scan(&contact.UserID, &contact.Phone, &contact.Verified, &contact.OptedOut,
		&contact.ConsentVersion, &contact.VerifiedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			// Fall back to the number on the user account so the parent can opt in
			// before a handshake row exists.
			var phone string
			if userErr := p.pool.QueryRow(ctx, `SELECT phone_wa FROM users WHERE id = $1`, userID).Scan(&phone); userErr != nil {
				return WAContact{}, false, nil
			}
			return WAContact{UserID: userID, Phone: phone}, phone != "", nil
		}
		return WAContact{}, false, fmt.Errorf("read wa contact: %w", err)
	}
	return contact, true, nil
}

// SaveWAConsent records opt-in/opt-out with the policy version. Opting out also
// drops verification so messages stop immediately.
func (p *Postgres) SaveWAConsent(ctx context.Context, userID, phone, version string, optIn bool) error {
	phone = model.NormalizePhone(phone)
	if userID == "" || phone == "" {
		return fmt.Errorf("%w: nomor WhatsApp dan akun wajib diisi", ErrInvalidMasterData)
	}
	var optedOutAt *time.Time
	if !optIn {
		now := time.Now()
		optedOutAt = &now
	}
	_, err := p.pool.Exec(ctx, `
		INSERT INTO whatsapp_handshake_contacts
			(user_id, phone_wa, consent_version, opted_out, opt_out_at, verified, verified_at)
		VALUES ($1, $2, $3, $4, $5, FALSE, NULL)
		ON CONFLICT (user_id) WHERE user_id IS NOT NULL DO UPDATE SET
			phone_wa = EXCLUDED.phone_wa,
			consent_version = EXCLUDED.consent_version,
			opted_out = EXCLUDED.opted_out,
			opt_out_at = EXCLUDED.opt_out_at,
			verified = CASE WHEN EXCLUDED.opted_out THEN FALSE ELSE whatsapp_handshake_contacts.verified END,
			verified_at = CASE WHEN EXCLUDED.opted_out THEN NULL ELSE whatsapp_handshake_contacts.verified_at END,
			updated_at = now()
	`, userID, phone, strings.TrimSpace(version), !optIn, optedOutAt)
	if err != nil {
		return fmt.Errorf("save wa consent: %w", err)
	}
	if optIn {
		_, _ = p.pool.Exec(ctx, `UPDATE parent_profiles SET phone_wa = $2 WHERE user_id = $1`, userID, phone)
	}
	return nil
}

func (p *Postgres) SetWAHandshakePIN(ctx context.Context, userID, pin string, expires time.Time) error {
	_, err := p.pool.Exec(ctx, `
		UPDATE whatsapp_handshake_contacts
		SET pin_hash = $2, pin_expires_at = $3, updated_at = now()
		WHERE user_id = $1
	`, userID, handshakePINHash(userID, pin), expires)
	if err != nil {
		return fmt.Errorf("save handshake pin: %w", err)
	}
	return nil
}

// VerifyWAHandshake checks the PIN once and marks the number verified.
func (p *Postgres) VerifyWAHandshake(ctx context.Context, userID, pin string) (bool, error) {
	var stored string
	var expires *time.Time
	if err := p.pool.QueryRow(ctx, `
		SELECT pin_hash, pin_expires_at FROM whatsapp_handshake_contacts WHERE user_id = $1
	`, userID).Scan(&stored, &expires); err != nil {
		return false, nil
	}
	if stored == "" || expires == nil || time.Now().After(*expires) {
		return false, nil
	}
	if subtle.ConstantTimeCompare([]byte(stored), []byte(handshakePINHash(userID, pin))) != 1 {
		return false, nil
	}
	tag, err := p.pool.Exec(ctx, `
		UPDATE whatsapp_handshake_contacts
		SET verified = TRUE, verified_at = now(), pin_hash = '', pin_expires_at = NULL,
		    consent_version = CASE WHEN consent_version = '' THEN '2026-12-06' ELSE consent_version END,
		    updated_at = now()
		WHERE user_id = $1 AND opted_out = FALSE
	`, userID)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}

// ParentWAContact resolves the parent of a student by the student's app ID.
func (p *Postgres) ParentWAContact(ctx context.Context, studentAppID string) (WAContact, bool, error) {
	var contact WAContact
	err := p.pool.QueryRow(ctx, `
		SELECT u.id, u.phone_wa,
		       COALESCE(h.verified, FALSE), COALESCE(h.opted_out, FALSE),
		       COALESCE(h.consent_version, ''), h.verified_at
		FROM students s
		JOIN users u ON u.student_profile_id = s.app_id AND u.role = 'parent'
		LEFT JOIN whatsapp_handshake_contacts h ON h.user_id = u.id
		WHERE s.app_id = $1
		LIMIT 1
	`, studentAppID).Scan(&contact.UserID, &contact.Phone, &contact.Verified, &contact.OptedOut,
		&contact.ConsentVersion, &contact.VerifiedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return WAContact{}, false, nil
		}
		return WAContact{}, false, fmt.Errorf("read parent wa contact: %w", err)
	}
	return contact, true, nil
}

// EnqueueNotification records one outgoing WhatsApp message and its outcome so
// failures and consent skips are visible in the queue instead of disappearing.
func (p *Postgres) EnqueueNotification(ctx context.Context, phone, message, status, errMessage string) error {
	payload, err := json.Marshal(map[string]any{"to": phone, "message": message})
	if err != nil {
		return err
	}
	_, err = p.pool.Exec(ctx, `
		INSERT INTO notification_queues (payload, status, error)
		VALUES ($1::jsonb, $2, $3)
	`, payload, status, errMessage)
	if err != nil {
		return fmt.Errorf("enqueue notification: %w", err)
	}
	return nil
}
