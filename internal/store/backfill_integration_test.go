package store

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"wesmk/internal/db"
)

// The backfill copies students from the app_state blob. A demo or imported
// student has no users row yet, and skipping it left the normalized table empty
// while the log still claimed the rows were copied.
func TestBackfillKeepsStudentsWithoutAccount(t *testing.T) {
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
	t.Cleanup(func() { pool.Close() })
	if err := db.Migrate(ctx, pool); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	service := NewPostgres(pool)
	suffix := time.Now().UnixNano() % 1_000_000
	userID := fmt.Sprintf("usr-bf-%d", suffix)
	linkedApp := fmt.Sprintf("std-bf-linked-%d", suffix)
	orphanApp := fmt.Sprintf("std-bf-orphan-%d", suffix)
	nisnLinked := fmt.Sprintf("%010d", suffix)
	nisnOrphan := fmt.Sprintf("%010d", suffix+1)
	t.Cleanup(func() {
		ctx := context.Background()
		_, _ = pool.Exec(ctx, `DELETE FROM students WHERE app_id IN ($1, $2)`, linkedApp, orphanApp)
		_, _ = pool.Exec(ctx, `DELETE FROM users WHERE id = $1`, userID)
		_ = service.ResetState(ctx)
	})

	if _, err := pool.Exec(ctx, `
		INSERT INTO users (id, identifier, full_name, role, password_hash, is_active)
		VALUES ($1, $2, 'Siswa Tertaut', 'student', 'x', TRUE)
	`, userID, nisnLinked); err != nil {
		t.Fatalf("insert user: %v", err)
	}

	state := fmt.Sprintf(`{
		"students": [
			{"id": %q, "userId": %q, "nisn": %q, "fullName": "Siswa Tertaut"},
			{"id": %q, "userId": "usr-belum-ada", "nisn": %q, "fullName": "Siswa Tanpa Akun"}
		],
		"invoices": [], "attendances": [], "ledger": []
	}`, linkedApp, userID, nisnLinked, orphanApp, nisnOrphan)
	if err := service.PutState(ctx, []byte(state)); err != nil {
		t.Fatalf("put state: %v", err)
	}
	if err := service.BackfillDomainData(ctx); err != nil {
		t.Fatalf("backfill: %v", err)
	}

	var orphanUser *string
	if err := pool.QueryRow(ctx, `SELECT user_id FROM students WHERE app_id = $1`, orphanApp).Scan(&orphanUser); err != nil {
		t.Fatalf("student without account was not backfilled: %v", err)
	}
	if orphanUser != nil {
		t.Fatalf("student without account got user_id %q, want NULL", *orphanUser)
	}

	var linkedUser string
	if err := pool.QueryRow(ctx, `SELECT user_id FROM students WHERE app_id = $1`, linkedApp).Scan(&linkedUser); err != nil {
		t.Fatalf("linked student was not backfilled: %v", err)
	}
	if linkedUser != userID {
		t.Fatalf("linked student user_id = %q, want %q", linkedUser, userID)
	}

	// Admin profile edits must keep working before the account exists.
	if err := service.UpdateStudentProfile(ctx, orphanApp, StudentProfileUpdate{
		FullName: "Siswa Tanpa Akun (baru)", ParentName: "Orang Tua Uji",
	}); err != nil {
		t.Fatalf("update profile without account: %v", err)
	}
	var name string
	if err := pool.QueryRow(ctx, `SELECT full_name FROM students WHERE app_id = $1`, orphanApp).Scan(&name); err != nil {
		t.Fatalf("read profile: %v", err)
	}
	if name != "Siswa Tanpa Akun (baru)" {
		t.Fatalf("full_name = %q, want the edited name", name)
	}
}
