package state

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math"
	"strings"
	"time"
)

type PaymentResult struct {
	IntentID      string `json:"intentId"`
	InvoiceID     string `json:"invoiceId"`
	Status        string `json:"status"`
	Amount        int64  `json:"amount"`
	VANumber      string `json:"vaNumber"`
	Provider      string `json:"provider,omitempty"`
	ReceiptNumber string `json:"receiptNumber,omitempty"`
	ExpiresAt     string `json:"expiresAt,omitempty"`
	PaidAt        string `json:"paidAt,omitempty"`
	AlreadyPaid   bool   `json:"alreadyPaid,omitempty"`
}

// VAIssue carries a virtual account issued by the payment provider. A zero
// value keeps the local development fallback number.
type VAIssue struct {
	Number    string
	Provider  string
	ExpiresAt time.Time
}

// CreatePaymentIntent records a pending VA payment without changing the
// invoice. The gateway settles it later through the signed webhook.
func CreatePaymentIntent(doc map[string]any, studentID, invoiceID string, now time.Time) (PaymentResult, error) {
	return CreatePaymentIntentWithVA(doc, studentID, invoiceID, VAIssue{}, now)
}

// CreatePaymentIntentWithVA is CreatePaymentIntent for a VA already issued by
// the provider, so the stored number is the one a parent actually pays.
func CreatePaymentIntentWithVA(doc map[string]any, studentID, invoiceID string, va VAIssue, now time.Time) (PaymentResult, error) {
	ExpireStalePaymentIntents(doc, now)
	invoice, _, err := payableInvoice(doc, studentID, invoiceID)
	if err != nil {
		return PaymentResult{}, err
	}
	if intent := pendingIntent(doc, invoiceID, studentID, now); intent != nil {
		return intentResult(intent), nil
	}

	intent := newIntent(invoiceID, studentID, dueAmount(invoice), va, now)
	doc["paymentIntents"] = append(asList(doc["paymentIntents"]), intent)
	return intentResult(intent), nil
}

// PendingPaymentIntent reports an existing unexpired intent so the handler can
// reuse it without calling the provider again.
func PendingPaymentIntent(doc map[string]any, studentID, invoiceID string, now time.Time) (PaymentResult, bool) {
	intent := pendingIntent(doc, invoiceID, studentID, now)
	if intent == nil {
		return PaymentResult{}, false
	}
	return intentResult(intent), true
}

// PayableAmount returns the outstanding amount of an invoice owned by student.
func PayableAmount(doc map[string]any, studentID, invoiceID string) (int64, error) {
	invoice, _, err := payableInvoice(doc, studentID, invoiceID)
	if err != nil {
		return 0, err
	}
	return dueAmount(invoice), nil
}

// SettlePaymentIntent is the production path after a gateway callback. It is
// idempotent per provider reference: replaying the same callback returns the
// original receipt, while a different reference for a paid intent is refused so
// the gateway reconciles instead of double-crediting the invoice.
func SettlePaymentIntent(doc map[string]any, intentID, providerRef string, amount int64, receiptSecret string, now time.Time) (PaymentResult, error) {
	intent := findIntent(doc, intentID)
	if intent == nil {
		return PaymentResult{}, fmt.Errorf("%w: payment intent", ErrNotFound)
	}
	providerRef = strings.TrimSpace(providerRef)
	if providerRef == "" || amount <= 0 {
		return PaymentResult{}, fmt.Errorf("%w: referensi atau nominal callback", ErrInvalid)
	}
	if text(intent["status"]) == "PAID" {
		if ref := text(intent["providerRef"]); ref != "" && ref != providerRef {
			return PaymentResult{}, fmt.Errorf("%w: intent sudah dibayar dengan referensi lain", ErrConflict)
		}
		result := intentResult(intent)
		result.AlreadyPaid = true
		return result, nil
	}
	if text(intent["status"]) != "PENDING" {
		return PaymentResult{}, fmt.Errorf("%w: status payment intent", ErrConflict)
	}
	if intentExpired(intent, now) {
		intent["status"] = "EXPIRED"
		return PaymentResult{}, fmt.Errorf("%w: virtual account kedaluwarsa", ErrConflict)
	}
	// One gateway reference may settle exactly one intent.
	if other := intentByProviderRef(doc, providerRef); other != nil && text(other["id"]) != intentID {
		return PaymentResult{}, fmt.Errorf("%w: referensi pembayaran sudah dipakai", ErrConflict)
	}
	quoted, _ := number(intent["amount"])
	if int64(math.Round(quoted)) != amount {
		return PaymentResult{}, fmt.Errorf("%w: nominal callback tidak sama dengan intent", ErrInvalid)
	}
	invoice := findInvoiceByID(doc, text(intent["invoiceId"]))
	if invoice == nil {
		return PaymentResult{}, fmt.Errorf("%w: tagihan", ErrNotFound)
	}
	if dueAmount(invoice) != amount {
		return PaymentResult{}, fmt.Errorf("%w: nominal tagihan sudah berubah", ErrConflict)
	}
	return settleIntent(doc, intent, providerRef, amount, receiptSecret, now)
}

