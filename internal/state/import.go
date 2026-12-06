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

// ParseStudentImportCSV parses a student import CSV (header: nisn,name,class,major,parent_phone)
// into valid rows and a failure report (FR-IDN-06). It never writes; the caller
// persists valid rows and shows the failures.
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
		if len(row) < 2 {
			failures = append(failures, ImportFailure{Line: line, Reason: "kolom kurang (min. nisn,name)"})
			continue
		}
		nisn := strings.TrimSpace(row[0])
		name := strings.TrimSpace(row[1])
		if nisn == "" || name == "" {
			failures = append(failures, ImportFailure{Line: line, Reason: "nisn/nama kosong"})
			continue
		}
		if _, err := strconv.Atoi(nisn); err != nil {
			failures = append(failures, ImportFailure{Line: line, Reason: "nisn bukan angka"})
			continue
		}
		class := ""
		major := ""
		phone := ""
		if len(row) > 2 {
			class = strings.TrimSpace(row[2])
		}
		if len(row) > 3 {
			major = strings.TrimSpace(row[3])
		}
		if len(row) > 4 {
			phone = strings.TrimSpace(row[4])
		}
		valid = append(valid, NewStudentInput{
			NISN: nisn, FullName: name, Classroom: class, MajorCode: major, ParentPhone: phone,
		})
	}
	return valid, failures
}
