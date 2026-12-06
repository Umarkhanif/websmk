package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"time"

	"wesmk/internal/state"
	"wesmk/internal/store"
)

// autoBillingCheckInterval controls how often the server retries an automatic
// billing run that has not happened yet for the current period.
const autoBillingCheckInterval = 12 * time.Hour

// errAutoBillingDone aborts the state transaction when the period already has
// its automatic run, without writing an audit row or touching the document.
var errAutoBillingDone = errors.New("auto-billing already ran for this period")

// RunAutoBilling creates the current period's SPP invoices at most once per
// period. The marker is checked inside the locked state row, so restarted or
// concurrent servers never bill the same period twice. A failed run leaves no
// marker so the scheduler can retry after the missing tariff is added.
func (s *Server) RunAutoBilling(ctx context.Context, now time.Time) (state.InvoiceRunResult, bool, error) {
	period := now.Format("2006-01")
	var result state.InvoiceRunResult

	updated, err := s.storeDB.UpdateStateAudited(ctx, store.StateAudit{
		ActorID: "system",
		Role:    "system",
		Action:  "billing.auto",
	}, func(raw json.RawMessage) (json.RawMessage, error) {
		doc, err := decodeState(raw)
		if err != nil {
			return nil, err
		}
		if strVal(doc, "lastAutoBillingPeriod") == period {
			return nil, errAutoBillingDone
		}
		value, err := state.GenerateMonthlyInvoices(doc, period, now)
		result = value
		if err != nil {
			return nil, err
		}
		doc["lastAutoBillingPeriod"] = period
		doc["lastAutoBillingAt"] = now.UTC().Format(time.RFC3339)
		return json.Marshal(doc)
	})
	if errors.Is(err, errAutoBillingDone) {
		return result, false, nil
	}
	if err != nil {
		return result, false, err
	}
	s.syncDomainShadow(ctx, updated)
	return result, true, nil
}

// RunBillingScheduler runs the automatic monthly billing without an external
// cron: once at startup and then every autoBillingCheckInterval. In production
// this is what makes the run happen on the first of the month even though the
// process may start after midnight.
func (s *Server) RunBillingScheduler(ctx context.Context) {
	check := func(now time.Time) {
		result, ran, err := s.RunAutoBilling(ctx, now)
		if err != nil {
			log.Printf("[billing] auto-billing %s belum bisa dijalankan: %v", now.Format("2006-01"), err)
			return
		}
		if ran {
			log.Printf("[billing] auto-billing %s: %d tagihan dibuat, %d sudah ada, %d beasiswa penuh, %d tanpa tarif",
				result.Period, result.Created, result.Skipped, result.Discounted, result.NoTariff)
		}
	}

	check(time.Now())
	ticker := time.NewTicker(autoBillingCheckInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-ticker.C:
			check(now)
		}
	}
}
