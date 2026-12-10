package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"wesmk/internal/config"
	"wesmk/internal/db"
	"wesmk/internal/store"
)

// newCallbackHarness wires the callback handler to a real Postgres pool. The
// handler is public (HMAC-authenticated), so no auth service or Redis is needed.
func newCallbackHarness(t *testing.T) (*pgxpool.Pool, *Server) {
	t.Helper()
	dsn := os.Getenv("WESMK_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("WESMK_TEST_DATABASE_URL not set")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	t.Cleanup(cancel)
	pool, err := db.Open(ctx, dsn)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(pool.Close)
	if err := db.Migrate(ctx, pool); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	storeDB := store.NewPostgres(pool)
	t.Cleanup(func() { _ = storeDB.ResetState(context.Background()) })
	return pool, &Server{
		cfg:     config.Config{PaymentWebhookSecret: "callback-secret", ReceiptSecret: "receipt-secret"},
		storeDB: storeDB,
	}
}

func postCallback(srv *Server, body string) *httptest.ResponseRecorder {
	timestamp := fmt.Sprint(time.Now().Unix())
	req := httptest.NewRequest(http.MethodPost, "/payments/callback", strings.NewReader(body))
	req.Header.Set("X-Wesmk-Timestamp", timestamp)
	req.Header.Set("X-Wesmk-Signature", signBody("callback-secret", timestamp, []byte(body)))
	rec := httptest.NewRecorder()
	srv.handlePaymentCallback(rec, req)
	return rec
}

// A rejected callback still means real money may have moved at the gateway.
// The state row is rolled back, so the rejection has to be recorded separately.
func TestPaymentCallbackRejectionIsAudited(t *testing.T) {
	pool, srv := newCallbackHarness(t)
	ctx := context.Background()
	if err := store.NewPostgres(pool).PutState(ctx, []byte(`{"paymentIntents":[],"invoices":[],"students":[],"ledger":[]}`)); err != nil {
		t.Fatalf("put state: %v", err)
	}

	rec := postCallback(srv, `{"intentId":"pi-tidak-ada","providerRef":"ref-uji","amount":150000}`)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("callback for an unknown intent = %d, want 404", rec.Code)
	}
	var detail string
	if err := pool.QueryRow(ctx, `
		SELECT detail::text FROM state_audit_log
		WHERE action = 'payment.callback.rejected'
		ORDER BY id DESC LIMIT 1
	`).Scan(&detail); err != nil {
		t.Fatalf("rejected callback left no audit row: %v", err)
	}
	if !strings.Contains(detail, "pi-tidak-ada") || !strings.Contains(detail, "ref-uji") {
		t.Fatalf("audit detail = %s, want the intent and provider reference", detail)
	}
}

func TestPaymentCallbackSettlesPendingIntentOnce(t *testing.T) {
	pool, srv := newCallbackHarness(t)
	ctx := context.Background()
	expires := time.Now().Add(30 * time.Minute).UTC().Format(time.RFC3339)
	state := fmt.Sprintf(`{
		"paymentIntents":[{"id":"pi-1","invoiceId":"inv-1","amount":150000,"status":"PENDING","expiresAt":%q}],
		"invoices":[{"id":"inv-1","studentId":"std-1","studentName":"Siswa Uji","finalAmount":150000,"paidAmount":0,"status":"UNPAID"}],
		"students":[],"ledger":[]
	}`, expires)
	if err := store.NewPostgres(pool).PutState(ctx, []byte(state)); err != nil {
		t.Fatalf("put state: %v", err)
	}

	body := `{"intentId":"pi-1","providerRef":"ref-1","amount":150000}`
	if rec := postCallback(srv, body); rec.Code != http.StatusOK {
		t.Fatalf("settle callback = %d (%s), want 200", rec.Code, rec.Body.String())
	}
	// A gateway retry must not credit the invoice twice.
	if rec := postCallback(srv, body); rec.Code != http.StatusOK {
		t.Fatalf("replayed callback = %d, want 200", rec.Code)
	}

	var raw []byte
	if err := pool.QueryRow(ctx, `SELECT data FROM app_state WHERE id = 1`).Scan(&raw); err != nil {
		t.Fatalf("read state: %v", err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("decode state: %v", err)
	}
	invoices, _ := doc["invoices"].([]any)
	if len(invoices) != 1 {
		t.Fatalf("invoices = %d, want 1", len(invoices))
	}
	invoice := invoices[0].(map[string]any)
	if paid, _ := invoice["paidAmount"].(float64); paid != 150000 {
		t.Fatalf("paidAmount = %v, want 150000 after one settlement", paid)
	}
	if status, _ := invoice["status"].(string); status != "PAID" {
		t.Fatalf("invoice status = %q, want PAID", status)
	}
	ledger, _ := doc["ledger"].([]any)
	if len(ledger) != 1 {
		t.Fatalf("ledger rows = %d, want 1 (replay must not add another)", len(ledger))
	}
	entry := ledger[0].(map[string]any)
	if txType, _ := entry["txType"].(string); txType != "PAYMENT_VA" {
		t.Fatalf("ledger txType = %q, want PAYMENT_VA", txType)
	}
	if receipt, _ := entry["receiptNumber"].(string); !strings.HasPrefix(receipt, "KWT-VA-") {
		t.Fatalf("receipt number = %q, want KWT-VA- prefix", receipt)
	}
}
