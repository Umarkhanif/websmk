package state

import (
	"errors"
	"strings"
	"testing"
	"time"
)

const paymentState = `{
  "students": [
    {"id": "std-1", "fullName": "Budi"},
    {"id": "std-2", "fullName": "Rahma"}
  ],
  "invoices": [
    {"id": "inv-1", "studentId": "std-1", "studentName": "Budi", "finalAmount": 350000, "paidAmount": 100000, "status": "PARTIAL"},
    {"id": "inv-2", "studentId": "std-2", "studentName": "Rahma", "finalAmount": 200000, "paidAmount": 0, "status": "UNPAID"}
  ],
  "ledger": [],
  "paymentIntents": []
}`

const testSecret = "unit-test-receipt-secret"

func TestSettlePaymentIntentIssuesServerReceipt(t *testing.T) {
	doc := mustDoc(t, paymentState)
	now := time.Date(2026, 10, 25, 10, 0, 0, 0, time.UTC)

	intent, err := CreatePaymentIntent(doc, "std-1", "inv-1", now)
	if err != nil {
		t.Fatalf("create intent: %v", err)
	}
	result, err := SettlePaymentIntent(doc, intent.IntentID, "ref-1", 250000, testSecret, now)
	if err != nil {
		t.Fatalf("settle intent: %v", err)
	}
	if result.Amount != 250000 || result.Status != "PAID" {
		t.Fatalf("result = %+v, want 250000 PAID", result)
	}
	if !strings.HasPrefix(result.ReceiptNumber, "KWT-VA-") {
		t.Fatalf("receipt = %q, want a KWT-VA number", result.ReceiptNumber)
	}

	invoice := findInvoice(doc, "inv-1", "std-1")
	if paid, _ := number(invoice["paidAmount"]); paid != 350000 {
		t.Fatalf("invoice paid = %v, want 350000", paid)
	}
	if status := text(invoice["status"]); status != "PAID" {
		t.Fatalf("invoice status = %q, want PAID", status)
	}

	ledger := asList(doc["ledger"])
	if len(ledger) != 1 {
		t.Fatalf("ledger entries = %d, want 1", len(ledger))
	}
	entry := asMap(ledger[0])
	if got := text(entry["signatureHmac"]); got == "" || got == "hmac_sha256_" {
		t.Fatalf("ledger signature = %q, want a server HMAC", got)
	}
	expected := ReceiptSignature(testSecret, "inv-1", result.ReceiptNumber, 250000, result.PaidAt)
	if got := text(entry["signatureHmac"]); got != expected {
		t.Fatalf("ledger signature = %q, want %q", got, expected)
	}

	replay, err := SettlePaymentIntent(doc, intent.IntentID, "ref-1", 250000, testSecret, now.Add(time.Minute))
	if err != nil {
		t.Fatalf("replay payment: %v", err)
	}
	if !replay.AlreadyPaid || replay.ReceiptNumber != result.ReceiptNumber {
		t.Fatalf("replay = %+v, want the original receipt", replay)
	}
	if got := len(asList(doc["ledger"])); got != 1 {
		t.Fatalf("ledger entries after replay = %d, want 1", got)
	}
}

func TestPaymentIntentKeepsProviderVirtualAccount(t *testing.T) {
	doc := mustDoc(t, paymentState)
	now := time.Date(2026, 10, 25, 10, 30, 0, 0, time.UTC)
	expires := now.Add(12 * time.Hour)

	intent, err := CreatePaymentIntentWithVA(doc, "std-2", "inv-2", VAIssue{
		Number:    "8808123456789012",
		Provider:  "fake",
		ExpiresAt: expires,
	}, now)
	if err != nil {
		t.Fatalf("create intent with VA: %v", err)
	}
	if intent.VANumber != "8808123456789012" {
		t.Fatalf("VA = %q, want the provider number", intent.VANumber)
	}
	if intent.Provider != "fake" {
		t.Fatalf("result provider = %q, want fake", intent.Provider)
	}
	stored := findIntent(doc, intent.IntentID)
	if got := text(stored["provider"]); got != "fake" {
		t.Fatalf("provider = %q, want fake", got)
	}
	if got := text(stored["expiresAt"]); got != expires.UTC().Format(time.RFC3339) {
		t.Fatalf("expiresAt = %q, want the provider expiry", got)
	}

	pending, ok := PendingPaymentIntent(doc, "std-2", "inv-2", now.Add(time.Hour))
	if !ok || pending.IntentID != intent.IntentID || pending.VANumber != intent.VANumber {
		t.Fatalf("pending = %+v, %v, want the stored intent", pending, ok)
	}
	if _, ok := PendingPaymentIntent(doc, "std-1", "inv-2", now); ok {
		t.Fatal("foreign student must not see the intent")
	}
}

