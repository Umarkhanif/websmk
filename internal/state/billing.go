package state

import (
	"fmt"
	"strings"
	"time"
)

// FeeTariff types allowed in v1.0 (PRD D-13).
var validFeeTypes = map[string]bool{"SPP": true, "PKL": true, "UKK": true}

// InvoiceRunResult reports what one billing run did, so the UI can show an
// honest summary instead of "berhasil" with no numbers.
type InvoiceRunResult struct {
	Period      string
	Created     int
	Skipped     int
	NoTariff    int
	Discounted  int
	TotalAmount int64
}

// UpsertFeeTariff creates or updates one tariff. The natural key is
// (type, majorCode, gradeLevel, academicYear); amount changes do not rewrite
// invoices that already exist.
func UpsertFeeTariff(doc map[string]any, feeType, majorCode, gradeLevel string, amount int64, dueDay int, now time.Time) error {
	feeType = strings.ToUpper(strings.TrimSpace(feeType))
	if !validFeeTypes[feeType] {
		return fmt.Errorf("%w: jenis tarif tidak dikenal", ErrInvalid)
	}
	if amount <= 0 {
		return fmt.Errorf("%w: nominal tarif harus lebih dari nol", ErrInvalid)
	}
	if dueDay < 1 || dueDay > 28 {
		dueDay = 10
	}
	majorCode = strings.ToUpper(strings.TrimSpace(majorCode))
	gradeLevel = strings.ToUpper(strings.TrimSpace(gradeLevel))
	if gradeLevel != "" && gradeLevel != "X" && gradeLevel != "XI" && gradeLevel != "XII" {
		return fmt.Errorf("%w: tingkat harus X, XI, atau XII", ErrInvalid)
	}
	year := text(doc["academicYear"])

	for _, item := range asList(doc["feeTariffs"]) {
		tariff := asMap(item)
		if tariff == nil {
			continue
		}
		if text(tariff["type"]) == feeType &&
			strings.EqualFold(text(tariff["majorCode"]), majorCode) &&
			strings.EqualFold(text(tariff["gradeLevel"]), gradeLevel) &&
			text(tariff["academicYear"]) == year {
			tariff["amount"] = amount
			tariff["dueDay"] = dueDay
			tariff["updatedAt"] = now.UTC().Format(time.RFC3339)
			return nil
		}
	}

	entry := map[string]any{
		"id":           fmt.Sprintf("tariff-%s-%s-%s", feeType, orDash(gradeLevel), orDash(majorCode)),
		"type":         feeType,
		"majorCode":    majorCode,
		"gradeLevel":   gradeLevel,
		"academicYear": year,
		"amount":       amount,
		"dueDay":       dueDay,
		"createdAt":    now.UTC().Format(time.RFC3339),
	}
	doc["feeTariffs"] = append(asList(doc["feeTariffs"]), entry)
	return nil
}

// GenerateMonthlyInvoices creates one SPP invoice per active non-alumni
// student for period YYYY-MM. It is idempotent: running it twice produces the
// same invoices and reports the second run as skipped. Students that cannot be
// billed (missing tariff, 100% scholarship) are recorded in billingExceptions
// so the run leaves an audit trail instead of silently skipping them.
func GenerateMonthlyInvoices(doc map[string]any, period string, now time.Time) (InvoiceRunResult, error) {
	period = strings.TrimSpace(period)
	month, err := time.Parse("2006-01", period)
	if err != nil {
		return InvoiceRunResult{}, fmt.Errorf("%w: periode harus YYYY-MM", ErrInvalid)
	}

	tariffs := make([]map[string]any, 0)
	for _, item := range asList(doc["feeTariffs"]) {
		if tariff := asMap(item); tariff != nil && text(tariff["type"]) == "SPP" {
			tariffs = append(tariffs, tariff)
		}
	}
	if len(tariffs) == 0 {
		return InvoiceRunResult{}, fmt.Errorf("%w: tarif SPP belum dibuat", ErrUnavailable)
	}

	result := InvoiceRunResult{Period: period}
	invoices := asList(doc["invoices"])

	for _, item := range asList(doc["students"]) {
		student := asMap(item)
		if student == nil || student["isAlumni"] == true {
			continue
		}
		studentID := text(student["id"])
		if studentID == "" {
			continue
		}
		if hasMonthlyInvoice(invoices, studentID, period) {
			result.Skipped++
			continue
		}

		grade := gradeLevelOf(text(student["classroomName"]))
		major := strings.ToUpper(strings.TrimSpace(text(student["majorCode"])))
		tariff := matchTariff(tariffs, grade, major)
		if tariff == nil {
			result.NoTariff++
			appendBillingException(doc, period, student, "TARIF_HILANG", "Tarif SPP untuk tingkat/jurusan siswa belum dibuat", now)
			continue
		}

		base, _ := number(tariff["amount"])
		discountPct, _ := number(student["discountPercent"])
		if discountPct >= 100 {
			result.Discounted++
			appendBillingException(doc, period, student, "BEASISWA_PENUH", "Beasiswa 100%: tagihan tidak dibuat", now)
			continue
		}
		deduction := int64(base * discountPct / 100)
		final := int64(base) - deduction
		dueDay := 10
		if d, ok := number(tariff["dueDay"]); ok && d >= 1 && d <= 28 {
			dueDay = int(d)
		}

		invoice := map[string]any{
			"id":                   fmt.Sprintf("inv-%s-%s-spp", period, studentID),
			"invoiceNumber":        fmt.Sprintf("INV/%d/%02d/%04d", month.Year(), month.Month(), len(invoices)+1),
			"invoiceType":          "SPP",
			"studentId":            studentID,
			"studentName":          text(student["fullName"]),
			"periodMonthYear":      period,
			"baseAmount":           int64(base),
			"scholarshipDeduction": deduction,
			"finalAmount":          final,
			"paidAmount":           0,
			"status":               "UNPAID",
			"dueDate":              time.Date(month.Year(), month.Month(), dueDay, 0, 0, 0, 0, time.UTC).Format("2006-01-02"),
			"createdAt":            now.UTC().Format(time.RFC3339),
		}
		invoices = append(invoices, invoice)
		result.Created++
		result.TotalAmount += final
	}

	doc["invoices"] = invoices
	return result, nil
}

