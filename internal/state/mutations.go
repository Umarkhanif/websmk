package state

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"math"
	"strings"
	"time"
)

// UpdateLeaderValidation records the class leader's validation of today's class
// session and triggers an emergency Piket alert if the class is empty.
func UpdateLeaderValidation(doc map[string]any, studentID, status string, now time.Time) error {
	valid := map[string]bool{"VALID_FULL": true, "TASK_ONLY": true, "EMPTY_CLASS": true}
	if !valid[status] {
		return fmt.Errorf("%w: status validasi tidak valid", ErrInvalid)
	}
	student := findStudent(doc, studentID)
	if student == nil {
		return ErrNotFound
	}
	// A class journal is validated by the class leader or secretary; any other
	// student would be overwriting a record about their own class.
	leader, _ := student["isKetuaKelas"].(bool)
	secretary, _ := student["isSekretaris"].(bool)
	if !leader && !secretary {
		return fmt.Errorf("%w: hanya ketua atau sekretaris kelas yang dapat memvalidasi jurnal", ErrForbidden)
	}
	studentName := text(student["fullName"])
	journal := asMap(doc["classJournal"])
	if journal == nil {
		journal = map[string]any{}
		doc["classJournal"] = journal
	}
	journal["leaderValidationStatus"] = status
	journal["validatedByStudentId"] = studentID
	journal["validatedAt"] = now.UTC().Format(time.RFC3339)

	if status == "EMPTY_CLASS" {
		className := text(student["classroomName"])
		if className == "" {
			return fmt.Errorf("%w: kelas siswa belum tercatat", ErrUnavailable)
		}
		for _, item := range asList(doc["piketClassrooms"]) {
			cls := asMap(item)
			if cls != nil && text(cls["name"]) == className {
				cls["status"] = "RED_EMPTY"
				cls["note"] = fmt.Sprintf("Sinyal Darurat (Laporan %s): %s kosong & butuh Guru Inval segera!", studentName, className)
				return nil
			}
		}
		return fmt.Errorf("%w: kelas %s belum terdaftar di papan piket", ErrUnavailable, className)
	}
	return nil
}

// SubmitReflection stores a student's learning radar feedback.
func SubmitReflection(doc map[string]any, studentID, level, complaint string, now time.Time) error {
	student := findStudent(doc, studentID)
	if student == nil {
		return ErrNotFound
	}
	if level != "UNDERSTOOD" && level != "CONFUSED" {
		level = "UNDERSTOOD"
	}
	journalID := text(asMap(doc["classJournal"])["id"])
	if journalID == "" {
		return fmt.Errorf("%w: jurnal kelas hari ini", ErrUnavailable)
	}
	doc["studentReflection"] = map[string]any{
		"id":                   fmt.Sprintf("ref-%d", now.UnixNano()%100000),
		"journalId":            journalID,
		"studentId":            studentID,
		"studentName":          text(student["fullName"]),
		"understandingLevel":   level,
		"privateComplaintText": strings.TrimSpace(complaint),
		"createdAt":            now.UTC().Format(time.RFC3339),
	}
	return nil
}

// SubmitPeerReport appends an anonymous peer bullying/facility report into escrow
// and returns the report id plus a tracking code (FR-BLY-04). reporterHash is a
// one-way reference stored in the case file; the encrypted identity is kept
// separately by the caller (FR-BLY-03).
func SubmitPeerReport(doc map[string]any, category, location, targetName, description, reporterHash, evidenceBlobID string, now time.Time) (reportID, trackingCode string, err error) {
	if strings.TrimSpace(targetName) == "" || strings.TrimSpace(description) == "" {
		return "", "", ErrInvalid
	}
	// Resolve the reported name to a real student record when possible; the
	// report keeps the typed name either way so BK can still follow up.
	targetID := ""
	className := ""
	for _, item := range asList(doc["students"]) {
		if candidate := asMap(item); candidate != nil && text(candidate["fullName"]) == strings.TrimSpace(targetName) {
			targetID = text(candidate["id"])
			className = text(candidate["classroomName"])
			break
		}
	}
	// Random, not time-derived: a 10k-wide ID space collides after ~118 reports
	// (birthday bound) and would merge two students' case threads.
	reportID = "pr-" + strings.ToLower(randomHex(8))
	trackingCode = strings.ToUpper(randomHex(8))
	entry := map[string]any{
		"id":                 reportID,
		"targetStudentName":  strings.TrimSpace(targetName),
		"targetStudentId":    targetID,
		"targetStudentClass": className,
		"articleCategory":    strings.TrimSpace(category),
		"location":           strings.TrimSpace(location),
		"description":        strings.TrimSpace(description),
		"status":             "BARU",
		"trackingCode":       trackingCode,
		"reporterRef":        strings.TrimSpace(reporterHash),
		"evidenceBlobId":     strings.TrimSpace(evidenceBlobID),
		"createdAt":          now.UTC().Format(time.RFC3339),
	}
	doc["peerReports"] = append([]any{entry}, asList(doc["peerReports"])...)
	return reportID, trackingCode, nil
}

// DocumentUpload is the validated file metadata supplied by the upload endpoint.
type DocumentUpload struct {
	FileName  string
	MimeType  string
	BlobID    string
	SizeBytes int
	MagicHex  string
}

// UploadStudentDocument marks a student document as uploaded and awaiting TU verification.
func UploadStudentDocument(doc map[string]any, studentID, docID string, upload DocumentUpload, now time.Time) error {
	if strings.TrimSpace(upload.BlobID) == "" || upload.SizeBytes <= 0 {
		return ErrInvalid
	}
	for _, item := range asList(doc["studentDocuments"]) {
		rec := asMap(item)
		if rec != nil && text(rec["id"]) == docID && text(rec["studentId"]) == studentID {
			fileName := strings.TrimSpace(upload.FileName)
			if fileName == "" {
				return ErrInvalid
			}
			sizeKB := (upload.SizeBytes + 1023) / 1024
			if sizeKB <= 0 {
				sizeKB = 1
			}
			rec["fileName"] = fileName
			rec["fileSizeKb"] = sizeKB
			rec["mimeType"] = upload.MimeType
			rec["blobId"] = upload.BlobID
			rec["mimeHeaderHex"] = upload.MagicHex
			rec["uploadedAt"] = now.Format("2006-01-02")
			rec["status"] = "MENUNGGU_CEK"
			delete(rec, "rejectReason")
			return nil
		}
	}
	return ErrNotFound
}

// CreateAssignment publishes a teacher task for one classroom. The due date is
// validated server-side so a client cannot backdate a closed task.
func CreateAssignment(doc map[string]any, teacherID, teacherName, className, subjectName, title, description, dueDate string, now time.Time) error {
	dueDate = strings.TrimSpace(dueDate)
	if strings.TrimSpace(title) == "" || strings.TrimSpace(className) == "" || strings.TrimSpace(subjectName) == "" {
		return ErrInvalid
	}
	if _, err := time.Parse("2006-01-02", dueDate); err != nil {
		return ErrInvalid
	}
	today := now.In(time.FixedZone("WIB", 7*3600)).Format("2006-01-02")
	if dueDate < today {
		return ErrInvalid
	}
	entry := map[string]any{
		"id":          fmt.Sprintf("asg-%04d", now.UnixNano()%10000),
		"className":   strings.TrimSpace(className),
		"subjectName": strings.TrimSpace(subjectName),
		"title":       strings.TrimSpace(title),
		"description": strings.TrimSpace(description),
		"dueDate":     dueDate,
		"teacherId":   strings.TrimSpace(teacherID),
		"teacherName": teacherName,
		"createdAt":   now.In(time.FixedZone("WIB", 7*3600)).Format("2006-01-02 15:04 WIB"),
	}
	doc["assignments"] = append([]any{entry}, asList(doc["assignments"])...)
	return nil
}

