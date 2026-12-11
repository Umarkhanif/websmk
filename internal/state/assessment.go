package state

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
)

var (
	ErrNotFound    = errors.New("data tidak ditemukan")
	ErrConflict    = errors.New("konflik data")
	ErrUnavailable = errors.New("data belum tersedia")
	ErrInvalid     = errors.New("data tidak valid")
	ErrForbidden   = errors.New("akses ditolak")
	// ErrNotStarted marks a submission that arrived before the server-side
	// start, so it can be told apart from an anti-cheat lock.
	ErrNotStarted = errors.New("sesi belum dimulai")
	// ErrKioskStale marks a write from a kiosk that stopped checking in, so a
	// student who walks away from the exam page cannot keep writing answers.
	ErrKioskStale = errors.New("kiosk ujian tidak aktif")
)

const (
	// examHeartbeatTTL is how old the last kiosk check-in may be before an exam
	// write is refused.
	examHeartbeatTTL = 60 * time.Second
	// examHeartbeatGap locks the session when the kiosk was silent this long and
	// then came back; only a teacher unlock reopens it.
	examHeartbeatGap = 90 * time.Second
)

type QuizAnswer struct {
	QuestionID string `json:"questionId"`
	OptionKey  string `json:"optionKey"`
}

type QuizResult struct {
	QuizID           string `json:"quizId"`
	Score            int    `json:"score"`
	CorrectCount     int    `json:"correctCount"`
	QuestionCount    int    `json:"questionCount"`
	SubmittedAt      string `json:"submittedAt"`
	AlreadySubmitted bool   `json:"alreadySubmitted,omitempty"`
}

// StartQuiz records the server-side start time for a student's daily quiz and
// the total time budget (sum of per-question timeLimitSec). The deadline is
// enforced by SubmitQuiz, not by client-side JS (FR-AKD-14). Repeated calls keep
// the first start so a refresh cannot extend the timer.
func StartQuiz(doc map[string]any, studentID string, now time.Time) error {
	student := findStudent(doc, studentID)
	if student == nil {
		return fmt.Errorf("%w: profil siswa", ErrNotFound)
	}
	quiz := asMap(doc["dailyQuiz"])
	questions := asList(quiz["questions"])
	if quiz == nil || len(questions) == 0 {
		return fmt.Errorf("%w: kuis harian", ErrUnavailable)
	}
	quizID := text(quiz["id"])
	budget := 0
	for _, item := range questions {
		q := asMap(item)
		if q == nil {
			continue
		}
		if sec, ok := number(q["timeLimitSec"]); ok && sec > 0 {
			budget += int(sec)
		}
	}
	for _, item := range asList(doc["quizSessions"]) {
		s := asMap(item)
		if s != nil && text(s["studentId"]) == studentID && text(s["quizId"]) == quizID {
			return nil
		}
	}
	doc["quizSessions"] = append(asList(doc["quizSessions"]), map[string]any{
		"id":             fmt.Sprintf("qs-%d", now.UnixNano()),
		"studentId":      studentID,
		"quizId":         quizID,
		"startedAt":      now.UTC().Format(time.RFC3339),
		"totalBudgetSec": budget,
	})
	return nil
}

