package state

import (
	"strings"
	"time"
)

// EssayDraft is an AI-generated draft assessment for an essay answer. It is
// never final: the teacher reviews and finalizes the grade (FR-CBT-06).
type EssayDraft struct {
	ID        string
	StudentID string
	Question  string
	Answer    string
	Draft     string
	CreatedAt string
}

// SaveEssayDraft stores an AI draft for a teacher's review.
func SaveEssayDraft(doc map[string]any, studentID, question, answer, draft string, now time.Time) error {
	studentID = strings.TrimSpace(studentID)
	question = strings.TrimSpace(question)
	draft = strings.TrimSpace(draft)
	if studentID == "" || question == "" || draft == "" {
		return ErrInvalid
	}
	if findStudent(doc, studentID) == nil {
		return ErrNotFound
	}
	doc["essayDrafts"] = append(asList(doc["essayDrafts"]), map[string]any{
		"id":        "ed-" + now.UTC().Format("20060102150405"),
		"studentId": studentID,
		"question":  question,
		"answer":    strings.TrimSpace(answer),
		"draft":     draft,
		"createdAt": now.UTC().Format(time.RFC3339),
	})
	return nil
}