// SubmitStudentTask records a workshop task submission. When assignmentID is
// set, the task must belong to the student's classroom and not be past due.
func SubmitStudentTask(doc map[string]any, studentID, assignmentID, taskTitle, fileName, blobID, mimeType string, fileSizeKB int, now time.Time) error {
	student := findStudent(doc, studentID)
	if student == nil || strings.TrimSpace(blobID) == "" {
		return ErrInvalid
	}
	journal := asMap(doc["classJournal"])
	subject := "Administrasi Infrastruktur Jaringan"
	if journal != nil && text(journal["subjectName"]) != "" {
		subject = text(journal["subjectName"])
	}
	var assignment map[string]any
	dueDate := ""
	if strings.TrimSpace(assignmentID) != "" {
		for _, item := range asList(doc["assignments"]) {
			candidate := asMap(item)
			if candidate != nil && text(candidate["id"]) == assignmentID {
				assignment = candidate
				break
			}
		}
		if assignment == nil || text(assignment["className"]) != text(student["classroomName"]) {
			return ErrNotFound
		}
		for _, item := range asList(doc["taskSubmissions"]) {
			existing := asMap(item)
			if existing != nil && text(existing["assignmentId"]) == assignmentID && text(existing["studentId"]) == studentID {
				return ErrInvalid
			}
		}
		dueDate = text(assignment["dueDate"])
		today := now.In(time.FixedZone("WIB", 7*3600)).Format("2006-01-02")
		if dueDate != "" && dueDate < today {
			return ErrInvalid
		}
		subject = text(assignment["subjectName"])
		if strings.TrimSpace(taskTitle) == "" {
			taskTitle = text(assignment["title"])
		}
	}
	if strings.TrimSpace(taskTitle) == "" {
		return ErrInvalid
	}
	if strings.TrimSpace(fileName) == "" || fileSizeKB <= 0 {
		return ErrInvalid
	}
	entry := map[string]any{
		"id":           fmt.Sprintf("tsk-%04d", now.UnixNano()%10000),
		"assignmentId": strings.TrimSpace(assignmentID),
		"studentId":    studentID,
		"studentName":  text(student["fullName"]),
		"subjectName":  subject,
		"taskTitle":    strings.TrimSpace(taskTitle),
		"fileName":     strings.TrimSpace(fileName),
		"fileSizeKb":   fileSizeKB,
		"blobId":       blobID,
		"mimeType":     mimeType,
		"submittedAt":  now.In(time.FixedZone("WIB", 7*3600)).Format("2006-01-02 15:04 WIB"),
		"status":       "TERKIRIM",
	}
	doc["taskSubmissions"] = append([]any{entry}, asList(doc["taskSubmissions"])...)
	return nil
}

// GradeTaskSubmission stores a teacher score for a submitted workshop task.
func GradeTaskSubmission(doc map[string]any, taskID string, score int, now time.Time) error {
	if strings.TrimSpace(taskID) == "" || score < 0 || score > 100 {
		return ErrInvalid
	}
	for _, item := range asList(doc["taskSubmissions"]) {
		record := asMap(item)
		if record == nil || text(record["id"]) != taskID {
			continue
		}
		record["score"] = score
		record["status"] = "DINILAI"
		record["gradedAt"] = now.In(time.FixedZone("WIB", 7*3600)).Format("2006-01-02 15:04 WIB")
		return nil
	}
	return ErrNotFound
}

// AddPklCheckin validates posted GPS coordinates with Haversine and records a
// PKL attendance log. Missing or out-of-range coordinates are rejected: the
// server never invents a location, EXIF verification, or a selfie.
func AddPklCheckin(doc map[string]any, studentID string, lat, lng float64, now time.Time) error {
	student := findStudent(doc, studentID)
	if student == nil {
		return ErrNotFound
	}
	if lat < -90 || lat > 90 || lng < -180 || lng > 180 || (lat == 0 && lng == 0) {
		return ErrInvalid
	}
	placements := asList(doc["pklPlacements"])
	if len(placements) == 0 {
		return ErrUnavailable
	}
	var placement map[string]any
	for _, item := range placements {
		if candidate := asMap(item); candidate != nil && text(candidate["studentId"]) == studentID {
			placement = candidate
			break
		}
	}
	if placement == nil {
		// Legacy placements predate the student link. Only accept an unlinked
		// list when it is unambiguous (a single partner).
		if len(placements) != 1 {
			return ErrUnavailable
		}
		placement = asMap(placements[0])
	}
	targetLat, okLat := number(placement["gpsLat"])
	targetLng, okLng := number(placement["gpsLng"])
	if !okLat || !okLng {
		return ErrUnavailable
	}
	radius, _ := number(placement["radiusMeters"])
	if radius <= 0 {
		radius = 100
	}
	dist := CalculateHaversineMeters(lat, lng, targetLat, targetLng)
	status := "VALID_IN_RADIUS"
	if float64(dist) > radius {
		status = "OUT_OF_GEOFENCE"
	}
	entry := map[string]any{
		"id":             fmt.Sprintf("pkl-att-%04d", now.UnixNano()%10000),
		"studentId":      studentID,
		"studentName":    text(student["fullName"]),
		"placementId":    text(placement["id"]),
		"companyName":    text(placement["companyName"]),
		"timestamp":      now.In(time.FixedZone("WIB", 7*3600)).Format("2006-01-02 15:04 WIB"),
		"studentLat":     lat,
		"studentLng":     lng,
		"distanceMeters": dist,
		"geofenceStatus": status,
		"exifVerified":   false,
	}
	doc["pklAttendanceLogs"] = append([]any{entry}, asList(doc["pklAttendanceLogs"])...)
	return nil
}

// AddPklJournal appends a daily PKL activity journal awaiting DUDI and teacher approval.
func AddPklJournal(doc map[string]any, studentID, activityTitle, competency, photoBlobID string, now time.Time) error {
	student := findStudent(doc, studentID)
	if student == nil || strings.TrimSpace(activityTitle) == "" {
		return ErrInvalid
	}
	var placementID, companyName string
	for _, item := range asList(doc["pklPlacements"]) {
		if p := asMap(item); p != nil && text(p["studentId"]) == studentID {
			placementID = text(p["id"])
			companyName = text(p["companyName"])
			break
		}
	}
	if placementID == "" {
		return fmt.Errorf("%w: penempatan PKL siswa", ErrUnavailable)
	}
	entry := map[string]any{
		"id":                 fmt.Sprintf("pkl-jrn-%04d", now.UnixNano()%10000),
		"studentId":          studentID,
		"studentName":        text(student["fullName"]),
		"placementId":        placementID,
		"companyName":        companyName,
		"date":               now.Format("2006-01-02"),
		"activityTitle":      strings.TrimSpace(activityTitle),
		"competencyLearned":  strings.TrimSpace(competency),
		"photoBlobId":        strings.TrimSpace(photoBlobID),
		"workPhotoUrl":       "",
		"supervisorApproved": false,
		"teacherApproved":    false,
	}
	doc["pklJournals"] = append([]any{entry}, asList(doc["pklJournals"])...)
	return nil
}

// ApplyBkkJob submits a 1-click job application to a BKK partner opening.
func ApplyBkkJob(doc map[string]any, studentID, jobID string, now time.Time) error {
	student := findStudent(doc, studentID)
	if student == nil {
		return ErrNotFound
	}
	for _, item := range asList(doc["bkkApplications"]) {
		app := asMap(item)
		if app != nil && text(app["studentId"]) == studentID && text(app["jobId"]) == jobID {
			return nil
		}
	}
	var targetJob map[string]any
	for _, item := range asList(doc["bkkJobs"]) {
		job := asMap(item)
		if job != nil && text(job["id"]) == jobID {
			targetJob = job
			break
		}
	}
	if targetJob == nil {
		return ErrNotFound
	}
	cnt, _ := number(targetJob["applicantCount"])
	targetJob["applicantCount"] = cnt + 1
	entry := map[string]any{
		"id":          fmt.Sprintf("app-%04d", now.UnixNano()%10000),
		"jobId":       jobID,
		"jobTitle":    text(targetJob["jobTitle"]),
		"companyName": text(targetJob["companyName"]),
		"studentId":   studentID,
		"studentName": text(student["fullName"]),
		"appliedDate": now.Format("2006-01-02"),
		"status":      "TERKIRIM",
	}
	doc["bkkApplications"] = append([]any{entry}, asList(doc["bkkApplications"])...)
	return nil
}

// UpdateBmwChoice updates a student's post-graduation career path (BEKERJA / MELANJUTKAN / WIRAUSAHA).
func UpdateBmwChoice(doc map[string]any, studentID, choice string) error {
	if !validBMWChoices[choice] {
		return ErrInvalid
	}
	student := findStudent(doc, studentID)
	if student == nil {
		return ErrNotFound
	}
	student["bmwChoice"] = choice
	return nil
}

// AddStudentExpense adds a study/workshop expense record.
func AddStudentExpense(doc map[string]any, studentID, category, title string, amount int, note string, now time.Time) error {
	if strings.TrimSpace(title) == "" || amount <= 0 {
		return ErrInvalid
	}
	entry := map[string]any{
		"id":          fmt.Sprintf("exp-%04d", now.UnixNano()%10000),
		"studentId":   studentID,
		"category":    category,
		"itemTitle":   strings.TrimSpace(title),
		"amount":      amount,
		"date":        now.Format("2006-01-02"),
		"receiptNote": strings.TrimSpace(note),
	}
	doc["studentExpenses"] = append([]any{entry}, asList(doc["studentExpenses"])...)
	return nil
}

