package state

import (
	"errors"
	"strconv"
	"strings"
	"testing"
	"time"
)

const assessmentState = `{
  "students": [{"id": "std-1", "fullName": "Budi", "nisn": "0058471290", "examDeadlineAt": "2099-01-01T00:00:00Z"}],
  "dailyQuiz": {
    "id": "quiz-1",
    "questions": [
      {"id": "q1", "correctKey": "A"},
      {"id": "q2", "correctKey": "B"},
      {"id": "q3", "correctKey": "C"}
    ]
  },
  "quizAttempts": [],
  "examQuestions": [
    {"id": "e1", "examId": "exam-1", "questionNumber": 1, "questionType": "MCQ", "correctKey": "A"},
    {"id": "e2", "examId": "exam-1", "questionNumber": 2, "questionType": "MCQ", "correctKey": "B"},
    {"id": "e3", "examId": "exam-1", "questionNumber": 3, "questionType": "ESSAY"}
  ],
  "proctorStudents": [{"id": "ps-1", "studentId": "std-1", "status": "ACTIVE", "progress": "0/40"}],
  "examSubmissions": []
}`

func TestSubmitQuizScoresOnServerAndReplaysFirstAttempt(t *testing.T) {
	doc := mustDoc(t, assessmentState)
	now := time.Date(2026, 10, 25, 9, 0, 0, 0, time.UTC)
	if err := StartQuiz(doc, "std-1", now); err != nil {
		t.Fatalf("start quiz: %v", err)
	}

	result, err := SubmitQuiz(doc, "std-1", []QuizAnswer{
		{QuestionID: "q1", OptionKey: "A"},
		{QuestionID: "q2", OptionKey: "A"},
		{QuestionID: "q3", OptionKey: "C"},
	}, now)
	if err != nil {
		t.Fatalf("submit quiz: %v", err)
	}
	if result.Score != 67 || result.CorrectCount != 2 || result.QuestionCount != 3 {
		t.Fatalf("result = %+v, want 2/3 = 67", result)
	}
	if got, _ := number(findStudent(doc, "std-1")["dailyQuizAvg"]); got != 67 {
		t.Fatalf("stored dailyQuizAvg = %v, want 67", got)
	}

	replay, err := SubmitQuiz(doc, "std-1", []QuizAnswer{
		{QuestionID: "q1", OptionKey: "A"},
		{QuestionID: "q2", OptionKey: "B"},
		{QuestionID: "q3", OptionKey: "C"},
	}, now.Add(time.Hour))
	if err != nil {
		t.Fatalf("replay quiz: %v", err)
	}
	if !replay.AlreadySubmitted || replay.Score != 67 {
		t.Fatalf("replay = %+v, want the first 67 score", replay)
	}
	if got := len(asList(doc["quizAttempts"])); got != 1 {
		t.Fatalf("attempts = %d, want 1", got)
	}
}

func TestSubmitQuizRequiresAnswersAndBank(t *testing.T) {
	doc := mustDoc(t, assessmentState)
	if _, err := SubmitQuiz(doc, "std-1", nil, time.Now()); !errors.Is(err, ErrInvalid) {
		t.Fatalf("empty answers error = %v, want ErrInvalid", err)
	}
	if _, err := SubmitQuiz(doc, "std-missing", []QuizAnswer{{QuestionID: "q1", OptionKey: "A"}}, time.Now()); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown student error = %v, want ErrNotFound", err)
	}

	empty := mustDoc(t, `{"students": [{"id": "std-1"}]}`)
	if _, err := SubmitQuiz(empty, "std-1", []QuizAnswer{{QuestionID: "q1", OptionKey: "A"}}, time.Now()); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("missing quiz error = %v, want ErrUnavailable", err)
	}
}

