package state

import (
	"testing"
	"time"
)

func TestScheduleResitExam(t *testing.T) {
	doc := map[string]any{
		"students": []any{map[string]any{"id": "std-1", "fullName": "Budi"}},
	}
	now := time.Date(2026, 12, 6, 8, 0, 0, 0, time.UTC)
	exam, err := ScheduleResitExam(doc, "std-1", "exam-1", "Tidak hadir karena sakit", "Nilai maksimal 80", 1, now)
	if err != nil {
		t.Fatalf("schedule: %v", err)
	}
	if exam.MaxAttempts != 1 || exam.GradingPolicy == "" || len(asList(doc["resitExams"])) != 1 {
		t.Fatalf("resit not stored correctly: %+v", exam)
	}
	if _, err := ScheduleResitExam(doc, "std-x", "exam-1", "r", "p", 1, now); err != ErrNotFound {
		t.Fatalf("unknown student err = %v, want ErrNotFound", err)
	}
	if _, err := ScheduleResitExam(doc, "std-1", "", "r", "p", 1, now); err != ErrInvalid {
		t.Fatalf("empty subject err = %v, want ErrInvalid", err)
	}
}