// UpdateProctorStatus records anti-cheat tab switch warnings or locks in CBT.
// The browser may only report WARN and LOCKED signals; counters, tokens, and the
// transition back to ACTIVE are owned by the server (teacher unlock endpoints).
func UpdateProctorStatus(doc map[string]any, studentID, status, reason string, now time.Time) error {
	student := findStudent(doc, studentID)
	if student == nil {
		return ErrNotFound
	}
	if status != "WARN" && status != "LOCKED" {
		return fmt.Errorf("%w: klien hanya boleh melaporkan WARN atau LOCKED", ErrInvalid)
	}
	nisn := text(student["nisn"])
	for _, item := range asList(doc["proctorStudents"]) {
		ps := asMap(item)
		if ps != nil && text(ps["studentId"]) == studentID {
			current := text(ps["status"])
			// A lock (and a submitted session) is permanent until an authorized
			// teacher/QR unlock. Later browser reports must not change it.
			if current == "LOCKED" || current == "SUBMITTED" {
				return nil
			}
			warnCnt, _ := number(ps["warnCount"])
			lockCnt, _ := number(ps["lockCount"])
			if status == "WARN" {
				warnCnt++
				ps["warnCount"] = warnCnt
				if warnCnt >= 3 {
					status = "LOCKED"
				}
			}
			if status == "LOCKED" {
				lockCnt++
				ps["lockCount"] = lockCnt
				sfx := nisn
				if len(sfx) > 4 {
					sfx = sfx[len(sfx)-4:]
				}
				ps["unlockToken"] = fmt.Sprintf("UNK-%s-%04d", sfx, now.UnixNano()%10000)
			}
			ps["status"] = status
			if reason != "" {
				ps["lastViolation"] = reason
			}
			return nil
		}
	}
	return nil
}

// SubmitParentLeave updates a child's attendance status from an official parent form.
func SubmitParentLeave(doc map[string]any, studentID, leaveType, leaveDate, leaveNote string, now time.Time) error {
	status := "IZIN_ORTU"
	prefix := "Form Izin Resmi Akun Ortu"
	if strings.ToUpper(leaveType) == "SAKIT" {
		status = "SAKIT_ORTU"
		prefix = "Form Sakit Resmi Akun Ortu"
	}
	if leaveDate == "" {
		leaveDate = now.Format("2006-01-02")
	}
	source := fmt.Sprintf("%s (%s): %s", prefix, leaveDate, strings.TrimSpace(leaveNote))
	for _, item := range asList(doc["attendances"]) {
		att := asMap(item)
		if att != nil && text(att["studentId"]) == studentID {
			att["status"] = status
			att["verifiedSource"] = source
			att["updatedAt"] = now.UTC().Format(time.RFC3339)
			return nil
		}
	}
	return nil
}

// BookCareerConsultation creates a BMW career consultation ticket from a parent.
func BookCareerConsultation(doc map[string]any, studentID, chosenPath, topicNote string, now time.Time) error {
	student := findStudent(doc, studentID)
	if student == nil || strings.TrimSpace(topicNote) == "" {
		return ErrInvalid
	}
	if !validBMWChoices[chosenPath] {
		chosenPath = "BEKERJA"
	}
	entry := map[string]any{
		"id":          fmt.Sprintf("bmw-%04d", now.UnixNano()%10000),
		"studentId":   studentID,
		"studentName": text(student["fullName"]),
		"parentName":  text(student["parentName"]),
		"chosenPath":  chosenPath,
		"topicNote":   strings.TrimSpace(topicNote),
		"status":      "MENUNGGU_JADWAL",
		"createdAt":   now.Format("2006-01-02"),
	}
	doc["careerConsultations"] = append([]any{entry}, asList(doc["careerConsultations"])...)
	return nil
}

// UpdateScholarship updates a student's scholarship tier and recalculates unpaid invoices.
func UpdateScholarship(doc map[string]any, studentID, scholarshipType string, discountPct int) error {
	student := findStudent(doc, studentID)
	if student == nil {
		return ErrNotFound
	}
	if discountPct < 0 {
		discountPct = 0
	}
	if discountPct > 100 {
		discountPct = 100
	}
	student["scholarshipType"] = scholarshipType
	student["discountPercent"] = discountPct

	for _, item := range asList(doc["invoices"]) {
		inv := asMap(item)
		if inv != nil && text(inv["studentId"]) == studentID && text(inv["status"]) != "PAID" {
			base, _ := number(inv["baseAmount"])
			paid, _ := number(inv["paidAmount"])
			deduction := math.Round(base * float64(discountPct) / 100.0)
			finalAmt := math.Max(0, base-deduction)
			status := "UNPAID"
			if paid >= finalAmt {
				status = "PAID"
			} else if paid > 0 {
				status = "PARTIAL"
			}
			inv["scholarshipDeduction"] = deduction
			inv["finalAmount"] = finalAmt
			inv["status"] = status
		}
	}
	return nil
}

// SendWaBillingReminder records the polite WhatsApp reminder timestamp on an invoice.
func SendWaBillingReminder(doc map[string]any, invoiceID string, now time.Time) error {
	for _, item := range asList(doc["invoices"]) {
		inv := asMap(item)
		if inv != nil && recordID(inv["id"]) == invoiceID {
			inv["lastReminderSentAt"] = now.In(time.FixedZone("WIB", 7*3600)).Format("15:04 WIB")
			return nil
		}
	}
	return ErrNotFound
}

// GrantDispensation issues a 7-day exam clearance dispensation without altering cash balances.
func GrantDispensation(doc map[string]any, studentID, reason, grantedBy string, now time.Time) error {
	student := findStudent(doc, studentID)
	if student == nil {
		return ErrNotFound
	}
	// A dispensation opens the exam gate, so it needs the officer's own written
	// reason. A canned default would put words in their mouth on the document.
	reason = strings.TrimSpace(reason)
	if len(reason) < 5 {
		return fmt.Errorf("%w: alasan dispensasi wajib diisi (minimal 5 karakter)", ErrInvalid)
	}
	if strings.TrimSpace(grantedBy) == "" {
		return fmt.Errorf("%w: pejabat pemberi dispensasi tidak diketahui", ErrInvalid)
	}
	entry := map[string]any{
		"id":             "disp-" + strings.ToLower(randomHex(6)),
		"studentId":      studentID,
		"studentName":    text(student["fullName"]),
		"examPeriod":     "Penilaian Akhir Semester Ganjil 2026",
		"clearanceType":  "DISPENSATION_7D",
		"reasonCategory": strings.TrimSpace(reason),
		"validUntil":     now.Add(7 * 24 * time.Hour).UTC().Format(time.RFC3339),
		"grantedBy":      grantedBy,
	}
	doc["dispensations"] = append([]any{entry}, asList(doc["dispensations"])...)
	return nil
}

// RecordCashPayment verifies the 6-digit treasurer PIN on the server and appends
// an HMAC-signed PAYMENT_CASH entry to the immutable ledger.
func RecordCashPayment(doc map[string]any, invoiceID string, amount int64, pinInput, expectedPIN, actorID, actorName, receiptSecret string, now time.Time) error {
	if strings.TrimSpace(expectedPIN) == "" {
		return fmt.Errorf("%w: PIN Kasir 6-digit belum dikonfigurasi di server", ErrInvalid)
	}
	if !hmac.Equal([]byte(expectedPIN), []byte(strings.TrimSpace(pinInput))) {
		return fmt.Errorf("%w: PIN Kasir 6-digit tidak sesuai", ErrInvalid)
	}
	if amount <= 0 {
		return fmt.Errorf("%w: nominal pembayaran harus lebih dari 0", ErrInvalid)
	}
	var targetInv map[string]any
	for _, item := range asList(doc["invoices"]) {
		inv := asMap(item)
		if inv != nil && recordID(inv["id"]) == invoiceID {
			targetInv = inv
			break
		}
	}
	if targetInv == nil {
		return ErrNotFound
	}
	finalAmt, _ := number(targetInv["finalAmount"])
	paidAmt, _ := number(targetInv["paidAmount"])
	remaining := int64(math.Round(finalAmt - paidAmt))
	if remaining <= 0 {
		return fmt.Errorf("%w: tagihan sudah lunas", ErrConflict)
	}
	if amount > remaining {
		return fmt.Errorf("%w: nominal melebihi sisa tagihan", ErrInvalid)
	}
	nextPaid := math.Min(finalAmt, paidAmt+float64(amount))
	nextStatus := "PARTIAL"
	if nextPaid >= finalAmt {
		nextStatus = "PAID"
	}
	targetInv["paidAmount"] = nextPaid
	targetInv["status"] = nextStatus

	receiptNumber := fmt.Sprintf("KWT-CASH-%s-%s", now.UTC().Format("20060102"), randomHex(2))
	createdAt := now.UTC().Format(time.RFC3339)
	sig := ReceiptSignature(receiptSecret, invoiceID, receiptNumber, amount, createdAt)

	entry := map[string]any{
		"id":                   nextLedgerID(doc),
		"invoiceId":            invoiceID,
		"receiptNumber":        receiptNumber,
		"txType":               "PAYMENT_CASH",
		"amountDelta":          float64(amount),
		"studentName":          text(targetInv["studentName"]),
		"actorUserId":          actorID,
		"actorName":            actorName,
		"treasurerPinVerified": true,
		"signatureHmac":        sig,
		"createdAt":            createdAt,
	}
	doc["ledger"] = append([]any{entry}, asList(doc["ledger"])...)
	return nil
}

