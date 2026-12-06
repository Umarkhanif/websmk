package httpapi

import (
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/tealeg/xlsx/v3"

	"wesmk/internal/state"
	"wesmk/internal/store"
)

// handleAdminImportGradesXLSX imports an e-Rapor grade spreadsheet (FR-TU-03/04).
// Columns: nisn, subject, score. Rows are appended to importedGrades; the source
// file is recorded for traceability.
func (s *Server) handleAdminImportGradesXLSX(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "admin_tu")
	if !ok {
		return
	}
	file, _, err := r.FormFile("xlsx")
	if err != nil {
		redirectWithFlash(w, r, "/admin/dapodik-erapor", "Berkas Excel wajib diunggah.", "danger")
		return
	}
	defer file.Close()
	grades, failures := parseGradesXLSX(file)
	if len(grades) == 0 {
		msg := "Tidak ada baris valid."
		if len(failures) > 0 {
			msg += " " + failures[0].Reason
		}
		redirectWithFlash(w, r, "/admin/dapodik-erapor", msg, "danger")
		return
	}
	if err := s.mutateStateDoc(r.Context(), func(doc map[string]any) error {
		list, _ := doc["importedGrades"].([]any)
		for _, g := range grades {
			list = append(list, map[string]any{
				"nisn": g.NISN, "subject": g.Subject, "score": g.Score,
				"importedAt": time.Now().UTC().Format(time.RFC3339),
			})
		}
		doc["importedGrades"] = list
		return nil
	}); err != nil {
		redirectWithFlash(w, r, "/admin/dapodik-erapor", "Impor gagal: "+err.Error(), "danger")
		return
	}
	s.auditAccount(r.Context(), authVal, "erapor.import", "", "", map[string]any{"rows": len(grades)})
	redirectWithFlash(w, r, "/admin/dapodik-erapor", fmt.Sprintf("%d nilai diimpor, %d dilewati.", len(grades), len(failures)), "success")
}

type importedGrade struct {
	NISN    string
	Subject string
	Score   int
}

func parseGradesXLSX(r io.Reader) ([]importedGrade, []state.ImportFailure) {
	out := make([]importedGrade, 0)
	failures := make([]state.ImportFailure, 0)
	data, err := io.ReadAll(r)
	if err != nil {
		return out, append(failures, state.ImportFailure{Reason: "berkas tidak dapat dibaca"})
	}
	f, err := xlsx.OpenBinary(data)
	if err != nil {
		return out, append(failures, state.ImportFailure{Reason: "Excel tidak dapat dibaca: " + err.Error()})
	}
	if len(f.Sheets) == 0 {
		return out, append(failures, state.ImportFailure{Reason: "tidak ada sheet"})
	}
	rowIdx := 0
	_ = f.Sheets[0].ForEachRow(func(row *xlsx.Row) error {
		rowIdx++
		if rowIdx == 1 {
			return nil // header
		}
		get := func(idx int) string {
			c := row.GetCell(idx)
			if c == nil {
				return ""
			}
			return strings.TrimSpace(c.String())
		}
		nisn := get(0)
		subject := get(1)
		scoreStr := get(2)
		if nisn == "" || subject == "" || scoreStr == "" {
			failures = append(failures, state.ImportFailure{Line: rowIdx, Reason: "kolom kosong"})
			return nil
		}
		score, err := strconv.Atoi(scoreStr)
		if err != nil || score < 0 || score > 100 {
			failures = append(failures, state.ImportFailure{Line: rowIdx, Reason: "nilai tidak valid"})
			return nil
		}
		out = append(out, importedGrade{NISN: nisn, Subject: subject, Score: score})
		return nil
	})
	return out, failures
}

// handleAdminImportDapodikForm imports a Dapodik roster spreadsheet and creates
// student + guardian accounts (FR-TU-04). Columns:
// nisn, name, class, major, parent_phone, parent_name, consent.
func (s *Server) handleAdminImportDapodikForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "admin_tu")
	if !ok {
		return
	}
	file, _, err := r.FormFile("xlsx")
	if err != nil {
		redirectWithFlash(w, r, "/admin/dapodik-erapor", "Berkas Excel wajib diunggah.", "danger")
		return
	}
	defer file.Close()
	rows, failures := parseRosterXLSX(file)
	classes, _ := s.storeDB.ListClassrooms(r.Context())
	byName := map[string]store.Classroom{}
	for _, c := range classes {
		byName[strings.ToLower(strings.TrimSpace(c.Name))] = c
	}
	created := 0
	for _, row := range rows {
		class, found := byName[strings.ToLower(strings.TrimSpace(row.Classroom))]
		if !found {
			failures = append(failures, state.ImportFailure{Reason: "kelas tidak dikenal: " + row.Classroom})
			continue
		}
		if err := s.createStudentFromImport(r.Context(), authVal, row, class); err != nil {
			failures = append(failures, state.ImportFailure{Reason: row.FullName + ": " + err.Error()})
			continue
		}
		created++
	}
	s.auditAccount(r.Context(), authVal, "dapodik.import", "", "", map[string]any{"rows": created})
	redirectWithFlash(w, r, "/admin/dapodik-erapor", fmt.Sprintf("Impor Dapodik: %d siswa dibuat, %d dilewati.", created, len(failures)), "success")
}

func parseRosterXLSX(r io.Reader) ([]state.NewStudentInput, []state.ImportFailure) {
	out := make([]state.NewStudentInput, 0)
	failures := make([]state.ImportFailure, 0)
	data, _ := io.ReadAll(r)
	f, err := xlsx.OpenBinary(data)
	if err != nil || len(f.Sheets) == 0 {
		return out, append(failures, state.ImportFailure{Reason: "Excel tidak dapat dibaca"})
	}
	rowIdx := 0
	_ = f.Sheets[0].ForEachRow(func(row *xlsx.Row) error {
		rowIdx++
		if rowIdx == 1 {
			return nil
		}
		get := func(idx int) string {
			c := row.GetCell(idx)
			if c == nil {
				return ""
			}
			return strings.TrimSpace(c.String())
		}
		nisn, name, class := get(0), get(1), get(2)
		major, phone, parentName := get(3), get(4), get(5)
		consent := strings.ToLower(get(6))
		if nisn == "" || name == "" || class == "" || parentName == "" {
			failures = append(failures, state.ImportFailure{Line: rowIdx, Reason: "kolom wajib kosong"})
			return nil
		}
		if consent != "yes" && consent != "on" {
			failures = append(failures, state.ImportFailure{Line: rowIdx, Reason: "consent wali belum disetujui"})
			return nil
		}
		out = append(out, state.NewStudentInput{
			NISN: nisn, FullName: name, Classroom: class, MajorCode: major,
			ParentPhone: phone, ParentName: parentName,
		})
		return nil
	})
	return out, failures
}
