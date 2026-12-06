package worker

import (
	"context"
	"errors"
	"log"
	"time"

	"wesmk/internal/store"
)

const maxNotificationAttempts = 5

// NotificationWorker consumes durable jobs from Postgres. Redis is only the
// wake-up signal: a restart or lost signal cannot lose a message.
type NotificationWorker struct {
	Store *store.Postgres
	Cache *store.Cache
	Send  func(ctx context.Context, phone, message string) error
}

// Run sweeps due jobs, then blocks for a signal or the sweep interval.
func (w *NotificationWorker) Run(ctx context.Context) {
	log.Printf("[worker] notification worker started")
	for {
		if ctx.Err() != nil {
			return
		}
		w.ProcessDue(ctx)
		id, err := w.Cache.WaitNotification(ctx, 5*time.Second)
		if err != nil {
			if errors.Is(err, context.Canceled) || ctx.Err() != nil {
				return
			}
			log.Printf("[worker] signal error: %v", err)
			time.Sleep(time.Second)
			continue
		}
		if id != "" {
			w.ProcessOne(ctx, id)
		}
	}
}

func (w *NotificationWorker) ProcessDue(ctx context.Context) {
	ids, err := w.Store.DueNotificationIDs(ctx, 50)
	if err != nil {
		log.Printf("[worker] list due: %v", err)
		return
	}
	for _, id := range ids {
		w.ProcessOne(ctx, id)
	}
}

func (w *NotificationWorker) ProcessOne(ctx context.Context, id string) bool {
	job, claimed, err := w.Store.ClaimNotification(ctx, id)
	if err != nil {
		log.Printf("[worker] claim %s: %v", id, err)
		return false
	}
	if !claimed {
		return false
	}
	sendErr := errors.New("payload tanpa nomor tujuan")
	if job.Phone != "" {
		sendErr = w.Send(ctx, job.Phone, job.Message)
	}
	if sendErr == nil {
		if err := w.Store.MarkNotificationSent(ctx, id); err != nil {
			log.Printf("[worker] mark sent %s: %v", id, err)
		}
		return true
	}
	dead, err := w.Store.RetryNotification(ctx, id, sendErr.Error(), maxNotificationAttempts)
	if err != nil {
		log.Printf("[worker] retry %s: %v", id, err)
		return false
	}
	if dead {
		_ = w.Cache.SignalDeadLetter(ctx, id)
		log.Printf("[worker] dead-letter %s after %d attempts: %v", id, job.Attempts+1, sendErr)
	}
	return false
}