func TestPaymentIsScopedToTheOwner(t *testing.T) {
	doc := mustDoc(t, paymentState)

	if _, err := CreatePaymentIntent(doc, "std-1", "inv-2", time.Now()); !errors.Is(err, ErrNotFound) {
		t.Fatalf("foreign invoice error = %v, want ErrNotFound", err)
	}
	if _, err := CreatePaymentIntent(doc, "std-2", "inv-1", time.Now()); !errors.Is(err, ErrNotFound) {
		t.Fatalf("foreign intent error = %v, want ErrNotFound", err)
	}
	if _, err := CreatePaymentIntent(doc, "std-ghost", "inv-1", time.Now()); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown student error = %v, want ErrNotFound", err)
	}
}

func TestPaymentIntentIsReusedAndSettledByCallback(t *testing.T) {
	doc := mustDoc(t, paymentState)
	now := time.Date(2026, 10, 25, 11, 0, 0, 0, time.UTC)

	first, err := CreatePaymentIntent(doc, "std-2", "inv-2", now)
	if err != nil {
		t.Fatalf("create intent: %v", err)
	}
	if first.Status != "PENDING" || first.Amount != 200000 || first.VANumber == "" {
		t.Fatalf("intent = %+v, want a PENDING 200000 VA", first)
	}
	again, err := CreatePaymentIntent(doc, "std-2", "inv-2", now.Add(time.Minute))
	if err != nil {
		t.Fatalf("recreate intent: %v", err)
	}
	if again.IntentID != first.IntentID {
		t.Fatalf("intent id changed from %q to %q, want reuse", first.IntentID, again.IntentID)
	}
	if got := len(asList(doc["paymentIntents"])); got != 1 {
		t.Fatalf("intents = %d, want 1", got)
	}

	if _, err := SettlePaymentIntent(doc, "pi-missing", "ref-1", 200000, testSecret, now); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown intent error = %v, want ErrNotFound", err)
	}

	paid, err := SettlePaymentIntent(doc, first.IntentID, "ref-1", 200000, testSecret, now.Add(2*time.Minute))
	if err != nil {
		t.Fatalf("settle intent: %v", err)
	}
	if paid.Status != "PAID" || paid.AlreadyPaid {
		t.Fatalf("settled = %+v, want a first-time PAID", paid)
	}
	if got := len(asList(doc["ledger"])); got != 1 {
		t.Fatalf("ledger entries = %d, want 1", got)
	}

	replay, err := SettlePaymentIntent(doc, first.IntentID, "ref-1", 200000, testSecret, now.Add(3*time.Minute))
	if err != nil {
		t.Fatalf("replay settle: %v", err)
	}
	if !replay.AlreadyPaid {
		t.Fatalf("replay = %+v, want AlreadyPaid", replay)
	}
	if got := len(asList(doc["ledger"])); got != 1 {
		t.Fatalf("ledger entries after replay = %d, want 1", got)
	}
}

func TestExpiredPaymentIntentIsNotSettled(t *testing.T) {
	doc := mustDoc(t, paymentState)
	now := time.Date(2026, 10, 25, 12, 0, 0, 0, time.UTC)

	intent, err := CreatePaymentIntent(doc, "std-2", "inv-2", now)
	if err != nil {
		t.Fatalf("create intent: %v", err)
	}

	late := now.Add(48 * time.Hour)
	if _, err := SettlePaymentIntent(doc, intent.IntentID, "ref-late", 200000, testSecret, late); !errors.Is(err, ErrConflict) {
		t.Fatalf("late settlement error = %v, want ErrConflict", err)
	}
	if got := len(asList(doc["ledger"])); got != 0 {
		t.Fatalf("ledger entries = %d, want 0 for an expired intent", got)
	}

	fresh, err := CreatePaymentIntent(doc, "std-2", "inv-2", late)
	if err != nil {
		t.Fatalf("create fresh intent: %v", err)
	}
	if fresh.IntentID == intent.IntentID {
		t.Fatal("expired intent must not be reused")
	}
}