// SubmitQuiz scores answers against the server-held quiz and records one
// attempt per student per quiz. Replays return the first score.
func SubmitQuiz(doc map[string]any, studentID string, answers []QuizAnswer, now time.Time) (QuizResult, error) {
	student := findStudent(doc, studentID)
	if student == nil {
		return QuizResult{}, fmt.Errorf("%w: profil siswa", ErrNotFound)
	}
	quiz := asMap(doc["dailyQuiz"])
	questions := asList(quiz["questions"])
	if quiz == nil || len(questions) == 0 {
		return QuizResult{}, fmt.Errorf("%w: kuis harian", ErrUnavailable)
	}
	if len(answers) == 0 {
		return QuizResult{}, fmt.Errorf("%w: jawaban kosong", ErrInvalid)
	}

	quizID := text(quiz["id"])
	for _, item := range asList(doc["quizAttempts"]) {
		record := asMap(item)
		if record != nil && text(record["studentId"]) == studentID && text(record["quizId"]) == quizID {
			return quizResultFrom(record, true), nil
		}
	}

	// Server-side per-question timer (FR-AKD-14): reject a submission that
	// arrives after the recorded start plus the total question time budget.
	// Without a session there is no timer, so a direct submit is refused.
	sessionStarted := false
	for _, item := range asList(doc["quizSessions"]) {
		s := asMap(item)
		if s == nil || text(s["studentId"]) != studentID || text(s["quizId"]) != quizID {
			continue
		}
		sessionStarted = true
		budget, _ := number(s["totalBudgetSec"])
		if budget <= 0 {
			break
		}
		startedAt, perr := time.Parse(time.RFC3339, text(s["startedAt"]))
		if perr == nil {
			grace := 5 * time.Second
			if now.Sub(startedAt) > time.Duration(budget)*time.Second+grace {
				return QuizResult{}, fmt.Errorf("%w: waktu kuis habis", ErrUnavailable)
			}
		}
		break
	}
	if !sessionStarted {
		return QuizResult{}, fmt.Errorf("%w: kuis belum dimulai lewat server", ErrNotStarted)
	}

	answerByQuestion := map[string]string{}
	auditAnswers := []any{}
	for _, answer := range answers {
		questionID := strings.TrimSpace(answer.QuestionID)
		option := strings.TrimSpace(answer.OptionKey)
		if questionID == "" || option == "" {
			continue
		}
		answerByQuestion[questionID] = option
		auditAnswers = append(auditAnswers, map[string]any{
			"questionId": questionID,
			"optionKey":  option,
		})
	}
	if len(answerByQuestion) == 0 {
		return QuizResult{}, fmt.Errorf("%w: jawaban kosong", ErrInvalid)
	}

	correct := 0
	for _, item := range questions {
		question := asMap(item)
		if question == nil {
			continue
		}
		if answerByQuestion[text(question["id"])] == text(question["correctKey"]) {
			correct++
		}
	}

	total := len(questions)
	score := int(math.Round(float64(correct) / float64(total) * 100))
	submittedAt := now.UTC().Format(time.RFC3339)
	student["dailyQuizAvg"] = float64(score)

	record := map[string]any{
		"id":            fmt.Sprintf("quiz-%d", now.UnixNano()),
		"quizId":        quizID,
		"studentId":     studentID,
		"studentName":   text(student["fullName"]),
		"score":         score,
		"correctCount":  correct,
		"questionCount": total,
		"answers":       auditAnswers,
		"submittedAt":   submittedAt,
	}
	doc["quizAttempts"] = append(asList(doc["quizAttempts"]), record)

	return QuizResult{
		QuizID:        quizID,
		Score:         score,
		CorrectCount:  correct,
		QuestionCount: total,
		SubmittedAt:   submittedAt,
	}, nil
}

func quizResultFrom(record map[string]any, already bool) QuizResult {
	score, _ := number(record["score"])
	correct, _ := number(record["correctCount"])
	total, _ := number(record["questionCount"])
	return QuizResult{
		QuizID:           text(record["quizId"]),
		Score:            int(score),
		CorrectCount:     int(correct),
		QuestionCount:    int(total),
		SubmittedAt:      text(record["submittedAt"]),
		AlreadySubmitted: already,
	}
}

type ExamAnswer struct {
	QuestionNumber int    `json:"questionNumber"`
	Answer         string `json:"answer"`
}

type ExamResult struct {
	ExamID           string `json:"examId"`
	McqCorrect       int    `json:"mcqCorrect"`
	McqTotal         int    `json:"mcqTotal"`
	McqScore         int    `json:"mcqScore"`
	EssayCount       int    `json:"essayCount"`
	SubmittedAt      string `json:"submittedAt"`
	AlreadySubmitted bool   `json:"alreadySubmitted,omitempty"`
}

// SubmitExam archives the raw answers and scores multiple-choice questions on
// the server. Essay answers are stored for the teacher's rubric review.
func SubmitExam(doc map[string]any, studentID string, answers []ExamAnswer, now time.Time) (ExamResult, error) {
	return SubmitExamForSubject(doc, studentID, "", "", answers, now)
}

