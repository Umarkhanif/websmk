package store

import "context"

// StudentViolation is one shadow row from student_violations, shaped like the
// blob violation record so dual-read builders stay unchanged. StudentID is the
// student app_id (not the table UUID) to match the blob read model.
type StudentViolation struct {
	AppID            string
	StudentID        string
	StudentName      string
	ArticleCode      string
	ArticleTitle     string
	SourceType       string
	PointsDeducted   int
	Status           string
	SummonLetterHash string
	CreatedAt        string
}

// BlobRecord returns the violation as a blob-compatible map.
func (v StudentViolation) BlobRecord() map[string]any {
	return map[string]any{
		"id":               v.AppID,
		"studentId":        v.StudentID,
		"studentName":      v.StudentName,
		"articleCode":      v.ArticleCode,
		"articleTitle":     v.ArticleTitle,
		"sourceType":       v.SourceType,
		"pointsDeducted":   v.PointsDeducted,
		"status":           v.Status,
		"summonLetterHash": v.SummonLetterHash,
		"createdAt":        v.CreatedAt,
	}
}

// ListViolations reads the shadow student_violations table. Only the discipline
// portal reads violations, and that role is authorized for the full set, so no
// per-student scoping is needed for the dual-read slice.
func (p *Postgres) ListViolations(ctx context.Context) ([]StudentViolation, error) {
	rows, err := p.pool.Query(ctx, `
		SELECT sv.app_id, s.app_id, sv.student_name, sv.article_code, sv.article_title,
		       sv.source_type, sv.points_deducted, sv.status, sv.summon_letter_hash,
		       to_char(sv.created_at AT TIME ZONE 'Asia/Jakarta', 'YYYY-MM-DD"T"HH24:MI:SS')
		FROM student_violations sv
		JOIN students s ON s.id = sv.student_id
		WHERE sv.app_id IS NOT NULL
		ORDER BY sv.created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]StudentViolation, 0)
	for rows.Next() {
		var v StudentViolation
		if err := rows.Scan(&v.AppID, &v.StudentID, &v.StudentName, &v.ArticleCode,
			&v.ArticleTitle, &v.SourceType, &v.PointsDeducted, &v.Status,
			&v.SummonLetterHash, &v.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}