func TestSubmitExamGradesMcqAndQueuesEssay(t *testing.T) {
	doc := mustDoc(t, assessmentState)
	now := time.Date(2026, 10, 25, 9, 0, 0, 0, time.UTC)
	RecordExamHeartbeat(doc, "std-1", now)

	result, err := SubmitExam(doc, "std-1", []ExamAnswer{
		{QuestionNumber: 1, Answer: "a"},
		{QuestionNumber: 2, Answer: "A"},
		{QuestionNumber: 3, Answer: "Cek kabel, lalu DHCP pool, lalu firewall UDP 67."},
	}, now)
	if err != nil {
		t.Fatalf("submit exam: %v", err)
	}
	if result.McqCorrect != 1 || result.McqTotal != 2 || result.McqScore != 50 || result.EssayCount != 1 {
		t.Fatalf("result = %+v, want 1/2 MCQ = 50 and 1 essay queued", result)
	}

	if got, _ := number(findStudent(doc, "std-1")["cbtScore"]); got != 50 {
		t.Fatalf("stored cbtScore = %v, want the graded 50", got)
	}

	proctor := findOwnedRecord(asList(doc["proctorStudents"]), "ps-1", "std-1")
	if status := text(proctor["status"]); status != "SUBMITTED" {
		t.Fatalf("proctor status = %q, want SUBMITTED", status)
	}

	replay, err := SubmitExam(doc, "std-1", []ExamAnswer{
		{QuestionNumber: 1, Answer: "A"},
		{QuestionNumber: 2, Answer: "B"},
	}, now.Add(time.Hour))
	if err != nil {
		t.Fatalf("replay exam: %v", err)
	}
	if !replay.AlreadySubmitted || replay.McqScore != 50 {
		t.Fatalf("replay = %+v, want the first 50 score", replay)
	}
}

func TestSubmitExamIgnoresDuplicateAnswers(t *testing.T) {
	doc := mustDoc(t, assessmentState)
	RecordExamHeartbeat(doc, "std-1", time.Now())

	result, err := SubmitExam(doc, "std-1", []ExamAnswer{
		{QuestionNumber: 1, Answer: "A"},
		{QuestionNumber: 1, Answer: "A"},
		{QuestionNumber: 2, Answer: "A"},
	}, time.Now())
	if err != nil {
		t.Fatalf("submit exam: %v", err)
	}
	if result.McqTotal != 2 || result.McqCorrect != 1 || result.McqScore != 50 {
		t.Fatalf("result = %+v, want duplicates collapsed to 1/2 = 50", result)
	}
}

func TestSubmitExamBlockedWhenProctorLocked(t *testing.T) {
	doc := mustDoc(t, `{
		"students": [{"id": "std-1", "fullName": "Budi", "nisn": "0058471290", "examDeadlineAt": "2099-01-01T00:00:00Z"}],
		"examQuestions": [
			{"id": "e1", "examId": "exam-1", "questionNumber": 1, "questionType": "MCQ", "correctKey": "A"}
		],
		"proctorStudents": [{"id": "ps-1", "studentId": "std-1", "status": "LOCKED", "warnCount": 2}],
		"examSubmissions": []
	}`)

	_, err := SubmitExam(doc, "std-1", []ExamAnswer{
		{QuestionNumber: 1, Answer: "A"},
	}, time.Now())
	if !errors.Is(err, ErrForbidden) {
		t.Fatalf("locked student error = %v, want ErrForbidden", err)
	}
}

func TestQuizServerTimerEnforced(t *testing.T) {
	doc := map[string]any{
		"students": []any{map[string]any{"id": "std-1", "fullName": "Budi"}},
		"dailyQuiz": map[string]any{
			"id": "quiz-1",
			"questions": []any{
				map[string]any{"id": "q1", "correctKey": "A", "timeLimitSec": 10},
			},
		},
	}
	start := time.Date(2026, 12, 6, 8, 0, 0, 0, time.UTC)
	if err := StartQuiz(doc, "std-1", start); err != nil {
		t.Fatalf("start: %v", err)
	}
	answers := []QuizAnswer{{QuestionID: "q1", OptionKey: "A"}}

	// Within budget (10s + 5s grace): accepted.
	if _, err := SubmitQuiz(doc, "std-1", answers, start.Add(12*time.Second)); err != nil {
		t.Fatalf("within budget should pass: %v", err)
	}

	// A second student past the budget is rejected.
	doc2 := map[string]any{
		"students": []any{map[string]any{"id": "std-2", "fullName": "Siti"}},
		"dailyQuiz": map[string]any{
			"id":        "quiz-1",
			"questions": []any{map[string]any{"id": "q1", "correctKey": "A", "timeLimitSec": 10}},
		},
	}
	if err := StartQuiz(doc2, "std-2", start); err != nil {
		t.Fatalf("start2: %v", err)
	}
	if _, err := SubmitQuiz(doc2, "std-2", answers, start.Add(30*time.Second)); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("past budget error = %v, want ErrUnavailable", err)
	}
}

