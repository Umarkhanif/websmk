package store

import "context"

// TaskAssignment is one shadow row from the assignments table, shaped like the
// blob assignment record so dual-read builders stay unchanged.
type TaskAssignment struct {
	AppID       string
	ClassName   string
	SubjectName string
	Title       string
	Description string
	DueDate     string
	TeacherName string
}

// BlobRecord returns the assignment as a blob-compatible map.
func (a TaskAssignment) BlobRecord() map[string]any {
	return map[string]any{
		"id":          a.AppID,
		"className":   a.ClassName,
		"subjectName": a.SubjectName,
		"title":       a.Title,
		"description": a.Description,
		"dueDate":     a.DueDate,
		"teacherName": a.TeacherName,
	}
}

// ListAssignments reads the shadow assignments table. Assignments carry no
// student PII, so they are safe to read for any role during dual-read.
func (p *Postgres) ListAssignments(ctx context.Context) ([]TaskAssignment, error) {
	rows, err := p.pool.Query(ctx, `
		SELECT app_id, class_name, subject_name, title, description, due_date, teacher_name
		FROM assignments
		ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]TaskAssignment, 0)
	for rows.Next() {
		var a TaskAssignment
		if err := rows.Scan(&a.AppID, &a.ClassName, &a.SubjectName, &a.Title,
			&a.Description, &a.DueDate, &a.TeacherName); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// TaskSubmission is one shadow row from assignment_submissions, shaped like the
// blob task submission record. student_id is the student app_id (not the table
// UUID) so it matches the blob read model used by the builders.
type TaskSubmission struct {
	AppID        string
	AssignmentID string
	StudentID    string
	StudentName  string
	SubjectName  string
	TaskTitle    string
	FileName     string
	FileSizeKB   int
	BlobID       string
	MimeType     string
	Status       string
	Score        int
}

// BlobRecord returns the submission as a blob-compatible map.
func (t TaskSubmission) BlobRecord() map[string]any {
	return map[string]any{
		"id":           t.AppID,
		"assignmentId": t.AssignmentID,
		"studentId":    t.StudentID,
		"studentName":  t.StudentName,
		"subjectName":  t.SubjectName,
		"taskTitle":    t.TaskTitle,
		"fileName":     t.FileName,
		"fileSizeKb":   t.FileSizeKB,
		"blobId":       t.BlobID,
		"mimeType":     t.MimeType,
		"status":       t.Status,
		"score":        t.Score,
	}
}

// ListTaskSubmissions reads the shadow task submissions. The student_id is the
// student app_id via a join so callers can scope by the same id the blob uses.
// Not yet wired into the read path: submissions are sensitive and need
// scope-aware hydration before the flag is turned on.
func (p *Postgres) ListTaskSubmissions(ctx context.Context) ([]TaskSubmission, error) {
	rows, err := p.pool.Query(ctx, `
		SELECT asub.app_id, asub.assignment_id, s.app_id, s.full_name,
		       COALESCE(asg.subject_name, ''), asub.task_title, asub.file_name,
		       asub.file_size_kb, asub.blob_id, asub.mime_type, asub.status,
		       COALESCE(asub.score, 0)
		FROM assignment_submissions asub
		JOIN students s ON s.id = asub.student_id
		LEFT JOIN assignments asg ON asg.app_id = asub.assignment_id
		WHERE asub.app_id IS NOT NULL
		ORDER BY asub.created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]TaskSubmission, 0)
	for rows.Next() {
		var t TaskSubmission
		if err := rows.Scan(&t.AppID, &t.AssignmentID, &t.StudentID, &t.StudentName,
			&t.SubjectName, &t.TaskTitle, &t.FileName, &t.FileSizeKB, &t.BlobID,
			&t.MimeType, &t.Status, &t.Score); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}