// ExecuteReversal verifies the Headmaster's 6-digit OTP and appends a REVERSAL_VOID
// entry to the append-only ledger without deleting historical rows.
func ExecuteReversal(doc map[string]any, ledgerID int64, reason, otpInput, actorID, actorName, receiptSecret string, now time.Time) error {
	// A void entry without a written reason is not auditable, so the reason is
	// part of the payload rather than an optional note.
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return fmt.Errorf("%w: alasan pembatalan wajib diisi", ErrInvalid)
	}
	expectedOTP := strings.TrimSpace(text(doc["activeHeadmasterOtp"]))
	if expectedOTP == "" {
		return fmt.Errorf("%w: kode OTP Kepala Sekolah belum diterbitkan", ErrInvalid)
	}
	if expiry := strings.TrimSpace(text(doc["activeHeadmasterOtpExpiresAt"])); expiry != "" {
		expiresAt, err := time.Parse(time.RFC3339, expiry)
		if err != nil || now.After(expiresAt) {
			return fmt.Errorf("%w: kode OTP Kepala Sekolah sudah kedaluwarsa", ErrInvalid)
		}
	}
	if !hmac.Equal([]byte(expectedOTP), []byte(strings.TrimSpace(otpInput))) {
		return fmt.Errorf("%w: kode OTP Kepala Sekolah tidak valid", ErrInvalid)
	}
	var original map[string]any
	for _, item := range asList(doc["ledger"]) {
		rec := asMap(item)
		if rec != nil {
			idVal, _ := number(rec["id"])
			if int64(idVal) == ledgerID {
				original = rec
				break
			}
		}
	}
	if original == nil {
		return ErrNotFound
	}
	origDelta, _ := number(original["amountDelta"])
	revDelta := -int64(math.Round(origDelta))
	invoiceID := text(original["invoiceId"])
	receiptNumber := fmt.Sprintf("REV-%s-%s", now.UTC().Format("20060102"), randomHex(2))
	createdAt := now.UTC().Format(time.RFC3339)
	sig := ReceiptSignature(receiptSecret, invoiceID, receiptNumber, revDelta, createdAt)

	// Link the entry to the request it settles when one exists, so the reason
	// and the approval stay traceable instead of pointing at a random id.
	approvalRef := "appr-" + randomHex(4)
	for _, item := range asList(doc["reversalRequests"]) {
		req := asMap(item)
		if req == nil {
			continue
		}
		if reqLedgerID, _ := number(req["ledgerId"]); int64(reqLedgerID) == ledgerID {
			if id := text(req["id"]); id != "" {
				approvalRef = id
			}
			break
		}
	}

	entry := map[string]any{
		"id":                   nextLedgerID(doc),
		"invoiceId":            invoiceID,
		"receiptNumber":        receiptNumber,
		"txType":               "REVERSAL_VOID",
		"amountDelta":          float64(revDelta),
		"studentName":          text(original["studentName"]),
		"actorUserId":          actorID,
		"actorName":            actorName,
		"treasurerPinVerified": true,
		// Never persist the OTP itself; keep the approval reference and the
		// written reason for audit.
		"reversalApprovalId": approvalRef,
		"reversalReason":     reason,
		"signatureHmac":      sig,
		"createdAt":          createdAt,
	}
	doc["ledger"] = append([]any{entry}, asList(doc["ledger"])...)

	// A reversal must move the invoice back out of PAID; otherwise reports and
	// the exam gate still treat the refunded invoice as settled.
	if invoice := findInvoiceByID(doc, invoiceID); invoice != nil {
		final := invoiceAmount(invoice)
		paid, _ := number(invoice["paidAmount"])
		paid += float64(revDelta)
		if paid < 0 {
			paid = 0
		}
		if paid > final {
			paid = final
		}
		invoice["paidAmount"] = paid
		invoice["status"] = invoiceStatus(paid, final)
	}

	for _, item := range asList(doc["reversalRequests"]) {
		req := asMap(item)
		if req != nil {
			reqLedgerID, _ := number(req["ledgerId"])
			if int64(reqLedgerID) == ledgerID {
				req["status"] = "SELESAI_DIBUKUKAN"
				req["decisionReason"] = reason
				delete(req, "otpCode")
			}
		}
	}

	// An OTP authorizes exactly one reversal.
	delete(doc, "activeHeadmasterOtp")
	delete(doc, "activeHeadmasterOtpExpiresAt")
	return nil
}

// AlertPiketAbsent sends a 1-click teacher absence signal to the Piket radar.
// The classroom is resolved from the teacher assignment recorded in the radar,
// so no class name is invented at write time.
func AlertPiketAbsent(doc map[string]any, teacherName string) error {
	for _, item := range asList(doc["piketClassrooms"]) {
		cls := asMap(item)
		if cls != nil && text(cls["teacher"]) == teacherName {
			cls["status"] = "RED_EMPTY"
			cls["note"] = fmt.Sprintf("Sinyal Darurat (1-Klik Izin Guru %s): %s membutuhkan Guru Inval segera!", teacherName, text(cls["name"]))
			return nil
		}
	}
	return fmt.Errorf("%w: kelas yang Anda ampu belum terdaftar di papan piket", ErrNotFound)
}

// UpdateClassJournal updates the active syllabus topic, teacher notes, and daily quiz topic.
func UpdateClassJournal(doc map[string]any, topic, notes, aiSmartNotes string) error {
	if strings.TrimSpace(topic) == "" {
		return ErrInvalid
	}
	journal := asMap(doc["classJournal"])
	if journal == nil {
		journal = map[string]any{}
		doc["classJournal"] = journal
	}
	journal["syllabusTopic"] = strings.TrimSpace(topic)
	if strings.TrimSpace(notes) != "" {
		journal["teacherNotes"] = strings.TrimSpace(notes)
	}
	if strings.TrimSpace(aiSmartNotes) != "" {
		journal["aiSmartNotes"] = strings.TrimSpace(aiSmartNotes)
	}
	if quiz := asMap(doc["dailyQuiz"]); quiz != nil {
		quiz["topic"] = strings.TrimSpace(topic)
	}
	return nil
}

// ToggleStudentAlpa toggles a student's class attendance between ALPA_BOLOS and HADIR_GERBANG.
func ToggleStudentAlpa(doc map[string]any, attendanceID string, now time.Time) error {
	for _, item := range asList(doc["attendances"]) {
		att := asMap(item)
		if att != nil && text(att["id"]) == attendanceID {
			curr := text(att["status"])
			next := "ALPA_BOLOS"
			source := "Ditandai Alpa / Bolos oleh Guru di Kelas"
			if curr == "ALPA_BOLOS" {
				next = "HADIR_GERBANG"
				source = "Tap Kartu RFID Gerbang"
			}
			att["status"] = next
			att["verifiedSource"] = source
			if next == "ALPA_BOLOS" {
				studentName := text(att["studentName"])
				if student := findStudent(doc, text(att["studentId"])); student != nil && text(student["classroomName"]) != "" {
					studentName += " (" + text(student["classroomName"]) + ")"
				}
				v := map[string]any{
					"id":             fmt.Sprintf("v-%04d", now.UnixNano()%10000),
					"studentId":      text(att["studentId"]),
					"studentName":    studentName,
					"articleCode":    "PASAL-14",
					"articleTitle":   "Membolos Jam Pelajaran Kejuruan (Ditandai Guru Mapel)",
					"sourceType":     "CLASS_ALPA",
					"pointsDeducted": 15,
					"status":         "TERCATAT",
					"createdAt":      now.UTC().Format(time.RFC3339),
				}
				doc["violations"] = append([]any{v}, asList(doc["violations"])...)
			}
			return nil
		}
	}
	return ErrNotFound
}

