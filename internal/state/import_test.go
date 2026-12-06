package state

import (
	"strings"
	"testing"
)

func TestParseStudentImportCSV(t *testing.T) {
	csv := "nisn,name,class,major,parent_phone\n" +
		"1234567890,Budi,X TKJ 1,TKJ,0812\n" +
		"bad,Nani,X RPL 1,RPL,0813\n" +
		",Kosong,X TKJ 1,TKJ,0814\n"
	valid, failures := ParseStudentImportCSV(strings.NewReader(csv))
	if len(valid) != 1 || valid[0].NISN != "1234567890" || valid[0].FullName != "Budi" {
		t.Fatalf("valid = %+v, want 1 valid row", valid)
	}
	if len(failures) != 2 {
		t.Fatalf("failures = %+v, want 2 (bad nisn + empty name)", failures)
	}
}
