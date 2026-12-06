package httpapi

import (
	"bytes"
	"encoding/csv"
	"testing"
)

func readCSV(t *testing.T, buf *bytes.Buffer) [][]string {
	t.Helper()
	rows, err := csv.NewReader(buf).ReadAll()
	if err != nil {
		t.Fatalf("parse csv: %v\n%s", err, buf.String())
	}
	return rows
}

func TestWriteCashLedgerCSV(t *testing.T) {
	doc := map[string]any{
		"invoices": []any{
			map[string]any{"id": "inv-1", "invoiceNumber": "INV/2026/12/0001"},
		},
		"ledger": []any{
			map[string]any{
				"id": 9, "invoiceId": "inv-1", "receiptNumber": "KWT-1",
				"txType": "PAYMENT_CASH", "amountDelta": 250000.0, "studentName": "Budi",
				"actorName": "Bendahara", "treasurerPinVerified": true,
				"signatureHmac": "sig", "createdAt": "2026-12-06T08:00:00Z",
			},
		},
	}
	var buf bytes.Buffer
	cw := csv.NewWriter(&buf)
	if err := writeCashLedgerCSV(cw, doc); err != nil {
		t.Fatalf("write: %v", err)
	}
	cw.Flush()

	rows := readCSV(t, &buf)
	if len(rows) != 2 {
		t.Fatalf("rows = %d, want header + 1", len(rows))
	}
	row := rows[1]
	if row[1] != "KWT-1" || row[4] != "INV/2026/12/0001" || row[6] != "250000" || row[8] != "ya" {
		t.Fatalf("unexpected cash row: %v", row)
	}
}

func TestWriteArrearsCSVSkipsPaidAndSorts(t *testing.T) {
	doc := map[string]any{
		"students": []any{
			map[string]any{"id": "std-1", "nisn": "111", "classroomName": "X TKJ 1", "majorCode": "TKJ"},
		},
		"invoices": []any{
			map[string]any{"id": "inv-paid", "invoiceNumber": "INV/2", "studentId": "std-1", "studentName": "Budi", "finalAmount": 100000.0, "paidAmount": 100000.0},
			map[string]any{"id": "inv-b", "invoiceNumber": "INV/3", "studentId": "std-1", "studentName": "Citra", "periodMonthYear": "2026-12", "finalAmount": 150000.0, "paidAmount": 50000.0, "dueDate": "2026-12-10", "status": "PARTIAL"},
			map[string]any{"id": "inv-a", "invoiceNumber": "INV/1", "studentId": "std-1", "studentName": "Andi", "periodMonthYear": "2026-11", "finalAmount": 200000.0, "paidAmount": 0.0, "dueDate": "2026-11-10", "status": "UNPAID"},
		},
	}
	var buf bytes.Buffer
	cw := csv.NewWriter(&buf)
	if err := writeArrearsCSV(cw, doc); err != nil {
		t.Fatalf("write: %v", err)
	}
	cw.Flush()

	rows := readCSV(t, &buf)
	if len(rows) != 3 {
		t.Fatalf("rows = %d, want header + 2 outstanding\n%s", len(rows), buf.String())
	}
	if rows[1][3] != "Andi" || rows[1][9] != "200000" {
		t.Fatalf("first arrears row = %v, want Andi sorted first", rows[1])
	}
	if rows[2][1] != "2026-12" || rows[2][5] != "X TKJ 1" || rows[2][9] != "100000" {
		t.Fatalf("second arrears row = %v", rows[2])
	}
	if rows[2][0] != "INV/3" {
		t.Fatalf("partial invoice missing from export: %v", rows[2])
	}
}