// AddExamQuestion appends a new question to the question bank and records which
// teacher owns it, so the question bank stays per-mapel instead of school-wide.
func AddExamQuestion(doc map[string]any, teacherID, subjectName, kdCode, qType, questionText, optA, optB, optC, optD, correctKey, rubric string, now time.Time) error {
	subjectName = strings.TrimSpace(subjectName)
	if subjectName == "" || strings.TrimSpace(questionText) == "" {
		return ErrInvalid
	}
	if qType != "ESSAY" {
		qType = "MULTIPLE_CHOICE"
	}
	questions := asList(doc["examQuestions"])
	entry := map[string]any{
		"id":             fmt.Sprintf("q-%d", now.UnixNano()),
		"questionNumber": len(questions) + 1,
		"questionType":   qType,
		"teacherId":      strings.TrimSpace(teacherID),
		"subjectName":    subjectName,
		"kdCode":         strings.TrimSpace(kdCode),
		"questionText":   strings.TrimSpace(questionText),
		"options": []any{
			map[string]any{"key": "A", "text": optA},
			map[string]any{"key": "B", "text": optB},
			map[string]any{"key": "C", "text": optC},
			map[string]any{"key": "D", "text": optD},
		},
		"correctKey":  strings.ToUpper(strings.TrimSpace(correctKey)),
		"essayRubric": strings.TrimSpace(rubric),
	}
	doc["examQuestions"] = append(questions, entry)
	return nil
}

// DeleteExamQuestion removes a question owned by teacherID and renumbers the
// remaining items. Legacy questions without an owner stay deletable so old rows
// can still be cleaned up, but an owned question belongs to one teacher only.
func DeleteExamQuestion(doc map[string]any, questionID, teacherID string) bool {
	questions := asList(doc["examQuestions"])
	var target map[string]any
	for _, item := range questions {
		if q := asMap(item); q != nil && text(q["id"]) == questionID {
			target = q
			break
		}
	}
	if target == nil {
		return false
	}
	if owner := text(target["teacherId"]); owner != "" && owner != teacherID {
		return false
	}
	out := make([]any, 0, len(questions))
	for _, item := range questions {
		q := asMap(item)
		if q == nil || text(q["id"]) == questionID {
			continue
		}
		q["questionNumber"] = len(out) + 1
		out = append(out, q)
	}
	doc["examQuestions"] = out
	return true
}

// UnlockProctorStudent unlocks a locked CBT student session.
func UnlockProctorStudent(doc map[string]any, studentID string) {
	UnlockProctorStudentWithToken(doc, studentID, "")
}

// UnlockProctorStudentWithToken verifies the student's QR unlock token before
// restoring the session.
func UnlockProctorStudentWithToken(doc map[string]any, studentID, token string) bool {
	for _, item := range asList(doc["proctorStudents"]) {
		ps := asMap(item)
		if ps == nil || text(ps["studentId"]) != studentID {
			continue
		}
		if token != "" && text(ps["unlockToken"]) != strings.TrimSpace(token) {
			return false
		}
		ps["status"] = "ACTIVE"
		ps["lastViolation"] = "Telah di-unlock oleh Pengawas"
		return true
	}
	return false
}

// MassUnlockProctor unlocks all student sessions in the lab at once.
// MassUnlockProctor restores only the sessions named by the caller, so one
// proctor cannot open another teacher's room. The reason is cleared instead of
// filled with a diagnosis nobody verified.
func MassUnlockProctor(doc map[string]any, studentIDs map[string]bool, actorName string) int {
	unlocked := 0
	for _, item := range asList(doc["proctorStudents"]) {
		ps := asMap(item)
		if ps == nil || !studentIDs[text(ps["studentId"])] {
			continue
		}
		ps["status"] = "ACTIVE"
		ps["lastViolation"] = ""
		ps["massUnlockBy"] = actorName
		unlocked++
	}
	return unlocked
}

// GrantEmergency2hTicket issues a 2-hour proctor emergency exam clearance ticket.
func GrantEmergency2hTicket(doc map[string]any, studentID, grantedBy string, now time.Time) {
	studentName := studentID
	if s := findStudent(doc, studentID); s != nil {
		studentName = text(s["fullName"])
	}
	for _, item := range asList(doc["proctorStudents"]) {
		if ps := asMap(item); ps != nil && text(ps["studentId"]) == studentID {
			ps["status"] = "ACTIVE"
			ps["hasEmergency2hTicket"] = true
			if text(ps["name"]) != "" {
				studentName = text(ps["name"])
			}
		}
	}
	disp := map[string]any{
		"id":             fmt.Sprintf("disp-2h-%04d", now.UnixNano()%10000),
		"studentId":      studentID,
		"studentName":    studentName,
		"examPeriod":     "Sesi Darurat 2 Jam Ujian CBT",
		"clearanceType":  "EMERGENCY_SESSION_2H",
		"reasonCategory": "Tiket Darurat 2 Jam Pengawas Ruangan",
		"validUntil":     now.Add(2 * time.Hour).UTC().Format(time.RFC3339),
		"grantedBy":      grantedBy,
	}
	doc["dispensations"] = append([]any{disp}, asList(doc["dispensations"])...)
}

// GradeEssayToRapor updates a student's CBT score after teacher essay grading.
func GradeEssayToRapor(doc map[string]any, studentID string, score int) error {
	student := findStudent(doc, studentID)
	if student == nil {
		return ErrNotFound
	}
	if score < 0 {
		score = 0
	}
	if score > 100 {
		score = 100
	}
	student["cbtScore"] = float64(score)
	return nil
}

// UpdateHomeroomAttitude filters 5 teacher attitude ratings with MAD and updates the student profile.
func UpdateHomeroomAttitude(doc map[string]any, studentID string, scores []float64, homeroomNote string) (float64, error) {
	student := findStudent(doc, studentID)
	if student == nil {
		return 0, ErrNotFound
	}
	hasViol := make([]bool, len(scores))
	filtered, _, _, _, _ := FilterOutlierAttitudeRatings(scores, hasViol)
	student["attitudeScore"] = math.Round(filtered)
	if strings.TrimSpace(homeroomNote) != "" {
		student["homeroomNote"] = strings.TrimSpace(homeroomNote)
	}
	return filtered, nil
}

// BulkApprovePklJournals approves PKL journals only for students whose classroom
// is in allowedClasses (classroom ID or name). The map comes from the teacher's
// own classes so one teacher cannot approve another teacher's students.
// It returns how many journals changed.
func BulkApprovePklJournals(doc map[string]any, allowedClasses map[string]bool) int {
	approved := 0
	for _, item := range asList(doc["pklJournals"]) {
		j := asMap(item)
		if j == nil || j["teacherApproved"] == true {
			continue
		}
		student := findStudent(doc, text(j["studentId"]))
		if student == nil {
			continue
		}
		if !allowedClasses[text(student["classroomId"])] && !allowedClasses[text(student["classroomName"])] {
			continue
		}
		j["teacherApproved"] = true
		approved++
	}
	return approved
}

// AddManualViolation records a discipline violation.
func AddManualViolation(doc map[string]any, studentID, articleCode, articleTitle string, points int, now time.Time) error {
	studentID = strings.TrimSpace(studentID)
	if studentID == "" || strings.TrimSpace(articleTitle) == "" {
		return ErrInvalid
	}
	// Bind the sanction to a student ID, never a typed name: two students can
	// share a name, and a violation is a document the school can be asked to prove.
	student := findStudent(doc, studentID)
	if student == nil {
		return ErrNotFound
	}
	studentName := text(student["fullName"])
	// A sanction must not be guessed: a typo would otherwise become a default
	// 10 points or a thousand-point penalty. Tata tertib scale is 1..100.
	if points <= 0 || points > 100 {
		return fmt.Errorf("%w: poin pelanggaran harus 1..100", ErrInvalid)
	}
	entry := map[string]any{
		"id":             "v-" + strings.ToLower(randomHex(8)),
		"studentId":      studentID,
		"studentName":    studentName,
		"articleCode":    strings.TrimSpace(articleCode),
		"articleTitle":   strings.TrimSpace(articleTitle),
		"sourceType":     "MANUAL",
		"pointsDeducted": points,
		"status":         "TERCATAT",
		"createdAt":      now.UTC().Format(time.RFC3339),
	}
	doc["violations"] = append([]any{entry}, asList(doc["violations"])...)
	return nil
}

// IssueSummonLetter issues an HMAC-signed parent summon letter for a violation.
func IssueSummonLetter(doc map[string]any, violationID string, head Letterhead, secret string, now time.Time) (string, error) {
	for _, item := range asList(doc["violations"]) {
		v := asMap(item)
		if v != nil && text(v["id"]) == violationID {
			studentName := text(v["studentName"])
			letter := CreateOfficialLetter(doc, "SURAT_PANGGILAN_ORTU", studentName, "Orang Tua / Wali dari "+studentName, head, secret, now)
			hash := text(letter["hmacHash"])
			v["status"] = "SURAT_PANGGILAN_1"
			v["summonLetterHash"] = hash
			return hash, nil
		}
	}
	return "", ErrNotFound
}

