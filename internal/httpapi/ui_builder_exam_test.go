package httpapi

import (
	"testing"

	"wesmk/internal/domain/exam"
	"wesmk/internal/ui"
)

func TestExamQuestionViewFromDomain(t *testing.T) {
	question := exam.Question{
		AppID: "q-1", QuestionNumber: 3, QuestionType: "MCQ",
		SubjectName: "Jaringan", KDCode: "KD-3.1",
		TemplateContent: "VLAN {{vlan}} di router",
		DynamicVars:     map[string]any{"vlan": "10"},
		Options:         []exam.Option{{Key: "A", Text: "Trunk"}},
		CorrectKey:      "A",
	}
	view := examQuestionViewFromDomain(question)
	if view.QuestionText != "VLAN 10 di router" {
		t.Fatalf("template not substituted: %q", view.QuestionText)
	}
	if view.ID != "q-1" || view.KdCode != "KD-3.1" || len(view.Options) != 1 || view.CorrectKey != "A" {
		t.Fatalf("unexpected question view: %+v", view)
	}

	safe := examQuestionViewFromDomain(question.WithoutAnswers())
	if safe.CorrectKey != "" {
		t.Fatalf("student view leaked the answer: %+v", safe)
	}
}

func TestProctorViewFromDomain(t *testing.T) {
	view := proctorViewFromDomain(exam.Session{
		AppID: "ps-1", StudentAppID: "std-1", StudentName: "Budi", NISN: "005",
		Status: "LOCKED", Progress: "3/40", WarnCount: 2, LockCount: 1,
		LastViolation: "blur", UnlockToken: "tok", Emergency2h: true,
	})
	if view.ID != "ps-1" || view.Status != "LOCKED" || view.WarnCount != 2 ||
		view.LockCount != 1 || !view.Emergency2h || view.UnlockToken != "tok" {
		t.Fatalf("unexpected proctor view: %+v", view)
	}
}

func TestBuildExamSchedulesUsesPublishedData(t *testing.T) {
	doc := map[string]any{
		"examSchedules": []any{
			map[string]any{"id": "jadwal-1", "subjectName": "Jaringan", "status": "READY", "questionCount": 20},
			map[string]any{"id": "jadwal-2", "subjectName": "Matematika", "status": "WAITING", "statusBadge": "Menunggu"},
		},
	}
	schedules := buildExamSchedules(doc, map[string]int{"jadwal-1": 88})
	if len(schedules) != 2 {
		t.Fatalf("got %d schedules, want 2", len(schedules))
	}
	if schedules[0].Status != "SUBMITTED" || schedules[0].Score != 88 || schedules[0].ActionURL != "" {
		t.Fatalf("submitted schedule not derived from server data: %+v", schedules[0])
	}
	if schedules[1].Status != "WAITING" || schedules[1].ActionURL != "" || schedules[1].SubjectName != "Matematika" {
		t.Fatalf("unexpected waiting schedule: %+v", schedules[1])
	}
}

func TestBuildExamSchedulesInviteOnlyWhenReady(t *testing.T) {
	doc := map[string]any{
		"examSchedules": []any{
			map[string]any{"id": "jadwal-1", "subjectName": "Jaringan", "status": "READY"},
		},
	}
	schedules := buildExamSchedules(doc, nil)
	if schedules[0].ActionURL != "/student/exam-kiosk?subject=jadwal-1" {
		t.Fatalf("ready schedule must link to its own exam: %+v", schedules[0])
	}
}

func TestBuildExamSchedulesInventsNothingWithoutData(t *testing.T) {
	if got := buildExamSchedules(map[string]any{}, nil); len(got) != 0 {
		t.Fatalf("got %d fabricated schedules, want none", len(got))
	}
}

func TestDropStudentExamNavRemovesExamItems(t *testing.T) {
	nav := ui.NavFor("student")
	filtered := dropStudentExamNav(nav)
	for _, item := range filtered {
		if item.ID == "exam-lobby" || item.ID == "exam-kiosk" {
			t.Fatalf("exam nav item %q should be hidden when there is no schedule", item.ID)
		}
	}
	if len(filtered) != len(nav)-2 {
		t.Fatalf("got %d nav items, want %d after dropping two exam items", len(filtered), len(nav)-2)
	}
}