// SubmitExamForSubject archives answers for a specific subject/exam schedule ID.
// When subjectName is set, only questions for that subject (plus legacy rows
// without a subject) are scored, so questions from another mapel cannot inflate
// the result.
func SubmitExamForSubject(doc map[string]any, studentID, subjectID, subjectName string, answers []ExamAnswer, now time.Time) (ExamResult, error) {
	student := findStudent(doc, studentID)
	if student == nil {
		return ExamResult{}, fmt.Errorf("%w: profil siswa", ErrNotFound)
	}
	// Submitting without a server-recorded deadline would skip the eligibility
	// gate and the 90-minute window entirely, so a start is mandatory.
	deadline, started := ExamDeadline(doc, studentID)
	if !started {
		return ExamResult{}, fmt.Errorf("%w: ujian belum dimulai lewat server", ErrNotStarted)
	}
	if now.After(deadline) {
		return ExamResult{}, fmt.Errorf("%w: waktu ujian habis", ErrInvalid)
	}
	for _, item := range asList(doc["proctorStudents"]) {
		ps := asMap(item)
		if ps != nil && text(ps["studentId"]) == studentID {
			if text(ps["status"]) == "LOCKED" {
				return ExamResult{}, fmt.Errorf("%w: sesi ujian sedang terkunci oleh sistem anti-curang", ErrForbidden)
			}
			break
		}
	}
	// Submitting from a kiosk that stopped checking in means the exam page was
	// closed, backgrounded long enough, or its JS was switched off.
	if ExamHeartbeatStale(doc, studentID, now, examHeartbeatTTL) {
		return ExamResult{}, fmt.Errorf("%w: kembalikan kiosk ke depan layar lalu kirim ulang", ErrKioskStale)
	}
	questions := asList(doc["examQuestions"])
	if len(questions) == 0 {
		return ExamResult{}, fmt.Errorf("%w: bank soal ujian", ErrUnavailable)
	}
	if subjectName = strings.TrimSpace(subjectName); subjectName != "" {
		scoped := make([]any, 0, len(questions))
		for _, item := range questions {
			question := asMap(item)
			if question == nil {
				continue
			}
			if text(question["subjectName"]) == "" || text(question["subjectName"]) == subjectName {
				scoped = append(scoped, question)
			}
		}
		if len(scoped) > 0 {
			questions = scoped
		}
	}
	if len(answers) == 0 {
		return ExamResult{}, fmt.Errorf("%w: jawaban kosong", ErrInvalid)
	}

	first := asMap(questions[0])
	examID := text(first["examId"])
	if examID == "" {
		examID = "exam-active"
	}
	subjectID = strings.TrimSpace(subjectID)
	if subjectID != "" && subjectID != "exam-sch-01" && subjectID != "exam-cbt-tkj-01" {
		examID = subjectID
	}
	for _, item := range asList(doc["examSubmissions"]) {
		record := asMap(item)
		if record != nil && text(record["studentId"]) == studentID {
			recExamID := text(record["examId"])
			if recExamID == examID || (subjectID == "exam-sch-01" && (recExamID == "exam-cbt-tkj-01" || recExamID == "exam-sch-01")) {
				return examResultFrom(record, true), nil
			}
		}
	}

	sort.Slice(answers, func(i, j int) bool { return answers[i].QuestionNumber < answers[j].QuestionNumber })

	mcqCorrect := 0
	mcqTotal := 0
	essayCount := 0
	audit := []any{}
	seenNumbers := map[int]bool{}
	for _, answer := range answers {
		textAnswer := strings.TrimSpace(answer.Answer)
		if answer.QuestionNumber < 1 || textAnswer == "" || seenNumbers[answer.QuestionNumber] {
			continue
		}
		question := examQuestionFor(questions, answer.QuestionNumber)
		if question == nil {
			continue
		}
		// One answer per number: duplicates must not inflate the score.
		seenNumbers[answer.QuestionNumber] = true
		questionType := text(question["questionType"])
		// The paper shown to this student may have reordered and relabelled the
		// options, so the clicked label is mapped back to the stored key here.
		answerKey := textAnswer
		if shuffleSeed := text(student["examShuffleSeed"]); shuffleSeed != "" {
			optionKeys := make([]string, 0, 5)
			for _, opt := range asList(question["options"]) {
				if key := text(asMap(opt)["key"]); key != "" {
					optionKeys = append(optionKeys, key)
				}
			}
			answerKey = MapShuffledAnswer(shuffleSeed, text(question["id"]), optionKeys, textAnswer)
		}
		correct := false
		if questionType == "ESSAY" {
			essayCount++
		} else {
			mcqTotal++
			correct = strings.EqualFold(answerKey, text(question["correctKey"]))
			if correct {
				mcqCorrect++
			}
		}
		audit = append(audit, map[string]any{
			"questionNumber": answer.QuestionNumber,
			"questionId":     text(question["id"]),
			"questionType":   questionType,
			"answer":         textAnswer,
			"correct":        correct,
		})
	}
	if len(audit) == 0 {
		return ExamResult{}, fmt.Errorf("%w: jawaban kosong", ErrInvalid)
	}

	mcqScore := 0
	if mcqTotal > 0 {
		mcqScore = int(math.Round(float64(mcqCorrect) / float64(mcqTotal) * 100))
		// The CBT component of the holistic report is a server result, not a
		// number the kiosk can post about itself.
		student["cbtScore"] = float64(mcqScore)
	}
	submittedAt := now.UTC().Format(time.RFC3339)

	totalQuestions := len(questions)
	if totalQuestions < 40 {
		totalQuestions = 40
	}
	progress := fmt.Sprintf("%d/%d", len(audit), totalQuestions)
	markProctorSubmitted(doc, student, progress, now)

	doc["examSubmissions"] = append(asList(doc["examSubmissions"]), map[string]any{
		"id":          fmt.Sprintf("exam-%d", now.UnixNano()),
		"examId":      examID,
		"studentId":   studentID,
		"studentName": text(student["fullName"]),
		"answers":     audit,
		"mcqCorrect":  mcqCorrect,
		"mcqTotal":    mcqTotal,
		"mcqScore":    mcqScore,
		"essayCount":  essayCount,
		"submittedAt": submittedAt,
	})

	return ExamResult{
		ExamID:      examID,
		McqCorrect:  mcqCorrect,
		McqTotal:    mcqTotal,
		McqScore:    mcqScore,
		EssayCount:  essayCount,
		SubmittedAt: submittedAt,
	}, nil
}

