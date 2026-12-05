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