func settleIntent(doc map[string]any, intent map[string]any, providerRef string, amount int64, receiptSecret string, now time.Time) (PaymentResult, error) {
	invoiceID := text(intent["invoiceId"])
	invoice := findInvoiceByID(doc, invoiceID)
	if invoice == nil {
		return PaymentResult{}, fmt.Errorf("%w: tagihan", ErrNotFound)
	}

	receiptNumber := "KWT-VA-" + now.UTC().Format("20060102") + "-" + randomHex(2)
	createdAt := now.UTC().Format(time.RFC3339)
	signature := ReceiptSignature(receiptSecret, invoiceID, receiptNumber, amount, createdAt)

	final := invoiceAmount(invoice)
	paid, _ := number(invoice["paidAmount"])
	paid += float64(amount)
	if paid > final {
		paid = final
	}
	invoice["paidAmount"] = paid
	invoice["status"] = invoiceStatus(paid, final)

	entry := map[string]any{
		"id":                   nextLedgerID(doc),
		"invoiceId":            invoiceID,
		"receiptNumber":        receiptNumber,
		"txType":               "PAYMENT_VA",
		"amountDelta":          float64(amount),
		"studentName":          text(invoice["studentName"]),
		"actorUserId":          "payment-gateway",
		"actorName":            "Payment Gateway (VA)",
		"treasurerPinVerified": false,
		"signatureHmac":        signature,
		"createdAt":            createdAt,
	}
	doc["ledger"] = append([]any{entry}, asList(doc["ledger"])...)

	intent["status"] = "PAID"
	intent["amount"] = float64(amount)
	intent["paidAt"] = createdAt
	intent["receiptNumber"] = receiptNumber
	intent["providerRef"] = providerRef

	return intentResult(intent), nil
}

// ExpireStalePaymentIntents flips past-due PENDING intents to EXPIRED so reports
// do not show a payable VA that the gateway already rejects.
func ExpireStalePaymentIntents(doc map[string]any, now time.Time) int {
	expired := 0
	for _, item := range asList(doc["paymentIntents"]) {
		intent := asMap(item)
		if intent != nil && text(intent["status"]) == "PENDING" && intentExpired(intent, now) {
			intent["status"] = "EXPIRED"
			expired++
		}
	}
	return expired
}

func intentByProviderRef(doc map[string]any, providerRef string) map[string]any {
	for _, item := range asList(doc["paymentIntents"]) {
		intent := asMap(item)
		if intent != nil && text(intent["providerRef"]) == providerRef {
			return intent
		}
	}
	return nil
}

func findInvoiceByID(doc map[string]any, invoiceID string) map[string]any {
	for _, item := range asList(doc["invoices"]) {
		invoice := asMap(item)
		if invoice != nil && recordID(invoice["id"]) == invoiceID {
			return invoice
		}
	}
	return nil
}

func invoiceStatus(paid, final float64) string {
	switch {
	case final > 0 && paid >= final:
		return "PAID"
	case paid > 0:
		return "PARTIAL"
	default:
		return "UNPAID"
	}
}

func payableInvoice(doc map[string]any, studentID, invoiceID string) (map[string]any, map[string]any, error) {
	student := findStudent(doc, studentID)
	if student == nil {
		return nil, nil, fmt.Errorf("%w: profil siswa", ErrNotFound)
	}
	invoice := findInvoice(doc, invoiceID, studentID)
	if invoice == nil {
		return nil, nil, fmt.Errorf("%w: tagihan", ErrNotFound)
	}
	if text(invoice["status"]) == "PAID" || dueAmount(invoice) <= 0 {
		return nil, nil, fmt.Errorf("%w: tagihan sudah lunas", ErrConflict)
	}
	return invoice, student, nil
}