func examResultFrom(record map[string]any, already bool) ExamResult {
	correct, _ := number(record["mcqCorrect"])
	total, _ := number(record["mcqTotal"])
	score, _ := number(record["mcqScore"])
	essay, _ := number(record["essayCount"])
	return ExamResult{
		ExamID:           text(record["examId"]),
		McqCorrect:       int(correct),
		McqTotal:         int(total),
		McqScore:         int(score),
		EssayCount:       int(essay),
		SubmittedAt:      text(record["submittedAt"]),
		AlreadySubmitted: already,
	}
}

// examQuestionFor mirrors the kiosk's question-number mapping: exact number
// first, then the bank repeats to fill the 40-question session.
func examQuestionFor(questions []any, number int) map[string]any {
	for _, item := range questions {
		question := asMap(item)
		if question != nil && intValue(question["questionNumber"]) == number {
			return question
		}
	}
	// Never map an unknown number to some other question: a forged form could
	// otherwise submit extra answer keys and be scored against them.
	return nil
}

func markProctorSubmitted(doc map[string]any, student map[string]any, progress string, now time.Time) {
	studentID := text(student["id"])
	for _, item := range asList(doc["proctorStudents"]) {
		session := asMap(item)
		if session != nil && text(session["studentId"]) == studentID {
			session["status"] = "SUBMITTED"
			session["progress"] = progress
			return
		}
	}
	doc["proctorStudents"] = append(asList(doc["proctorStudents"]), map[string]any{
		"id":            fmt.Sprintf("ps-%d", now.UnixNano()),
		"studentId":     studentID,
		"name":          text(student["fullName"]),
		"nisn":          text(student["nisn"]),
		"progress":      progress,
		"status":        "SUBMITTED",
		"warnCount":     0,
		"lockCount":     0,
		"lastViolation": "",
	})
}

