package state

import (
	"encoding/csv"
	"io"
	"strconv"
	"strings"
)

// ImportFailure describes one rejected CSV row with its line number and reason.
type ImportFailure struct {
	Line   int
	Reason string
}

// ParseStudentImportCSV parses a student import CSV into valid rows and a failure
// report (FR-IDN-06). Header:
// nisn,name,class,major,parent_phone,parent_name,consent
// A row is valid only when nisn, name, class, parent_name are present and
// consent is "yes"/"on" (the guardian agreed to the privacy policy).
func ParseStudentImportCSV(r io.Reader) ([]NewStudentInput, []ImportFailure) {
	reader := csv.NewReader(r)
	reader.FieldsPerRecord = -1
	reader.TrimLeadingSpace = true
	rows, err := reader.ReadAll()
	valid := make([]NewStudentInput, 0)
	failures := make([]ImportFailure, 0)
	if err != nil {
		return valid, append(failures, ImportFailure{Line: 0, Reason: "CSV tidak dapat dibaca: " + err.Error()})
	}
	for i, row := range rows {
		line := i + 1
		if i == 0 {
			continue // header
		}
		get := func(idx int) string {
			if idx < len(row) {
				return strings.TrimSpace(row[idx])
			}
			return ""
		}
		nisn := get(0)
		name := get(1)
		class := get(2)
		major := get(3)
		phone := get(4)
		parentName := get(5)
		consent := strings.ToLower(get(6))
		if nisn == "" || name == "" {
			failures = append(failures, ImportFailure{Line: line, Reason: "nisn/nama kosong"})
			continue
		}
		if _, err := strconv.Atoi(nisn); err != nil {
			failures = append(failures, ImportFailure{Line: line, Reason: "nisn bukan angka"})
			continue
		}
		if class == "" {
			failures = append(failures, ImportFailure{Line: line, Reason: "kelas kosong"})
			continue
		}
		if parentName == "" {
			failures = append(failures, ImportFailure{Line: line, Reason: "nama wali kosong"})
			continue
		}
		if consent != "yes" && consent != "on" {
			failures = append(failures, ImportFailure{Line: line, Reason: "consent wali belum disetujui"})
			continue
		}
		valid = append(valid, NewStudentInput{
			NISN: nisn, FullName: name, Classroom: class, MajorCode: major,
			ParentPhone: phone, ParentName: parentName,
		})
	}
	return valid, failures
}
