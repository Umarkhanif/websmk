package httpapi

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"wesmk/internal/db"
	"wesmk/internal/store"
)

func TestRunReconciliationRecordsDailyReport(t *testing.T) {
	dsn := os.Getenv("WESMK_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("WESMK_TEST_DATABASE_URL not set")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	pool, err := db.Open(ctx, dsn)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer pool.Close()
	if err := db.Migrate(ctx, pool); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	storeDB := store.NewPostgres(pool)
	if err := storeDB.ResetState(ctx); err != nil {
		t.Fatalf("reset state: %v", err)
	}

	balancedDoc := `{
		"invoices": [
			{"id":"inv-recon-1","invoiceNumber":"INV/2026/12/9001","studentId":"std-recon","studentName":"Budi","finalAmount":100000,"paidAmount":100000,"status":"PAID"}
		],
		"ledger": [
			{"id":1001,"invoiceId":"inv-recon-1","amountDelta":100000,"txType":"PAYMENT_CASH"}
		]
	}`
	if err := storeDB.PutState(ctx, json.RawMessage(balancedDoc)); err != nil {
		t.Fatalf("put state: %v", err)
	}
	srv := &Server{storeDB: storeDB, metrics: &httpMetrics{}}
	day := time.Date(2026, 12, 6, 2, 0, 0, 0, time.UTC)

	result, ran, err := srv.RunReconciliation(ctx, day)
	if err != nil || !ran {
		t.Fatalf("run pertama: ran=%v err=%v", ran, err)
	}
	if !result.Balanced() {
		t.Fatalf("harus seimbang: %+v", result.Issues)
	}
	if _, ran, err := srv.RunReconciliation(ctx, day.Add(time.Hour)); err != nil || ran {
		t.Fatalf("run kedua harus dilewati: ran=%v err=%v", ran, err)
	}

	// Next day with a ledger that no longer matches the invoice must alert.
	brokenDoc := strings.Replace(balancedDoc, `"amountDelta":100000`, `"amountDelta":90000`, 1)
	if err := storeDB.PutState(ctx, json.RawMessage(brokenDoc)); err != nil {
		t.Fatalf("put state kedua: %v", err)
	}
	nextDay := day.Add(24 * time.Hour)
	result, ran, err = srv.RunReconciliation(ctx, nextDay)
	if err != nil || !ran {
		t.Fatalf("run hari berikutnya: ran=%v err=%v", ran, err)
	}
	if result.Balanced() || len(result.Issues) != 1 {
		t.Fatalf("hasil = %+v, want satu selisih", result)
	}
	if result.Issues[0].Kind != "SELISIH_LEDGER" {
		t.Fatalf("jenis selisih = %q, want SELISIH_LEDGER", result.Issues[0].Kind)
	}

	recorder := httptest.NewRecorder()
	srv.handleMetrics(recorder, httptest.NewRequest("GET", "/api/metrics", nil))
	body := recorder.Body.String()
	if !strings.Contains(body, "wesmk_reconciliation_issues 1") {
		t.Fatalf("metrics tidak melaporkan selisih:\n%s", body)
	}
	if !strings.Contains(body, "wesmk_reconciliation_runs_total 2") {
		t.Fatalf("metrics tidak menghitung run:\n%s", body)
	}
}
