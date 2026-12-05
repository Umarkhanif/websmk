package store

import (
	"context"
	"fmt"
	"strings"

	"wesmk/internal/model"
)

// TeacherProfile is one educator account with the school-side teacher row.
type TeacherProfile struct {
	UserID     string
	TeacherID  string
	FullName   string
	Identifier string
	NIP        string
	Phone      string
	Active     bool
}

// ListTeacherProfiles returns every teacher account, including those without a
// teachers row yet, so Admin TU can complete the profile.
func (p *Postgres) ListTeacherProfiles(ctx context.Context) ([]TeacherProfile, error) {
	rows, err := p.pool.Query(ctx, `
		SELECT u.id, COALESCE(t.id::text, ''), u.full_name, u.identifier,
		       COALESCE(NULLIF(t.nip, ''), u.identifier), COALESCE(u.phone_wa, ''), u.is_active
		FROM users u
		LEFT JOIN teachers t ON t.user_id = u.id
		WHERE u.role = 'teacher'
		ORDER BY u.is_active DESC, u.full_name
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	profiles := make([]TeacherProfile, 0)
	for rows.Next() {
		var p TeacherProfile
		if err := rows.Scan(&p.UserID, &p.TeacherID, &p.FullName, &p.Identifier, &p.NIP, &p.Phone, &p.Active); err != nil {
			return nil, err
		}
		profiles = append(profiles, p)
	}
	return profiles, rows.Err()
}

// CreateTeacherProfile creates the login account and the teachers row together.
func (p *Postgres) CreateTeacherProfile(ctx context.Context, input model.User, nip string) error {
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	tag, err := tx.Exec(ctx, `
		INSERT INTO users (id, identifier, full_name, role, phone_wa, attributes, password_hash, is_active)
		VALUES ($1, $2, $3, 'teacher', $4, '{}'::jsonb, $5, TRUE)
		ON CONFLICT (identifier) DO NOTHING
	`, input.ID, strings.TrimSpace(input.Username), strings.TrimSpace(input.FullName),
		model.NormalizePhone(input.PhoneWA), input.PasswordHash)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrAccountExists
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO teachers (user_id, nip) VALUES ($1, $2)
		ON CONFLICT (user_id) DO UPDATE SET nip = EXCLUDED.nip
	`, input.ID, strings.TrimSpace(nip)); err != nil {
		return fmt.Errorf("create teacher profile: %w", err)
	}
	return tx.Commit(ctx)
}

// UpdateTeacherProfile edits the display fields and ensures a teachers row exists.
func (p *Postgres) UpdateTeacherProfile(ctx context.Context, userID, fullName, nip, phone string) (bool, error) {
	fullName = strings.TrimSpace(fullName)
	if strings.TrimSpace(userID) == "" || fullName == "" {
		return false, ErrInvalidMasterData
	}
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	tag, err := tx.Exec(ctx, `
		UPDATE users SET full_name = $2, phone_wa = $3, updated_at = now()
		WHERE id = $1 AND role = 'teacher'
	`, userID, fullName, model.NormalizePhone(phone))
	if err != nil {
		return false, err
	}
	if tag.RowsAffected() == 0 {
		return false, nil
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO teachers (user_id, nip) VALUES ($1, $2)
		ON CONFLICT (user_id) DO UPDATE SET nip = EXCLUDED.nip
	`, userID, strings.TrimSpace(nip)); err != nil {
		return false, fmt.Errorf("update teacher profile: %w", err)
	}
	return true, tx.Commit(ctx)
}