// SaveExamDraft persists in-progress exam answers server-side so a refresh or
// reconnect can rehydrate them (FR-CBT-03). It never scores; SubmitExam still
// archives the final answers.
func SaveExamDraft(doc map[string]any, studentID, subjectID string, answers []ExamAnswer, now time.Time) error {
	student := findStudent(doc, studentID)
	if student == nil {
		return fmt.Errorf("%w: profil siswa", ErrNotFound)
	}
	draft := make([]any, 0, len(answers))
	for _, a := range answers {
		draft = append(draft, map[string]any{"questionNumber": a.QuestionNumber, "answer": a.Answer})
	}
	for _, item := range asList(doc["proctorStudents"]) {
		session := asMap(item)
		if session != nil && text(session["studentId"]) == studentID {
			session["draftAnswers"] = draft
			session["draftSubjectId"] = subjectID
			session["draftSavedAt"] = now.UTC().Format(time.RFC3339)
			return nil
		}
	}
	doc["proctorStudents"] = append(asList(doc["proctorStudents"]), map[string]any{
		"id":             fmt.Sprintf("ps-%d", now.UnixNano()),
		"studentId":      studentID,
		"name":           text(student["fullName"]),
		"nisn":           text(student["nisn"]),
		"status":         "IN_PROGRESS",
		"progress":       "",
		"draftAnswers":   draft,
		"draftSubjectId": subjectID,
		"draftSavedAt":   now.UTC().Format(time.RFC3339),
	})
	return nil
}

// ExamDraft returns the server-saved draft answers for a student, or nil.
func ExamDraft(doc map[string]any, studentID, subjectID string) []ExamAnswer {
	for _, item := range asList(doc["proctorStudents"]) {
		session := asMap(item)
		if session == nil || text(session["studentId"]) != studentID {
			continue
		}
		if subjectID != "" && text(session["draftSubjectId"]) != "" && text(session["draftSubjectId"]) != subjectID {
			continue
		}
		out := make([]ExamAnswer, 0)
		for _, raw := range asList(session["draftAnswers"]) {
			m := asMap(raw)
			if m == nil {
				continue
			}
			out = append(out, ExamAnswer{QuestionNumber: intValue(m["questionNumber"]), Answer: text(m["answer"])})
		}
		return out
	}
	return nil
}

// RecordExamHeartbeat marks the student's kiosk as alive server-side (FR-CBT-05).
// The detection logic lives on the server, so disabling client JS cannot hide a
// stalled kiosk: the missing heartbeats are observable here.
func RecordExamHeartbeat(doc map[string]any, studentID string, now time.Time) {
	for _, item := range asList(doc["proctorStudents"]) {
		session := asMap(item)
		if session == nil || text(session["studentId"]) != studentID {
			continue
		}
		previous := text(session["lastHeartbeatAt"])
		session["lastHeartbeatAt"] = now.UTC().Format(time.RFC3339)
		status := text(session["status"])
		if status != "ACTIVE" && status != "IN_PROGRESS" {
			return
		}
		// A kiosk that vanished and reappeared was not watching the screen the
		// whole time; the session locks until a teacher unlocks it.
		if parsed, err := time.Parse(time.RFC3339, previous); err == nil && now.Sub(parsed) > examHeartbeatGap {
			session["status"] = "LOCKED"
			lockCnt, _ := number(session["lockCount"])
			session["lockCount"] = lockCnt + 1
			session["lastViolation"] = fmt.Sprintf("Kiosk ujian terputus %d detik (heartbeat hilang)", int(now.Sub(parsed).Seconds()))
			if unlock := text(session["unlockToken"]); unlock == "" {
				session["unlockToken"] = fmt.Sprintf("UNK-%04d", now.UnixNano()%10000)
			}
		}
		return
	}
}

// ExamHeartbeatStale reports whether an in-progress exam kiosk has stopped
// sending heartbeats beyond the timeout (a server-side, non-JS signal).
func ExamHeartbeatStale(doc map[string]any, studentID string, now time.Time, timeout time.Duration) bool {
	for _, item := range asList(doc["proctorStudents"]) {
		session := asMap(item)
		if session == nil || text(session["studentId"]) != studentID {
			continue
		}
		if text(session["status"]) == "SUBMITTED" {
			return false
		}
		last := text(session["lastHeartbeatAt"])
		if last == "" {
			return true
		}
		parsed, err := time.Parse(time.RFC3339, last)
		if err != nil {
			return true
		}
		return now.Sub(parsed) > timeout
	}
	return false
}

func intValue(value any) int {
	if parsed, ok := number(value); ok {
		return int(parsed)
	}
	return 0
}

// ExamSeed returns the per-student permutation seed assigned when the exam
// started. An empty seed means the stored order is used (legacy sessions).
func ExamSeed(doc map[string]any, studentID string) string {
	student := findStudent(doc, studentID)
	if student == nil {
		return ""
	}
	return text(student["examShuffleSeed"])
}