func TestExamDraftRoundTrip(t *testing.T) {
	doc := map[string]any{
		"students": []any{map[string]any{"id": "std-1", "fullName": "Budi", "nisn": "1"}},
	}
	now := time.Date(2026, 12, 6, 8, 0, 0, 0, time.UTC)
	answers := []ExamAnswer{{QuestionNumber: 1, Answer: "A"}, {QuestionNumber: 2, Answer: "C"}}
	if err := SaveExamDraft(doc, "std-1", "exam-1", answers, now); err != nil {
		t.Fatalf("save draft: %v", err)
	}
	got := ExamDraft(doc, "std-1", "exam-1")
	if len(got) != 2 || got[0].Answer != "A" || got[1].QuestionNumber != 2 {
		t.Fatalf("draft = %+v, want the saved answers", got)
	}
	if other := ExamDraft(doc, "std-1", "exam-other"); len(other) != 0 {
		t.Fatalf("other subject draft = %+v, want empty", other)
	}
}

func TestExamHeartbeatStale(t *testing.T) {
	doc := map[string]any{
		"students":        []any{map[string]any{"id": "std-1", "fullName": "Budi"}},
		"proctorStudents": []any{map[string]any{"studentId": "std-1", "status": "IN_PROGRESS"}},
	}
	now := time.Date(2026, 12, 6, 8, 0, 0, 0, time.UTC)
	// No heartbeat yet: stale.
	if !ExamHeartbeatStale(doc, "std-1", now, 30*time.Second) {
		t.Fatalf("expected stale without heartbeat")
	}
	RecordExamHeartbeat(doc, "std-1", now)
	if ExamHeartbeatStale(doc, "std-1", now.Add(10*time.Second), 30*time.Second) {
		t.Fatalf("fresh heartbeat must not be stale")
	}
	if !ExamHeartbeatStale(doc, "std-1", now.Add(60*time.Second), 30*time.Second) {
		t.Fatalf("old heartbeat must be stale")
	}
}

func TestSubmitExamScoresOnlyTheActiveSubject(t *testing.T) {
	doc := mustDoc(t, `{
		"students": [{"id": "std-1", "fullName": "Siswa", "cbtScore": 0, "examDeadlineAt": "2099-01-01T00:00:00Z"}],
		"proctorStudents": [{"id": "ps-1", "studentId": "std-1", "status": "ACTIVE"}],
		"examQuestions": [
			{"id": "q-aij", "questionNumber": 1, "questionType": "MULTIPLE_CHOICE", "subjectName": "AIJ", "correctKey": "A"},
			{"id": "q-mtk", "questionNumber": 2, "questionType": "MULTIPLE_CHOICE", "subjectName": "Matematika", "correctKey": "A"}
		]
	}`)
	RecordExamHeartbeat(doc, "std-1", time.Now())
	result, err := SubmitExamForSubject(doc, "std-1", "exam-active", "AIJ", []ExamAnswer{
		{QuestionNumber: 1, Answer: "A"},
		{QuestionNumber: 2, Answer: "A"},
	}, time.Now())
	if err != nil {
		t.Fatalf("submit exam: %v", err)
	}
	if result.McqTotal != 1 || result.McqScore != 100 {
		t.Fatalf("result = %+v, want only the AIJ question scored (1/1 = 100)", result)
	}
}

