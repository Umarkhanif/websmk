package state

import (
	"errors"
	"testing"
	"time"
)

func billingDoc(t *testing.T) map[string]any {
	t.Helper()
	return mustDoc(t, `{
		"academicYear": "2026/2027",
		"students": [
			{"id":"std-1","fullName":"Budi","classroomName":"XII TKJ 1","majorCode":"TKJ","discountPercent":0},
			{"id":"std-2","fullName":"Siti","classroomName":"XI RPL 1","majorCode":"RPL","discountPercent":50},
			{"id":"std-3","fullName":"Alumni","classroomName":"XII TKJ 1","majorCode":"TKJ","isAlumni":true}
		],
		"invoices": []
	}`)
}

func TestGenerateMonthlyInvoicesIsIdempotent(t *testing.T) {
	doc := billingDoc(t)
	now := time.Date(2026, 10, 1, 8, 0, 0, 0, time.UTC)

	if err := UpsertFeeTariff(doc, "SPP", "", "XII", 350000, 10, now); err != nil {
		t.Fatalf("tarif XII: %v", err)
	}
	if err := UpsertFeeTariff(doc, "SPP", "", "XI", 300000, 10, now); err != nil {
		t.Fatalf("tarif XI: %v", err)
	}

	first, err := GenerateMonthlyInvoices(doc, "2026-10", now)
	if err != nil {
		t.Fatalf("run pertama: %v", err)
	}
	if first.Created != 2 || first.Skipped != 0 {
		t.Fatalf("run pertama = %+v, want created 2 skipped 0", first)
	}

	second, err := GenerateMonthlyInvoices(doc, "2026-10", now)
	if err != nil {
		t.Fatalf("run kedua: %v", err)
	}
	if second.Created != 0 || second.Skipped != 2 {
		t.Fatalf("run kedua = %+v, want created 0 skipped 2", second)
	}

	if got := len(asList(doc["invoices"])); got != 2 {
		t.Fatalf("invoices = %d, want 2", got)
	}
	for _, item := range asList(doc["invoices"]) {
		inv := asMap(item)
		if text(inv["studentId"]) == "std-2" {
			if got, _ := number(inv["finalAmount"]); got != 150000 {
				t.Fatalf("tagihan beasiswa 50%% = %v, want 150000", got)
			}
		}
		if text(inv["studentId"]) == "std-3" {
			t.Fatal("alumni must not receive an invoice")
		}
	}
}

func TestGenerateMonthlyInvoicesUsesMostSpecificTariff(t *testing.T) {
	doc := billingDoc(t)
	now := time.Date(2026, 10, 1, 8, 0, 0, 0, time.UTC)

	if err := UpsertFeeTariff(doc, "SPP", "", "", 250000, 10, now); err != nil {
		t.Fatalf("tarif umum: %v", err)
	}
	if err := UpsertFeeTariff(doc, "SPP", "TKJ", "XII", 400000, 10, now); err != nil {
		t.Fatalf("tarif TKJ XII: %v", err)
	}

	if _, err := GenerateMonthlyInvoices(doc, "2026-11", now); err != nil {
		t.Fatalf("generate: %v", err)
	}
	for _, item := range asList(doc["invoices"]) {
		inv := asMap(item)
		if text(inv["studentId"]) == "std-1" {
			if got, _ := number(inv["finalAmount"]); got != 400000 {
				t.Fatalf("tagihan TKJ XII = %v, want 400000", got)
			}
		}
		if text(inv["studentId"]) == "std-2" {
			if got, _ := number(inv["finalAmount"]); got != 125000 {
				t.Fatalf("tagihan RPL (umum - 50%%) = %v, want 125000", got)
			}
		}
	}
}

func TestGenerateMonthlyInvoicesRecordsExceptions(t *testing.T) {
	doc := billingDoc(t)
	students := asList(doc["students"])
	asMap(students[1])["discountPercent"] = 100
	// std-2 becomes a full-scholarship student; std-1 has no tariff at all.
	doc["students"] = students

	now := time.Date(2026, 10, 1, 8, 0, 0, 0, time.UTC)
	if _, err := GenerateMonthlyInvoices(doc, "2026-10", now); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("tanpa tarif harus ErrUnavailable, dapat %v", err)
	}

	if err := UpsertFeeTariff(doc, "SPP", "", "XI", 300000, 10, now); err != nil {
		t.Fatalf("tarif XI: %v", err)
	}
	result, err := GenerateMonthlyInvoices(doc, "2026-10", now)
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if result.Created != 0 || result.Discounted != 1 || result.NoTariff != 1 {
		t.Fatalf("result = %+v, want created 0, beasiswa penuh 1, tanpa tarif 1", result)
	}
	exceptions := asList(doc["billingExceptions"])
	if len(exceptions) != 2 {
		t.Fatalf("exceptions = %d, want 2: %v", len(exceptions), exceptions)
	}
	reasons := map[string]bool{}
	for _, item := range exceptions {
		entry := asMap(item)
		reasons[text(entry["reason"])] = true
		if text(entry["period"]) != "2026-10" {
			t.Fatalf("periode pengecualian = %q, want 2026-10", text(entry["period"]))
		}
	}
	if !reasons["TARIF_HILANG"] || !reasons["BEASISWA_PENUH"] {
		t.Fatalf("alasan pengecualian = %v, want TARIF_HILANG dan BEASISWA_PENUH", reasons)
	}

	if _, err := GenerateMonthlyInvoices(doc, "2026-10", now); err != nil {
		t.Fatalf("run kedua: %v", err)
	}
	if got := len(asList(doc["billingExceptions"])); got != 2 {
		t.Fatalf("pengecualian setelah run kedua = %d, want 2 (tidak duplikat)", got)
	}
}

func TestGenerateMonthlyInvoicesRequiresTariff(t *testing.T) {
	doc := billingDoc(t)
	if _, err := GenerateMonthlyInvoices(doc, "2026-10", time.Now()); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("error = %v, want ErrUnavailable", err)
	}
}

func TestGenerateMonthlyInvoicesRejectsBadPeriod(t *testing.T) {
	doc := billingDoc(t)
	if _, err := GenerateMonthlyInvoices(doc, "Oktober", time.Now()); !errors.Is(err, ErrInvalid) {
		t.Fatalf("error = %v, want ErrInvalid", err)
	}
}

func TestDueRemindersWindow(t *testing.T) {
	now := time.Date(2026, 12, 6, 8, 0, 0, 0, time.UTC)
	doc := map[string]any{
		"students": []any{map[string]any{"id": "std-1", "fullName": "Budi", "parentPhone": "0812"}},
		"invoices": []any{
			map[string]any{"id": "inv-a", "studentId": "std-1", "studentName": "Budi", "status": "UNPAID", "dueDate": "2026-12-07"},
			map[string]any{"id": "inv-b", "studentId": "std-1", "studentName": "Budi", "status": "UNPAID", "dueDate": "2026-12-20"},
			map[string]any{"id": "inv-c", "studentId": "std-1", "studentName": "Budi", "status": "PAID", "dueDate": "2026-12-07"},
		},
	}
	got := DueReminders(doc, now)
	if len(got) != 1 || got[0].InvoiceID != "inv-a" {
		t.Fatalf("got %+v, want only inv-a in the H-3..H+7 window", got)
	}
	if got[0].Phone != "0812" {
		t.Fatalf("phone = %q, want parent phone", got[0].Phone)
	}
}
