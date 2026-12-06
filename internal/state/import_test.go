package state

import (
	"strings"
	"testing"
)

func TestParseStudentImportCSV(t *testing.T) {
	csv := "nisn,name,class,major,parent_phone,parent_name,consent\n" +
		"1234567890,Budi,X TKJ 1,TKJ,0812,Budi Sr,yes\n" +
		"bad,Nani,X RPL 1,RPL,0813,Nani Sr,yes\n" +
		"1234567891,Kosong,X TKJ 1,TKJ,0814,,yes\n" +
		"1234567892,Tom,X TKJ 1,TKJ,0815,Tom Sr,no\n"
	valid, failures := ParseStudentImportCSV(strings.NewReader(csv))
	if len(valid) != 1 || valid[0].NISN != "1234567890" || valid[0].ParentName != "Budi Sr" {
		t.Fatalf("valid = %+v, want 1 valid row with parent", valid)
	}
	if len(failures) != 3 {
		t.Fatalf("failures = %+v, want 3 (bad nisn + no parent + no consent)", failures)
	}
}
