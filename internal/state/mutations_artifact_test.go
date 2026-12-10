package state

import (
	"errors"
	"testing"
	"time"
)

func TestSubmitReflectionUsesRealJournalID(t *testing.T) {
	doc := map[string]any{
		"students":     []any{map[string]any{"id": "std-1", "fullName": "Budi"}},
		"classJournal": map[string]any{"id": "jrn-nyata-01"},
	}

	if err := SubmitReflection(doc, "std-1", "UNDERSTOOD", "", time.Now()); err != nil {
		t.Fatalf("reflection: %v", err)
	}
	entry := asMap(doc["studentReflection"])
	if id := text(entry["journalId"]); id != "jrn-nyata-01" {
		t.Fatalf("journalId = %q, want the real class journal id", id)
	}
}

func TestSubmitReflectionRefusesWithoutJournal(t *testing.T) {
	doc := map[string]any{"students": []any{map[string]any{"id": "std-1", "fullName": "Budi"}}}

	if err := SubmitReflection(doc, "std-1", "UNDERSTOOD", "", time.Now()); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("error = %v, want ErrUnavailable when today's journal is missing", err)
	}
}

func TestAddPklJournalRequiresStudentsOwnPlacement(t *testing.T) {
	doc := map[string]any{
		"students": []any{map[string]any{"id": "std-1", "fullName": "Budi"}},
		"pklPlacements": []any{
			map[string]any{"id": "pkl-2", "studentId": "std-2", "companyName": "PT B"},
		},
	}

	if err := AddPklJournal(doc, "std-1", "Splicing fiber", "", "", time.Now()); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("error = %v, want ErrUnavailable without a student placement", err)
	}
	if got := len(asList(doc["pklJournals"])); got != 0 {
		t.Fatalf("wrote %d journals, want none", got)
	}
}

func TestAddPklJournalDoesNotInventPhoto(t *testing.T) {
	doc := map[string]any{
		"students":      []any{map[string]any{"id": "std-1", "fullName": "Budi"}},
		"pklPlacements": []any{map[string]any{"id": "pkl-1", "studentId": "std-1", "companyName": "PT A"}},
	}

	if err := AddPklJournal(doc, "std-1", "Splicing fiber", "Instalasi", "", time.Now()); err != nil {
		t.Fatalf("journal: %v", err)
	}
	entry := asMap(asList(doc["pklJournals"])[0])
	if photo := text(entry["workPhotoUrl"]); photo != "" {
		t.Fatalf("workPhotoUrl = %q, want empty because no photo was uploaded", photo)
	}
}

func TestSubmitStudentTaskRejectsMissingFileMetadata(t *testing.T) {
	doc := map[string]any{"students": []any{map[string]any{"id": "std-1", "fullName": "Budi"}}}

	if err := SubmitStudentTask(doc, "std-1", "", "Tugas", "", "blob-1", "application/pdf", 12, time.Now()); !errors.Is(err, ErrInvalid) {
		t.Fatalf("error = %v, want ErrInvalid without a file name", err)
	}
	if err := SubmitStudentTask(doc, "std-1", "", "Tugas", "x.pdf", "blob-1", "application/pdf", 0, time.Now()); !errors.Is(err, ErrInvalid) {
		t.Fatalf("error = %v, want ErrInvalid without a file size", err)
	}
}

func TestAlertPiketAbsentFlagsTeachersOwnClass(t *testing.T) {
	doc := map[string]any{
		"piketClassrooms": []any{
			map[string]any{"id": "cls-1", "name": "XII TKJ 1", "teacher": "Guru Lain", "status": "GREEN"},
			map[string]any{"id": "cls-2", "name": "XI RPL 2", "teacher": "Bu Dewi", "status": "GREEN"},
		},
	}

	if err := AlertPiketAbsent(doc, "Bu Dewi"); err != nil {
		t.Fatalf("alert: %v", err)
	}
	flagged := asMap(asList(doc["piketClassrooms"])[1])
	if status := text(flagged["status"]); status != "RED_EMPTY" {
		t.Fatalf("status = %q, want RED_EMPTY on the teacher's own class", status)
	}
	if status := text(asMap(asList(doc["piketClassrooms"])[0])["status"]); status != "GREEN" {
		t.Fatalf("other class status = %q, want untouched", status)
	}
}

func TestAlertPiketAbsentRejectsUnassignedTeacher(t *testing.T) {
	doc := map[string]any{
		"piketClassrooms": []any{map[string]any{"id": "cls-1", "name": "XII TKJ 1", "teacher": "Guru Lain"}},
	}

	if err := AlertPiketAbsent(doc, "Guru Baru"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("error = %v, want ErrNotFound for a teacher without a radar class", err)
	}
}

