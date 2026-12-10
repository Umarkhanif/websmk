package store

import (
	"context"
	"fmt"
	"strings"

	"wesmk/internal/model"
)

// StudentProfileUpdate carries the editable student fields. The login
// identifier (NISN) of the student and the parent phone stay under Admin TU's
// account tools, so editing a profile cannot silently move an account.
type StudentProfileUpdate struct {
	FullName      string
	NISN          string
	ClassroomID   string
	ClassroomName string
	MajorCode     string
	ParentName    string
	ParentPhone   string
}

// UpdateStudentProfile edits the normalized student row and its linked login
// accounts in one transaction. Returns ErrStudentNISNExists on a duplicate NISN.
func (p *Postgres) UpdateStudentProfile(ctx context.Context, appID string, input StudentProfileUpdate) error {
	appID = strings.TrimSpace(appID)
	input.FullName = strings.TrimSpace(input.FullName)
	if appID == "" || input.FullName == "" {
		return ErrInvalidMasterData
	}
	phone := model.NormalizePhone(input.ParentPhone)

	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// Imported/demo students may not have a login account yet.
	var userID *string
	if err := tx.QueryRow(ctx, `SELECT user_id FROM students WHERE app_id = $1`, appID).Scan(&userID); err != nil {
		return ErrStudentNotFound
	}

	if _, err := tx.Exec(ctx, `
		UPDATE students SET
			full_name = $2,
			nisn = COALESCE(NULLIF($3, ''), nisn),
			classroom_id = COALESCE(NULLIF($4, '')::uuid, classroom_id),
			classroom_name = COALESCE(NULLIF($5, ''), classroom_name),
			major_code = COALESCE(NULLIF($6, ''), major_code),
			parent_name = $7,
			parent_phone = $8,
			updated_at = now()
		WHERE app_id = $1
	`, appID, input.FullName, strings.TrimSpace(input.NISN), strings.TrimSpace(input.ClassroomID),
		strings.TrimSpace(input.ClassroomName), strings.ToUpper(strings.TrimSpace(input.MajorCode)),
		strings.TrimSpace(input.ParentName), phone); err != nil {
		if isUniqueViolation(err, "students_nisn_key") {
			return ErrStudentNISNExists
		}
		return fmt.Errorf("update student: %w", err)
	}

	if userID != nil {
		if _, err := tx.Exec(ctx, `UPDATE users SET full_name = $2, updated_at = now() WHERE id = $1`, *userID, input.FullName); err != nil {
			return fmt.Errorf("update student user: %w", err)
		}
	}
	if _, err := tx.Exec(ctx, `
		UPDATE users SET full_name = $2, phone_wa = $3, updated_at = now()
		WHERE student_profile_id = $1 AND role = 'parent'
	`, appID, strings.TrimSpace(input.ParentName), phone); err != nil {
		return fmt.Errorf("update parent user: %w", err)
	}
	if _, err := tx.Exec(ctx, `UPDATE parent_profiles SET phone_wa = $2 WHERE user_id IN (
		SELECT id FROM users WHERE student_profile_id = $1 AND role = 'parent'
	)`, appID, phone); err != nil {
		return fmt.Errorf("update parent profile: %w", err)
	}

	return tx.Commit(ctx)
}

// SetStudentAccountActive enables or disables the login of the student linked to
// one profile. History stays intact; only access is cut.
func (p *Postgres) SetStudentAccountActive(ctx context.Context, appID string, active bool) (bool, error) {
	tag, err := p.pool.Exec(ctx, `
		UPDATE users SET is_active = $2, updated_at = now()
		WHERE student_profile_id = $1 AND role = 'student'
	`, appID, active)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}