// ResolvePeerReport updates the status of an escrow peer bullying report.
// ResolvePeerReport records the BK decision on a peer report: valid or not, with
// a written reason, the deciding officer, and the time (FR-DSC-04). Points are
// never changed here; they only follow a separate disciplinary decision.
func ResolvePeerReport(doc map[string]any, reportID, status, reason, followUp, decidedBy string, now time.Time) {
	status = strings.TrimSpace(status)
	if status == "" {
		return
	}
	for _, item := range asList(doc["peerReports"]) {
		if pr := asMap(item); pr != nil && text(pr["id"]) == reportID {
			pr["status"] = status
			pr["decisionReason"] = strings.TrimSpace(reason)
			pr["followUp"] = strings.TrimSpace(followUp)
			pr["decidedBy"] = strings.TrimSpace(decidedBy)
			pr["decidedAt"] = now.UTC().Format(time.RFC3339)
		}
	}
}

// ScheduleConsultation marks a parent career consultation ticket as scheduled by BK.
func ScheduleConsultation(doc map[string]any, consultID string) {
	for _, item := range asList(doc["careerConsultations"]) {
		if c := asMap(item); c != nil && text(c["id"]) == consultID {
			c["status"] = "TERJADWAL_BK"
		}
	}
}

// AddCounselingSession opens a new monitored counseling case for BK. The
// student is chosen from the roster by name; no score or status is invented.
func AddCounselingSession(doc map[string]any, studentName, counselorName, issueSummary, startDate, endDate, notes string, now time.Time) (string, error) {
	studentName = strings.TrimSpace(studentName)
	issueSummary = strings.TrimSpace(issueSummary)
	counselorName = strings.TrimSpace(counselorName)
	startDate = strings.TrimSpace(startDate)
	endDate = strings.TrimSpace(endDate)
	if studentName == "" || issueSummary == "" || counselorName == "" || startDate == "" || endDate == "" {
		return "", fmt.Errorf("%w: siswa, konselor, ringkasan masalah, dan periode wajib diisi", ErrInvalid)
	}
	if endDate < startDate {
		return "", fmt.Errorf("%w: tanggal selesai tidak boleh sebelum tanggal mulai", ErrInvalid)
	}
	id := "cs-" + now.UTC().Format("20060102150405")
	doc["counselingSessions"] = append(asList(doc["counselingSessions"]), map[string]any{
		"id": id, "studentName": studentName, "counselorName": counselorName,
		"issueSummary": issueSummary, "startMonitoringDate": startDate, "endMonitoringDate": endDate,
		"recoveryStatus": "MONITORING", "dailyCheckinsCompleted": 0, "notes": strings.TrimSpace(notes),
	})
	return id, nil
}

// UpdateCounselingSession updates a student's counseling recovery status.
func UpdateCounselingSession(doc map[string]any, sessionID, status, notes string) {
	for _, item := range asList(doc["counselingSessions"]) {
		if cs := asMap(item); cs != nil && text(cs["id"]) == sessionID {
			if status != "" {
				cs["recoveryStatus"] = status
			}
			if strings.TrimSpace(notes) != "" {
				cs["notes"] = strings.TrimSpace(notes)
			}
			checkins, _ := number(cs["dailyCheckinsCompleted"])
			cs["dailyCheckinsCompleted"] = checkins + 1
		}
	}
}

// AssignInvalTeacher assigns a substitute teacher to an empty classroom and awards +5 Teacher Impact points.
func AssignInvalTeacher(doc map[string]any, classroomID, teacherName, taskNote string) {
	for _, item := range asList(doc["piketClassrooms"]) {
		if cls := asMap(item); cls != nil && text(cls["id"]) == classroomID {
			cls["status"] = "GREEN"
			cls["note"] = fmt.Sprintf("Guru Inval Ditugaskan: %s (+5 Poin Teacher Impact). Tugas: %s.", teacherName, taskNote)
		}
	}
	for _, item := range asList(doc["teacherImpacts"]) {
		if t := asMap(item); t != nil && text(t["teacherName"]) == teacherName {
			bonus, _ := number(t["substituteBonusPoints"])
			growth, _ := number(t["calibratedScoreGrowth"])
			lowConf, _ := number(t["lowConfusionRate"])
			leaderVal, _ := number(t["leaderValidationRate"])
			nextBonus := bonus + 5
			t["substituteBonusPoints"] = nextBonus
			t["finalImpactScore"] = CalculateTeacherImpactScore(growth, lowConf, leaderVal, 88, nextBonus)
		}
	}
}

// VerifyStudentDoc approves or rejects a student document in the Admin TU queue.
// An unknown document ID returns ErrNotFound so the handler cannot report a
// success that never happened.
func VerifyStudentDoc(doc map[string]any, docID string, approved bool, rejectReason string) error {
	docID = strings.TrimSpace(docID)
	if docID == "" {
		return ErrInvalid
	}
	for _, item := range asList(doc["studentDocuments"]) {
		if d := asMap(item); d != nil && text(d["id"]) == docID {
			if approved {
				d["status"] = "VALID_DISETUJUI"
				delete(d, "rejectReason")
			} else {
				d["status"] = "DITOLAK"
				d["rejectReason"] = strings.TrimSpace(rejectReason)
			}
			return nil
		}
	}
	return ErrNotFound
}

// NewStudentInput is the identity part shared by the blob snapshot and the
// normalized onboarding transaction. IDs are generated by the handler so both
// stores use the same values.
type NewStudentInput struct {
	ID           string
	UserID       string
	ParentUserID string
	FullName     string
	NISN         string
	ClassroomID  string
	Classroom    string
	MajorCode    string
	ParentName   string
	ParentPhone  string
}

// AddNewStudent adds a student profile and initial tuition invoice in Admin TU.
// The NISN must be exactly ten digits and unique inside the current snapshot.
func AddNewStudent(doc map[string]any, input NewStudentInput, now time.Time) error {
	fullName := strings.TrimSpace(input.FullName)
	nisn := strings.TrimSpace(input.NISN)
	classroom := strings.TrimSpace(input.Classroom)
	majorCode := strings.TrimSpace(input.MajorCode)
	parentName := strings.TrimSpace(input.ParentName)
	parentPhone := strings.TrimSpace(input.ParentPhone)
	if fullName == "" || classroom == "" || majorCode == "" || parentName == "" || parentPhone == "" {
		return ErrInvalid
	}
	if len(nisn) != 10 {
		return fmt.Errorf("%w: NISN harus 10 digit", ErrInvalid)
	}
	for _, r := range nisn {
		if r < '0' || r > '9' {
			return fmt.Errorf("%w: NISN hanya boleh angka", ErrInvalid)
		}
	}
	for _, item := range asList(doc["students"]) {
		existing := asMap(item)
		if existing != nil && text(existing["nisn"]) == nisn {
			return fmt.Errorf("%w: NISN sudah terdaftar", ErrInvalid)
		}
	}

	classroomID := strings.TrimSpace(input.ClassroomID)
	if classroomID == "" {
		classroomID = "cls-" + strings.ToLower(strings.ReplaceAll(classroom, " ", "-"))
	}
	std := map[string]any{
		"id":                     input.ID,
		"userId":                 input.UserID,
		"nisn":                   nisn,
		"nik":                    "",
		"fullName":               fullName,
		"classroomId":            classroomID,
		"classroomName":          classroom,
		"majorCode":              majorCode,
		"parentId":               input.ParentUserID,
		"parentName":             parentName,
		"parentPhone":            parentPhone,
		"isKetuaKelas":           false,
		"isSekretaris":           false,
		"isAlumni":               false,
		"scholarshipType":        "NONE",
		"discountPercent":        0,
		"attitudeScore":          90,
		"cbtScore":               0,
		"dailyQuizAvg":           0,
		"attendanceConductScore": 100,
		"activeBadge":            "Siswa Baru",
		"activeBadgeReason":      "Profil baru dibuat oleh Admin TU.",
		"homeroomNote":           "",
		"bmwChoice":              "",
	}
	doc["students"] = append(asList(doc["students"]), std)

	inv := map[string]any{
		"id":                   fmt.Sprintf("inv-%04d", now.UnixNano()%10000),
		"invoiceNumber":        fmt.Sprintf("INV/%d/%02d/%04d", now.Year(), int(now.Month()), 1000+(now.UnixNano()%9000)),
		"studentId":            input.ID,
		"studentName":          fullName,
		"periodMonthYear":      indonesianMonth(now.Month()) + " " + fmt.Sprintf("%d", now.Year()),
		"baseAmount":           350000,
		"scholarshipDeduction": 0,
		"finalAmount":          350000,
		"paidAmount":           0,
		"status":               "UNPAID",
		"vaNumber":             "",
		"gatewayProvider":      "",
		"createdAt":            now.UTC().Format(time.RFC3339),
	}
	doc["invoices"] = append(asList(doc["invoices"]), inv)
	return nil
}

