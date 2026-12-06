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

// reconciliationCheckInterval decides how quickly a missed daily run is caught
// up after a restart; the run itself is recorded at most once per date.
const reconciliationCheckInterval = 6 * time.Hour

// errReconciliationDone aborts the state transaction when today already has a
// recorded reconciliation, so restarts do not add duplicate runs.
var errReconciliationDone = errors.New("rekonsiliasi hari ini sudah dijalankan")

// RunReconciliation compares invoice paidAmount with the append-only ledger,
// stores the report, and alerts when the books do not balance. It is safe to
// call from a scheduler: the date marker lives in the locked state row.
func (s *Server) RunReconciliation(ctx context.Context, now time.Time) (state.ReconciliationResult, bool, error) {
	date := now.UTC().Format("2006-01-02")
	var result state.ReconciliationResult

	updated, err := s.storeDB.UpdateStateAudited(ctx, store.StateAudit{
		ActorID: "system",
		Role:    "system",
		Action:  "finance.reconcile",
	}, func(raw json.RawMessage) (json.RawMessage, error) {
		doc, err := decodeState(raw)
		if err != nil {
			return nil, err
		}
		runs := asMapSlice(doc["reconciliationRuns"])
		if len(runs) > 0 && strVal(runs[0], "date") == date {
			return nil, errReconciliationDone
		}

		result = state.ReconcileLedger(doc, now)
		storedIssues := result.Issues
		truncated := false
		if len(storedIssues) > 100 {
			storedIssues = storedIssues[:100]
			truncated = true
		}
		entry := map[string]any{
			"date":             result.Date,
			"createdAt":        now.UTC().Format(time.RFC3339),
			"balanced":         result.Balanced(),
			"invoiceCount":     result.InvoiceCount,
			"ledgerCount":      result.LedgerCount,
			"invoicePaidTotal": result.InvoicePaidTotal,
			"ledgerTotal":      result.LedgerTotal,
			"issueCount":       len(result.Issues),
			"issues":           storedIssues,
			"issuesTruncated":  truncated,
		}
		trimmed := []any{entry}
		for i, run := range runs {
			if i >= 30 {
				break
			}
			trimmed = append(trimmed, run)
		}
		doc["reconciliationRuns"] = trimmed
		return json.Marshal(doc)
	})
	if errors.Is(err, errReconciliationDone) {
		return result, false, nil
	}
	if err != nil {
		return result, false, err
	}

	s.metrics.reconciliationRuns.Add(1)
	s.metrics.reconciliationIssues.Store(int64(len(result.Issues)))
	s.syncDomainShadow(ctx, updated)

	if result.Balanced() {
		log.Printf("[reconciliation] %s seimbang: %d tagihan, total tercatat Rp%d",
			result.Date, result.InvoiceCount, result.InvoicePaidTotal)
	} else {
		log.Printf("[reconciliation] %s TIDAK SEIMBANG: %d selisih dari %d tagihan dan %d entri ledger",
			result.Date, len(result.Issues), result.InvoiceCount, result.LedgerCount)
		for i, issue := range result.Issues {
			if i >= 5 {
				log.Printf("[reconciliation] ... %d selisih lainnya, lihat reconciliationRuns di state", len(result.Issues)-i)
				break
			}
			log.Printf("[reconciliation] %s tagihan=%s siswa=%q expected=%d actual=%d (%s)",
				issue.Kind, issue.InvoiceID, issue.StudentName, issue.Expected, issue.Actual, issue.Detail)
		}
	}
	return result, true, nil
}

// RunReconciliationScheduler runs the daily reconciliation at startup and every
// reconciliationCheckInterval. The metrics it updates feed the "selisih != 0"
// alert in monitoring.
func (s *Server) RunReconciliationScheduler(ctx context.Context) {
	check := func(now time.Time) {
		if _, _, err := s.RunReconciliation(ctx, now); err != nil {
			log.Printf("[reconciliation] belum bisa dijalankan: %v", err)
		}
	}

	check(time.Now())
	ticker := time.NewTicker(reconciliationCheckInterval)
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