// Permutation returns a deterministic 0..n-1 order derived from the seed and
// salt, so a refresh keeps the same paper while two students get different ones.
func Permutation(seed, salt string, n int) []int {
	order := make([]int, n)
	for i := range order {
		order[i] = i
	}
	if seed == "" || n < 2 {
		return order
	}
	sum := sha256.Sum256([]byte(seed + "|" + salt))
	for i := n - 1; i > 0; i-- {
		j := int(sum[i%len(sum)]) % (i + 1)
		order[i], order[j] = order[j], order[i]
	}
	return order
}

// ShuffledOptionKeys returns the stored option keys in the order the student
// sees them; the displayed labels are A, B, C, ... in that order.
func ShuffledOptionKeys(seed, questionID string, keys []string) []string {
	out := append([]string(nil), keys...)
	if seed == "" || len(out) < 2 {
		return out
	}
	sum := sha256.Sum256([]byte(seed + "|" + questionID + "|opsi"))
	for i := len(out) - 1; i > 0; i-- {
		j := int(sum[i%len(sum)]) % (i + 1)
		out[i], out[j] = out[j], out[i]
	}
	return out
}

// MapShuffledAnswer maps the label the student clicked back to the stored key,
// so the answer key never has to travel to the browser.
func MapShuffledAnswer(seed, questionID string, keys []string, answer string) string {
	answer = strings.ToUpper(strings.TrimSpace(answer))
	if seed == "" || answer == "" || len(keys) == 0 {
		return answer
	}
	index := int(answer[0] - 'A')
	shuffled := ShuffledOptionKeys(seed, questionID, keys)
	if index < 0 || index >= len(shuffled) {
		return answer
	}
	return shuffled[index]
}

// ensureProctorSession binds a started exam to a live proctor row, creating an
// ACTIVE one when the student has never had a kiosk session.
func ensureProctorSession(doc map[string]any, student map[string]any, now time.Time) {
	studentID := text(student["id"])
	for _, item := range asList(doc["proctorStudents"]) {
		session := asMap(item)
		if session == nil || text(session["studentId"]) != studentID {
			continue
		}
		if text(session["status"]) == "" {
			session["status"] = "ACTIVE"
		}
		session["lastHeartbeatAt"] = now.UTC().Format(time.RFC3339)
		return
	}
	doc["proctorStudents"] = append(asList(doc["proctorStudents"]), map[string]any{
		"id":              "ps-" + strings.ToLower(randomHex(6)),
		"studentId":       studentID,
		"name":            text(student["fullName"]),
		"nisn":            text(student["nisn"]),
		"status":          "ACTIVE",
		"progress":        "",
		"warnCount":       0,
		"lockCount":       0,
		"lastViolation":   "",
		"lastHeartbeatAt": now.UTC().Format(time.RFC3339),
	})
}

// StartExam records a server-side CBT deadline for a student. Repeated calls
// keep the first deadline so a refresh cannot extend the timer.
func StartExam(doc map[string]any, studentID string, now time.Time, duration time.Duration) (time.Time, error) {
	student := findStudent(doc, studentID)
	if student == nil {
		return time.Time{}, fmt.Errorf("%w: profil siswa", ErrNotFound)
	}
	// A started exam always has a live proctor session, so the heartbeat rule
	// below has something to check from the first second.
	ensureProctorSession(doc, student, now)
	if text(student["examShuffleSeed"]) == "" {
		student["examShuffleSeed"] = strings.ToLower(randomHex(8))
	}
	if existing := text(student["examDeadlineAt"]); existing != "" {
		if parsed, err := time.Parse(time.RFC3339, existing); err == nil {
			return parsed, nil
		}
	}
	deadline := now.Add(duration).UTC()
	student["examStartedAt"] = now.UTC().Format(time.RFC3339)
	student["examDeadlineAt"] = deadline.Format(time.RFC3339)
	return deadline, nil
}

// ExamDeadline returns the server-side CBT deadline, if any.
func ExamDeadline(doc map[string]any, studentID string) (time.Time, bool) {
	student := findStudent(doc, studentID)
	if student == nil {
		return time.Time{}, false
	}
	parsed, err := time.Parse(time.RFC3339, text(student["examDeadlineAt"]))
	if err != nil {
		return time.Time{}, false
	}
	return parsed, true
}