func indonesianMonth(month time.Month) string {
	names := []string{"Januari", "Februari", "Maret", "April", "Mei", "Juni",
		"Juli", "Agustus", "September", "Oktober", "November", "Desember"}
	if month < time.January || month > time.December {
		return ""
	}
	return names[int(month)-1]
}

// Letterhead is a snapshot of the school profile used on official letters, so
// an old letter keeps the identity it was issued with.
type Letterhead struct {
	SchoolName     string
	NPSN           string
	LetterCode     string
	Address        string
	City           string
	Phone          string
	Email          string
	Website        string
	HeadmasterName string
	HeadmasterNIP  string
}

func romanMonth(month time.Month) string {
	months := [...]string{"I", "II", "III", "IV", "V", "VI", "VII", "VIII", "IX", "X", "XI", "XII"}
	if month < time.January || month > time.December {
		return "I"
	}
	return months[int(month)-1]
}

// nextLetterSequence returns one past the highest sequence already issued in
// the given year, so the register never reuses a number.
func nextLetterSequence(doc map[string]any, year int) int {
	suffix := fmt.Sprintf("/%d", year)
	highest := 0
	for _, item := range asList(doc["officialLetters"]) {
		letter := asMap(item)
		if letter == nil {
			continue
		}
		number := text(letter["letterNumber"])
		if !strings.HasSuffix(number, suffix) {
			continue
		}
		parts := strings.Split(number, "/")
		if len(parts) != 5 {
			continue
		}
		sequence := 0
		if _, err := fmt.Sscanf(parts[1], "%d", &sequence); err == nil && sequence > highest {
			highest = sequence
		}
	}
	return highest + 1
}

// CreateOfficialLetter issues an HMAC-SHA256 signed official school letter.
func CreateOfficialLetter(doc map[string]any, letterType, studentName, recipient string, head Letterhead, secret string, now time.Time) map[string]any {
	code := strings.TrimSpace(head.LetterCode)
	if code == "" {
		code = strings.TrimSpace(head.NPSN)
	}
	if code == "" {
		code = "SMK"
	}
	// A letter number is a document identifier, so it must not collide: take the
	// next sequence for this year from the register, not a hashed timestamp.
	letterNumber := fmt.Sprintf("421.5/%03d/%s/%s/%d", nextLetterSequence(doc, now.Year()), code, romanMonth(now.Month()), now.Year())
	issueDate := now.Format("2006-01-02")
	mac := hmac.New(sha256.New, []byte(secret))
	fmt.Fprintf(mac, "%s|%s|%s|%s", letterNumber, letterType, studentName, issueDate)
	hash := hex.EncodeToString(mac.Sum(nil))[:32]

	letter := map[string]any{
		"id":            "ltr-" + strings.ToLower(randomHex(8)),
		"letterNumber":  letterNumber,
		"letterType":    letterType,
		"studentName":   strings.TrimSpace(studentName),
		"recipient":     strings.TrimSpace(recipient),
		"issueDate":     issueDate,
		"schoolName":    strings.TrimSpace(head.SchoolName),
		"schoolNPSN":    strings.TrimSpace(head.NPSN),
		"schoolAddress": strings.TrimSpace(head.Address),
		"schoolCity":    strings.TrimSpace(head.City),
		"schoolPhone":   strings.TrimSpace(head.Phone),
		"schoolEmail":   strings.TrimSpace(head.Email),
		"schoolWebsite": strings.TrimSpace(head.Website),
		"signerName":    strings.TrimSpace(head.HeadmasterName),
		"signerNIP":     strings.TrimSpace(head.HeadmasterNIP),
		"signerRole":    "Kepala Sekolah",
		"hmacHash":      hash,
		"isVerified":    true,
	}
	doc["officialLetters"] = append([]any{letter}, asList(doc["officialLetters"])...)
	return letter
}

// TriggerDapodikSync appends a full Dapodik & e-Rapor synchronization log.
func TriggerDapodikSync(doc map[string]any, now time.Time) {
	studentsCount := len(asList(doc["students"]))
	entry := map[string]any{
		"id":            fmt.Sprintf("sync-%04d", now.UnixNano()%10000),
		"syncTimestamp": now.In(time.FixedZone("WIB", 7*3600)).Format("2006-01-02 15:04 WIB"),
		"entitySynced":  fmt.Sprintf("Sinkronisasi Penuh (%d Profil Siswa & Nilai e-Rapor 360°)", studentsCount),
		"recordsCount":  1340 + studentsCount,
		"status":        "SUKSES_100%",
	}
	doc["dapodikLogs"] = append([]any{entry}, asList(doc["dapodikLogs"])...)
}

// AddPklPlacement adds an industrial partner (DUDI) with geofence and supervisor PIN.
func AddPklPlacement(doc map[string]any, companyName, sector, address string, lat, lng float64, radius int, pin string, now time.Time) error {
	if strings.TrimSpace(companyName) == "" {
		return ErrInvalid
	}
	if radius <= 0 {
		radius = 100
	}
	pin = strings.TrimSpace(pin)
	if !validSupervisorPin(pin) {
		return fmt.Errorf("%w: PIN supervisor harus 6 digit angka", ErrInvalid)
	}
	entry := map[string]any{
		"id":              fmt.Sprintf("pkl-%04d", now.UnixNano()%10000),
		"companyName":     strings.TrimSpace(companyName),
		"industrySector":  strings.TrimSpace(sector),
		"address":         strings.TrimSpace(address),
		"gpsLat":          lat,
		"gpsLng":          lng,
		"radiusMeters":    radius,
		"supervisorName":  "Supervisor Mitra DUDI",
		"supervisorPhone": "081199887766",
		"supervisorPin":   hashSupervisorPin(pin),
	}
	doc["pklPlacements"] = append(asList(doc["pklPlacements"]), entry)
	return nil
}

// AddBkkJob adds a new BKK job vacancy.
func AddBkkJob(doc map[string]any, companyName, jobTitle, salaryRange string, majors []string, now time.Time) error {
	if strings.TrimSpace(companyName) == "" || strings.TrimSpace(jobTitle) == "" {
		return ErrInvalid
	}
	if len(majors) == 0 {
		majors = []string{"TKJ", "RPL"}
	}
	mAny := make([]any, len(majors))
	for i, m := range majors {
		mAny[i] = m
	}
	entry := map[string]any{
		"id":             fmt.Sprintf("job-%04d", now.UnixNano()%10000),
		"companyName":    strings.TrimSpace(companyName),
		"jobTitle":       strings.TrimSpace(jobTitle),
		"targetedMajors": mAny,
		"salaryRange":    strings.TrimSpace(salaryRange),
		"deadlineDate":   "2026-12-31",
		"requirements":   []any{"Lulusan SMK", "Portofolio Rapor Holistik 360°"},
		"applicantCount": 1,
	}
	doc["bkkJobs"] = append(asList(doc["bkkJobs"]), entry)
	return nil
}

// GenerateReversalOTP generates a fresh 6-digit Headmaster OTP for ledger reversal.
func GenerateReversalOTP(doc map[string]any, reqID string, now time.Time) (string, error) {
	var buf [4]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return "", fmt.Errorf("otp: %w", err)
	}
	otp := fmt.Sprintf("%06d", 100000+int(binary.BigEndian.Uint32(buf[:])%900000))
	doc["activeHeadmasterOtp"] = otp
	doc["activeHeadmasterOtpExpiresAt"] = now.Add(5 * time.Minute).UTC().Format(time.RFC3339)
	if reqID != "" {
		for _, item := range asList(doc["reversalRequests"]) {
			if r := asMap(item); r != nil && text(r["id"]) == reqID {
				r["status"] = "OTORISASI_OTP_TERBIT"
			}
		}
	}
	return otp, nil
}

const supervisorPinHashPrefix = "sha256:"

func hashSupervisorPin(pin string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(pin)))
	return supervisorPinHashPrefix + hex.EncodeToString(sum[:])
}

func validSupervisorPin(pin string) bool {
	if len(pin) != 6 {
		return false
	}
	for _, char := range pin {
		if char < '0' || char > '9' {
			return false
		}
	}
	return true
}

// supervisorPinMatches compares a stored PIN (hash or legacy plaintext) with the
// submitted value in constant time.
func supervisorPinMatches(stored, input string) bool {
	stored = strings.TrimSpace(stored)
	input = strings.TrimSpace(input)
	if stored == "" || input == "" {
		return false
	}
	if strings.HasPrefix(stored, supervisorPinHashPrefix) {
		expected := hashSupervisorPin(input)
		return subtle.ConstantTimeCompare([]byte(expected), []byte(stored)) == 1
	}
	return subtle.ConstantTimeCompare([]byte(stored), []byte(input)) == 1
}

