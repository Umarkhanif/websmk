package httpapi

import (
	"encoding/csv"
	"net/http"
	"sort"
	"strconv"
	"time"
)

// handleAdminAttendanceExportCSV streams a per-student attendance recap (FR-AKD-11).
func (s *Server) handleAdminAttendanceExportCSV(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "admin_tu", "headmaster")
	if !ok {
		return
	}
	doc, err := s.loadStateForRole(r.Context(), authVal.user.Role)
	if err != nil {
		redirectWithFlash(w, r, "/admin/master-data", "Presensi gagal dibaca untuk ekspor.", "danger")
		return
	}
	s.auditAccount(r.Context(), authVal, "attendance.export", "", "", nil)
	writeFinanceCSV(w, "rekap_presensi_wesmk_"+time.Now().Format("2006-01-02")+".csv", func(cw *csv.Writer) error {
		return writeAttendanceRecapCSV(cw, doc)
	})
}

type recapRow struct {
	name, class string
	counts      map[string]int
	total       int
}

func writeAttendanceRecapCSV(cw *csv.Writer, doc map[string]any) error {
	rows := map[string]*recapRow{}
	for _, item := range asMapSlice(doc["attendances"]) {
		studentID := strVal(item, "studentId")
		if studentID == "" {
			continue
		}
		row := rows[studentID]
		if row == nil {
			row = &recapRow{name: strVal(item, "studentName"), class: strVal(item, "className"), counts: map[string]int{}}
			rows[studentID] = row
		}
		status := strVal(item, "status")
		if status == "" {
			status = "TIDAK_TERCATAT"
		}
		row.counts[status]++
		row.total++
	}
	ordered := make([]*recapRow, 0, len(rows))
	for _, row := range rows {
		ordered = append(ordered, row)
	}
	sort.Slice(ordered, func(i, j int) bool { return ordered[i].name < ordered[j].name })

	if err := cw.Write([]string{"Nama", "Kelas", "Hadir", "Izin", "Sakit", "Alpa", "Total"}); err != nil {
		return err
	}
	for _, row := range ordered {
		if err := cw.Write([]string{
			row.name, row.class,
			strconv.Itoa(row.counts["HADIR"]), strconv.Itoa(row.counts["IZIN"]),
			strconv.Itoa(row.counts["SAKIT"]), strconv.Itoa(row.counts["ALPA"]), strconv.Itoa(row.total),
		}); err != nil {
			return err
		}
	}
	return nil
}
