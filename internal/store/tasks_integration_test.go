package store

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"wesmk/internal/db"
)

func TestTaskCutoverShadow(t *testing.T) {
	dsn := os.Getenv("WESMK_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("WESMK_TEST_DATABASE_URL not set")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	pool, err := db.Open(ctx, dsn)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer pool.Close()
	if err := db.Migrate(ctx, pool); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	p := NewPostgres(pool)

	suffix := time.Now().UnixNano()
	userID := fmt.Sprintf("itest-task-user-%d", suffix)
	studentAppID := fmt.Sprintf("itest-task-std-%d", suffix)
	nisn := fmt.Sprintf("%010d", suffix%10000000000)
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM users WHERE id = $1`, userID)
	})

	if _, err := pool.Exec(ctx, `
		INSERT INTO users (id, identifier, full_name, role, password_hash)
		VALUES ($1, $1, 'Siswa Tugas', 'student', 'x')
	`, userID); err != nil {
		t.Fatalf("insert user: %v", err)
	}

	doc := map[string]any{
		"students": []any{map[string]any{
			"id": studentAppID, "userId": userID, "nisn": nisn, "fullName": "Siswa Tugas",
		}},
		"assignments": []any{
			map[string]any{
				"id": "asg-itest-1", "className": "X TKJ 1", "subjectName": "Jaringan",
				"title": "Instalasi kabel", "description": "Praktikum", "dueDate": "2026-12-30",
				"teacherName": "Guru",
			},
		},
		"taskSubmissions": []any{
			map[string]any{
				"id": "tsk-itest-1", "assignmentId": "asg-itest-1", "studentId": studentAppID,
				"taskTitle": "Instalasi kabel", "fileName": "hasil.pdf", "fileSizeKb": 12,
				"blobId": "blob-itest-1", "mimeType": "application/pdf", "status": "TERKIRIM",
			},
		},
	}

	if err := p.SyncDomainFromState(ctx, doc); err != nil {
		t.Fatalf("sync: %v", err)
	}

	var className, title string
	if err := pool.QueryRow(ctx, `SELECT class_name, title FROM assignments WHERE app_id = 'asg-itest-1'`).Scan(&className, &title); err != nil {
		t.Fatalf("read assignment: %v", err)
	}
	if className != "X TKJ 1" || title != "Instalasi kabel" {
		t.Fatalf("assignment not shadowed: %q / %q", className, title)
	}

	var fileName, blobID string
	var fileSize int
	if err := pool.QueryRow(ctx, `
		SELECT file_name, blob_id, file_size_kb FROM assignment_submissions WHERE app_id = 'tsk-itest-1'
	`).Scan(&fileName, &blobID, &fileSize); err != nil {
		t.Fatalf("read submission: %v", err)
	}
	if fileName != "hasil.pdf" || blobID != "blob-itest-1" || fileSize != 12 {
		t.Fatalf("submission not shadowed: %q / %q / %d", fileName, blobID, fileSize)
	}

	// Dual-read: assignments come back blob-shaped for any role.
	assignments, err := p.ListAssignments(ctx)
	if err != nil {
		t.Fatalf("list assignments: %v", err)
	}
	found := false
	for _, a := range assignments {
		if a.AppID == "asg-itest-1" {
			found = true
			if rec := a.BlobRecord(); rec["className"] != "X TKJ 1" || rec["dueDate"] != "2026-12-30" {
				t.Fatalf("assignment blob record wrong: %+v", rec)
			}
		}
	}
	if !found {
		t.Fatalf("ListAssignments missing the shadowed assignment")
	}

	// Submissions read back with the student app_id (not the table UUID).
	subs, err := p.ListTaskSubmissions(ctx)
	if err != nil {
		t.Fatalf("list submissions: %v", err)
	}
	matched := false
	for _, sub := range subs {
		if sub.AppID == "tsk-itest-1" {
			matched = true
			if sub.StudentID != studentAppID {
				t.Fatalf("submission student_id = %q, want app_id %q", sub.StudentID, studentAppID)
			}
		}
	}
	if !matched {
		t.Fatalf("ListTaskSubmissions missing the shadowed submission")
	}

	// Idempotent: a second sync must not create a duplicate row.
	if err := p.SyncDomainFromState(ctx, doc); err != nil {
		t.Fatalf("sync 2: %v", err)
	}
	var count int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM assignment_submissions WHERE app_id = 'tsk-itest-1'`).Scan(&count); err != nil {
		t.Fatalf("count: %v", err)
	}
	if count != 1 {
		t.Fatalf("got %d submission rows after re-sync, want 1", count)
	}
}