func TestSubmitExamIgnoresUnknownQuestionNumbers(t *testing.T) {
	doc := mustDoc(t, `{
		"students": [{"id": "std-1", "fullName": "Siswa", "examDeadlineAt": "2099-01-01T00:00:00Z"}],
		"proctorStudents": [{"id": "ps-1", "studentId": "std-1", "status": "ACTIVE"}],
		"examQuestions": [
			{"id": "q-1", "questionNumber": 1, "questionType": "MULTIPLE_CHOICE", "subjectName": "AIJ", "correctKey": "A"}
		]
	}`)
	RecordExamHeartbeat(doc, "std-1", time.Now())
	_, err := SubmitExam(doc, "std-1", []ExamAnswer{{QuestionNumber: 99, Answer: "A"}}, time.Now())
	if !errors.Is(err, ErrInvalid) {
		t.Fatalf("forged question number error = %v, want ErrInvalid", err)
	}
}

func TestSubmitExamRequiresServerStart(t *testing.T) {
	doc := mustDoc(t, `{
		"students": [{"id": "std-1", "fullName": "Siswa"}],
		"examQuestions": [
			{"id": "e1", "examId": "exam-1", "questionNumber": 1, "questionType": "MCQ", "correctKey": "A"}
		],
		"examSubmissions": []
	}`)
	if _, err := SubmitExam(doc, "std-1", []ExamAnswer{{QuestionNumber: 1, Answer: "A"}}, time.Now()); !errors.Is(err, ErrNotStarted) {
		t.Fatalf("submit without start error = %v, want ErrNotStarted", err)
	}
}

func TestSubmitQuizRequiresServerStart(t *testing.T) {
	doc := mustDoc(t, `{
		"students": [{"id": "std-1", "fullName": "Siswa"}],
		"dailyQuiz": {"id": "quiz-1", "questions": [{"id": "q1", "correctKey": "A"}]},
		"quizSessions": [], "quizAttempts": []
	}`)
	if _, err := SubmitQuiz(doc, "std-1", []QuizAnswer{{QuestionID: "q1", OptionKey: "A"}}, time.Now()); !errors.Is(err, ErrNotStarted) {
		t.Fatalf("submit quiz without start error = %v, want ErrNotStarted", err)
	}
}

func TestSubmitExamRejectsStaleKiosk(t *testing.T) {
	doc := mustDoc(t, `{
		"students": [{"id": "std-1", "fullName": "Siswa", "examDeadlineAt": "2099-01-01T00:00:00Z"}],
		"proctorStudents": [{"id": "ps-1", "studentId": "std-1", "status": "ACTIVE",
			"lastHeartbeatAt": "2026-12-10T08:00:00Z"}],
		"examQuestions": [
			{"id": "e1", "examId": "exam-1", "questionNumber": 1, "questionType": "MCQ", "correctKey": "A"}
		],
		"examSubmissions": []
	}`)
	now := time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC)
	if _, err := SubmitExam(doc, "std-1", []ExamAnswer{{QuestionNumber: 1, Answer: "A"}}, now); !errors.Is(err, ErrKioskStale) {
		t.Fatalf("stale kiosk error = %v, want ErrKioskStale", err)
	}

	// A kiosk that checked in seconds ago may submit; one that comes back after
	// a long silence is locked by the heartbeat gap rule (see
	// TestHeartbeatGapLocksSession) and needs a teacher unlock.
	fresh := mustDoc(t, `{
		"students": [{"id": "std-1", "fullName": "Siswa", "examDeadlineAt": "2099-01-01T00:00:00Z"}],
		"proctorStudents": [{"id": "ps-1", "studentId": "std-1", "status": "ACTIVE",
			"lastHeartbeatAt": "2026-12-10T08:59:55Z"}],
		"examQuestions": [
			{"id": "e1", "examId": "exam-1", "questionNumber": 1, "questionType": "MCQ", "correctKey": "A"}
		],
		"examSubmissions": []
	}`)
	if _, err := SubmitExam(fresh, "std-1", []ExamAnswer{{QuestionNumber: 1, Answer: "A"}}, now); err != nil {
		t.Fatalf("fresh kiosk submit: %v", err)
	}
}

