package state

import (
	"strings"
	"time"
)

// ExamEligible is the single server-side definition of whether a student may
// start an exam (PRD §19.5, contract K8). The UI badge and the exam-start
// endpoint both use it, so hiding a button can never be the only gate.
//
// Rules:
//  1. no invoice for the student -> eligible;
//  2. every invoice paid -> eligible;
//  3. otherwise an active dispensation (7-day or 2-hour emergency ticket) opens
//     the gate until validUntil.
func ExamEligible(doc map[string]any, studentID string, now time.Time) (bool, string) {
	if findStudent(doc, studentID) == nil {
		return false, "profil siswa tidak ditemukan"
	}

	hasInvoice := false
	unpaid := 0
	for _, item := range asList(doc["invoices"]) {
		inv := asMap(item)
		if inv == nil || text(inv["studentId"]) != studentID {
			continue
		}
		hasInvoice = true
		final, _ := number(inv["finalAmount"])
		paid, _ := number(inv["paidAmount"])
		status := strings.ToUpper(strings.TrimSpace(text(inv["status"])))
		if status == "PAID" || (final > 0 && paid >= final) {
			continue
		}
		unpaid++
	}

	if !hasInvoice {
		return true, "tidak ada tagihan"
	}
	if unpaid == 0 {
		return true, "semua tagihan lunas"
	}
	if activeDispensation(doc, studentID, now) {
		return true, "dispensasi aktif"
	}
	return false, "ada tagihan belum lunas"
}

// activeDispensation reports whether the student holds a dispensation that is
// still valid at now. An entry without a parseable validUntil is ignored so a
// malformed record never opens the exam gate by accident.
func activeDispensation(doc map[string]any, studentID string, now time.Time) bool {
	for _, item := range asList(doc["dispensations"]) {
		disp := asMap(item)
		if disp == nil || text(disp["studentId"]) != studentID {
			continue
		}
		validUntil := strings.TrimSpace(text(disp["validUntil"]))
		if validUntil == "" {
			continue
		}
		parsed, err := time.Parse(time.RFC3339, validUntil)
		if err == nil && parsed.After(now) {
			return true
		}
	}
	return false
}