func findInvoice(doc map[string]any, invoiceID, studentID string) map[string]any {
	for _, item := range asList(doc["invoices"]) {
		invoice := asMap(item)
		if invoice != nil && recordID(invoice["id"]) == invoiceID && text(invoice["studentId"]) == studentID {
			return invoice
		}
	}
	return nil
}

func newIntent(invoiceID, studentID string, amount int64, va VAIssue, now time.Time) map[string]any {
	number := strings.TrimSpace(va.Number)
	if number == "" {
		number = vaNumber(now)
	}
	provider := strings.TrimSpace(va.Provider)
	if provider == "" {
		provider = "va"
	}
	expiresAt := va.ExpiresAt
	if expiresAt.IsZero() {
		expiresAt = now.Add(24 * time.Hour)
	}
	// A random suffix keeps two intents created in the same nanosecond (tests,
	// frozen clocks, fast retries) from sharing an id.
	return map[string]any{
		"id":        fmt.Sprintf("pi-%d-%s", now.UnixNano(), strings.ToLower(randomHex(3))),
		"invoiceId": invoiceID,
		"studentId": studentID,
		"amount":    float64(amount),
		"status":    "PENDING",
		"vaNumber":  number,
		"provider":  provider,
		"createdAt": now.UTC().Format(time.RFC3339),
		"expiresAt": expiresAt.UTC().Format(time.RFC3339),
	}
}

func pendingIntent(doc map[string]any, invoiceID, studentID string, now time.Time) map[string]any {
	for _, item := range asList(doc["paymentIntents"]) {
		intent := asMap(item)
		if intent != nil &&
			text(intent["invoiceId"]) == invoiceID &&
			text(intent["studentId"]) == studentID &&
			text(intent["status"]) == "PENDING" &&
			!intentExpired(intent, now) {
			return intent
		}
	}
	return nil
}

func intentExpired(intent map[string]any, now time.Time) bool {
	expiresAt, err := time.Parse(time.RFC3339, text(intent["expiresAt"]))
	if err != nil {
		return false
	}
	return !now.Before(expiresAt)
}

func findIntent(doc map[string]any, intentID string) map[string]any {
	for _, item := range asList(doc["paymentIntents"]) {
		intent := asMap(item)
		if intent != nil && text(intent["id"]) == intentID {
			return intent
		}
	}
	return nil
}

func intentResult(intent map[string]any) PaymentResult {
	amount, _ := number(intent["amount"])
	return PaymentResult{
		IntentID:      text(intent["id"]),
		InvoiceID:     text(intent["invoiceId"]),
		Status:        text(intent["status"]),
		Amount:        int64(amount),
		VANumber:      text(intent["vaNumber"]),
		Provider:      text(intent["provider"]),
		ReceiptNumber: text(intent["receiptNumber"]),
		ExpiresAt:     text(intent["expiresAt"]),
		PaidAt:        text(intent["paidAt"]),
	}
}

func dueAmount(invoice map[string]any) int64 {
	finalAmount := invoiceAmount(invoice)
	paid, _ := number(invoice["paidAmount"])
	amount := int64(math.Round(finalAmount)) - int64(math.Round(paid))
	if amount < 0 {
		return 0
	}
	return amount
}

func invoiceAmount(invoice map[string]any) float64 {
	finalAmount, _ := number(invoice["finalAmount"])
	return finalAmount
}

func nextLedgerID(doc map[string]any) int64 {
	var maxID int64
	for _, item := range asList(doc["ledger"]) {
		record := asMap(item)
		if record == nil {
			continue
		}
		if id, ok := number(record["id"]); ok && int64(id) > maxID {
			maxID = int64(id)
		}
	}
	if maxID < 1000 {
		maxID = 1000
	}
	return maxID + 1
}

func vaNumber(now time.Time) string {
	return fmt.Sprintf("88019%06d", now.UnixNano()%1_000_000)
}

func randomHex(bytesCount int) string {
	buf := make([]byte, bytesCount)
	if _, err := rand.Read(buf); err != nil {
		return strings.ToUpper(fmt.Sprintf("%x", time.Now().UnixNano()%0xffff))
	}
	return strings.ToUpper(hex.EncodeToString(buf))
}

// ReceiptSignature is reproducible so a public verification endpoint can
// validate a receipt without trusting the browser.
func ReceiptSignature(secret, invoiceID, receiptNumber string, amount int64, createdAt string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	fmt.Fprintf(mac, "%s|%s|%d|%s", invoiceID, receiptNumber, amount, createdAt)
	return hex.EncodeToString(mac.Sum(nil))
}
