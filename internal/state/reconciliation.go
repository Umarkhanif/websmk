package state

import (
	"math"
	"time"
)

// Reconciliation issue kinds shown to operators.
const (
	ReconLedgerMismatch = "SELISIH_LEDGER"
	ReconLedgerOrphan   = "LEDGER_TANPA_TAGIHAN"
	ReconNominalInvalid = "NOMINAL_TIDAK_VALID"
	ReconStatusMismatch = "STATUS_TIDAK_COCOK"
)

// ReconciliationIssue is one concrete difference between what an invoice says
// was paid and what the append-only ledger recorded.
type ReconciliationIssue struct {
	Kind        string `json:"kind"`
	InvoiceID   string `json:"invoiceId,omitempty"`
	StudentName string `json:"studentName,omitempty"`
	Expected    int64  `json:"expected"`
	Actual      int64  `json:"actual"`
	Detail      string `json:"detail,omitempty"`
}

// ReconciliationResult is the daily balance check. Balanced means the ledger
// total for every invoice equals its paidAmount and every ledger row points at
// a real invoice.
type ReconciliationResult struct {
	Date             string                `json:"date"`
	InvoiceCount     int                   `json:"invoiceCount"`
	LedgerCount      int                   `json:"ledgerCount"`
	InvoicePaidTotal int64                 `json:"invoicePaidTotal"`
	LedgerTotal      int64                 `json:"ledgerTotal"`
	Issues           []ReconciliationIssue `json:"issues"`
}

func (r ReconciliationResult) Balanced() bool { return len(r.Issues) == 0 }

// ReconcileLedger compares the payment ledger with invoice paidAmount. It only
// reads the document; the caller persists the result and alerts on issues.
func ReconcileLedger(doc map[string]any, now time.Time) ReconciliationResult {
	result := ReconciliationResult{
		Date:   now.UTC().Format("2006-01-02"),
		Issues: []ReconciliationIssue{},
	}

	invoices := map[string]map[string]any{}
	for _, item := range asList(doc["invoices"]) {
		invoice := asMap(item)
		if invoice == nil {
			continue
		}
		id := recordID(invoice["id"])
		if id == "" {
			continue
		}
		invoices[id] = invoice
	}

	ledgerSums := map[string]int64{}
	for _, item := range asList(doc["ledger"]) {
		entry := asMap(item)
		if entry == nil {
			continue
		}
		result.LedgerCount++
		delta, _ := number(entry["amountDelta"])
		amount := int64(math.Round(delta))
		result.LedgerTotal += amount

		invoiceID := recordID(entry["invoiceId"])
		if _, ok := invoices[invoiceID]; !ok {
			result.Issues = append(result.Issues, ReconciliationIssue{
				Kind:        ReconLedgerOrphan,
				InvoiceID:   invoiceID,
				StudentName: text(entry["studentName"]),
				Actual:      amount,
				Detail:      "entri ledger tidak menunjuk tagihan yang ada",
			})
			continue
		}
		ledgerSums[invoiceID] += amount
	}

	for id, invoice := range invoices {
		paid, _ := number(invoice["paidAmount"])
		final, _ := number(invoice["finalAmount"])
		paidAmount := int64(math.Round(paid))
		finalAmount := int64(math.Round(final))

		result.InvoiceCount++
		result.InvoicePaidTotal += paidAmount

		if paidAmount < 0 || paidAmount > finalAmount {
			result.Issues = append(result.Issues, ReconciliationIssue{
				Kind:        ReconNominalInvalid,
				InvoiceID:   id,
				StudentName: text(invoice["studentName"]),
				Expected:    finalAmount,
				Actual:      paidAmount,
				Detail:      "paidAmount di luar rentang 0..finalAmount",
			})
		}

		if ledgerSum := ledgerSums[id]; ledgerSum != paidAmount {
			result.Issues = append(result.Issues, ReconciliationIssue{
				Kind:        ReconLedgerMismatch,
				InvoiceID:   id,
				StudentName: text(invoice["studentName"]),
				Expected:    paidAmount,
				Actual:      ledgerSum,
				Detail:      "paidAmount tidak sama dengan jumlah entri ledger",
			})
		}

		expectedStatus := invoiceStatus(paid, final)
		if recorded := text(invoice["status"]); recorded != "" && recorded != expectedStatus {
			result.Issues = append(result.Issues, ReconciliationIssue{
				Kind:        ReconStatusMismatch,
				InvoiceID:   id,
				StudentName: text(invoice["studentName"]),
				Detail:      "status tercatat " + recorded + ", seharusnya " + expectedStatus,
			})
		}
	}

	return result
}
