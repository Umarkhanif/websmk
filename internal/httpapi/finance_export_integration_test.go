package httpapi

import (
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestFinanceExportRequiresTreasurerRole(t *testing.T) {
	ts, pool, storeDB := setupIDORServer(t)
	ctx := context.Background()
	suffix := time.Now().UnixNano() % 10000000
	nishTreasurer := fmt.Sprintf("313%07d", suffix)
	nishStudent := fmt.Sprintf("414%07d", suffix)
	treasurerID := fmt.Sprintf("usr-fx-t-%d", suffix)
	seedUser(t, pool, treasurerID, nishTreasurer, "treasurer", "rahasia-bendahara", "")
	seedUser(t, pool, fmt.Sprintf("usr-fx-s-%d", suffix), nishStudent, "student", "rahasia-siswa", "std-fx")
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM users WHERE identifier = ANY($1)`, []string{nishTreasurer, nishStudent})
	})

	seedState(t, pool, map[string]any{
		"students": []any{
			map[string]any{"id": "std-fx", "nisn": "4140001", "fullName": "Budi", "classroomName": "X TKJ 1", "majorCode": "TKJ"},
		},
		"invoices": []any{
			map[string]any{
				"id": "inv-fx-1", "invoiceNumber": "INV/2026/12/0001", "invoiceType": "SPP",
				"studentId": "std-fx", "studentName": "Budi", "periodMonthYear": "2026-12",
				"finalAmount": 350000, "paidAmount": 100000, "status": "PARTIAL", "dueDate": "2026-12-10",
			},
		},
		"ledger": []any{
			map[string]any{
				"id": 77, "invoiceId": "inv-fx-1", "receiptNumber": "KWT-FX-1",
				"txType": "PAYMENT_CASH", "amountDelta": 100000, "studentName": "Budi",
				"actorName": "Bendahara", "treasurerPinVerified": true,
				"signatureHmac": "sig-fx", "createdAt": "2026-12-06T03:04:05Z",
			},
		},
	})

	treasurer := loginStaffMFA(t, ts, storeDB, treasurerID, nishTreasurer, "rahasia-bendahara")

	cash := fetchCSV(t, treasurer, ts.URL+"/treasurer/export/cash.csv")
	if cash[0][1] != "No Kwitansi" || cash[1][1] != "KWT-FX-1" || cash[1][6] != "100000" {
		t.Fatalf("unexpected cash export: %v", cash)
	}

	arrears := fetchCSV(t, treasurer, ts.URL+"/treasurer/export/arrears.csv")
	if len(arrears) != 2 || arrears[1][0] != "INV/2026/12/0001" || arrears[1][9] != "250000" {
		t.Fatalf("unexpected arrears export: %v", arrears)
	}

	student := loginClient(t, ts, nishStudent, "rahasia-siswa")
	for _, path := range []string{"/treasurer/export/cash.csv", "/treasurer/export/arrears.csv"} {
		resp, err := student.Get(ts.URL + path)
		if err != nil {
			t.Fatalf("student GET %s: %v", path, err)
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode == http.StatusOK || strings.Contains(string(body), "KWT-FX-1") {
			t.Fatalf("student must not export %s: status=%d", path, resp.StatusCode)
		}
	}
}

func fetchCSV(t *testing.T, client *http.Client, url string) [][]string {
	t.Helper()
	resp, err := client.Get(url)
	if err != nil {
		t.Fatalf("GET %s: %v", url, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET %s status = %d, want 200", url, resp.StatusCode)
	}
	if got := resp.Header.Get("Content-Type"); !strings.HasPrefix(got, "text/csv") {
		t.Fatalf("content type = %q, want text/csv", got)
	}
	rows, err := csv.NewReader(resp.Body).ReadAll()
	if err != nil {
		t.Fatalf("parse %s: %v", url, err)
	}
	return rows
}
