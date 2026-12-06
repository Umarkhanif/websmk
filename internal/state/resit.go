package state

import (
	"fmt"
	"strings"
	"time"
)

// ResitExam is a scheduled remedial/supplementary exam with its own reason,
// attempt limit, and grading policy (FR-CBT-14).
type ResitExam struct {
	ID            string
	StudentID     string
	SubjectID     string
	Reason        string
	GradingPolicy string
	MaxAttempts   int
	Attempts      int
	ScheduledAt   string
}

// ScheduleResitExam creates a new remedial exam schedule for a student. The
// reason, attempt limit, and grading policy are mandatory so the make-up exam is
// governed, not an arbitrary re-open.
func ScheduleResitExam(doc map[string]any, studentID, subjectID, reason, gradingPolicy string, maxAttempts int, now time.Time) (ResitExam, error) {
	studentID = strings.TrimSpace(studentID)
	subjectID = strings.TrimSpace(subjectID)
	reason = strings.TrimSpace(reason)
	gradingPolicy = strings.TrimSpace(gradingPolicy)
	if studentID == "" || subjectID == "" || reason == "" || gradingPolicy == "" {
		return ResitExam{}, ErrInvalid
	}
	if findStudent(doc, studentID) == nil {
		return ResitExam{}, ErrNotFound
	}
	if maxAttempts <= 0 {
		maxAttempts = 1
	}
	exam := ResitExam{
		ID:            fmt.Sprintf("resit-%d", now.UnixNano()),
		StudentID:     studentID,
		SubjectID:     subjectID,
		Reason:        reason,
		GradingPolicy: gradingPolicy,
		MaxAttempts:   maxAttempts,
		Attempts:      0,
		ScheduledAt:   now.UTC().Format(time.RFC3339),
	}
	doc["resitExams"] = append(asList(doc["resitExams"]), map[string]any{
		"id": exam.ID, "studentId": exam.StudentID, "subjectId": exam.SubjectID,
		"reason": exam.Reason, "gradingPolicy": exam.GradingPolicy,
		"maxAttempts": exam.MaxAttempts, "attempts": exam.Attempts, "scheduledAt": exam.ScheduledAt,
	})
	return exam, nil
}
