package store

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"wesmk/internal/db"
)

func TestWhatsAppConsentAndHandshakeGateMessages(t *testing.T) {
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
	userID := "usr-wa-" + time.Now().Format("150405.000000")
	phone := fmt.Sprintf("0813%08d", suffix)
	_, _ = pool.Exec(ctx, `DELETE FROM users WHERE id = $1`, userID)
	if _, err := pool.Exec(ctx, `
		INSERT INTO users (id, identifier, full_name, role, phone_wa, password_hash, is_active)
		VALUES ($1, $2, 'Wali Uji', 'parent', $3, 'x', TRUE)
	`, userID, "wa-"+time.Now().Format("150405.000000"), phone); err != nil {
		t.Fatalf("insert user: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM users WHERE id = $1`, userID)
		_, _ = pool.Exec(context.Background(), `DELETE FROM notification_queues WHERE payload->>'to' = $1`, phone)
	})

	if err := service.SaveWAConsent(ctx, userID, phone, "2026-12-06", true); err != nil {
		t.Fatalf("opt in: %v", err)
	}
	contact, ok, err := service.WAContact(ctx, userID)
	if err != nil || !ok || contact.Verified || contact.WAAllowed() || contact.ConsentVersion != "2026-12-06" {
		t.Fatalf("contact after opt-in = %+v, %v %v", contact, ok, err)
	}

	if err := service.SetWAHandshakePIN(ctx, userID, "123456", time.Now().Add(10*time.Minute)); err != nil {
		t.Fatalf("set pin: %v", err)
	}
	if verified, _ := service.VerifyWAHandshake(ctx, userID, "000000"); verified {
		t.Fatal("wrong PIN must fail")
	}
	if verified, err := service.VerifyWAHandshake(ctx, userID, "123456"); err != nil || !verified {
		t.Fatalf("verify = %v, %v", verified, err)
	}
	contact, _, _ = service.WAContact(ctx, userID)
	if !contact.WAAllowed() {
		t.Fatalf("verified contact must allow messages: %+v", contact)
	}

	if err := service.SaveWAConsent(ctx, userID, phone, "2026-12-06", false); err != nil {
		t.Fatalf("opt out: %v", err)
	}
	contact, _, _ = service.WAContact(ctx, userID)
	if contact.WAAllowed() || !contact.OptedOut {
		t.Fatalf("opt-out contact = %+v", contact)
	}

	if err := service.EnqueueNotification(ctx, phone, "uji", "SKIPPED_NO_CONSENT", "opt-out"); err != nil {
		t.Fatalf("enqueue: %v", err)
	}
	var status string
	if err := pool.QueryRow(ctx, `SELECT status FROM notification_queues WHERE payload->>'to' = $1`, phone).Scan(&status); err != nil || status != "SKIPPED_NO_CONSENT" {
		t.Fatalf("queue status = %q, %v", status, err)
	}
}
