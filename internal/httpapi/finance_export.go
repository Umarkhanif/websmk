package httpapi

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"time"

	"wesmk/internal/store"
)

// financeCSVExport streams financial reports as CSV. Exports are read-only and
// audited because they move ledger and arrears data outside the portal.
func (s *Server) handleFinanceExportCashCSV(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "treasurer", "headmaster")
	if !ok {
		return
	}
	doc, err := s.loadStateForRole(r.Context(), authVal.user.Role)
	if err != nil {
		redirectWithFlash(w, r, "/treasurer/reports", "Buku kas gagal dibaca untuk ekspor.", "danger")
		return
	}
	s.auditFinanceExport(r, authVal, "finance.export.cash")
	writeFinanceCSV(w, "kas_wesmk_"+time.Now().Format("2006-01-02")+".csv", func(cw *csv.Writer) error {
		return writeCashLedgerCSV(cw, doc)
	})
}

func (s *Server) handleFinanceExportArrearsCSV(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "treasurer", "headmaster")
	if !ok {
		return
	}
	doc, err := s.loadStateForRole(r.Context(), authVal.user.Role)
	if err != nil {
		redirectWithFlash(w, r, "/treasurer/reports", "Data tunggakan gagal dibaca untuk ekspor.", "danger")
		return
	}
	s.auditFinanceExport(r, authVal, "finance.export.arrears")
	writeFinanceCSV(w, "tunggakan_wesmk_"+time.Now().Format("2006-01-02")+".csv", func(cw *csv.Writer) error {
		return writeArrearsCSV(cw, doc)
	})
}

func (s *Server) auditFinanceExport(r *http.Request, authVal requestAuth, action string) {
	detail, _ := json.Marshal(map[string]any{"at": time.Now().UTC().Format(time.RFC3339)})
	_ = s.storeDB.RecordStateAudit(r.Context(), store.StateAudit{
		ActorID: authVal.user.ID, Role: authVal.user.Role, Action: action, Detail: detail,
	})
}

func writeFinanceCSV(w http.ResponseWriter, filename string, fill func(*csv.Writer) error) {
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename=%q`, filename))
	cw := csv.NewWriter(w)
	if err := fill(cw); err != nil {
		// Headers are already sent; the client keeps whatever rows were written.
		return
	}
	cw.Flush()
}

// writeCashLedgerCSV lists every append-only ledger entry with its receipt,
// invoice, actor, and HMAC so the export can be reconciled offline.
func writeCashLedgerCSV(cw *csv.Writer, doc map[string]any) error {
	invoiceNumbers := map[string]string{}
	for _, im := range asMapSlice(doc["invoices"]) {
		invoiceNumbers[strVal(im, "id")] = strVal(im, "invoiceNumber")
	}

	if err := cw.Write([]string{
		"ID", "No Kwitansi", "Tanggal", "Tipe Transaksi", "No Tagihan",
		"Siswa", "Mutasi (Rp)", "Petugas", "PIN Terverifikasi", "Hash HMAC",
	}); err != nil {
		return err
	}
	for _, lm := range asMapSlice(doc["ledger"]) {
		pin := "tidak"
		if lm["treasurerPinVerified"] == true {
			pin = "ya"
		}
		row := []string{
			strVal(lm, "id"),
			strVal(lm, "receiptNumber"),
			strVal(lm, "createdAt"),
			strVal(lm, "txType"),
			invoiceNumbers[strVal(lm, "invoiceId")],
			strVal(lm, "studentName"),
			strconv.Itoa(intVal(lm, "amountDelta")),
			strVal(lm, "actorName"),
			pin,
			strVal(lm, "signatureHmac"),
		}
		if err := cw.Write(row); err != nil {
			return err
		}
	}
	return nil
}

// writeArrearsCSV lists only invoices that still owe money, sorted by student
// name and period so the file is stable between exports.
func writeArrearsCSV(cw *csv.Writer, doc map[string]any) error {
	students := map[string]map[string]any{}
	for _, sm := range asMapSlice(doc["students"]) {
		students[strVal(sm, "id")] = sm
	}

	type row struct {
		student string
		period  string
		cells   []string
	}
	rows := make([]row, 0)
	for _, im := range asMapSlice(doc["invoices"]) {
		total := intVal(im, "finalAmount")
		paid := intVal(im, "paidAmount")
		remaining := total - paid
		if remaining <= 0 {
			continue
		}
		studentID := strVal(im, "studentId")
		sm := students[studentID]
		rows = append(rows, row{
			student: strVal(im, "studentName"),
			period:  strVal(im, "periodMonthYear"),
			cells: []string{
				strVal(im, "invoiceNumber"),
				strVal(im, "periodMonthYear"),
				strVal(im, "invoiceType"),
				strVal(im, "studentName"),
				strVal(sm, "nisn"),
				strVal(sm, "classroomName"),
				strVal(sm, "majorCode"),
				strconv.Itoa(total),
				strconv.Itoa(paid),
				strconv.Itoa(remaining),
				strVal(im, "dueDate"),
				strVal(im, "status"),
			},
		})
	}
	sort.SliceStable(rows, func(i, j int) bool {
		if rows[i].student != rows[j].student {
			return rows[i].student < rows[j].student
		}
		return rows[i].period < rows[j].period
	})

	if err := cw.Write([]string{
		"No Tagihan", "Periode", "Jenis", "Siswa", "NISN", "Kelas", "Jurusan",
		"Total Tagihan (Rp)", "Sudah Dibayar (Rp)", "Sisa (Rp)", "Jatuh Tempo", "Status",
	}); err != nil {
		return err
	}
	for _, item := range rows {
		if err := cw.Write(item.cells); err != nil {
			return err
		}
	}
	return nil
}
