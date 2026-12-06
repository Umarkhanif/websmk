package worker

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"wesmk/internal/db"
	"wesmk/internal/store"
)

func TestNotificationWorkerSendsAndDeadLetters(t *testing.T) {
	dsn := os.Getenv("WESMK_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("WESMK_TEST_DATABASE_URL not set")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	pool, err := db.Open(ctx, dsn)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { pool.Close() })
	if err := db.Migrate(ctx, pool); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	service := store.NewPostgres(pool)
	cache := (*store.Cache)(nil)
	if redisURL := os.Getenv("WESMK_TEST_REDIS_URL"); redisURL != "" {
		cache, err = store.OpenCache(ctx, redisURL)
		if err != nil {
			t.Fatalf("redis: %v", err)
		}
		t.Cleanup(func() { cache.Close() })
	}
	phone := "081200009999"
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM notification_queues WHERE payload->>'to' = $1`, phone)
	})

	okWorker := &NotificationWorker{Store: service, Cache: cache, Send: func(context.Context, string, string) error { return nil }}
	id, err := service.EnqueueOutgoingNotification(ctx, phone, "halo")
	if err != nil {
		t.Fatalf("enqueue: %v", err)
	}
	if !okWorker.ProcessOne(ctx, id) {
		t.Fatal("expected job to be sent")
	}
	if status, _, _, err := service.NotificationStatus(ctx, id); err != nil || status != "SENT" {
		t.Fatalf("status = %q, %v", status, err)
	}

	failWorker := &NotificationWorker{Store: service, Cache: cache, Send: func(context.Context, string, string) error {
		return errors.New("gateway down")
	}}
	id, err = service.EnqueueOutgoingNotification(ctx, phone, "gagal")
	if err != nil {
		t.Fatalf("enqueue fail: %v", err)
	}
	for i := 0; i < maxNotificationAttempts; i++ {
		_, _ = pool.Exec(ctx, `UPDATE notification_queues SET next_attempt_at = now() WHERE id = $1`, id)
		failWorker.ProcessOne(ctx, id)
	}
	status, attempts, errMessage, err := service.NotificationStatus(ctx, id)
	if err != nil || status != "FAILED" || attempts != maxNotificationAttempts || errMessage != "gateway down" {
		t.Fatalf("dead letter = %q attempts=%d err=%q (%v)", status, attempts, errMessage, err)
	}
}
