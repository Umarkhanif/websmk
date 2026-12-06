package state

import (
	"errors"
	"testing"
	"time"
)

func TestReconcileLedgerFindsAllDifferences(t *testing.T) {
	doc := mustDoc(t, `{
		"invoices": [
			{"id":"inv-1","studentName":"Budi","finalAmount":350000,"paidAmount":350000,"status":"PAID"},
			{"id":"inv-2","studentName":"Siti","finalAmount":300000,"paidAmount":100000,"status":"PARTIAL"},
			{"id":"inv-3","studentName":"Dedi","finalAmount":100000,"paidAmount":50000,"status":"UNPAID"},
			{"id":"inv-4","studentName":"Rina","finalAmount":100000,"paidAmount":120000,"status":"PAID"}
		],
		"ledger": [
			{"invoiceId":"inv-1","amountDelta":350000},
			{"invoiceId":"inv-2","amountDelta":150000},
			{"invoiceId":"inv-3","amountDelta":50000},
			{"invoiceId":"inv-4","amountDelta":100000},
			{"invoiceId":"inv-4","amountDelta":20000},
			{"invoiceId":"ghost","amountDelta":5000}
		]
	}`)

	result := ReconcileLedger(doc, time.Date(2026, 12, 6, 2, 0, 0, 0, time.UTC))
	if result.Balanced() {
		t.Fatal("rekonsiliasi harus menemukan selisih")
	}
	if result.Date != "2026-12-06" || result.InvoiceCount != 4 || result.LedgerCount != 6 {
		t.Fatalf("hitung = %+v, want date 2026-12-06, 4 tagihan, 6 entri", result)
	}
	if result.InvoicePaidTotal != 620000 || result.LedgerTotal != 675000 {
		t.Fatalf("total = %d/%d, want 620000/675000", result.InvoicePaidTotal, result.LedgerTotal)
	}

	kinds := map[string]string{}
	for _, issue := range result.Issues {
		kinds[issue.InvoiceID] = issue.Kind
	}
	if kinds["inv-1"] != "" {
		t.Fatalf("inv-1 seimbang, tapi dilaporkan %q", kinds["inv-1"])
	}
	if kinds["inv-2"] != ReconLedgerMismatch {
		t.Fatalf("inv-2 = %q, want %s", kinds["inv-2"], ReconLedgerMismatch)
	}
	if kinds["inv-3"] != ReconStatusMismatch {
		t.Fatalf("inv-3 = %q, want %s", kinds["inv-3"], ReconStatusMismatch)
	}
	if kinds["inv-4"] != ReconNominalInvalid {
		t.Fatalf("inv-4 = %q, want %s", kinds["inv-4"], ReconNominalInvalid)
	}
	if kinds["ghost"] != ReconLedgerOrphan {
		t.Fatalf("ghost = %q, want %s", kinds["ghost"], ReconLedgerOrphan)
	}
}

func TestReconcileLedgerBalanced(t *testing.T) {
	doc := mustDoc(t, `{
		"invoices": [
			{"id":"inv-1","studentName":"Budi","finalAmount":350000,"paidAmount":100000,"status":"PARTIAL"}
		],
		"ledger": [
			{"invoiceId":"inv-1","amountDelta":150000},
			{"invoiceId":"inv-1","amountDelta":-50000}
		]
	}`)

	result := ReconcileLedger(doc, time.Now())
	if !result.Balanced() {
		t.Fatalf("harus seimbang, dapat %+v", result.Issues)
	}
	if result.InvoicePaidTotal != 100000 || result.LedgerTotal != 100000 {
		t.Fatalf("total = %d/%d, want 100000/100000", result.InvoicePaidTotal, result.LedgerTotal)
	}
}

func TestCashPaymentRejectsOverpay(t *testing.T) {
	doc := mustDoc(t, `{
		"invoices": [
			{"id":"inv-cash","invoiceNumber":"INV/2026/12/1","studentId":"std-1","studentName":"Budi","finalAmount":100000,"paidAmount":60000,"status":"PARTIAL"}
		],
		"ledger": [
			{"id":1000,"invoiceId":"inv-cash","amountDelta":60000,"txType":"PAYMENT_CASH"}
		]
	}`)
	now := time.Date(2026, 12, 6, 2, 0, 0, 0, time.UTC)

	err := RecordCashPayment(doc, "inv-cash", 50000, "123456", "123456", "usr-1", "Bendahara", "secret", now)
	if !errors.Is(err, ErrInvalid) {
		t.Fatalf("kelebihan bayar = %v, want ErrInvalid", err)
	}
	if got := len(asList(doc["ledger"])); got != 1 {
		t.Fatalf("ledger = %d, want 1 setelah penolakan", got)
	}

	if err := RecordCashPayment(doc, "inv-cash", 40000, "123456", "123456", "usr-1", "Bendahara", "secret", now); err != nil {
		t.Fatalf("bayar sisa tagihan: %v", err)
	}
	result := ReconcileLedger(doc, now)
	if !result.Balanced() {
		t.Fatalf("setelah bayar pas harus seimbang: %+v", result.Issues)
	}
}
