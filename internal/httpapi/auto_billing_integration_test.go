package httpapi

import (
	"context"
	"encoding/json"
	"os"
	"testing"
	"time"

	"wesmk/internal/db"
	"wesmk/internal/store"
)

// TestRunAutoBillingOncePerPeriod exercises the scheduler against Postgres: the
// first call bills the period, the second is a no-op even when the document
// changed, and skipped students leave exception records.
func TestRunAutoBillingOncePerPeriod(t *testing.T) {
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

	doc := `{
		"academicYear": "2026/2027",
		"students": [
			{"id":"std-auto-1","nisn":"111","fullName":"Budi","classroomName":"XII TKJ 1","majorCode":"TKJ"},
			{"id":"std-auto-2","nisn":"222","fullName":"Siti","classroomName":"XI RPL 1","majorCode":"RPL","discountPercent":100},
			{"id":"std-auto-3","nisn":"333","fullName":"Tanpa Tarif","classroomName":"XII RPL 1","majorCode":"RPL"}
		],
		"feeTariffs": [
			{"id":"tariff-spp-XII-TKJ","type":"SPP","gradeLevel":"XII","majorCode":"TKJ","academicYear":"2026/2027","amount":350000,"dueDay":10},
			{"id":"tariff-spp-XI-RPL","type":"SPP","gradeLevel":"XI","majorCode":"RPL","academicYear":"2026/2027","amount":300000,"dueDay":10}
		],
		"invoices": []
	}`
	if err := storeDB.PutState(ctx, json.RawMessage(doc)); err != nil {
		t.Fatalf("put state: %v", err)
	}
	srv := &Server{storeDB: storeDB}
	now := time.Date(2026, 10, 1, 0, 5, 0, 0, time.UTC)

	first, ran, err := srv.RunAutoBilling(ctx, now)
	if err != nil || !ran {
		t.Fatalf("run pertama: ran=%v err=%v", ran, err)
	}
	if first.Created != 1 || first.Discounted != 1 || first.NoTariff != 1 {
		t.Fatalf("run pertama = %+v, want created 1, beasiswa penuh 1, tanpa tarif 1", first)
	}

	second, ran, err := srv.RunAutoBilling(ctx, now.Add(2*time.Hour))
	if err != nil {
		t.Fatalf("run kedua: %v", err)
	}
	if ran || second.Created != 0 {
		t.Fatalf("run kedua = %+v ran=%v, want tidak jalan lagi", second, ran)
	}

	raw, err := storeDB.GetState(ctx)
	if err != nil {
		t.Fatalf("get state: %v", err)
	}
	var saved map[string]any
	if err := json.Unmarshal(raw, &saved); err != nil {
		t.Fatalf("decode state: %v", err)
	}
	if got := strVal(saved, "lastAutoBillingPeriod"); got != "2026-10" {
		t.Fatalf("lastAutoBillingPeriod = %q, want 2026-10", got)
	}
	if got := len(asMapSlice(saved["invoices"])); got != 1 {
		t.Fatalf("invoices = %d, want 1", got)
	}
	exceptions := asMapSlice(saved["billingExceptions"])
	if len(exceptions) != 2 {
		t.Fatalf("billingExceptions = %d, want 2: %v", len(exceptions), exceptions)
	}

	// Next period runs again, so the marker is per period, not permanent.
	next, ran, err := srv.RunAutoBilling(ctx, time.Date(2026, 11, 1, 0, 5, 0, 0, time.UTC))
	if err != nil || !ran {
		t.Fatalf("run periode baru: ran=%v err=%v", ran, err)
	}
	if next.Created != 1 {
		t.Fatalf("run periode baru = %+v, want created 1", next)
	}
}
