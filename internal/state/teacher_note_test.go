package state

import (
	"testing"
	"time"
)

func TestTeacherImpactNoteReview(t *testing.T) {
	doc := map[string]any{
		"teacherImpacts": []any{map[string]any{"teacherName": "Guru A"}},
	}
	now := time.Date(2026, 12, 6, 8, 0, 0, 0, time.UTC)
	if err := AddTeacherImpactNote(doc, "Guru A", "Saya keberatan dengan komponen jurnal", now); err != nil {
		t.Fatalf("add note: %v", err)
	}
	rec := asMap(asList(doc["teacherImpacts"])[0])
	notes := asList(rec["teacherNotes"])
	if len(notes) != 1 || rec["headmasterReviewed"] != false {
		t.Fatalf("note not added / wrongly reviewed: %+v", rec)
	}
	noteID := text(asMap(notes[0])["id"])
	if err := ReviewTeacherImpactNote(doc, "Guru A", noteID, now); err != nil {
		t.Fatalf("review: %v", err)
	}
	rec = asMap(asList(doc["teacherImpacts"])[0])
	if rec["headmasterReviewed"] != true || asMap(asList(rec["teacherNotes"])[0])["reviewed"] != true {
		t.Fatalf("note not reviewed: %+v", rec)
	}
	if err := AddTeacherImpactNote(doc, "Guru X", "x", now); err != ErrNotFound {
		t.Fatalf("unknown teacher err = %v, want ErrNotFound", err)
	}
}