// ApprovePklJournalByDudi verifies the DUDI supervisor's 6-digit PIN and approves the journal.
func ApprovePklJournalByDudi(doc map[string]any, journalID, pinInput string, now time.Time) error {
	var targetJournal map[string]any
	for _, item := range asList(doc["pklJournals"]) {
		if j := asMap(item); j != nil && text(j["id"]) == journalID {
			targetJournal = j
			break
		}
	}
	if targetJournal == nil {
		return ErrNotFound
	}

	placementID := text(targetJournal["placementId"])
	var placement map[string]any
	for _, item := range asList(doc["pklPlacements"]) {
		if p := asMap(item); p != nil && (text(p["id"]) == placementID || placementID == "") {
			placement = p
			break
		}
	}
	storedPin := ""
	if placement != nil {
		storedPin = text(placement["supervisorPin"])
	}
	if storedPin == "" {
		return fmt.Errorf("%w: PIN Supervisor DUDI belum diatur untuk mitra ini", ErrInvalid)
	}
	if !supervisorPinMatches(storedPin, pinInput) {
		return fmt.Errorf("%w: PIN Supervisor DUDI tidak valid", ErrInvalid)
	}
	if !strings.HasPrefix(storedPin, supervisorPinHashPrefix) {
		// Legacy plaintext PIN: upgrade at rest after a successful check.
		placement["supervisorPin"] = hashSupervisorPin(pinInput)
	}
	targetJournal["supervisorApproved"] = true
	targetJournal["approvedAt"] = now.UTC().Format(time.RFC3339)
	return nil
}

// ResetStudentExam clears a student's submission and restores their active CBT session, logging the action for audit.
func ResetStudentExam(doc map[string]any, studentID, subjectID, proctorUserID, proctorName, reason string, now time.Time) error {
	student := findStudent(doc, studentID)
	studentName := studentID
	if student != nil {
		studentName = text(student["fullName"])
		student["cbtScore"] = 0
	}

	// 1. Remove exam submission so student can restart the exam
	var keptSubmissions []any
	for _, item := range asList(doc["examSubmissions"]) {
		rec := asMap(item)
		if rec == nil {
			continue
		}
		if text(rec["studentId"]) == studentID {
			if subjectID == "" || text(rec["examId"]) == subjectID || subjectID == "exam-cbt-tkj-01" || subjectID == "exam-sch-01" {
				continue
			}
		}
		keptSubmissions = append(keptSubmissions, rec)
	}
	doc["examSubmissions"] = keptSubmissions

	// 2. Reset proctor student status
	for _, item := range asList(doc["proctorStudents"]) {
		ps := asMap(item)
		if ps == nil || text(ps["studentId"]) != studentID {
			continue
		}
		if text(ps["name"]) != "" {
			studentName = text(ps["name"])
		}
		ps["status"] = "ACTIVE"
		ps["progress"] = "0/40"
		ps["lockCount"] = 0
		ps["warnCount"] = 0
		ps["unlockToken"] = ""
		ps["hasEmergency2hTicket"] = true
		cleanReason := strings.TrimSpace(reason)
		if cleanReason == "" {
			cleanReason = "Restart Ujian oleh Pengawas"
		}
		ps["lastViolation"] = fmt.Sprintf("Reset Ujian oleh Pengawas (%s): %s", proctorName, cleanReason)
	}

	if strings.TrimSpace(reason) == "" {
		reason = "Kendala teknis / izin pengawas ruangan"
	}
	if strings.TrimSpace(subjectID) == "" {
		subjectID = "exam-cbt-tkj-01"
	}

	// 3. Append to audit log
	logEntry := map[string]any{
		"id":            fmt.Sprintf("rst-%04d", now.UnixNano()%10000),
		"studentId":     studentID,
		"studentName":   studentName,
		"subjectId":     subjectID,
		"proctorUserId": proctorUserID,
		"proctorName":   proctorName,
		"reason":        reason,
		"isBulk":        false,
		"createdAt":     now.UTC().Format(time.RFC3339),
	}
	doc["examResetLogs"] = append([]any{logEntry}, asList(doc["examResetLogs"])...)
	return nil
}

// BulkResetStudentExams resets exams for multiple students or all students in the room.
func BulkResetStudentExams(doc map[string]any, studentIDs []string, subjectID, proctorUserID, proctorName, reason string, now time.Time) (int, error) {
	if strings.TrimSpace(reason) == "" {
		reason = "Reset Massal Pengawas Ruangan"
	}

	targetIDs := make(map[string]bool)
	all := false
	for _, id := range studentIDs {
		if id == "ALL" || id == "*" {
			all = true
			break
		}
		if trimmed := strings.TrimSpace(id); trimmed != "" {
			targetIDs[trimmed] = true
		}
	}

	// An empty selection means "no one", never "everyone": a scoped caller
	// that filtered every student out must not fall back to a global reset.
	if all {
		for _, item := range asList(doc["proctorStudents"]) {
			if ps := asMap(item); ps != nil {
				targetIDs[text(ps["studentId"])] = true
			}
		}
	}

	count := 0
	for sID := range targetIDs {
		_ = ResetStudentExam(doc, sID, subjectID, proctorUserID, proctorName, reason, now)
		count++
	}

	if count > 1 {
		bulkLog := map[string]any{
			"id":            fmt.Sprintf("rst-bulk-%04d", now.UnixNano()%10000),
			"studentId":     fmt.Sprintf("%d Siswa", count),
			"studentName":   fmt.Sprintf("Reset Massal (%d Peserta Ruangan)", count),
			"subjectId":     subjectID,
			"proctorUserId": proctorUserID,
			"proctorName":   proctorName,
			"reason":        reason,
			"isBulk":        true,
			"createdAt":     now.UTC().Format(time.RFC3339),
		}
		doc["examResetLogs"] = append([]any{bulkLog}, asList(doc["examResetLogs"])...)
	}

	return count, nil
}

// AddBugReport records an incident or bug report directed to the developer admin page.
func AddBugReport(doc map[string]any, report map[string]any, now time.Time) string {
	reportID := fmt.Sprintf("bug-%04d", now.UnixNano()%10000)
	title := strings.TrimSpace(text(report["title"]))
	if title == "" {
		title = "Laporan Masalah Sistem"
	}
	category := strings.TrimSpace(text(report["category"]))
	if category == "" {
		category = "UMUM"
	}
	severity := strings.TrimSpace(text(report["severity"]))
	if severity == "" {
		severity = "medium"
	}
	entry := map[string]any{
		"id":             reportID,
		"reporterUserId": text(report["reporterUserId"]),
		"reporterName":   text(report["reporterName"]),
		"reporterRole":   text(report["reporterRole"]),
		"category":       category,
		"title":          title,
		"description":    strings.TrimSpace(text(report["description"])),
		"pageUrl":        strings.TrimSpace(text(report["pageUrl"])),
		"severity":       severity,
		"status":         "OPEN",
		"developerNotes": "",
		"createdAt":      now.UTC().Format(time.RFC3339),
		"updatedAt":      now.UTC().Format(time.RFC3339),
	}
	doc["bugReports"] = append([]any{entry}, asList(doc["bugReports"])...)
	return reportID
}

// UpdateBugReportStatus modifies status and appends developer notes on a bug report.
func UpdateBugReportStatus(doc map[string]any, reportID, status, devNotes string, now time.Time) error {
	for _, item := range asList(doc["bugReports"]) {
		rec := asMap(item)
		if rec != nil && text(rec["id"]) == reportID {
			if strings.TrimSpace(status) != "" {
				rec["status"] = strings.ToUpper(strings.TrimSpace(status))
			}
			if strings.TrimSpace(devNotes) != "" {
				rec["developerNotes"] = strings.TrimSpace(devNotes)
			}
			rec["updatedAt"] = now.UTC().Format(time.RFC3339)
			return nil
		}
	}
	return ErrNotFound
}

// UpdateStudentRecord edits the student snapshot kept in app_state. The
// normalized students row is updated by the caller in the same request so the
// directed and table views do not drift.
func UpdateStudentRecord(doc map[string]any, studentID, fullName, classroomName, majorCode, parentName, parentPhone string) error {
	student := findStudent(doc, studentID)
	if student == nil {
		return ErrNotFound
	}
	fullName = strings.TrimSpace(fullName)
	if fullName == "" {
		return ErrInvalid
	}
	student["fullName"] = fullName
	if v := strings.TrimSpace(classroomName); v != "" {
		student["classroomName"] = v
	}
	if v := strings.ToUpper(strings.TrimSpace(majorCode)); v != "" {
		student["majorCode"] = v
	}
	student["parentName"] = strings.TrimSpace(parentName)
	student["parentPhone"] = strings.TrimSpace(parentPhone)
	return nil
}
