package state

import (
	"testing"
	"time"
)

const eligibleStudent = `{"id":"std-1","fullName":"Budi","nisn":"0058471290"}`

func eligibilityDoc(t *testing.T, invoices, dispensations string) map[string]any {
	t.Helper()
	return mustDoc(t, `{
		"students": [`+eligibleStudent+`],
		"invoices": `+invoices+`,
		"dispensations": `+dispensations+`
	}`)
}

func TestExamEligibleWithoutInvoice(t *testing.T) {
	doc := eligibilityDoc(t, `[]`, `[]`)
	ok, _ := ExamEligible(doc, "std-1", time.Now())
	if !ok {
		t.Fatal("student without invoice must be eligible")
	}
}

func TestExamEligibleRequiresEveryInvoicePaid(t *testing.T) {
	doc := eligibilityDoc(t, `[
		{"id":"inv-1","studentId":"std-1","finalAmount":350000,"paidAmount":350000,"status":"PAID"},
		{"id":"inv-2","studentId":"std-1","finalAmount":250000,"paidAmount":0,"status":"UNPAID"}
	]`, `[]`)

	ok, reason := ExamEligible(doc, "std-1", time.Now())
	if ok {
		t.Fatalf("one unpaid invoice must block the exam, reason=%q", reason)
	}
}

func TestExamEligibleRejectsPartialPayment(t *testing.T) {
	doc := eligibilityDoc(t, `[
		{"id":"inv-1","studentId":"std-1","finalAmount":350000,"paidAmount":100000,"status":"PARTIAL"}
	]`, `[]`)

	if ok, _ := ExamEligible(doc, "std-1", time.Now()); ok {
		t.Fatal("partial payment must not open the exam gate")
	}
}

func TestExamEligibleOpensWithActiveDispensation(t *testing.T) {
	now := time.Date(2026, 12, 5, 8, 0, 0, 0, time.UTC)
	doc := eligibilityDoc(t, `[
		{"id":"inv-1","studentId":"std-1","finalAmount":350000,"paidAmount":0,"status":"UNPAID"}
	]`, `[
		{"id":"disp-1","studentId":"std-1","validUntil":"`+now.Add(48*time.Hour).Format(time.RFC3339)+`"}
	]`)

	ok, reason := ExamEligible(doc, "std-1", now)
	if !ok {
		t.Fatalf("active dispensation must open the gate, reason=%q", reason)
	}
}

func TestExamEligibleRejectsExpiredDispensation(t *testing.T) {
	now := time.Date(2026, 12, 5, 8, 0, 0, 0, time.UTC)
	doc := eligibilityDoc(t, `[
		{"id":"inv-1","studentId":"std-1","finalAmount":350000,"paidAmount":0,"status":"UNPAID"}
	]`, `[
		{"id":"disp-1","studentId":"std-1","validUntil":"`+now.Add(-time.Minute).Format(time.RFC3339)+`"}
	]`)

	if ok, _ := ExamEligible(doc, "std-1", now); ok {
		t.Fatal("expired dispensation must not open the gate")
	}
}

func TestExamEligibleRejectsUnknownStudent(t *testing.T) {
	doc := eligibilityDoc(t, `[]`, `[]`)
	if ok, _ := ExamEligible(doc, "std-missing", time.Now()); ok {
		t.Fatal("unknown student must not be eligible")
	}
}
