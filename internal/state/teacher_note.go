package state

import (
	"strings"
	"time"
)

// AddTeacherImpactNote records a teacher's right-of-reply note on their own
// impact summary (FR-TCH-05). The note is stored with the teacher's record and
// flagged as not yet reviewed; the headmaster must review before it is used.
func AddTeacherImpactNote(doc map[string]any, teacherName, note string, now time.Time) error {
	teacherName = strings.TrimSpace(teacherName)
	note = strings.TrimSpace(note)
	if teacherName == "" || note == "" {
		return ErrInvalid
	}
	for _, item := range asList(doc["teacherImpacts"]) {
		record := asMap(item)
		if record != nil && text(record["teacherName"]) == teacherName {
			notes := asList(record["teacherNotes"])
			notes = append(notes, map[string]any{
				"id":        "tn-" + now.UTC().Format("20060102150405"),
				"note":      note,
				"createdAt": now.UTC().Format(time.RFC3339),
				"reviewed":  false,
			})
			record["teacherNotes"] = notes
			record["headmasterReviewed"] = false
			return nil
		}
	}
	return ErrNotFound
}

// ReviewTeacherImpactNote marks a teacher's note as reviewed by the headmaster
// (FR-TCH-05: wajib meninjau sebelum dipakai).
func ReviewTeacherImpactNote(doc map[string]any, teacherName, noteID string, now time.Time) error {
	for _, item := range asList(doc["teacherImpacts"]) {
		record := asMap(item)
		if record == nil || text(record["teacherName"]) != teacherName {
			continue
		}
		for _, raw := range asList(record["teacherNotes"]) {
			note := asMap(raw)
			if note != nil && text(note["id"]) == noteID {
				note["reviewed"] = true
				note["reviewedAt"] = now.UTC().Format(time.RFC3339)
				record["headmasterReviewed"] = true
				return nil
			}
		}
	}
	return ErrNotFound
}
