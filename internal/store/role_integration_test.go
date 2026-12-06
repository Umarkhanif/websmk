package store

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"wesmk/internal/db"
)

func TestSetUserRole(t *testing.T) {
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
	userID := fmt.Sprintf("itest-role-user-%d", suffix)
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM users WHERE id = $1`, userID)
	})
	if _, err := pool.Exec(ctx, `
		INSERT INTO users (id, identifier, full_name, role, password_hash)
		VALUES ($1, $1, 'Uji Peran', 'teacher', 'x')
	`, userID); err != nil {
		t.Fatalf("insert user: %v", err)
	}

	found, err := p.SetUserRole(ctx, userID, "treasurer")
	if err != nil || !found {
		t.Fatalf("set role: found=%v err=%v", found, err)
	}
	var role string
	if err := pool.QueryRow(ctx, `SELECT role FROM users WHERE id = $1`, userID).Scan(&role); err != nil {
		t.Fatalf("read role: %v", err)
	}
	if role != "treasurer" {
		t.Fatalf("role = %q, want treasurer", role)
	}
}