// hasMonthlyInvoice reports whether the student already has an SPP invoice for
// the period, which keeps repeated runs from creating duplicates.
func hasMonthlyInvoice(invoices []any, studentID, period string) bool {
	for _, invItem := range invoices {
		inv := asMap(invItem)
		if inv == nil || text(inv["studentId"]) != studentID || text(inv["periodMonthYear"]) != period {
			continue
		}
		invoiceType := text(inv["invoiceType"])
		if invoiceType == "" {
			invoiceType = "SPP"
		}
		if invoiceType == "SPP" {
			return true
		}
	}
	return false
}

// appendBillingException records why a student was skipped. Entries are keyed
// by (period, student, reason) so a rerun does not duplicate the report.
func appendBillingException(doc map[string]any, period string, student map[string]any, reason, note string, now time.Time) {
	studentID := text(student["id"])
	for _, item := range asList(doc["billingExceptions"]) {
		existing := asMap(item)
		if existing == nil {
			continue
		}
		if text(existing["period"]) == period && text(existing["studentId"]) == studentID && text(existing["reason"]) == reason {
			return
		}
	}
	entry := map[string]any{
		"id":          fmt.Sprintf("bex-%s-%s-%s", period, studentID, strings.ToLower(reason)),
		"period":      period,
		"studentId":   studentID,
		"studentName": text(student["fullName"]),
		"reason":      reason,
		"note":        note,
		"createdAt":   now.UTC().Format(time.RFC3339),
	}
	doc["billingExceptions"] = append(asList(doc["billingExceptions"]), entry)
}

func gradeLevelOf(classroomName string) string {
	upper := strings.ToUpper(strings.TrimSpace(classroomName))
	switch {
	case strings.HasPrefix(upper, "XII"):
		return "XII"
	case strings.HasPrefix(upper, "XI"):
		return "XI"
	case strings.HasPrefix(upper, "X"):
		return "X"
	}
	return ""
}

// matchTariff picks the most specific tariff: major+grade, then grade, then general.
func matchTariff(tariffs []map[string]any, grade, major string) map[string]any {
	var best map[string]any
	bestScore := -1
	for _, tariff := range tariffs {
		tariffGrade := strings.ToUpper(strings.TrimSpace(text(tariff["gradeLevel"])))
		tariffMajor := strings.ToUpper(strings.TrimSpace(text(tariff["majorCode"])))
		if tariffGrade != "" && tariffGrade != grade {
			continue
		}
		if tariffMajor != "" && tariffMajor != major {
			continue
		}
		score := 0
		if tariffGrade != "" {
			score++
		}
		if tariffMajor != "" {
			score += 2
		}
		if score > bestScore {
			best = tariff
			bestScore = score
		}
	}
	return best
}

func orDash(value string) string {
	if value == "" {
		return "all"
	}
	return value
}

// DueReminder is one automated SPP reminder to enqueue (FR-FIN-08).
type DueReminder struct {
	InvoiceID   string
	StudentID   string
	StudentName string
	Phone       string
	Message     string
}

// DueReminders returns the reminders due in the H-3..H+7 window for UNPAID
// invoices not yet reminded today. The caller checks WhatsApp consent and
// enqueues; this function only reads the document and never sends.
func DueReminders(doc map[string]any, now time.Time) []DueReminder {
	wib := time.FixedZone("WIB", 7*3600)
	today := now.In(wib).Format("2006-01-02")
	lower := now.In(wib).AddDate(0, 0, -7).Format("2006-01-02")
	upper := now.In(wib).AddDate(0, 0, 3).Format("2006-01-02")

	out := make([]DueReminder, 0)
	for _, item := range asList(doc["invoices"]) {
		inv := asMap(item)
		if inv == nil || text(inv["status"]) != "UNPAID" {
			continue
		}
		due := text(inv["dueDate"])
		if due == "" || due < lower || due > upper {
			continue
		}
		if text(inv["lastReminderAt"]) == today {
			continue
		}
		studentID := text(inv["studentId"])
		student := findStudent(doc, studentID)
		phone := ""
		name := text(inv["studentName"])
		if student != nil {
			phone = text(student["parentPhone"])
			if name == "" {
				name = text(student["fullName"])
			}
		}
		out = append(out, DueReminder{
			InvoiceID:   recordID(inv["id"]),
			StudentID:   studentID,
			StudentName: name,
			Phone:       phone,
			Message:     "Pengingat SPP " + name + " jatuh tempo " + due + ". Mohon selesaikan pembayaran. Terima kasih.",
		})
	}
	return out
}
