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

func TestSelectActiveExamHonoursRequestedReadySchedule(t *testing.T) {
	schedules := []ui.ExamScheduleView{
		{ID: "jadwal-1", SubjectName: "Jaringan", Status: "READY"},
		{ID: "jadwal-2", SubjectName: "Matematika", Status: "READY"},
		{ID: "jadwal-3", SubjectName: "Inggris", Status: "SUBMITTED"},
	}
	active, hasReady, completed := selectActiveExam(schedules, "jadwal-2")
	if !hasReady || active.ID != "jadwal-2" || active.SubjectName != "Matematika" {
		t.Fatalf("clicked schedule must open, got %+v hasReady=%v", active, hasReady)
	}
	if completed != 1 {
		t.Fatalf("completed = %d, want 1", completed)
	}
	// No request (nav link) still opens the first READY schedule.
	active, hasReady, _ = selectActiveExam(schedules, "")
	if !hasReady || active.ID != "jadwal-1" {
		t.Fatalf("empty request must fall back to first READY, got %+v hasReady=%v", active, hasReady)
	}
}

func TestSelectActiveExamNeverOpensWaitingOrSubmitted(t *testing.T) {
	schedules := []ui.ExamScheduleView{
		{ID: "jadwal-1", SubjectName: "Jaringan", Status: "READY"},
		{ID: "jadwal-2", SubjectName: "Matematika", Status: "WAITING"},
		{ID: "jadwal-3", SubjectName: "Inggris", Status: "SUBMITTED"},
	}
	for _, requested := range []string{"jadwal-2", "jadwal-3", "jadwal-asing"} {
		active, hasReady, completed := selectActiveExam(schedules, requested)
		if !hasReady || active.ID != "jadwal-1" {
			t.Fatalf("requested %q must fall back to the READY schedule, got %+v hasReady=%v", requested, active, hasReady)
		}
		if completed != 1 {
			t.Fatalf("completed = %d, want 1", completed)
		}
	}
	if _, hasReady, _ := selectActiveExam(schedules[1:], "jadwal-2"); hasReady {
		t.Fatal("no READY schedule must report hasReady=false")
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

func TestApplyExamShuffleKeepsOrderStableAndRelabelsOptions(t *testing.T) {
	questions := []ui.ExamQuestionView{
		{ID: "q1", QuestionNumber: 7, QuestionType: "MCQ", Options: []ui.QuizOptionView{
			{Key: "A", Text: "satu"}, {Key: "B", Text: "dua"}, {Key: "C", Text: "tiga"}, {Key: "D", Text: "empat"},
		}},
		{ID: "q2", QuestionNumber: 3, QuestionType: "MCQ", Options: []ui.QuizOptionView{
			{Key: "A", Text: "x"}, {Key: "B", Text: "y"},
		}},
	}
	shuffled := applyExamShuffle("seed-uji", questions)
	if len(shuffled) != 2 {
		t.Fatalf("questions = %d, want 2", len(shuffled))
	}
	for index, question := range shuffled {
		if question.DisplayNumber != index+1 {
			t.Fatalf("question %d display number = %d", index, question.DisplayNumber)
		}
		for position, option := range question.Options {
			want := string(rune('A' + position))
			if option.Key != want {
				t.Fatalf("option %d key = %q, want %q", position, option.Key, want)
			}
		}
	}
	again := applyExamShuffle("seed-uji", questions)
	if again[0].ID != shuffled[0].ID || again[0].Options[0].Text != shuffled[0].Options[0].Text {
		t.Fatal("same seed must render the same paper on refresh")
	}
	if questions[0].DisplayNumber != 0 {
		t.Fatal("shuffle must not mutate the stored question list")
	}
}