func TestSubmitPeerReportLinksRealStudentID(t *testing.T) {
	doc := map[string]any{
		"students": []any{
			map[string]any{"id": "std-1", "fullName": "Budi", "classroomName": "X TKJ 1"},
		},
	}
	id, code, err := SubmitPeerReport(doc, "BULLYING", "Kantin", "Budi", "Diejek berulang", "hash-ref", "blob-evidence", time.Now())
	if err != nil {
		t.Fatalf("report: %v", err)
	}
	// 64 bits: the tracking code is the only credential on the public reporter
	// thread, so 32 bits (8 hex chars) was brute-forceable.
	if len(code) != 16 {
		t.Fatalf("tracking code = %q, want 16 hex chars", code)
	}
	// Random, not time-derived: a 10k ID space collides after ~118 reports.
	if len(id) != 19 || id[:3] != "pr-" {
		t.Fatalf("report id = %q, want pr-<16 hex>", id)
	}
	entry := asMap(asList(doc["peerReports"])[0])
	if entry["targetStudentId"] != "std-1" || entry["targetStudentClass"] != "X TKJ 1" {
		t.Fatalf("target not linked to the real student: %+v", entry)
	}
	if entry["trackingCode"] != code || entry["status"] != "BARU" {
		t.Fatalf("tracking/status not set: %+v", entry)
	}
	if entry["reporterRef"] != "hash-ref" {
		t.Fatalf("reporterRef not stored: %+v", entry)
	}
}

func TestUpdateStudentRecordKeepsIdentityAndEditsProfile(t *testing.T) {
	doc := map[string]any{
		"students": []any{map[string]any{
			"id": "std-1", "fullName": "Budi", "classroomName": "X TKJ 1",
			"majorCode": "TKJ", "parentName": "Ayah", "parentPhone": "0812",
		}},
	}
	if err := UpdateStudentRecord(doc, "std-1", "Budi Santoso", "XI TKJ 1", "TKJ", "Ayah Budi", "0813"); err != nil {
		t.Fatalf("update: %v", err)
	}
	student := asMap(asList(doc["students"])[0])
	if student["fullName"] != "Budi Santoso" || student["classroomName"] != "XI TKJ 1" || student["parentPhone"] != "0813" {
		t.Fatalf("unexpected student: %+v", student)
	}
	if err := UpdateStudentRecord(doc, "std-missing", "X", "", "", "", ""); err != ErrNotFound {
		t.Fatalf("missing student error = %v, want ErrNotFound", err)
	}
}

func TestAddManualViolationLinksRealStudentID(t *testing.T) {
	doc := map[string]any{
		"students": []any{map[string]any{"id": "std-1", "fullName": "Budi"}},
	}
	if err := AddManualViolation(doc, "Budi", "PASAL-01", "Terlambat", 10, time.Now()); err != nil {
		t.Fatalf("violation: %v", err)
	}
	entry := asMap(asList(doc["violations"])[0])
	if entry["studentId"] != "std-1" {
		t.Fatalf("studentId = %v, want the real student UUID", entry["studentId"])
	}
}

func TestAddManualViolationRejectsUnknownStudent(t *testing.T) {
	doc := map[string]any{
		"students": []any{map[string]any{"id": "std-1", "fullName": "Budi"}},
	}
	if err := AddManualViolation(doc, "Hantu", "PASAL-01", "X", 10, time.Now()); !errors.Is(err, ErrNotFound) {
		t.Fatalf("error = %v, want ErrNotFound rather than a fabricated std- id", err)
	}
	if got := len(asList(doc["violations"])); got != 0 {
		t.Fatalf("wrote %d violations, want none", got)
	}
}

func TestAddExamQuestionKeepsTeacherSubject(t *testing.T) {
	doc := map[string]any{}
	err := AddExamQuestion(doc, "Matematika", "KD-3.1", "MULTIPLE_CHOICE", "Berapa 1+1?", "1", "2", "3", "4", "B", "", time.Now())
	if err != nil {
		t.Fatalf("add question: %v", err)
	}
	questions := asList(doc["examQuestions"])
	if len(questions) != 1 {
		t.Fatalf("questions = %d, want 1", len(questions))
	}
	question := asMap(questions[0])
	if got := text(question["subjectName"]); got != "Matematika" {
		t.Fatalf("subjectName = %q, want Matematika", got)
	}
	if got := text(question["kdCode"]); got != "KD-3.1" {
		t.Fatalf("kdCode = %q, want KD-3.1", got)
	}
}