func TestPaymentCallbackRejectsAmountMismatch(t *testing.T) {
	doc := mustDoc(t, paymentState)
	now := time.Date(2026, 10, 25, 12, 30, 0, 0, time.UTC)

	intent, err := CreatePaymentIntent(doc, "std-2", "inv-2", now)
	if err != nil {
		t.Fatalf("create intent: %v", err)
	}
	if _, err := SettlePaymentIntent(doc, intent.IntentID, "ref-under", 199000, testSecret, now); !errors.Is(err, ErrInvalid) {
		t.Fatalf("underpayment error = %v, want ErrInvalid", err)
	}
	if _, err := SettlePaymentIntent(doc, intent.IntentID, "ref-over", 200001, testSecret, now); !errors.Is(err, ErrInvalid) {
		t.Fatalf("overpayment error = %v, want ErrInvalid", err)
	}
	if got := len(asList(doc["ledger"])); got != 0 {
		t.Fatalf("ledger entries = %d, want 0 after a rejected amount", got)
	}
	if status := text(findIntent(doc, intent.IntentID)["status"]); status != "PENDING" {
		t.Fatalf("intent status = %q, want PENDING", status)
	}
}

func TestPaymentCallbackRejectsDuplicateProviderRef(t *testing.T) {
	doc := mustDoc(t, paymentState)
	now := time.Date(2026, 10, 25, 13, 0, 0, 0, time.UTC)

	first, err := CreatePaymentIntent(doc, "std-2", "inv-2", now)
	if err != nil {
		t.Fatalf("create intent: %v", err)
	}
	if _, err := SettlePaymentIntent(doc, first.IntentID, "ref-shared", 200000, testSecret, now); err != nil {
		t.Fatalf("settle intent: %v", err)
	}

	second, err := CreatePaymentIntent(doc, "std-1", "inv-1", now)
	if err != nil {
		t.Fatalf("create second intent: %v", err)
	}
	if _, err := SettlePaymentIntent(doc, second.IntentID, "ref-shared", 250000, testSecret, now); !errors.Is(err, ErrConflict) {
		t.Fatalf("reused reference error = %v, want ErrConflict", err)
	}

	if _, err := SettlePaymentIntent(doc, first.IntentID, "ref-other", 200000, testSecret, now); !errors.Is(err, ErrConflict) {
		t.Fatalf("second reference for a paid intent = %v, want ErrConflict", err)
	}
	if got := len(asList(doc["ledger"])); got != 1 {
		t.Fatalf("ledger entries = %d, want 1", got)
	}
	if status := text(findInvoiceByID(doc, "inv-1")["status"]); status != "PARTIAL" {
		t.Fatalf("unrelated invoice status = %q, want PARTIAL", status)
	}
}

func TestStaleIntentsAreMarkedExpired(t *testing.T) {
	doc := mustDoc(t, paymentState)
	now := time.Date(2026, 10, 25, 14, 0, 0, 0, time.UTC)

	intent, err := CreatePaymentIntent(doc, "std-2", "inv-2", now)
	if err != nil {
		t.Fatalf("create intent: %v", err)
	}
	if expired := ExpireStalePaymentIntents(doc, now.Add(23*time.Hour)); expired != 0 {
		t.Fatalf("expired = %d before the TTL, want 0", expired)
	}
	if expired := ExpireStalePaymentIntents(doc, now.Add(25*time.Hour)); expired != 1 {
		t.Fatalf("expired = %d after the TTL, want 1", expired)
	}
	if status := text(findIntent(doc, intent.IntentID)["status"]); status != "EXPIRED" {
		t.Fatalf("intent status = %q, want EXPIRED", status)
	}
}

func TestReversalRestoresInvoiceAfterVAPayment(t *testing.T) {
	doc := mustDoc(t, paymentState)
	now := time.Date(2026, 10, 25, 15, 0, 0, 0, time.UTC)

	intent, err := CreatePaymentIntent(doc, "std-2", "inv-2", now)
	if err != nil {
		t.Fatalf("create intent: %v", err)
	}
	if _, err := SettlePaymentIntent(doc, intent.IntentID, "ref-paid", 200000, testSecret, now); err != nil {
		t.Fatalf("settle intent: %v", err)
	}

	otp, err := GenerateReversalOTP(doc, "", now)
	if err != nil {
		t.Fatalf("generate otp: %v", err)
	}
	ledgerID, _ := number(asMap(asList(doc["ledger"])[0])["id"])
	if err := ExecuteReversal(doc, int64(ledgerID), "refund VA", otp, "usr-b", "Bendahara", testSecret, now); err != nil {
		t.Fatalf("reversal: %v", err)
	}

	invoice := findInvoiceByID(doc, "inv-2")
	if status := text(invoice["status"]); status != "UNPAID" {
		t.Fatalf("invoice status = %q, want UNPAID after refund", status)
	}
	if paid, _ := number(invoice["paidAmount"]); paid != 0 {
		t.Fatalf("invoice paid = %v, want 0 after refund", paid)
	}
	if got := len(asList(doc["ledger"])); got != 2 {
		t.Fatalf("ledger entries = %d, want the payment and its reversal", got)
	}
}
