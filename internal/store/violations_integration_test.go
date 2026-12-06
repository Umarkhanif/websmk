package store

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"wesmk/internal/db"
)

func TestViolationCutoverShadow(t *testing.T) {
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
	userID := fmt.Sprintf("itest-vio-user-%d", suffix)
	studentAppID := fmt.Sprintf("itest-vio-std-%d", suffix)
	nisn := fmt.Sprintf("%010d", suffix%10000000000)
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM users WHERE id = $1`, userID)
	})

	if _, err := pool.Exec(ctx, `
		INSERT INTO users (id, identifier, full_name, role, password_hash)
		VALUES ($1, $1, 'Siswa Pelanggaran', 'student', 'x')
	`, userID); err != nil {
		t.Fatalf("insert user: %v", err)
	}

	doc := map[string]any{
		"students": []any{map[string]any{
			"id": studentAppID, "userId": userID, "nisn": nisn, "fullName": "Siswa Pelanggaran",
		}},
		"violations": []any{
			map[string]any{
				"id": "vio-itest-1", "studentId": studentAppID, "studentName": "Siswa Pelanggaran",
				"articleCode": "PASAL-01", "articleTitle": "Terlambat", "sourceType": "MANUAL",
				"pointsDeducted": 10, "status": "TERCATAT",
			},
		},
	}

	if err := p.SyncDomainFromState(ctx, doc); err != nil {
		t.Fatalf("sync: %v", err)
	}

	var points int
	var status string
	if err := pool.QueryRow(ctx, `
		SELECT points_deducted, status FROM student_violations WHERE app_id = 'vio-itest-1'
	`).Scan(&points, &status); err != nil {
		t.Fatalf("read violation: %v", err)
	}
	if points != 10 || status != "TERCATAT" {
		t.Fatalf("violation not shadowed: points=%d status=%q", points, status)
	}

	// Dual-read: violations come back blob-shaped with the student app_id.
	list, err := p.ListViolations(ctx)
	if err != nil {
		t.Fatalf("list violations: %v", err)
	}
	matched := false
	for _, v := range list {
		if v.AppID == "vio-itest-1" {
			matched = true
			rec := v.BlobRecord()
			if rec["studentId"] != studentAppID || rec["pointsDeducted"] != 10 {
				t.Fatalf("violation blob record wrong: %+v", rec)
			}
		}
	}
	if !matched {
		t.Fatalf("ListViolations missing the shadowed violation")
	}

	// Idempotent re-sync keeps a single row.
	if err := p.SyncDomainFromState(ctx, doc); err != nil {
		t.Fatalf("sync 2: %v", err)
	}
	var count int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM student_violations WHERE app_id = 'vio-itest-1'`).Scan(&count); err != nil {
		t.Fatalf("count: %v", err)
	}
	if count != 1 {
		t.Fatalf("got %d violation rows after re-sync, want 1", count)
	}
}