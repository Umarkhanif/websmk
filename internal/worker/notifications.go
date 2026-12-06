package worker

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"wesmk/internal/state"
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
	lastReminder := time.Time{}
	lastAlert := time.Time{}
	for {
		if ctx.Err() != nil {
			return
		}
		w.ProcessDue(ctx)
		if time.Since(lastReminder) >= 24*time.Hour {
			lastReminder = time.Now()
			w.EnqueueDueReminders(ctx)
		}
		if time.Since(lastAlert) >= 15*time.Minute {
			lastAlert = time.Now()
			w.AlertEmptyClasses(ctx)
		}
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

// EnqueueDueReminders enqueues SPP reminders in the H-3..H+7 window once per
// day, respecting WhatsApp consent (FR-FIN-08). Each reminded invoice is marked
// so a rerun the same day does not resend.
func (w *NotificationWorker) EnqueueDueReminders(ctx context.Context) {
	raw, err := w.Store.GetState(ctx)
	if err != nil || len(raw) == 0 {
		return
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		return
	}
	reminders := state.DueReminders(doc, time.Now())
	if len(reminders) == 0 {
		return
	}
	wib := time.FixedZone("WIB", 7*3600)
	today := time.Now().In(wib).Format("2006-01-02")
	changed := false
	queued := 0
	for _, r := range reminders {
		contact, ok, cErr := w.Store.ParentWAContact(ctx, r.StudentID)
		if cErr != nil || !ok || !contact.WAAllowed() {
			continue
		}
		jobID, qErr := w.Store.EnqueueOutgoingNotification(ctx, contact.Phone, r.Message)
		if qErr != nil {
			log.Printf("[reminder] enqueue %s: %v", r.InvoiceID, qErr)
			continue
		}
		markInvoiceReminded(doc, r.InvoiceID, today)
		changed = true
		queued++
		if sErr := w.Cache.SignalNotification(ctx, jobID); sErr != nil {
			log.Printf("[reminder] signal %s: %v", jobID, sErr)
		}
	}
	if changed {
		if pErr := w.Store.PutState(ctx, mustJSON(doc)); pErr != nil {
			log.Printf("[reminder] persist: %v", pErr)
		}
	}
	log.Printf("[reminder] queued %d SPP reminders", queued)
}

func markInvoiceReminded(doc map[string]any, invoiceID, today string) {
	list, _ := doc["invoices"].([]any)
	for _, item := range list {
		inv, _ := item.(map[string]any)
		if inv == nil {
			continue
		}
		id, _ := inv["id"].(string)
		if id == invoiceID {
			inv["lastReminderAt"] = today
		}
	}
}

func mustJSON(v any) []byte {
	b, _ := json.Marshal(v)
	return b
}

// AlertEmptyClasses flags ongoing scheduled classes that have no matching class
// journal (a potential empty class) at most every 15 minutes (FR-PKT-04). Alerts
// are logged and, when WESMK_ALERT_PHONE is set, enqueued to that number.
func (w *NotificationWorker) AlertEmptyClasses(ctx context.Context) {
	doc, err := w.Store.GetState(ctx)
	if err != nil || len(doc) == 0 {
		return
	}
	var stateDoc map[string]any
	if err := json.Unmarshal(doc, &stateDoc); err != nil {
		return
	}
	journal, _ := stateDoc["classJournal"].(map[string]any)
	journalClass, _ := journal["className"].(string)
	rows, err := w.Store.ListSchedules(ctx)
	if err != nil {
		return
	}
	wib := time.FixedZone("WIB", 7*3600)
	now := time.Now().In(wib)
	today := int(now.Weekday())
	if today == 0 {
		today = 7
	}
	nowMin := now.Hour()*60 + now.Minute()
	parse := func(s string) int {
		t, err := time.Parse("15:04", s)
		if err != nil {
			return -1
		}
		return t.Hour()*60 + t.Minute()
	}
	alertPhone := os.Getenv("WESMK_ALERT_PHONE")
	count := 0
	for _, s := range rows {
		if s.DayOfWeek != today {
			continue
		}
		start, end := parse(s.StartTime), parse(s.EndTime)
		if start < 0 || end < 0 || nowMin < start || nowMin > end {
			continue
		}
		if journalClass != "" && strings.EqualFold(journalClass, s.ClassName) {
			continue
		}
		count++
		msg := fmt.Sprintf("POTENSI KELAS KOSONG: %s (%s) jam %s-%s tanpa jurnal.", s.ClassName, s.SubjectID, s.StartTime, s.EndTime)
		log.Printf("[piket] %s", msg)
		if alertPhone != "" {
			if jobID, qErr := w.Store.EnqueueOutgoingNotification(ctx, alertPhone, msg); qErr == nil {
				_ = w.Cache.SignalNotification(ctx, jobID)
			}
		}
	}
	if count > 0 {
		log.Printf("[piket] %d potential empty classes flagged", count)
	}
}