func TestHeartbeatGapLocksSession(t *testing.T) {
	now := time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC)
	doc := map[string]any{
		"students": []any{map[string]any{"id": "std-1", "fullName": "Budi"}},
		"proctorStudents": []any{map[string]any{
			"id": "ps-1", "studentId": "std-1", "status": "ACTIVE",
			"lastHeartbeatAt": now.Add(-2 * time.Minute).Format(time.RFC3339),
		}},
	}
	RecordExamHeartbeat(doc, "std-1", now)
	session := asMap(asList(doc["proctorStudents"])[0])
	if status := text(session["status"]); status != "LOCKED" {
		t.Fatalf("status = %q, want LOCKED after a 2-minute gap", status)
	}
	if !strings.Contains(text(session["lastViolation"]), "terputus") {
		t.Fatalf("lastViolation = %q, want the gap duration recorded", text(session["lastViolation"]))
	}
	if text(session["unlockToken"]) == "" {
		t.Fatal("locked session must carry an unlock token for the teacher")
	}
}

func TestStartExamBindsLiveKioskSession(t *testing.T) {
	doc := map[string]any{"students": []any{map[string]any{"id": "std-1", "fullName": "Budi", "nisn": "0058471290"}}}
	now := time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC)
	if _, err := StartExam(doc, "std-1", now, 90*time.Minute); err != nil {
		t.Fatalf("start: %v", err)
	}
	if ExamHeartbeatStale(doc, "std-1", now, 60*time.Second) {
		t.Fatal("a fresh start must not look stale")
	}
}

func TestShuffledAnswerMapsBackToStoredKey(t *testing.T) {
	doc := mustDoc(t, `{
		"students": [{"id": "std-1", "fullName": "Budi", "examDeadlineAt": "2099-01-01T00:00:00Z",
			"examShuffleSeed": "seed-uji"}],
		"proctorStudents": [{"id": "ps-1", "studentId": "std-1", "status": "ACTIVE"}],
		"examQuestions": [{
			"id": "e1", "examId": "exam-1", "questionNumber": 1, "questionType": "MCQ", "correctKey": "C",
			"options": [
				{"key": "A", "text": "satu"}, {"key": "B", "text": "dua"},
				{"key": "C", "text": "tiga"}, {"key": "D", "text": "empat"}
			]
		}],
		"examSubmissions": []
	}`)
	now := time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC)
	RecordExamHeartbeat(doc, "std-1", now)

	keys := []string{"A", "B", "C", "D"}
	display := ""
	for _, label := range keys {
		if MapShuffledAnswer("seed-uji", "e1", keys, label) == "C" {
			display = label
			break
		}
	}
	if display == "" || display == "C" {
		t.Fatalf("display label for the correct option = %q, want a shuffled position", display)
	}
	result, err := SubmitExam(doc, "std-1", []ExamAnswer{{QuestionNumber: 1, Answer: display}}, now)
	if err != nil {
		t.Fatalf("submit: %v", err)
	}
	if result.McqScore != 100 || result.McqCorrect != 1 {
		t.Fatalf("result = %+v, want the clicked label mapped to the stored key", result)
	}

	// Same paper for the same seed, different paper for another student.
	first := Permutation("seed-uji", "soal", 6)
	again := Permutation("seed-uji", "soal", 6)
	other := Permutation("seed-lain", "soal", 6)
	if strings.Join(intsToStrings(first), ",") != strings.Join(intsToStrings(again), ",") {
		t.Fatal("permutation must be stable for one seed")
	}
	if strings.Join(intsToStrings(first), ",") == strings.Join(intsToStrings(other), ",") {
		t.Fatal("two seeds must not produce the same order")
	}
}

func intsToStrings(values []int) []string {
	out := make([]string, len(values))
	for i, v := range values {
		out[i] = strconv.Itoa(v)
	}
	return out
}
