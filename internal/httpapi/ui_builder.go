package httpapi

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"wesmk/internal/authz"
	"wesmk/internal/domain/identity"
	"wesmk/internal/model"
	"wesmk/internal/state"
	"wesmk/internal/store"
	"wesmk/internal/ui"
)

func (s *Server) csrfTokenFor(token string) string {
	mac := hmac.New(sha256.New, []byte(s.cfg.ReceiptSecret))
	mac.Write([]byte("csrf:" + token))
	return hex.EncodeToString(mac.Sum(nil))[:32]
}

func (s *Server) validCSRF(rToken, submitted string) bool {
	if rToken == "" || submitted == "" {
		return false
	}
	expected := s.csrfTokenFor(rToken)
	return hmac.Equal([]byte(expected), []byte(strings.TrimSpace(submitted)))
}

// loadStateForRole reads the state document and applies the role's read scope
// before it reaches a page builder. Student/parent builders keep the full doc
// and filter by their own profile ID; staff builders only receive their keys.
func (s *Server) loadStateForRole(ctx context.Context, role string) (map[string]any, error) {
	doc, err := s.loadOrSeedState(ctx)
	if err != nil {
		return nil, err
	}
	if state.IsStaffRole(role) && role != "headmaster" {
		doc = state.StaffView(doc, role)
	}
	s.hydrateAssignments(ctx, doc)
	return doc, nil
}

// hydrateAssignments replaces doc["assignments"] with the shadow table rows when
// WESMK_DOMAIN_TASKS is on and the table is non-empty. Assignments carry no
// student PII, so this is safe for every role. Task submissions stay on the blob
// until scope-aware hydration lands. Any error falls back to the blob.
func (s *Server) hydrateAssignments(ctx context.Context, doc map[string]any) {
	if !s.cfg.DomainTasks || s.storeDB == nil {
		return
	}
	rows, err := s.storeDB.ListAssignments(ctx)
	if err != nil {
		log.Printf("[tasks] dual-read assignments failed, fallback blob: %v", err)
		return
	}
	if len(rows) == 0 {
		return
	}
	list := make([]any, 0, len(rows))
	for _, a := range rows {
		list = append(list, a.BlobRecord())
	}
	doc["assignments"] = list
}

// hydrateTaskSubmissions replaces doc["taskSubmissions"] with the shadow rows for
// one student (studentAppID == user.StudentProfileID) when WESMK_DOMAIN_TASKS is
// on. Scoping to a single student prevents leaking other students' submissions.
// Empty or error falls back to the blob, which the builders already filter by id.
func (s *Server) hydrateTaskSubmissions(ctx context.Context, doc map[string]any, studentAppID string) {
	if !s.cfg.DomainTasks || s.storeDB == nil || studentAppID == "" {
		return
	}
	rows, err := s.storeDB.ListTaskSubmissions(ctx)
	if err != nil {
		log.Printf("[tasks] dual-read submissions failed, fallback blob: %v", err)
		return
	}
	list := make([]any, 0, len(rows))
	for _, sub := range rows {
		if sub.StudentID != studentAppID {
			continue
		}
		list = append(list, sub.BlobRecord())
	}
	if len(list) == 0 {
		return
	}
	doc["taskSubmissions"] = list
}

// applyDisciplineFilters narrows doc["violations"] and doc["peerReports"] by the
// status and category query params (FR-DSC-10). Empty params keep everything.
func applyDisciplineFilters(doc map[string]any, status, kategori string) {
	status = strings.TrimSpace(status)
	kategori = strings.ToLower(strings.TrimSpace(kategori))
	if status == "" && kategori == "" {
		return
	}
	match := func(kind, code, title string) bool {
		if status != "" && kind != status {
			return false
		}
		if kategori != "" &&
			!strings.Contains(strings.ToLower(code), kategori) &&
			!strings.Contains(strings.ToLower(title), kategori) {
			return false
		}
		return true
	}
	if list := asMapSlice(doc["violations"]); list != nil {
		kept := make([]any, 0, len(list))
		for _, v := range list {
			if match(strVal(v, "status"), strVal(v, "articleCode"), strVal(v, "articleTitle")) {
				kept = append(kept, v)
			}
		}
		doc["violations"] = kept
	}
	if list := asMapSlice(doc["peerReports"]); list != nil {
		kept := make([]any, 0, len(list))
		for _, p := range list {
			if match(strVal(p, "status"), strVal(p, "articleCategory"), strVal(p, "location")) {
				kept = append(kept, p)
			}
		}
		doc["peerReports"] = kept
	}
}

// hydrateViolations replaces doc["violations"] with the shadow rows when
// WESMK_DOMAIN_VIOLATIONS is on. Only the discipline portal reads violations and
// that role is authorized for the full set, so no per-student scoping is needed.
// Empty or error falls back to the blob.
func (s *Server) hydrateViolations(ctx context.Context, doc map[string]any) {
	if !s.cfg.DomainViolations || s.storeDB == nil {
		return
	}
	rows, err := s.storeDB.ListViolations(ctx)
	if err != nil {
		log.Printf("[violations] dual-read failed, fallback blob: %v", err)
		return
	}
	if len(rows) == 0 {
		return
	}
	list := make([]any, 0, len(rows))
	for _, v := range rows {
		list = append(list, v.BlobRecord())
	}
	doc["violations"] = list
}

// loadOrSeedState reads the global state document from Postgres, seeding it
// with the embedded default state if the database is empty.
func (s *Server) loadOrSeedState(ctx context.Context) (map[string]any, error) {
	raw, err := s.storeDB.GetState(ctx)
	if err != nil {
		return nil, err
	}
	if len(raw) == 0 {
		// Production never seeds demo data; the first admin bootstraps real data.
		if s.cfg.Env == "production" {
			return map[string]any{}, nil
		}
		defBytes := state.DefaultStateBytes()
		if putErr := s.storeDB.PutState(ctx, defBytes); putErr != nil {
			return state.DefaultStateMap()
		}
		raw = defBytes
	}
	doc, err := decodeState(raw)
	if err != nil {
		if s.cfg.Env == "production" {
			return nil, err
		}
		return state.DefaultStateMap()
	}
	return doc, nil
}

func (s *Server) mutateStateDoc(ctx context.Context, fn func(map[string]any) error) error {
	// Ensure state exists first
	if _, err := s.loadOrSeedState(ctx); err != nil {
		return err
	}
	actorID, role := "", ""
	if auth, ok := requestAuthFromContext(ctx); ok {
		actorID, role = auth.user.ID, auth.user.Role
	}
	var fnErr error
	updated, err := s.storeDB.UpdateStateAudited(ctx, store.StateAudit{
		ActorID: actorID,
		Role:    role,
		Action:  "web.form",
	}, func(raw json.RawMessage) (json.RawMessage, error) {
		doc, err := decodeState(raw)
		if err != nil {
			doc, _ = state.DefaultStateMap()
		}
		if err := fn(doc); err != nil {
			fnErr = err
			return nil, err
		}
		return json.Marshal(doc)
	})
	if fnErr != nil {
		return fnErr
	}
	if err == nil {
		s.syncDomainShadow(ctx, updated)
	}
	return err
}

func (s *Server) activeAcademicYearLabel(ctx context.Context) string {
	if s.storeDB != nil {
		if year, ok := s.storeDB.ActiveAcademicYear(ctx); ok {
			return year.Label + " " + year.Semester
		}
	}
	return "2026/2027 Ganjil"
}

func (s *Server) buildRoleShell(ctx context.Context, authVal requestAuth, activeTab, flash, flashKind string) ui.RoleShell {
	return s.buildRoleShellWithDoc(ctx, authVal, activeTab, flash, flashKind, nil)
}

// buildRoleShellWithDoc is buildRoleShell for handlers that already loaded the
// state document: the exam-schedule check reuses it instead of a second read.
func (s *Server) buildRoleShellWithDoc(ctx context.Context, authVal requestAuth, activeTab, flash, flashKind string, doc map[string]any) ui.RoleShell {
	nav := ui.NavFor(authVal.user.Role)
	// FR-CBT-13: menu ujian siswa hanya tampil bila ada jadwal nyata; tanpa jadwal, sembunyikan.
	if authVal.user.Role == "student" && !s.studentHasExamSchedule(ctx, doc) {
		nav = dropStudentExamNav(nav)
	}
	academicYear := s.activeAcademicYearLabel(ctx)
	return ui.RoleShell{
		Role:           authVal.user.Role,
		RoleLabel:      ui.RoleLabel(authVal.user.Role),
		FullName:       authVal.user.FullName,
		Initials:       ui.Initials(authVal.user.FullName),
		Username:       authVal.user.Username,
		SchoolName:     ui.SchoolName(),
		AcademicYear:   academicYear,
		ActiveTab:      activeTab,
		PageTitle:      ui.ActiveLabel(nav, activeTab),
		Nav:            nav,
		CSRFToken:      s.csrfTokenFor(authVal.token),
		Flash:          flash,
		FlashKind:      flashKind,
		AllowDemoReset: s.cfg.Env != "production",
	}
}

// studentHasExamSchedule reports whether the current student has any exam schedule
// derived from school data. Used to hide the exam nav when there is nothing scheduled.
func (s *Server) studentHasExamSchedule(ctx context.Context, doc map[string]any) bool {
	if doc == nil {
		loaded, err := s.loadOrSeedState(ctx)
		if err != nil {
			return false
		}
		doc = loaded
	}
	return len(buildExamSchedules(doc, nil)) > 0
}

// dropStudentExamNav removes the exam-lobby and exam-kiosk items from a student nav.
func dropStudentExamNav(nav []ui.NavItem) []ui.NavItem {
	out := make([]ui.NavItem, 0, len(nav))
	for _, item := range nav {
		if item.ID == "exam-lobby" || item.ID == "exam-kiosk" {
			continue
		}
		out = append(out, item)
	}
	return out
}

func asMapSlice(v any) []map[string]any {
	raw, _ := v.([]any)
	out := make([]map[string]any, 0, len(raw))
	for _, item := range raw {
		if m, ok := item.(map[string]any); ok && m != nil {
			out = append(out, m)
		}
	}
	return out
}

func strVal(m map[string]any, k string) string {
	if m == nil {
		return ""
	}
	switch v := m[k].(type) {
	case string:
		return v
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	case int:
		return strconv.Itoa(v)
	case int64:
		return strconv.FormatInt(v, 10)
	default:
		return ""
	}
}

func intVal(m map[string]any, k string) int {
	if m == nil {
		return 0
	}
	switch v := m[k].(type) {
	case float64:
		return int(math.Round(v))
	case int:
		return v
	case int64:
		return int(v)
	default:
		return 0
	}
}

func floatVal(m map[string]any, k string) float64 {
	if m == nil {
		return 0
	}
	switch v := m[k].(type) {
	case float64:
		return v
	case int:
		return float64(v)
	case int64:
		return float64(v)
	default:
		return 0
	}
}

func boolVal(m map[string]any, k string) bool {
	if m == nil {
		return false
	}
	b, _ := m[k].(bool)
	return b
}

func parseStudentView(m map[string]any) ui.StudentView {
	return ui.StudentView{
		ID:                strVal(m, "id"),
		FullName:          strVal(m, "fullName"),
		NISN:              strVal(m, "nisn"),
		NIK:               strVal(m, "nik"),
		ClassroomName:     strVal(m, "classroomName"),
		ParentName:        strVal(m, "parentName"),
		IsKetuaKelas:      boolVal(m, "isKetuaKelas"),
		IsSekretaris:      boolVal(m, "isSekretaris"),
		ScholarshipType:   strVal(m, "scholarshipType"),
		DiscountPercent:   intVal(m, "discountPercent"),
		AttitudeScore:     intVal(m, "attitudeScore"),
		DailyQuizAvg:      intVal(m, "dailyQuizAvg"),
		ActiveBadge:       strVal(m, "activeBadge"),
		ActiveBadgeReason: strVal(m, "activeBadgeReason"),
		HomeroomNote:      strVal(m, "homeroomNote"),
		BMWChoice:         strVal(m, "bmwChoice"),
	}
}

func parseInvoiceView(m map[string]any) ui.InvoiceView {
	finalAmt := intVal(m, "finalAmount")
	paidAmt := intVal(m, "paidAmount")
	rem := finalAmt - paidAmt
	if rem < 0 {
		rem = 0
	}
	status := strVal(m, "status")
	return ui.InvoiceView{
		ID:          strVal(m, "id"),
		Number:      strVal(m, "invoiceNumber"),
		Period:      strVal(m, "periodMonthYear"),
		Status:      status,
		StatusLabel: ui.StatusLabel(status),
		BaseAmount:  intVal(m, "baseAmount"),
		FinalAmount: finalAmt,
		PaidAmount:  paidAmt,
		Remaining:   rem,
		VANumber:    strVal(m, "vaNumber"),
		Provider:    strVal(m, "gatewayProvider"),
		IsPaid:      status == "PAID" || rem == 0,
	}
}

func findStudentMap(doc map[string]any, studentID string) map[string]any {
	students := asMapSlice(doc["students"])
	for _, s := range students {
		if strVal(s, "id") == studentID {
			return s
		}
	}
	if len(students) > 0 {
		return students[0]
	}
	return nil
}

func (s *Server) buildStudentDashboard(ctx context.Context, doc map[string]any, shell ui.RoleShell, user *model.User) ui.StudentDashboard {
	studentID := user.StudentProfileID
	s.hydrateTaskSubmissions(ctx, doc, studentID)
	stdMap := findStudentMap(doc, studentID)
	student := parseStudentView(stdMap)
	if profile := s.domainStudentProfile(ctx, user, studentID); profile != nil {
		applyDomainStudentProfile(&student, profile)
	}

	var invoice ui.InvoiceView
	hasInvoice := false
	for _, invMap := range asMapSlice(doc["invoices"]) {
		if strVal(invMap, "studentId") == student.ID {
			invoice = parseInvoiceView(invMap)
			hasInvoice = true
			break
		}
	}
	if views, ok := s.domainStudentInvoices(ctx, user, studentID); ok {
		invoice = views[0]
		hasInvoice = true
	}

	hasDisp := false
	for _, dMap := range asMapSlice(doc["dispensations"]) {
		if strVal(dMap, "studentId") != student.ID {
			continue
		}
		if vu := strVal(dMap, "validUntil"); vu != "" {
			if t, err := time.Parse(time.RFC3339, vu); err == nil && time.Now().After(t) {
				continue
			}
		}
		hasDisp = true
		break
	}
	// The exam gate must have exactly one definition; the UI only mirrors it.
	isCleared, _ := state.ExamEligible(doc, student.ID, time.Now())

	// No record means no record. Never show a fabricated HADIR 06:48.
	att := ui.AttendanceView{
		Label:       "Presensi Hari Ini",
		StatusLabel: "Belum tercatat",
	}
	for _, aMap := range asMapSlice(doc["attendances"]) {
		if strVal(aMap, "studentId") == student.ID {
			st := strVal(aMap, "status")
			att = ui.AttendanceView{
				Status:      st,
				StatusLabel: ui.StatusLabel(st),
				Label:       "Presensi Hari Ini",
				Time:        strVal(aMap, "gateTapTime"),
				Source:      strVal(aMap, "verifiedSource"),
			}
			break
		}
	}
	if records, ok := s.domainStudentAttendance(ctx, user, studentID); ok {
		att = attendanceViewFromDomain(records[0])
	}

	quizMap, _ := doc["dailyQuiz"].(map[string]any)
	qRaw := asMapSlice(quizMap["questions"])
	qViews := make([]ui.QuizQuestionView, 0, len(qRaw))
	for _, qm := range qRaw {
		opts := make([]ui.QuizOptionView, 0)
		for _, om := range asMapSlice(qm["options"]) {
			opts = append(opts, ui.QuizOptionView{
				Key:  strVal(om, "key"),
				Text: strVal(om, "text"),
			})
		}
		qViews = append(qViews, ui.QuizQuestionView{
			ID:      strVal(qm, "id"),
			Text:    strVal(qm, "questionText"),
			Options: opts,
		})
	}

	quizID := strVal(quizMap, "id")
	attempted := false
	quizScore := student.DailyQuizAvg
	for _, attMap := range asMapSlice(doc["quizAttempts"]) {
		if strVal(attMap, "studentId") == student.ID && strVal(attMap, "quizId") == quizID {
			attempted = true
			quizScore = intVal(attMap, "score")
			break
		}
	}

	quiz := ui.QuizView{
		ID:            quizID,
		Subject:       strVal(quizMap, "subjectName"),
		Topic:         strVal(quizMap, "topic"),
		QuestionCount: len(qViews),
		Deadline:      strVal(quizMap, "deadlineTime"),
		Average:       student.DailyQuizAvg,
		Attempted:     attempted,
		Score:         quizScore,
	}

	jMap, _ := doc["classJournal"].(map[string]any)
	leaderStatus := strVal(jMap, "leaderValidationStatus")
	if leaderStatus == "" {
		leaderStatus = "VALID_FULL"
	}
	journal := ui.JournalView{
		Subject:      strVal(jMap, "subjectName"),
		Topic:        strVal(jMap, "syllabusTopic"),
		TeacherName:  strVal(jMap, "teacherName"),
		Summary:      strVal(jMap, "teacherNotes"),
		LeaderStatus: leaderStatus,
	}

	return ui.StudentDashboard{
		Shell:           shell,
		Student:         student,
		Invoice:         invoice,
		HasInvoice:      hasInvoice,
		IsCleared:       isCleared,
		HasDispensation: hasDisp,
		Attendance:      att,
		Quiz:            quiz,
		QuizQuestions:   qViews,
		Journal:         journal,
		ShowLeaderPanel: student.IsKetuaKelas || student.IsSekretaris,
		LeaderStatus:    leaderStatus,
		Progress:        s.buildStudentProgress(doc, student),
	}
}

// buildStudentProgress collects the numbers that already exist in the state
// document so the student home page can show one honest snapshot instead of
// making the student open four different tabs to piece it together.
func raporWeightsView(weights state.RaporWeights) ui.RaporWeightsView {
	return ui.RaporWeightsView{CBT: weights.CBT, Quiz: weights.Quiz, Attitude: weights.Attitude, Attendance: weights.Attendance}
}

func (s *Server) buildStudentProgress(doc map[string]any, student ui.StudentView) ui.StudentProgressView {
	stdMap := findStudentMap(doc, student.ID)
	attendance := intVal(stdMap, "attendanceConductScore")
	weights := state.RaporWeightsForYear(doc, strVal(doc, "academicYear"))
	progress := ui.StudentProgressView{
		QuizAverage:   student.DailyQuizAvg,
		AttitudeScore: student.AttitudeScore,
		Attendance:    attendance,
		TotalExams:    len(asMapSlice(doc["examSchedules"])),
		PendingTasks:  0,
		HolisticScore: fmt.Sprintf("%.1f", state.CalculateHolisticScoreWeighted(float64(intVal(stdMap, "cbtScore")), float64(student.DailyQuizAvg), float64(student.AttitudeScore), float64(attendance), weights)),
		Weights:       raporWeightsView(weights),
	}
	examTotal, examSum := 0, 0
	for _, sub := range asMapSlice(doc["examSubmissions"]) {
		if strVal(sub, "studentId") != student.ID {
			continue
		}
		examTotal++
		examSum += intVal(sub, "mcqScore")
	}
	if examTotal > 0 {
		progress.ExamAverage = examSum / examTotal
	}
	progress.CompletedExams = examTotal
	if progress.CompletedExams > progress.TotalExams {
		progress.CompletedExams = progress.TotalExams
	}

	for _, jm := range asMapSlice(doc["pklJournals"]) {
		if strVal(jm, "studentId") == student.ID {
			progress.PklJournals++
		}
	}

	submitted := map[string]bool{}
	for _, tm := range asMapSlice(doc["taskSubmissions"]) {
		if strVal(tm, "studentId") == student.ID && strVal(tm, "assignmentId") != "" {
			submitted[strVal(tm, "assignmentId")] = true
		}
	}
	for _, am := range asMapSlice(doc["assignments"]) {
		if strVal(am, "className") == student.ClassroomName && !submitted[strVal(am, "id")] {
			progress.PendingTasks++
		}
	}

	return progress
}

func (s *Server) domainStudentProfile(ctx context.Context, user *model.User, studentID string) *identity.StudentProfile {
	if !s.cfg.DomainStudentProfile || s.studentProfiles == nil || user == nil {
		return nil
	}
	profile, err := s.studentProfiles.ForViewer(ctx, identity.Viewer{
		UserID:    user.ID,
		Role:      user.Role,
		StudentID: user.StudentProfileID,
	}, studentID)
	if err != nil {
		// Missing rows are expected until the first backfill runs; fall back to
		// the blob rather than breaking the dashboard.
		if !errors.Is(err, identity.ErrProfileNotFound) && !errors.Is(err, authz.ErrDenied) {
			log.Printf("domain student profile read failed: %v", err)
		}
		return nil
	}
	return profile
}

func applyDomainStudentProfile(view *ui.StudentView, profile *identity.StudentProfile) {
	if view == nil || profile == nil {
		return
	}
	if profile.FullName != "" {
		view.FullName = profile.FullName
	}
	if profile.NISN != "" {
		view.NISN = profile.NISN
	}
	if profile.NIK != "" {
		view.NIK = profile.NIK
	}
	if profile.ClassroomName != "" {
		view.ClassroomName = profile.ClassroomName
	}
	if profile.ParentName != "" {
		view.ParentName = profile.ParentName
	}
	if profile.ScholarshipType != "" {
		view.ScholarshipType = profile.ScholarshipType
	}
	if profile.BMWChoice != "" {
		view.BMWChoice = profile.BMWChoice
	}
	if profile.HomeroomNote != "" {
		view.HomeroomNote = profile.HomeroomNote
	}
	view.IsKetuaKelas = profile.IsKetuaKelas
	view.IsSekretaris = profile.IsSekretaris
	view.DiscountPercent = int(profile.DiscountPercent)
	view.AttitudeScore = profile.AttitudeScore
}

func (s *Server) buildStudentPortal(ctx context.Context, doc map[string]any, shell ui.RoleShell, user *model.User, tab string, requestedExamID string) ui.StudentPortalPage {
	dash := s.buildStudentDashboard(ctx, doc, shell, user)
	stdMap := findStudentMap(doc, dash.Student.ID)
	cbtScore := intVal(stdMap, "cbtScore")
	attScore := intVal(stdMap, "attendanceConductScore")
	weights := state.RaporWeightsForYear(doc, strVal(doc, "academicYear"))
	holistic := state.CalculateHolisticScoreWeighted(
		float64(cbtScore),
		float64(dash.Student.DailyQuizAvg),
		float64(dash.Student.AttitudeScore),
		float64(attScore),
		weights,
	)

	jMap, _ := doc["classJournal"].(map[string]any)
	if profile := s.domainStudentProfile(ctx, user, dash.Student.ID); profile != nil && profile.ClassroomID != "" && s.storeDB != nil {
		if entry, ok := s.storeDB.LatestClassJournalForClassroom(ctx, profile.ClassroomID); ok {
			jMap = map[string]any{
				"subjectName": entry.SubjectID, "syllabusTopic": entry.Topic,
				"teacherName": entry.TeacherName, "teacherNotes": entry.Notes,
			}
		}
	}
	refMap, _ := doc["studentReflection"].(map[string]any)

	examQs := make([]ui.ExamQuestionView, 0)
	// Only the session that is open now reaches the kiosk; the next session's
	// paper stays on the server.
	for _, qm := range asMapSlice(state.VisibleExamQuestions(doc)) {
		opts := make([]ui.QuizOptionView, 0)
		for _, om := range asMapSlice(qm["options"]) {
			opts = append(opts, ui.QuizOptionView{Key: strVal(om, "key"), Text: strVal(om, "text")})
		}
		qText := strVal(qm, "questionText")
		if qText == "" {
			qText = strVal(qm, "templateContent")
			if dynVars, ok := qm["dynamicVars"].(map[string]any); ok {
				for k, v := range dynVars {
					placeholder := "{{" + k + "}}"
					qText = strings.ReplaceAll(qText, placeholder, fmt.Sprintf("%v", v))
				}
			} else if strings.Contains(qText, "{{") {
				// FR-CBT-09: no explicit vars -> derive stable per-student numbers.
				for k, v := range state.StudentVars(dash.Student.ID) {
					qText = strings.ReplaceAll(qText, "{{"+k+"}}", strconv.Itoa(v))
				}
			}
		}
		tag := strVal(qm, "kdCode")
		if tag == "" {
			tag = strVal(qm, "competencyTag")
		}
		examQs = append(examQs, ui.ExamQuestionView{
			ID:             strVal(qm, "id"),
			QuestionNumber: intVal(qm, "questionNumber"),
			QuestionType:   strVal(qm, "questionType"),
			SubjectName:    strVal(qm, "subjectName"),
			KdCode:         tag,
			QuestionText:   qText,
			Options:        opts,
		})
	}
	if questions, ok := s.domainStudentExamQuestions(ctx, user, dash.Student.ID); ok && len(questions) >= len(examQs) {
		examQs = examQuestionViewsFromDomain(questions)
	}
	examQs = applyExamShuffle(state.ExamSeed(doc, dash.Student.ID), examQs)

	proctor := ui.ProctorSessionView{
		StudentID: dash.Student.ID,
		Name:      dash.Student.FullName,
		NISN:      dash.Student.NISN,
		Status:    "ACTIVE",
		Progress:  "0/40",
	}
	for _, pm := range asMapSlice(doc["proctorStudents"]) {
		if strVal(pm, "studentId") == dash.Student.ID {
			proctor = ui.ProctorSessionView{
				ID:            strVal(pm, "id"),
				StudentID:     strVal(pm, "studentId"),
				Name:          strVal(pm, "name"),
				NISN:          strVal(pm, "nisn"),
				Progress:      strVal(pm, "progress"),
				Status:        strVal(pm, "status"),
				WarnCount:     intVal(pm, "warnCount"),
				LockCount:     intVal(pm, "lockCount"),
				LastViolation: strVal(pm, "lastViolation"),
				UnlockToken:   strVal(pm, "unlockToken"),
				Emergency2h:   boolVal(pm, "hasEmergency2hTicket"),
			}
			break
		}
	}
	if sessions, ok := s.domainStudentExamSession(ctx, user, dash.Student.ID); ok {
		proctor = proctorViewFromDomain(sessions[0])
		if proctor.StudentID == "" {
			proctor.StudentID = dash.Student.ID
		}
		if proctor.Name == "" {
			proctor.Name = dash.Student.FullName
		}
		if proctor.NISN == "" {
			proctor.NISN = dash.Student.NISN
		}
	}

	submittedScores := map[string]int{}
	examScore := cbtScore
	for _, sub := range asMapSlice(doc["examSubmissions"]) {
		if strVal(sub, "studentId") == dash.Student.ID {
			sc := intVal(sub, "mcqScore")
			examScore = sc
			eid := strVal(sub, "examId")
			if eid == "" || eid == "exam-cbt-tkj-01" || eid == "exam-active" || eid == "exam-sch-01" {
				submittedScores["exam-sch-01"] = sc
			} else {
				submittedScores[eid] = sc
			}
		}
	}

	// Jadwal ujian dibaca dari data sekolah, bukan daftar mapel karangan.
	schedules := buildExamSchedules(doc, submittedScores)

	selectedExam, hasReadyExam, completedExamsCount := selectActiveExam(schedules, requestedExamID)
	activeExamID := selectedExam.ID
	activeExamDuration := selectedExam.DurationMin
	activeSubjectName := selectedExam.SubjectName
	activeSubjectTeacher := selectedExam.TeacherName
	activeSubjectRoom := selectedExam.Room
	activeSubjectTime := selectedExam.TimeSlot

	if activeExamDuration <= 0 {
		activeExamDuration = 90
	}
	examSubmitted := len(schedules) > 0 && !hasReadyExam && completedExamsCount == len(schedules)
	if hasReadyExam && proctor.Status == "SUBMITTED" {
		proctor.Status = "ACTIVE"
	}
	if activeExamID != "" && activeSubjectName != "" {
		// Only the active subject's questions belong to this exam. Questions
		// without a subject are legacy rows and stay visible until migrated.
		filtered := make([]ui.ExamQuestionView, 0, len(examQs))
		for _, question := range examQs {
			if question.SubjectName != "" && question.SubjectName != activeSubjectName {
				continue
			}
			question.SubjectName = activeSubjectName
			filtered = append(filtered, question)
		}
		examQs = filtered
	}

	docs := make([]ui.StudentDocView, 0)
	for _, dm := range asMapSlice(doc["studentDocuments"]) {
		if strVal(dm, "studentId") == dash.Student.ID {
			docs = append(docs, parseStudentDoc(dm))
		}
	}

	tasks := make([]ui.TaskSubmissionView, 0)
	for _, tm := range asMapSlice(doc["taskSubmissions"]) {
		if strVal(tm, "studentId") == dash.Student.ID {
			tasks = append(tasks, parseTaskSubmission(tm))
		}
	}

	submissionByAssignment := map[string]ui.TaskSubmissionView{}
	for _, task := range tasks {
		if task.AssignmentID != "" {
			submissionByAssignment[task.AssignmentID] = task
		}
	}
	assignments := make([]ui.AssignmentView, 0)
	for _, am := range asMapSlice(doc["assignments"]) {
		assignment := parseAssignment(am)
		if assignment.ClassName != dash.Student.ClassroomName {
			continue
		}
		if submission, ok := submissionByAssignment[assignment.ID]; ok {
			assignment.Submitted = true
			assignment.SubmissionID = submission.ID
			assignment.SubmissionStatus = submission.Status
			assignment.Score = submission.Score
		}
		assignments = append(assignments, assignment)
	}

	var pklPlacement ui.PklPlacementView
	if list := asMapSlice(doc["pklPlacements"]); len(list) > 0 {
		for _, pm := range list {
			if strVal(pm, "studentId") == dash.Student.ID {
				pklPlacement = parsePklPlacement(pm)
				break
			}
		}
		if pklPlacement.ID == "" && len(list) == 1 {
			pklPlacement = parsePklPlacement(list[0])
		}
	}

	pklLogs := make([]ui.PklLogView, 0)
	for _, lm := range asMapSlice(doc["pklAttendanceLogs"]) {
		if strVal(lm, "studentId") == dash.Student.ID {
			pklLogs = append(pklLogs, parsePklLog(lm))
		}
	}

	pklJournals := make([]ui.PklJournalView, 0)
	for _, jm := range asMapSlice(doc["pklJournals"]) {
		if strVal(jm, "studentId") == dash.Student.ID {
			pklJournals = append(pklJournals, parsePklJournal(jm))
		}
	}

	appliedJobs := map[string]bool{}
	for _, am := range asMapSlice(doc["bkkApplications"]) {
		app := parseBkkApp(am)
		if app.StudentID == dash.Student.ID {
			appliedJobs[app.JobID] = true
		}
	}

	bkkJobs := make([]ui.BkkJobView, 0)
	for _, jm := range asMapSlice(doc["bkkJobs"]) {
		job := parseBkkJob(jm)
		job.AlreadyApplied = appliedJobs[job.ID]
		bkkJobs = append(bkkJobs, job)
	}

	if placements, logs, journals, ok := s.domainStudentPkl(ctx, user, dash.Student.ID); ok {
		if len(placements) > 0 {
			pklPlacement = pklPlacementViewFromDomain(placements[0])
		}
		if len(logs) >= len(pklLogs) && len(pklLogs) > 0 {
			pklLogs = pklLogViewsFromDomain(logs)
		}
		if len(journals) >= len(pklJournals) && len(pklJournals) > 0 {
			pklJournals = pklJournalViewsFromDomain(journals)
		}
	}
	if jobs, apps, ok := s.domainStudentBkk(ctx, user, dash.Student.ID); ok {
		if len(jobs) >= len(bkkJobs) && len(bkkJobs) > 0 {
			applied := map[string]bool{}
			for _, app := range apps {
				applied[app.JobAppID] = true
			}
			bkkJobs = make([]ui.BkkJobView, 0, len(jobs))
			for _, job := range jobs {
				view := bkkJobViewFromDomain(job)
				view.AlreadyApplied = applied[view.ID]
				bkkJobs = append(bkkJobs, view)
			}
		}
	}

	expenses := make([]ui.StudentExpenseView, 0)
	totalExp := 0
	for _, em := range asMapSlice(doc["studentExpenses"]) {
		if strVal(em, "studentId") == dash.Student.ID {
			e := ui.StudentExpenseView{
				ID:          strVal(em, "id"),
				StudentID:   strVal(em, "studentId"),
				Category:    strVal(em, "category"),
				ItemTitle:   strVal(em, "itemTitle"),
				Amount:      intVal(em, "amount"),
				Date:        strVal(em, "date"),
				ReceiptNote: strVal(em, "receiptNote"),
			}
			totalExp += e.Amount
			expenses = append(expenses, e)
		}
	}

	allGraded := len(schedules) > 0
	totalScore := 0
	gradedCount := 0
	for _, sc := range schedules {
		if sc.Status != "SUBMITTED" {
			allGraded = false
		} else {
			totalScore += sc.Score
			gradedCount++
		}
	}
	avgScore := 0
	if allGraded && len(schedules) > 0 {
		avgScore = totalScore / len(schedules)
	}
	tier := "stellar"
	if avgScore >= 91 {
		tier = "stellar"
	} else if avgScore >= 81 {
		tier = "gold"
	} else if avgScore >= 71 {
		tier = "blue"
	} else {
		tier = "green"
	}

	for i := range pklJournals {
		pklJournals[i].ApprovalToken = pklApprovalToken(s.cfg.ReceiptSecret, pklJournals[i].ID)
	}

	recap := state.ComputeNilaiRapor(doc, dash.Student.ID)
	nilaiRows := make([]ui.NilaiRowView, 0, len(recap.Components))
	for _, c := range recap.Components {
		nilaiRows = append(nilaiRows, ui.NilaiRowView{Kind: c.Kind, Score: c.Score, Date: c.SubmittedAt})
	}

	return ui.StudentPortalPage{
		Shell:                  shell,
		WeeklySchedule:         s.schedulesForClass(ctx, dash.Student.ClassroomName),
		NilaiRows:              nilaiRows,
		NilaiHash:              recap.ReproHash,
		JoinCode:               state.ExamJoinCode(dash.Student.ID),
		StudentNames:           studentNames(doc),
		Tab:                    tab,
		RaporWeights:           raporWeightsView(weights),
		Student:                dash.Student,
		CbtScore:               cbtScore,
		AttendanceConductScore: attScore,
		HolisticScore:          fmt.Sprintf("%.1f", holistic),
		Invoice:                dash.Invoice,
		HasInvoice:             dash.HasInvoice,
		IsCleared:              dash.IsCleared,
		HasDispensation:        dash.HasDispensation,
		Journal:                dash.Journal,
		TeacherNotes:           strVal(jMap, "teacherNotes"),
		AiSmartNotes:           strVal(jMap, "aiSmartNotes"),
		Quiz:                   dash.Quiz,
		QuizQuestions:          dash.QuizQuestions,
		ReflectionLevel:        strVal(refMap, "understandingLevel"),
		ReflectionComplaint:    strVal(refMap, "privateComplaintText"),
		ExamQuestions:          examQs,
		ExamSchedules:          schedules,
		ActiveExamID:           activeExamID,
		ActiveExamDuration:     activeExamDuration,
		ActiveSubjectName:      activeSubjectName,
		ActiveSubjectTeacher:   activeSubjectTeacher,
		ActiveSubjectRoom:      activeSubjectRoom,
		ActiveSubjectTime:      activeSubjectTime,
		CompletedExamsCount:    completedExamsCount,
		TotalExamsCount:        len(schedules),
		ExamAverageScore:       avgScore,
		AllExamsGraded:         allGraded,
		ExamTier:               tier,
		Proctor:                proctor,
		ExamSubmitted:          examSubmitted,
		ExamScore:              examScore,
		Documents:              docs,
		Assignments:            assignments,
		TaskSubmissions:        tasks,
		PklPlacement:           pklPlacement,
		PklLogs:                pklLogs,
		PklJournals:            pklJournals,
		BkkJobs:                bkkJobs,
		Expenses:               expenses,
		TotalExpense:           totalExp,
	}
}

func (s *Server) buildParentPortal(ctx context.Context, doc map[string]any, shell ui.RoleShell, user *model.User, tab string) ui.ParentPortalPage {
	sp := s.buildStudentPortal(ctx, doc, shell, user, "dashboard", "")
	dash := s.buildStudentDashboard(ctx, doc, shell, user)

	leaves := make([]ui.ParentLeaveView, 0)
	if s.storeDB != nil && sp.Student.ID != "" {
		if rows, err := s.storeDB.ParentLeavesForStudent(ctx, sp.Student.ID); err == nil {
			for _, row := range rows {
				leaves = append(leaves, ui.ParentLeaveView{
					ID: row.ID, LeaveType: row.LeaveType, LeaveDate: row.LeaveDate,
					Note: row.Note, Status: row.Status, CreatedAt: row.CreatedAt,
				})
			}
		}
	}

	invs := make([]ui.InvoiceView, 0)
	ownInvIDs := map[string]bool{}
	for _, im := range asMapSlice(doc["invoices"]) {
		if strVal(im, "studentId") == sp.Student.ID {
			iv := parseInvoiceView(im)
			ownInvIDs[iv.ID] = true
			invs = append(invs, iv)
		}
	}

	ledger := make([]ui.LedgerEntryView, 0)
	for _, lm := range asMapSlice(doc["ledger"]) {
		entry := parseLedgerEntry(lm)
		if ownInvIDs[entry.InvoiceID] {
			ledger = append(ledger, entry)
		}
	}
	// Only switch slices when the domain read is at least as complete as the
	// blob, so a partially mapped student never hides a receipt.
	blobInvoiceCount, blobLedgerCount := len(invs), len(ledger)
	if views, ok := s.domainStudentInvoices(ctx, user, sp.Student.ID); ok && len(views) >= blobInvoiceCount {
		invs = views
	}
	if views, ok := s.domainStudentLedger(ctx, user, sp.Student.ID); ok && len(views) >= blobLedgerCount {
		ledger = views
	}

	consults := make([]ui.ConsultationView, 0)
	for _, cm := range asMapSlice(doc["careerConsultations"]) {
		if strVal(cm, "studentId") == sp.Student.ID {
			consults = append(consults, parseConsultation(cm))
		}
	}

	refLevel := sp.ReflectionLevel
	if refLevel == "" {
		refLevel = "UNDERSTOOD"
	}

	return ui.ParentPortalPage{
		Shell:                  shell,
		Tab:                    tab,
		RaporWeights:           sp.RaporWeights,
		Student:                sp.Student,
		CbtScore:               sp.CbtScore,
		AttendanceConductScore: sp.AttendanceConductScore,
		HolisticScore:          sp.HolisticScore,
		Attendance:             dash.Attendance,
		ReflectionLevel:        refLevel,
		ReflectionComplaint:    sp.ReflectionComplaint,
		Invoices:               invs,
		Ledger:                 ledger,
		Expenses:               sp.Expenses,
		TotalExpense:           sp.TotalExpense,
		Consultations:          consults,
		Leaves:                 leaves,
		Roadmap:                computeRoadmap(doc, sp.Student, invs, sp.TotalExpense),
		WeeklySchedule:         sp.WeeklySchedule,
		Children:               s.parentChildrenView(doc, user.ID),
	}
}

// studentNames lists student full names for the peer-report target picker (FR-BLY-01).
func studentNames(doc map[string]any) []string {
	out := make([]string, 0)
	for _, sm := range asMapSlice(doc["students"]) {
		if n := strVal(sm, "fullName"); n != "" {
			out = append(out, n)
		}
	}
	return out
}

// parentChildrenView lists the children linked to a parent account.
func (s *Server) parentChildrenView(doc map[string]any, parentUserID string) []ui.ChildOptionView {
	ids := state.ChildrenOfParent(doc, parentUserID)
	out := make([]ui.ChildOptionView, 0, len(ids))
	for _, id := range ids {
		name := id
		if st := findStudentMap(doc, id); st != nil {
			if n := strVal(st, "fullName"); n != "" {
				name = n
			}
		}
		out = append(out, ui.ChildOptionView{ID: id, Name: name})
	}
	return out
}

// computeRoadmap builds the data-driven cost plan (FR-FIN-17). It uses the
// official SPP/PKL/UKK tariffs and the student's level; when no SPP tariff
// exists it returns Available=false so the UI shows an empty state, never
// fabricated numbers.
func computeRoadmap(doc map[string]any, student ui.StudentView, invoices []ui.InvoiceView, toolExpenses int) ui.RoadmapView {
	spp, pkl, ukk := 0, 0, 0
	for _, tm := range asMapSlice(doc["feeTariffs"]) {
		switch strings.ToUpper(strVal(tm, "type")) {
		case "SPP":
			spp = intVal(tm, "amount")
		case "PKL":
			pkl = intVal(tm, "amount")
		case "UKK":
			ukk = intVal(tm, "amount")
		}
	}
	out := ui.RoadmapView{ToolExpenses: toolExpenses}
	if spp <= 0 {
		return out
	}
	out.Available = true
	out.SPPMonthly = spp

	level := ""
	if fields := strings.Fields(student.ClassroomName); len(fields) > 0 {
		level = strings.ToUpper(fields[0])
	}
	now := time.Now()
	month := int(now.Month())
	remaining := 0
	if month >= 7 { // semester ganjil (Jul–Dec)
		remaining = 13 - month
		if level != "XII" {
			remaining += 6 // semester genap berikutnya
		}
	} else { // semester genap (Jan–Jun)
		remaining = 7 - month
	}
	out.RemainingMonths = remaining
	out.TotalSPP = spp * remaining
	if level == "X" || level == "XI" {
		out.PKLCost = pkl
		out.UKKCost = ukk
	}
	for _, inv := range invoices {
		out.PaidSoFar += inv.PaidAmount
	}
	out.PaidSoFar += toolExpenses
	out.RemainingBalance = out.TotalSPP + out.PKLCost + out.UKKCost + toolExpenses - out.PaidSoFar
	if out.RemainingBalance < 0 {
		out.RemainingBalance = 0
	}
	return out
}

func (s *Server) buildTreasurerPortal(ctx context.Context, doc map[string]any, shell ui.RoleShell, user *model.User, tab string) ui.TreasurerPortalPage {
	students := make([]ui.StudentView, 0)
	for _, sm := range asMapSlice(doc["students"]) {
		students = append(students, parseStudentView(sm))
	}

	invoices := make([]ui.InvoiceView, 0)
	totalBilled := 0
	totalCollected := 0
	for _, im := range asMapSlice(doc["invoices"]) {
		iv := parseInvoiceView(im)
		totalBilled += iv.FinalAmount
		totalCollected += iv.PaidAmount
		invoices = append(invoices, iv)
	}
	blobInvoiceCount := len(invoices)
	if views, ok := s.domainAllInvoices(ctx, user); ok && len(views) >= blobInvoiceCount {
		invoices = views
		totalBilled, totalCollected = 0, 0
		for _, invoice := range invoices {
			totalBilled += invoice.FinalAmount
			totalCollected += invoice.PaidAmount
		}
	}
	totalArrears := totalBilled - totalCollected
	if totalArrears < 0 {
		totalArrears = 0
	}

	disps := make([]ui.DispensationView, 0)
	for _, dm := range asMapSlice(doc["dispensations"]) {
		disps = append(disps, ui.DispensationView{
			ID:            strVal(dm, "id"),
			StudentID:     strVal(dm, "studentId"),
			StudentName:   strVal(dm, "studentName"),
			ExamPeriod:    strVal(dm, "examPeriod"),
			ClearanceType: strVal(dm, "clearanceType"),
			Reason:        strVal(dm, "reasonCategory"),
			ValidUntil:    strVal(dm, "validUntil"),
			GrantedBy:     strVal(dm, "grantedBy"),
		})
	}

	ledger := make([]ui.LedgerEntryView, 0)
	for _, lm := range asMapSlice(doc["ledger"]) {
		ledger = append(ledger, parseLedgerEntry(lm))
	}
	if views, ok := s.domainAllLedger(ctx, user); ok && len(views) >= len(ledger) {
		ledger = views
	}

	revs := make([]ui.ReversalRequestView, 0)
	for _, rm := range asMapSlice(doc["reversalRequests"]) {
		revs = append(revs, parseReversalReq(rm))
	}

	tariffs := make([]ui.FeeTariffView, 0)
	for _, tm := range asMapSlice(doc["feeTariffs"]) {
		tariffs = append(tariffs, ui.FeeTariffView{
			Type:       strVal(tm, "type"),
			MajorCode:  strVal(tm, "majorCode"),
			GradeLevel: strVal(tm, "gradeLevel"),
			Amount:     intVal(tm, "amount"),
			DueDay:     intVal(tm, "dueDay"),
		})
	}

	return ui.TreasurerPortalPage{
		Shell:            shell,
		Tab:              tab,
		TotalBilled:      totalBilled,
		TotalCollected:   totalCollected,
		TotalArrears:     totalArrears,
		CollectionRate:   ui.Pct(totalCollected, totalBilled),
		Students:         students,
		Invoices:         invoices,
		Dispensations:    disps,
		Ledger:           ledger,
		ReversalRequests: revs,
		Tariffs:          tariffs,
		Recon:            buildReconView(doc, time.Now()),
	}
}

// buildReconView runs the daily ledger reconciliation for the treasurer alert.
func buildReconView(doc map[string]any, now time.Time) ui.ReconView {
	res := state.ReconcileLedger(doc, now)
	view := ui.ReconView{
		Balanced:     res.Balanced(),
		Date:         res.Date,
		InvoiceCount: res.InvoiceCount,
		LedgerCount:  res.LedgerCount,
		Issues:       make([]ui.ReconIssueView, 0, len(res.Issues)),
	}
	for _, issue := range res.Issues {
		view.Issues = append(view.Issues, ui.ReconIssueView{
			Kind: issue.Kind, InvoiceID: issue.InvoiceID, StudentName: issue.StudentName,
			Expected: issue.Expected, Actual: issue.Actual, Detail: issue.Detail,
		})
	}
	return view
}

func (s *Server) buildTeacherPortal(ctx context.Context, doc map[string]any, shell ui.RoleShell, user *model.User, tab string, selectedClassID string) ui.TeacherPortalPage {
	stdMap := findStudentMap(doc, "")
	activeStudent := parseStudentView(stdMap)
	cbtScore := intVal(stdMap, "cbtScore")

	todaySchedules := s.schedulesForToday(ctx, user.ID)
	homeroomClass := s.homeroomClassForTeacher(ctx, user.ID)
	classes := make([]ui.ClassOptionView, 0)
	seenClasses := map[string]bool{}
	if s.storeDB != nil {
		if all, err := s.storeDB.ListClassrooms(ctx); err == nil {
			for _, class := range all {
				if class.HomeroomTeacher != user.ID {
					continue
				}
				classes = append(classes, ui.ClassOptionView{ID: class.ID, Name: class.Name})
				seenClasses[class.ID] = true
			}
		}
	}
	for _, schedule := range todaySchedules {
		if schedule.ClassroomID == "" || seenClasses[schedule.ClassroomID] {
			continue
		}
		classes = append(classes, ui.ClassOptionView{ID: schedule.ClassroomID, Name: schedule.ClassName})
		seenClasses[schedule.ClassroomID] = true
	}

	if selectedClassID == "" && len(todaySchedules) > 0 {
		selectedClassID = todaySchedules[0].ClassroomID
	}
	if selectedClassID == "" && len(classes) > 0 {
		selectedClassID = classes[0].ID
	}
	activeClass := ""
	selectedSchedule := ""
	selectedSubject := ""
	for _, schedule := range todaySchedules {
		if schedule.ClassroomID != selectedClassID {
			continue
		}
		activeClass = schedule.ClassName
		selectedSchedule = schedule.ID
		selectedSubject = schedule.SubjectID
		break
	}
	for _, class := range classes {
		if class.ID == selectedClassID {
			if activeClass == "" {
				activeClass = class.Name
			}
			break
		}
	}

	journal := ui.JournalView{}
	journalNotes := ""
	journalSmartNotes := ""
	if selectedSchedule != "" && s.storeDB != nil {
		if entry, ok := s.storeDB.ClassJournalForScheduleDate(ctx, selectedSchedule, schoolDate()); ok {
			journal = ui.JournalView{
				Subject: entry.SubjectID, Topic: entry.Topic, TeacherName: entry.TeacherName,
				Summary: entry.Notes, LeaderStatus: "TERSIMPAN",
			}
			journalNotes = entry.Notes
			journalSmartNotes = entry.SmartNotes
		}
	}

	atts := make([]ui.AttendanceRowView, 0)
	if selectedClassID != "" && s.storeDB != nil {
		if roster, err := s.storeDB.ClassroomRoster(ctx, selectedClassID, schoolDate()); err == nil {
			for _, entry := range roster {
				status := entry.Status
				if status == "" {
					status = "BELUM_DICATAT"
				}
				atts = append(atts, ui.AttendanceRowView{
					ID: entry.AttendanceID, StudentID: entry.StudentAppID, StudentName: entry.FullName,
					NISN: entry.NISN, Status: status, StatusLabel: ui.StatusLabel(status),
					GateTapTime: entry.GateTapTime, VerifiedSource: entry.VerifiedSource,
				})
			}
		}
	}

	examQs := make([]ui.ExamQuestionView, 0)
	for _, qm := range asMapSlice(doc["examQuestions"]) {
		qText := strVal(qm, "questionText")
		if qText == "" {
			qText = strVal(qm, "templateContent")
			if dynVars, ok := qm["dynamicVars"].(map[string]any); ok {
				for k, v := range dynVars {
					placeholder := "{{" + k + "}}"
					qText = strings.ReplaceAll(qText, placeholder, fmt.Sprintf("%v", v))
				}
			}
		}
		tag := strVal(qm, "kdCode")
		if tag == "" {
			tag = strVal(qm, "competencyTag")
		}
		examQs = append(examQs, ui.ExamQuestionView{
			ID:             strVal(qm, "id"),
			QuestionNumber: intVal(qm, "questionNumber"),
			QuestionType:   strVal(qm, "questionType"),
			SubjectName:    strVal(qm, "subjectName"),
			KdCode:         tag,
			QuestionText:   qText,
			CorrectKey:     strVal(qm, "correctKey"),
			EssayRubric:    strVal(qm, "essayRubric"),
		})
	}
	blobQuestionCount := len(examQs)
	if questions, ok := s.domainTeacherExamQuestions(ctx, user); ok && len(questions) >= blobQuestionCount {
		examQs = examQuestionViewsFromDomain(questions)
	}

	proctors := make([]ui.ProctorSessionView, 0)
	for _, pm := range asMapSlice(doc["proctorStudents"]) {
		proctors = append(proctors, ui.ProctorSessionView{
			ID:            strVal(pm, "id"),
			StudentID:     strVal(pm, "studentId"),
			Name:          strVal(pm, "name"),
			NISN:          strVal(pm, "nisn"),
			Progress:      strVal(pm, "progress"),
			Status:        strVal(pm, "status"),
			WarnCount:     intVal(pm, "warnCount"),
			LockCount:     intVal(pm, "lockCount"),
			LastViolation: strVal(pm, "lastViolation"),
			UnlockToken:   strVal(pm, "unlockToken"),
			Emergency2h:   boolVal(pm, "hasEmergency2hTicket"),
		})
	}
	if sessions, ok := s.domainTeacherExamSessions(ctx, user); ok && len(sessions) >= len(proctors) {
		proctors = proctorViewsFromDomain(sessions)
	}

	pklLogs := make([]ui.PklLogView, 0)
	for _, lm := range asMapSlice(doc["pklAttendanceLogs"]) {
		pklLogs = append(pklLogs, parsePklLog(lm))
	}

	pklJournals := make([]ui.PklJournalView, 0)
	for _, jm := range asMapSlice(doc["pklJournals"]) {
		pklJournals = append(pklJournals, parsePklJournal(jm))
	}

	tasks := make([]ui.TaskSubmissionView, 0)
	for _, tm := range asMapSlice(doc["taskSubmissions"]) {
		tasks = append(tasks, parseTaskSubmission(tm))
	}

	submissionCounts := map[string]int{}
	for _, task := range tasks {
		if task.AssignmentID != "" {
			submissionCounts[task.AssignmentID]++
		}
	}
	assignments := make([]ui.AssignmentView, 0)
	ownedAssignments := map[string]bool{}
	for _, am := range asMapSlice(doc["assignments"]) {
		assignment := parseAssignment(am)
		if !sameTeacher(assignment.TeacherName, user.FullName) {
			continue
		}
		if selectedClassID != "" && assignment.ClassName != activeClass {
			continue
		}
		assignment.SubmissionCount = submissionCounts[assignment.ID]
		assignments = append(assignments, assignment)
		ownedAssignments[assignment.ID] = true
	}
	ownedTasks := make([]ui.TaskSubmissionView, 0)
	for _, task := range tasks {
		if ownedAssignments[task.AssignmentID] {
			ownedTasks = append(ownedTasks, task)
		}
	}
	tasks = ownedTasks

	if logs, journals, ok := s.domainTeacherPkl(ctx, user); ok {
		if len(logs) >= len(pklLogs) && len(pklLogs) > 0 {
			pklLogs = pklLogViewsFromDomain(logs)
		}
		if len(journals) >= len(pklJournals) && len(pklJournals) > 0 {
			pklJournals = pklJournalViewsFromDomain(journals)
		}
	}

	resetLogs := make([]ui.ExamResetLogView, 0)
	for _, rm := range asMapSlice(doc["examResetLogs"]) {
		resetLogs = append(resetLogs, ui.ExamResetLogView{
			ID:          strVal(rm, "id"),
			StudentID:   strVal(rm, "studentId"),
			StudentName: strVal(rm, "studentName"),
			SubjectID:   strVal(rm, "subjectId"),
			ProctorName: strVal(rm, "proctorName"),
			Reason:      strVal(rm, "reason"),
			IsBulk:      boolVal(rm, "isBulk"),
			CreatedAt:   strVal(rm, "createdAt"),
		})
	}

	return ui.TeacherPortalPage{
		Shell:            shell,
		Tab:              tab,
		HomeroomClass:    homeroomClass,
		ActiveClass:      activeClass,
		SelectedClassID:  selectedClassID,
		SelectedSchedule: selectedSchedule,
		SelectedSubject:  selectedSubject,
		Classes:          classes,
		Subjects:         s.teacherSubjectOptions(ctx, doc, user),
		TodaySchedules:   todaySchedules,
		ActiveStudent:    activeStudent,
		CbtScore:         cbtScore,
		Journal:          journal,
		TeacherNotes:     journalNotes,
		AiSmartNotes:     journalSmartNotes,
		Attendances:      atts,
		ExamQuestions:    examQs,
		ProctorStudents:  proctors,
		ExamResetLogs:    resetLogs,
		PklLogs:          pklLogs,
		PklJournals:      pklJournals,
		Assignments:      assignments,
		TaskSubmissions:  tasks,
	}
}

func sameTeacher(assignmentTeacher, current string) bool {
	a := strings.TrimSpace(assignmentTeacher)
	c := strings.TrimSpace(current)
	if a == "" || c == "" {
		return false
	}
	return a == c || strings.HasPrefix(c, a) || strings.HasPrefix(a, c)
}

func (s *Server) buildDisciplinePortal(doc map[string]any, shell ui.RoleShell, tab string) ui.DisciplinePortalPage {
	viols := make([]ui.ViolationView, 0)
	for _, vm := range asMapSlice(doc["violations"]) {
		viols = append(viols, ui.ViolationView{
			ID:               strVal(vm, "id"),
			StudentID:        strVal(vm, "studentId"),
			StudentName:      strVal(vm, "studentName"),
			ArticleCode:      strVal(vm, "articleCode"),
			ArticleTitle:     strVal(vm, "articleTitle"),
			SourceType:       strVal(vm, "sourceType"),
			PointsDeducted:   intVal(vm, "pointsDeducted"),
			Status:           strVal(vm, "status"),
			SummonLetterHash: strVal(vm, "summonLetterHash"),
			CreatedAt:        strVal(vm, "createdAt"),
		})
	}

	prs := make([]ui.PeerReportView, 0)
	now := time.Now()
	for _, pm := range asMapSlice(doc["peerReports"]) {
		createdAt, _ := time.Parse(time.RFC3339, strVal(pm, "createdAt"))
		reportID := strVal(pm, "id")
		msgs := make([]ui.PeerMessageView, 0)
		if s.storeDB != nil && reportID != "" {
			if rows, err := s.storeDB.ListPeerReportMessages(context.Background(), reportID, shell.FullName, shell.Role); err == nil {
				for _, m := range rows {
					msgs = append(msgs, ui.PeerMessageView{SenderRole: m.SenderRole, Message: m.Message, CreatedAt: m.CreatedAt})
				}
			}
		}
		prs = append(prs, ui.PeerReportView{
			ID:                   strVal(pm, "id"),
			TargetStudentName:    strVal(pm, "targetStudentName"),
			TargetStudentClass:   strVal(pm, "targetStudentClass"),
			ArticleCategory:      strVal(pm, "articleCategory"),
			Location:             strVal(pm, "location"),
			Description:          strVal(pm, "description"),
			ReporterClusterHash:  strVal(pm, "reporterClusterHash"),
			DistinctClusterCount: intVal(pm, "distinctClusterCount"),
			Status:               strVal(pm, "status"),
			CreatedAt:            strVal(pm, "createdAt"),
			SLABreached:          state.TriageBreached(strVal(pm, "articleCategory"), strVal(pm, "status"), now, createdAt),
			Messages:             msgs,
			TrackingCode:         strVal(pm, "trackingCode"),
		})
	}

	consults := make([]ui.ConsultationView, 0)
	for _, cm := range asMapSlice(doc["careerConsultations"]) {
		consults = append(consults, parseConsultation(cm))
	}

	csList := make([]ui.CounselingView, 0)
	// Counts come from real sessions only; a seed baseline here made an empty
	// school look like it had 8 recovered and 1 relapsed case.
	recovered := 0
	relapsed := 0
	active := 0
	for _, cm := range asMapSlice(doc["counselingSessions"]) {
		st := strVal(cm, "recoveryStatus")
		if st == "RECOVERED_SUCCESS" {
			recovered++
		} else if st == "RELAPSED_FAIL" {
			relapsed++
		} else {
			active++
		}
		csList = append(csList, ui.CounselingView{
			ID:                     strVal(cm, "id"),
			StudentID:              strVal(cm, "studentId"),
			StudentName:            strVal(cm, "studentName"),
			CounselorName:          strVal(cm, "counselorName"),
			IssueSummary:           strVal(cm, "issueSummary"),
			StartDate:              strVal(cm, "startMonitoringDate"),
			EndDate:                strVal(cm, "endMonitoringDate"),
			RecoveryStatus:         st,
			DailyCheckinsCompleted: intVal(cm, "dailyCheckinsCompleted"),
			Notes:                  strVal(cm, "notes"),
		})
	}

	tScore, tTrend := state.CalculateTransformationIndex(active, recovered, relapsed)

	students := make([]ui.StudentOption, 0, len(asMapSlice(doc["students"])))
	for _, item := range asMapSlice(doc["students"]) {
		students = append(students, ui.StudentOption{
			ID: strVal(item, "id"), Name: strVal(item, "fullName"), Class: strVal(item, "classroomName"),
		})
	}
	sort.Slice(students, func(i, j int) bool { return students[i].Name < students[j].Name })

	return ui.DisciplinePortalPage{
		Shell:               shell,
		Tab:                 tab,
		Students:            students,
		Violations:          viols,
		PeerReports:         prs,
		Consultations:       consults,
		CounselingSessions:  csList,
		TransformationScore: fmt.Sprintf("%.1f", tScore),
		TransformationTrend: tTrend,
		RecoveredCount:      recovered,
		ActiveCount:         active,
		LetterArchive:       buildLetterArchive(doc),
	}
}

// buildLetterArchive lists issued official letters for the discipline case archive (FR-DSC-08).
func buildLetterArchive(doc map[string]any) []ui.LetterView {
	out := make([]ui.LetterView, 0)
	for _, lm := range asMapSlice(doc["officialLetters"]) {
		out = append(out, parseLetter(lm))
	}
	return out
}

// piketClassStatus derives a classroom's radar state from the clock and the
// master schedule. It never defaults to "TERJADWAL" without checking the slot.
func piketClassStatus(startTime, endTime string, now time.Time) (string, string, string) {
	parseClock := func(value string) (int, bool) {
		parsed, err := time.Parse("15:04", strings.TrimSpace(value))
		if err != nil {
			return 0, false
		}
		return parsed.Hour()*60 + parsed.Minute(), true
	}
	start, startOK := parseClock(startTime)
	end, endOK := parseClock(endTime)
	if !startOK || !endOK {
		return "JAM TIDAK LENGKAP", "badge-neutral", "Jam mulai/selesai belum diisi di master jadwal."
	}
	nowMinute := now.Hour()*60 + now.Minute()
	switch {
	case nowMinute < start:
		return "TERJADWAL", "badge-neutral", "Belum mulai."
	case nowMinute <= end:
		return "BERLANGSUNG", "badge-teal", "Slot sedang berlangsung."
	default:
		return "SELESAI", "badge-neutral", "Slot sudah selesai."
	}
}

func (s *Server) buildPiketPortal(ctx context.Context, shell ui.RoleShell) ui.PiketPortalPage {
	todaySchedules := s.schedulesForToday(ctx, "")

	assignments := make([]ui.SubstituteAssignmentView, 0)
	assignmentBySchedule := map[string]string{}
	if s.storeDB != nil {
		if rows, err := s.storeDB.SubstituteAssignmentsForDate(ctx, schoolDate()); err == nil {
			for _, row := range rows {
				assignments = append(assignments, ui.SubstituteAssignmentView{
					ID: row.ID, ClassName: row.ClassName, Subject: row.SubjectID,
					TeacherName: row.TeacherName, OriginalTeacher: row.OriginalTeacher, Note: row.Note,
				})
				if row.ScheduleID != "" {
					assignmentBySchedule[row.ScheduleID] = row.TeacherName
				}
			}
		}
	}

	now := time.Now().In(time.FixedZone("WIB", 7*3600))
	// FR-PKT-01: the radar combines the timetable, the class journal, and the
	// clock. An ongoing slot with no matching journal entry is a potential
	// empty class, not just a time-based guess.
	doc, _ := s.loadOrSeedState(ctx)
	journal, _ := doc["classJournal"].(map[string]any)
	// A teacher's 1-click absence signal writes to piketClassrooms. Read it back
	// so the radar actually shows the emergency instead of dropping the signal.
	alertByClass := map[string]map[string]any{}
	for _, item := range asMapSlice(doc["piketClassrooms"]) {
		if strVal(item, "status") == "RED_EMPTY" {
			alertByClass[strings.ToLower(strVal(item, "name"))] = item
		}
	}
	clsList := make([]ui.PiketClassroomView, 0, len(todaySchedules))
	for _, schedule := range todaySchedules {
		status, class, note := piketClassStatus(schedule.StartTime, schedule.EndTime, now)
		if status == "BERLANGSUNG" {
			journalClass := strVal(journal, "className")
			journalSubject := strVal(journal, "subjectName")
			matches := journal != nil && journalClass != "" &&
				strings.EqualFold(journalClass, schedule.ClassName) &&
				(journalSubject == "" || strings.EqualFold(journalSubject, schedule.SubjectID))
			if matches {
				note = "Jurnal kelas terisi."
			} else {
				status, class, note = "POTENSI KOSONG", "badge-danger", "Slot berlangsung tanpa jurnal kelas."
			}
		}
		if alert, ok := alertByClass[strings.ToLower(schedule.ClassName)]; ok {
			status, class = "RED_EMPTY", "badge-danger"
			note = strVal(alert, "note")
		}
		if substitute, ok := assignmentBySchedule[schedule.ID]; ok {
			status, class, note = "DIGANTIKAN", "badge-success", "Guru pengganti: "+substitute
		}
		clsList = append(clsList, ui.PiketClassroomView{
			ID: schedule.ClassroomID, Name: schedule.ClassName, Subject: schedule.SubjectID,
			Teacher: schedule.TeacherName, Time: schedule.StartTime + "–" + schedule.EndTime,
			Room: schedule.RoomName, ScheduleID: schedule.ID, Status: status,
			StatusClass: class, Note: note,
		})
	}

	gateLogs := make([]ui.GateLogView, 0)
	teachers := make([]ui.TeacherImpactView, 0)
	if s.storeDB != nil {
		if rows, err := s.storeDB.RecentGateLogs(ctx, 50); err == nil {
			for _, row := range rows {
				gateLogs = append(gateLogs, ui.GateLogView{
					ID: row.ID, NISN: row.NISN, StudentName: row.StudentName, LogType: row.LogType,
					Reason: row.Reason, PassCode: row.PassCode, RecordedAt: row.RecordedAt,
				})
			}
		}
		if users, err := s.storeDB.ListUsers(ctx); err == nil {
			for _, account := range users {
				if account.Role != "teacher" || !account.IsActive {
					continue
				}
				teachers = append(teachers, ui.TeacherImpactView{
					ID: account.ID, TeacherName: account.FullName, NIP: account.Username,
				})
			}
		}
	}

	pending := make([]ui.PendingLeaveView, 0)
	if s.storeDB != nil {
		if rows, err := s.storeDB.PendingParentLeaves(ctx); err == nil {
			for _, row := range rows {
				pending = append(pending, ui.PendingLeaveView{
					ID: row.ID, StudentName: row.StudentName, ClassName: row.ClassName,
					LeaveType: row.LeaveType, LeaveDate: row.LeaveDate, Note: row.Note, CreatedAt: row.CreatedAt,
				})
			}
		}
	}

	return ui.PiketPortalPage{
		Shell:          shell,
		Classrooms:     clsList,
		TodaySchedules: todaySchedules,
		Assignments:    assignments,
		GateLogs:       gateLogs,
		Teachers:       teachers,
		PendingLeaves:  pending,
	}
}

func (s *Server) buildAdminTuPortal(ctx context.Context, user *model.User, doc map[string]any, shell ui.RoleShell, tab, section, query string, page int) ui.AdminTuPortalPage {
	if section != "classes" && section != "accounts" && section != "documents" && section != "profile" {
		section = "students"
	}
	if page < 1 {
		page = 1
	}
	students := make([]ui.StudentView, 0)
	for _, sm := range asMapSlice(doc["students"]) {
		students = append(students, parseStudentView(sm))
	}

	majors := make([]ui.MajorView, 0)
	for _, mm := range asMapSlice(doc["majors"]) {
		majors = append(majors, ui.MajorView{
			Code:             strVal(mm, "code"),
			Name:             strVal(mm, "name"),
			HeadOfMajor:      strVal(mm, "headOfMajor"),
			WorkshopRoom:     strVal(mm, "workshopRoom"),
			StudentCount:     intVal(mm, "studentCount"),
			DudiPartnerCount: intVal(mm, "dudiPartnerCount"),
		})
	}

	docs := make([]ui.StudentDocView, 0)
	for _, dm := range asMapSlice(doc["studentDocuments"]) {
		docs = append(docs, parseStudentDoc(dm))
	}

	letters := make([]ui.LetterView, 0)
	for _, lm := range asMapSlice(doc["officialLetters"]) {
		letters = append(letters, parseLetter(lm))
	}

	dapodik := make([]ui.DapodikLogView, 0)
	for _, dm := range asMapSlice(doc["dapodikLogs"]) {
		dapodik = append(dapodik, ui.DapodikLogView{
			ID:            strVal(dm, "id"),
			SyncTimestamp: strVal(dm, "syncTimestamp"),
			EntitySynced:  strVal(dm, "entitySynced"),
			RecordsCount:  intVal(dm, "recordsCount"),
			Status:        strVal(dm, "status"),
		})
	}

	placements := make([]ui.PklPlacementView, 0)
	for _, pm := range asMapSlice(doc["pklPlacements"]) {
		placements = append(placements, parsePklPlacement(pm))
	}

	jobs := make([]ui.BkkJobView, 0)
	for _, jm := range asMapSlice(doc["bkkJobs"]) {
		jobs = append(jobs, parseBkkJob(jm))
	}

	apps := make([]ui.BkkAppView, 0)
	for _, am := range asMapSlice(doc["bkkApplications"]) {
		apps = append(apps, parseBkkApp(am))
	}

	if rows, ok := s.domainAdminPkl(ctx, user); ok && len(rows) >= len(placements) && len(placements) > 0 {
		placements = pklPlacementViewsFromDomain(rows)
	}
	academicYears := make([]ui.AcademicYearView, 0)
	classrooms := make([]ui.ClassroomView, 0)
	schedules := make([]ui.ScheduleView, 0)
	if s.storeDB != nil {
		if years, err := s.storeDB.ListAcademicYears(ctx); err == nil {
			for _, year := range years {
				academicYears = append(academicYears, ui.AcademicYearView{
					ID: year.ID, Label: year.Label, Semester: year.Semester,
					StartDate: year.StartDate.Format("02 Jan 2006"), EndDate: year.EndDate.Format("02 Jan 2006"),
					Active: year.Active,
				})
			}
		}
		if classes, err := s.storeDB.ListClassrooms(ctx); err == nil {
			for _, class := range classes {
				classrooms = append(classrooms, ui.ClassroomView{
					ID: class.ID, Name: class.Name, GradeLevel: class.GradeLevel, MajorCode: class.MajorCode,
					MajorName: class.MajorName, HomeroomID: class.HomeroomTeacher,
					HomeroomName: class.HomeroomName, StudentCount: class.StudentCount,
				})
			}
		}
		if rows, err := s.storeDB.ListSchedules(ctx); err == nil {
			for _, schedule := range rows {
				schedules = append(schedules, scheduleViewFromStore(schedule))
			}
		}
	}

	schoolProfile := ui.SchoolProfileView{}
	if s.storeDB != nil {
		if profile, err := s.storeDB.SchoolProfile(ctx); err == nil {
			schoolProfile = ui.SchoolProfileView{
				Name: profile.Name, NPSN: profile.NPSN, LetterCode: profile.LetterCode,
				Address: profile.Address, City: profile.City, Phone: profile.Phone,
				Email: profile.Email, Website: profile.Website,
				HeadmasterName: profile.HeadmasterName, HeadmasterNIP: profile.HeadmasterNIP,
				LetterReady: profile.LetterReady(),
			}
		}
	}

	majorMasters := make([]ui.MajorView, 0)
	subjects := make([]ui.SubjectView, 0)
	if s.storeDB != nil {
		if rows, err := s.storeDB.ListMajors(ctx); err == nil {
			for _, major := range rows {
				majorMasters = append(majorMasters, ui.MajorView{ID: major.ID, Code: major.Code, Name: major.Name})
			}
		}
		if rows, err := s.storeDB.ListSubjects(ctx); err == nil {
			for _, subject := range rows {
				subjects = append(subjects, ui.SubjectView{ID: subject.ID, Code: subject.Code, Name: subject.Name})
			}
		}
	}

	rolloverYears := make([]ui.AcademicYearView, 0)
	for _, year := range academicYears {
		if !year.Active {
			rolloverYears = append(rolloverYears, year)
		}
	}
	rolloverRows := make([]ui.RolloverRowView, 0)
	rolloverReady := false
	for _, source := range classrooms {
		if source.StudentCount == 0 {
			continue
		}
		row := ui.RolloverRowView{
			ClassID: source.ID, ClassName: source.Name, GradeLevel: source.GradeLevel,
			MajorCode: source.MajorCode, StudentCount: source.StudentCount,
			Graduate: source.GradeLevel == 12,
		}
		if !row.Graduate {
			suffix := classSlotSuffix(source.Name)
			for _, target := range classrooms {
				if target.GradeLevel == source.GradeLevel+1 && target.MajorCode == source.MajorCode {
					row.Targets = append(row.Targets, target)
					if row.SuggestedTargetID == "" || (suffix != "" && classSlotSuffix(target.Name) == suffix) {
						row.SuggestedTargetID = target.ID
					}
				}
			}
		}
		rolloverRows = append(rolloverRows, row)
		if row.Graduate || len(row.Targets) > 0 {
			rolloverReady = true
		}
	}
	rolloverReady = rolloverReady && len(rolloverYears) > 0

	studentRows := make([]ui.StudentDirectoryView, 0)
	studentTotal := 0
	pageCount := 1
	if s.storeDB != nil {
		if rows, total, err := s.storeDB.StudentDirectory(ctx, query, 25, (page-1)*25); err == nil {
			studentTotal = total
			pageCount = (total + 24) / 25
			if pageCount < 1 {
				pageCount = 1
			}
			for _, row := range rows {
				studentRows = append(studentRows, ui.StudentDirectoryView{
					ID: row.ID, UserID: row.UserID, NISN: row.NISN, FullName: row.FullName,
					ClassroomName: row.ClassroomName, ClassroomID: row.ClassroomID,
					MajorCode: row.MajorCode, ParentName: row.ParentName, ParentPhone: row.ParentPhone,
					IsAlumni: row.IsAlumni, AccountActive: row.AccountActive,
				})
			}
		}
	}

	accounts := make([]ui.AccountView, 0)
	if s.storeDB != nil {
		if users, err := s.storeDB.ListUsers(ctx); err == nil {
			for _, account := range users {
				if query != "" && !strings.Contains(strings.ToLower(account.FullName+" "+account.Username+" "+account.Role), strings.ToLower(query)) {
					continue
				}
				accounts = append(accounts, ui.AccountView{
					ID:          account.ID,
					Identifier:  account.Username,
					FullName:    account.FullName,
					Role:        account.Role,
					RoleLabel:   ui.RoleLabel(account.Role),
					Phone:       account.PhoneWA,
					Active:      account.IsActive,
					IsSelf:      user != nil && user.ID == account.ID,
					TOTPEnabled: account.TOTPEnabled,
				})
			}
		}
	}

	teacherProfiles := make([]ui.TeacherProfileView, 0)
	if s.storeDB != nil {
		if profiles, err := s.storeDB.ListTeacherProfiles(ctx); err == nil {
			for _, p := range profiles {
				teacherProfiles = append(teacherProfiles, ui.TeacherProfileView{
					UserID: p.UserID, FullName: p.FullName, Identifier: p.Identifier,
					NIP: p.NIP, Phone: p.Phone, Active: p.Active,
				})
			}
		}
	}

	if jobRows, appRows, ok := s.domainAdminBkk(ctx, user); ok {
		if len(jobRows) >= len(jobs) && len(jobs) > 0 {
			jobs = make([]ui.BkkJobView, 0, len(jobRows))
			for _, job := range jobRows {
				jobs = append(jobs, bkkJobViewFromDomain(job))
			}
		}
		if len(appRows) >= len(apps) && len(apps) > 0 {
			apps = make([]ui.BkkAppView, 0, len(appRows))
			for _, app := range appRows {
				apps = append(apps, bkkAppViewFromDomain(app))
			}
		}
	}

	activeYear := false
	for _, year := range academicYears {
		if year.Active {
			activeYear = true
			break
		}
	}
	onboarding := []ui.OnboardingStep{
		{Label: "Profil sekolah & kepala sekolah", Detail: "Dipakai kop surat dan penandatangan", Done: schoolProfile.LetterReady, Href: "/admin/master-data?section=profile"},
		{Label: "Tahun ajaran aktif", Detail: "Satu periode aktif untuk seluruh portal", Done: activeYear, Href: "/admin/master-data?section=classes"},
		{Label: "Jurusan", Detail: "Minimal satu program keahlian", Done: len(majorMasters) > 0, Href: "/admin/master-data?section=classes"},
		{Label: "Mata pelajaran", Detail: "Dipakai saat menyusun jadwal", Done: len(subjects) > 0, Href: "/admin/master-data?section=classes"},
		{Label: "Kelas", Detail: "Wadah siswa dan jadwal", Done: len(classrooms) > 0, Href: "/admin/master-data?section=classes"},
		{Label: "Siswa pertama", Detail: "Siswa, akun login, dan akun wali", Done: studentTotal > 0, Href: "/admin/master-data?section=students"},
	}
	onboardingDone := true
	for _, step := range onboarding {
		if !step.Done {
			onboardingDone = false
			break
		}
	}

	raporWeights := state.RaporWeightsForYear(doc, strVal(doc, "academicYear"))

	return ui.AdminTuPortalPage{
		Shell:           shell,
		Tab:             tab,
		Section:         section,
		Query:           query,
		Page:            page,
		PageCount:       pageCount,
		StudentTotal:    studentTotal,
		StudentRows:     studentRows,
		TeacherProfiles: teacherProfiles,
		Students:        students,
		Majors:          majors,
		SchoolProfile:   schoolProfile,
		MajorMasters:    majorMasters,
		Subjects:        subjects,
		Teachers:        parseTeachers(doc),
		Documents:       docs,
		Letters:         letters,
		DapodikLogs:     dapodik,
		AcademicYear:    strVal(doc, "academicYear"),
		RaporWeights: ui.RaporWeightsView{
			CBT: raporWeights.CBT, Quiz: raporWeights.Quiz,
			Attitude: raporWeights.Attitude, Attendance: raporWeights.Attendance,
		},
		PklPlacements:  placements,
		BkkJobs:        jobs,
		BkkApps:        apps,
		Accounts:       accounts,
		AcademicYears:  academicYears,
		Classrooms:     classrooms,
		Schedules:      schedules,
		RolloverRows:   rolloverRows,
		RolloverYears:  rolloverYears,
		RolloverReady:  rolloverReady,
		Onboarding:     onboarding,
		OnboardingDone: onboardingDone,
	}
}

// classSlotSuffix strips the leading grade token so "X TKJ 1" and
// "XI TKJ 1" pair as the same class slot across school years.
func classSlotSuffix(name string) string {
	fields := strings.Fields(strings.TrimSpace(name))
	if len(fields) > 1 {
		switch fields[0] {
		case "X", "XI", "XII":
			return strings.Join(fields[1:], " ")
		}
	}
	return ""
}

func dayName(day int) string {
	names := []string{"", "Senin", "Selasa", "Rabu", "Kamis", "Jumat", "Sabtu", "Minggu"}
	if day < 1 || day > 7 {
		return "-"
	}
	return names[day]
}

func scheduleViewFromStore(schedule store.Schedule) ui.ScheduleView {
	return ui.ScheduleView{
		ID: schedule.ID, ClassroomID: schedule.ClassroomID, ClassName: schedule.ClassName, SubjectID: schedule.SubjectID,
		TeacherID: schedule.TeacherID, TeacherName: schedule.TeacherName, DayName: dayName(schedule.DayOfWeek),
		StartTime: schedule.StartTime, EndTime: schedule.EndTime, RoomName: schedule.RoomName,
	}
}

func schoolNow() time.Time {
	return time.Now().In(time.FixedZone("WIB", 7*3600))
}

func schoolDate() time.Time {
	now := schoolNow()
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
}

func schoolDayOfWeek() int {
	day := int(schoolNow().Weekday())
	if day == 0 {
		return 7
	}
	return day
}

// schedulesForClass returns the weekly timetable for one class (FR-AKD-12).
func (s *Server) schedulesForClass(ctx context.Context, className string) []ui.ScheduleView {
	if s.storeDB == nil || strings.TrimSpace(className) == "" {
		return nil
	}
	rows, err := s.storeDB.ListSchedules(ctx)
	if err != nil {
		return nil
	}
	out := make([]ui.ScheduleView, 0)
	for _, schedule := range rows {
		if !strings.EqualFold(schedule.ClassName, strings.TrimSpace(className)) {
			continue
		}
		out = append(out, scheduleViewFromStore(schedule))
	}
	return out
}

// schedulesForToday reads the Postgres schedule master. A teacher filter of ""
// returns every class for the piket board.
// teacherSubjectOptions lists exam subjects assigned to the teacher. Questions
// are labelled with the same subject name the exam schedule uses, so the CBT
// filter can match them. When no exam schedule exists yet, the teacher's own
// timetable subjects are offered instead.
func (s *Server) teacherSubjectOptions(ctx context.Context, doc map[string]any, user *model.User) []string {
	if user == nil {
		return nil
	}
	seen := map[string]bool{}
	out := make([]string, 0, 4)
	for _, item := range asMapSlice(doc["examSchedules"]) {
		subject := strings.TrimSpace(strVal(item, "subjectName"))
		if subject == "" || seen[subject] || !sameTeacher(strVal(item, "teacherName"), user.FullName) {
			continue
		}
		seen[subject] = true
		out = append(out, subject)
	}
	if s.storeDB != nil {
		if rows, err := s.storeDB.ListSchedules(ctx); err == nil {
			for _, schedule := range rows {
				if schedule.TeacherID != user.ID || strings.TrimSpace(schedule.SubjectID) == "" || seen[schedule.SubjectID] {
					continue
				}
				seen[schedule.SubjectID] = true
				out = append(out, schedule.SubjectID)
			}
		}
	}
	sort.Strings(out)
	return out
}

func (s *Server) schedulesForToday(ctx context.Context, teacherID string) []ui.ScheduleView {
	if s.storeDB == nil {
		return nil
	}
	rows, err := s.storeDB.ListSchedules(ctx)
	if err != nil {
		return nil
	}
	today := schoolDayOfWeek()
	views := make([]ui.ScheduleView, 0)
	for _, schedule := range rows {
		if schedule.DayOfWeek != today {
			continue
		}
		if teacherID != "" && schedule.TeacherID != teacherID {
			continue
		}
		views = append(views, scheduleViewFromStore(schedule))
	}
	return views
}

func (s *Server) homeroomClassForTeacher(ctx context.Context, teacherID string) string {
	if s.storeDB == nil {
		return ""
	}
	classes, err := s.storeDB.ListClassrooms(ctx)
	if err != nil {
		return ""
	}
	for _, class := range classes {
		if class.HomeroomTeacher == teacherID {
			return class.Name
		}
	}
	return ""
}

func (s *Server) buildHeadmasterPortal(ctx context.Context, doc map[string]any, shell ui.RoleShell, aiAdvice string) ui.HeadmasterPortalPage {
	disc := s.buildDisciplinePortal(doc, shell, "transformation-index")
	// FR-DSC-07: counseling notes are BK-only. The headmaster sees that a
	// session exists (oversight) but not the sensitive issue summary.
	for i := range disc.CounselingSessions {
		// FR-DSC-07: issue summary and session notes are BK clinical content.
		disc.CounselingSessions[i].IssueSummary = ""
		disc.CounselingSessions[i].Notes = ""
	}
	// §21 row "Laporan bullying: R agregat": the headmaster sees that a case
	// exists and its status, not the target identity, narrative, or BK thread.
	for i := range disc.PeerReports {
		disc.PeerReports[i].TargetStudentName = ""
		disc.PeerReports[i].Description = ""
		disc.PeerReports[i].Messages = nil
	}
	revs := make([]ui.ReversalRequestView, 0)
	for _, rm := range asMapSlice(doc["reversalRequests"]) {
		revs = append(revs, parseReversalReq(rm))
	}
	otp := strVal(doc, "activeHeadmasterOtp")
	teachers := parseTeachers(doc)
	// FR-TCH-01/02/04: compute the private impact from real data with a minimum
	// sample threshold; no ranking (order is alphabetical below).
	sampleCount := len(asMapSlice(doc["examSubmissions"])) + len(asMapSlice(doc["quizAttempts"]))
	for i := range teachers {
		res := state.ComputeTeacherImpact(state.TeacherImpactInput{
			ExamGrowthAvg:      teachers[i].CalibratedScoreGrowth,
			ExamSamples:        sampleCount,
			ConfusionDropAvg:   teachers[i].LowConfusionRate,
			ConfusionSamples:   sampleCount,
			LeaderValidation:   teachers[i].LeaderValidationRate,
			LeaderSamples:      sampleCount,
			JournalCompletePct: 0,
			SubstituteBonus:    teachers[i].SubstituteBonusPoints,
		})
		teachers[i].ImpactScore = res.Score
		teachers[i].ImpactEnough = res.Enough
	}
	// FR-TCH-02: no ranking. Order alphabetically, never by impact score.
	sort.Slice(teachers, func(i, j int) bool {
		return teachers[i].TeacherName < teachers[j].TeacherName
	})

	var lastType, lastHash, lastAt string
	if s.storeDB != nil {
		if signature, err := s.storeDB.LatestExecutiveSignature(ctx); err == nil && signature != nil {
			lastType, lastHash, lastAt = signature.DocumentType, signature.DocumentHash, signature.SignedAt
		}
	}

	recap, _ := state.PeerReportSLA(doc, time.Now())
	// FR-EXE-01: teacher KPI from the table (fallback to blob count).
	teacherCount := len(teachers)
	if s.storeDB != nil {
		if users, err := s.storeDB.ListUsers(context.Background()); err == nil {
			n := 0
			for _, u := range users {
				if u.Role == "teacher" && u.IsActive {
					n++
				}
			}
			if n > 0 {
				teacherCount = n
			}
		}
	}
	return ui.HeadmasterPortalPage{
		Shell:               shell,
		Teachers:            teachers,
		ReversalRequests:    revs,
		CounselingSessions:  disc.CounselingSessions,
		TransformationScore: disc.TransformationScore,
		TransformationTrend: disc.TransformationTrend,
		ActiveOTP:           otp,
		AiAdvice:            aiAdvice,
		LastSignatureType:   lastType,
		LastSignatureHash:   lastHash,
		LastSignatureAt:     lastAt,
		SLA:                 ui.SLARecapView{Total: recap.Total, Breached: recap.Breached, Urgent: recap.Urgent},
		TeacherCount:        teacherCount,
	}
}

func parseTeachers(doc map[string]any) []ui.TeacherImpactView {
	out := make([]ui.TeacherImpactView, 0)
	for _, tm := range asMapSlice(doc["teacherImpacts"]) {
		out = append(out, ui.TeacherImpactView{
			ID:                    strVal(tm, "id"),
			TeacherName:           strVal(tm, "teacherName"),
			NIP:                   strVal(tm, "nip"),
			Subject:               strVal(tm, "subject"),
			CalibratedScoreGrowth: floatVal(tm, "calibratedScoreGrowth"),
			LowConfusionRate:      floatVal(tm, "lowConfusionRate"),
			LeaderValidationRate:  floatVal(tm, "leaderValidationRate"),
			SubstituteBonusPoints: floatVal(tm, "substituteBonusPoints"),
			FinalImpactScore:      floatVal(tm, "finalImpactScore"),
			Notes:                 parseTeacherNotes(tm["teacherNotes"]),
		})
	}
	return out
}

func parseTeacherNotes(v any) []ui.TeacherNoteView {
	out := make([]ui.TeacherNoteView, 0)
	for _, raw := range asMapSlice(v) {
		out = append(out, ui.TeacherNoteView{
			ID: strVal(raw, "id"), Note: strVal(raw, "note"), Reviewed: boolVal(raw, "reviewed"),
		})
	}
	return out
}

func parseStudentDoc(dm map[string]any) ui.StudentDocView {
	return ui.StudentDocView{
		ID:           strVal(dm, "id"),
		StudentID:    strVal(dm, "studentId"),
		StudentName:  strVal(dm, "studentName"),
		DocType:      strVal(dm, "docType"),
		DocName:      strVal(dm, "docName"),
		FileName:     strVal(dm, "fileName"),
		BlobID:       strVal(dm, "blobId"),
		FileSizeKB:   intVal(dm, "fileSizeKb"),
		UploadedAt:   strVal(dm, "uploadedAt"),
		Status:       strVal(dm, "status"),
		RejectReason: strVal(dm, "rejectReason"),
	}
}

func parseAssignment(am map[string]any) ui.AssignmentView {
	return ui.AssignmentView{
		ID:          strVal(am, "id"),
		ClassName:   strVal(am, "className"),
		SubjectName: strVal(am, "subjectName"),
		Title:       strVal(am, "title"),
		Description: strVal(am, "description"),
		DueDate:     strVal(am, "dueDate"),
		TeacherName: strVal(am, "teacherName"),
	}
}

func parseTaskSubmission(tm map[string]any) ui.TaskSubmissionView {
	return ui.TaskSubmissionView{
		ID:           strVal(tm, "id"),
		AssignmentID: strVal(tm, "assignmentId"),
		StudentID:    strVal(tm, "studentId"),
		StudentName:  strVal(tm, "studentName"),
		SubjectName:  strVal(tm, "subjectName"),
		TaskTitle:    strVal(tm, "taskTitle"),
		FileName:     strVal(tm, "fileName"),
		BlobID:       strVal(tm, "blobId"),
		FileSizeKB:   intVal(tm, "fileSizeKb"),
		SubmittedAt:  strVal(tm, "submittedAt"),
		Status:       strVal(tm, "status"),
		Score:        intVal(tm, "score"),
	}
}

func parsePklPlacement(pm map[string]any) ui.PklPlacementView {
	return ui.PklPlacementView{
		ID:              strVal(pm, "id"),
		CompanyName:     strVal(pm, "companyName"),
		IndustrySector:  strVal(pm, "industrySector"),
		Address:         strVal(pm, "address"),
		GpsLat:          floatVal(pm, "gpsLat"),
		GpsLng:          floatVal(pm, "gpsLng"),
		RadiusMeters:    intVal(pm, "radiusMeters"),
		SupervisorName:  strVal(pm, "supervisorName"),
		SupervisorPhone: strVal(pm, "supervisorPhone"),
		SupervisorPin:   strVal(pm, "supervisorPin"),
	}
}

func parsePklLog(lm map[string]any) ui.PklLogView {
	return ui.PklLogView{
		ID:             strVal(lm, "id"),
		StudentID:      strVal(lm, "studentId"),
		StudentName:    strVal(lm, "studentName"),
		CompanyName:    strVal(lm, "companyName"),
		Timestamp:      strVal(lm, "timestamp"),
		DistanceMeters: intVal(lm, "distanceMeters"),
		GeofenceStatus: strVal(lm, "geofenceStatus"),
		ExifVerified:   boolVal(lm, "exifVerified"),
	}
}

func parsePklJournal(jm map[string]any) ui.PklJournalView {
	return ui.PklJournalView{
		ID:                 strVal(jm, "id"),
		StudentID:          strVal(jm, "studentId"),
		StudentName:        strVal(jm, "studentName"),
		PlacementID:        strVal(jm, "placementId"),
		CompanyName:        strVal(jm, "companyName"),
		Date:               strVal(jm, "date"),
		ActivityTitle:      strVal(jm, "activityTitle"),
		CompetencyLearned:  strVal(jm, "competencyLearned"),
		SupervisorApproved: boolVal(jm, "supervisorApproved"),
		TeacherApproved:    boolVal(jm, "teacherApproved"),
	}
}

func parseBkkJob(jm map[string]any) ui.BkkJobView {
	rawMajors, _ := jm["targetedMajors"].([]any)
	mStrs := make([]string, 0, len(rawMajors))
	for _, m := range rawMajors {
		if s, ok := m.(string); ok {
			mStrs = append(mStrs, s)
		}
	}
	return ui.BkkJobView{
		ID:             strVal(jm, "id"),
		CompanyName:    strVal(jm, "companyName"),
		JobTitle:       strVal(jm, "jobTitle"),
		TargetedMajors: strings.Join(mStrs, ", "),
		SalaryRange:    strVal(jm, "salaryRange"),
		DeadlineDate:   strVal(jm, "deadlineDate"),
		ApplicantCount: intVal(jm, "applicantCount"),
	}
}

func parseBkkApp(am map[string]any) ui.BkkAppView {
	return ui.BkkAppView{
		ID:          strVal(am, "id"),
		JobID:       strVal(am, "jobId"),
		JobTitle:    strVal(am, "jobTitle"),
		CompanyName: strVal(am, "companyName"),
		StudentID:   strVal(am, "studentId"),
		StudentName: strVal(am, "studentName"),
		AppliedDate: strVal(am, "appliedDate"),
		Status:      strVal(am, "status"),
	}
}

func parseLedgerEntry(lm map[string]any) ui.LedgerEntryView {
	return ui.LedgerEntryView{
		ID:               int64(intVal(lm, "id")),
		InvoiceID:        strVal(lm, "invoiceId"),
		ReceiptNumber:    strVal(lm, "receiptNumber"),
		TxType:           strVal(lm, "txType"),
		AmountDelta:      intVal(lm, "amountDelta"),
		StudentName:      strVal(lm, "studentName"),
		ActorName:        strVal(lm, "actorName"),
		PinVerified:      boolVal(lm, "treasurerPinVerified"),
		ReversalApproval: strVal(lm, "reversalApprovalId"),
		SignatureHmac:    strVal(lm, "signatureHmac"),
		CreatedAt:        strVal(lm, "createdAt"),
	}
}

func parseLetter(lm map[string]any) ui.LetterView {
	return ui.LetterView{
		ID:            strVal(lm, "id"),
		LetterNumber:  strVal(lm, "letterNumber"),
		LetterType:    strVal(lm, "letterType"),
		StudentName:   strVal(lm, "studentName"),
		Recipient:     strVal(lm, "recipient"),
		IssueDate:     strVal(lm, "issueDate"),
		SchoolName:    strVal(lm, "schoolName"),
		SchoolNPSN:    strVal(lm, "schoolNPSN"),
		SchoolAddress: strVal(lm, "schoolAddress"),
		SchoolCity:    strVal(lm, "schoolCity"),
		SchoolPhone:   strVal(lm, "schoolPhone"),
		SchoolEmail:   strVal(lm, "schoolEmail"),
		SchoolWebsite: strVal(lm, "schoolWebsite"),
		SignerName:    strVal(lm, "signerName"),
		SignerNIP:     strVal(lm, "signerNIP"),
		SignerRole:    strVal(lm, "signerRole"),
		HmacHash:      strVal(lm, "hmacHash"),
	}
}

func parseConsultation(cm map[string]any) ui.ConsultationView {
	return ui.ConsultationView{
		ID:          strVal(cm, "id"),
		StudentID:   strVal(cm, "studentId"),
		StudentName: strVal(cm, "studentName"),
		ParentName:  strVal(cm, "parentName"),
		ChosenPath:  strVal(cm, "chosenPath"),
		TopicNote:   strVal(cm, "topicNote"),
		Status:      strVal(cm, "status"),
		CreatedAt:   strVal(cm, "createdAt"),
	}
}

func parseReversalReq(rm map[string]any) ui.ReversalRequestView {
	return ui.ReversalRequestView{
		ID:              strVal(rm, "id"),
		LedgerID:        int64(intVal(rm, "ledgerId")),
		TxID:            strVal(rm, "txId"),
		CashierName:     strVal(rm, "cashierName"),
		AmountOriginal:  intVal(rm, "amountOriginal"),
		AmountCorrected: intVal(rm, "amountCorrected"),
		Reason:          strVal(rm, "reason"),
		Status:          strVal(rm, "status"),
		OtpCode:         strVal(rm, "otpCode"),
	}
}

func (s *Server) buildDeveloperDashboard(ctx context.Context, doc map[string]any, shell ui.RoleShell, tab, statusFilter string) ui.DeveloperPortalPage {
	statusFilter = strings.ToUpper(strings.TrimSpace(statusFilter))
	bugs := make([]ui.BugReportView, 0)
	total := 0
	open := 0
	investigating := 0
	resolved := 0

	for _, bm := range asMapSlice(doc["bugReports"]) {
		status := strings.ToUpper(strVal(bm, "status"))
		if status == "" {
			status = "OPEN"
		}
		sev := strings.ToLower(strVal(bm, "severity"))
		if sev == "" {
			sev = "medium"
		}
		total++
		switch status {
		case "OPEN":
			open++
		case "INVESTIGATING":
			investigating++
		case "FIXED", "RESOLVED", "CLOSED":
			resolved++
		}
		if statusFilter != "" && status != statusFilter && !(statusFilter == "RESOLVED" && (status == "FIXED" || status == "CLOSED")) {
			continue
		}

		sevClass := "badge-neutral"
		switch sev {
		case "critical":
			sevClass = "badge-danger"
		case "high", "major":
			sevClass = "badge-warning"
		case "medium":
			sevClass = "badge-teal"
		case "low", "enhancement":
			sevClass = "badge-neutral"
		}

		stClass := "badge-neutral"
		switch status {
		case "OPEN":
			stClass = "badge-danger"
		case "INVESTIGATING":
			stClass = "badge-warning"
		case "FIXED", "RESOLVED":
			stClass = "badge-success"
		case "CLOSED":
			stClass = "badge-teal"
		}

		cat := strVal(bm, "category")
		catLabel := cat
		switch cat {
		case "CBT_EXAM":
			catLabel = "Ujian & CBT"
		case "ATTENDANCE_GATE":
			catLabel = "Presensi & Gerbang"
		case "FINANCE_SPP":
			catLabel = "Keuangan & SPP"
		case "RAPOR_HOLISTIK":
			catLabel = "e-Rapor & Nilai"
		case "UI_UX":
			catLabel = "Tampilan / UI / Responsif"
		case "AUTH_ACCESS":
			catLabel = "Akun & Hak Akses"
		default:
			catLabel = "Umum / Sistem"
		}

		bugs = append(bugs, ui.BugReportView{
			ID:             strVal(bm, "id"),
			ReporterUserID: strVal(bm, "reporterUserId"),
			ReporterName:   strVal(bm, "reporterName"),
			ReporterRole:   strVal(bm, "reporterRole"),
			Category:       cat,
			CategoryLabel:  catLabel,
			Title:          strVal(bm, "title"),
			Description:    strVal(bm, "description"),
			PageURL:        strVal(bm, "pageUrl"),
			Severity:       strings.ToUpper(sev),
			SeverityClass:  sevClass,
			Status:         status,
			StatusClass:    stClass,
			DeveloperNotes: strVal(bm, "developerNotes"),
			CreatedAt:      strVal(bm, "createdAt"),
		})
	}

	resets := make([]ui.ExamResetLogView, 0)
	for _, rm := range asMapSlice(doc["examResetLogs"]) {
		resets = append(resets, ui.ExamResetLogView{
			ID:          strVal(rm, "id"),
			StudentID:   strVal(rm, "studentId"),
			StudentName: strVal(rm, "studentName"),
			SubjectID:   strVal(rm, "subjectId"),
			ProctorName: strVal(rm, "proctorName"),
			Reason:      strVal(rm, "reason"),
			IsBulk:      boolVal(rm, "isBulk"),
			CreatedAt:   strVal(rm, "createdAt"),
		})
	}

	env := s.cfg.Env
	if env == "" {
		env = "development"
	}
	page := ui.DeveloperPortalPage{
		Shell:             shell,
		Tab:               tab,
		BugStatusFilter:   statusFilter,
		TotalBugs:         total,
		OpenBugs:          open,
		InvestigatingBugs: investigating,
		ResolvedBugs:      resolved,
		BugReports:        bugs,
		ExamResetLogs:     resets,
		Env:               env,
	}
	if tab == "system" {
		page.CheckedAt = time.Now().Format("02 Jan 2006 15:04 WIB")
		checkCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
		defer cancel()
		page.DatabaseOK = s.storeDB == nil || s.storeDB.Ping(checkCtx) == nil
		page.RedisOK = s.cache == nil || s.cache.Ping(checkCtx) == nil
	}
	return page
}

func (s *Server) buildContactPage(shell ui.RoleShell, reporterName, reporterEmail, reporterRole, refererURL, successMsg, errorMsg string) ui.ContactPage {
	return ui.ContactPage{
		Shell:         shell,
		ReporterName:  reporterName,
		ReporterEmail: reporterEmail,
		ReporterRole:  reporterRole,
		RefererURL:    refererURL,
		SuccessMsg:    successMsg,
		ErrorMsg:      errorMsg,
	}
}

// applyExamShuffle gives each student their own question order and relabels the
// options A.. so a shared screenshot ("nomor 5 = B") does not transfer. Scoring
// maps the clicked label back with state.MapShuffledAnswer.
func applyExamShuffle(seed string, questions []ui.ExamQuestionView) []ui.ExamQuestionView {
	if len(questions) == 0 {
		return questions
	}
	order := state.Permutation(seed, "soal", len(questions))
	out := make([]ui.ExamQuestionView, 0, len(questions))
	for _, index := range order {
		question := questions[index]
		if seed != "" && len(question.Options) > 1 {
			keys := make([]string, 0, len(question.Options))
			textByKey := make(map[string]string, len(question.Options))
			for _, option := range question.Options {
				keys = append(keys, option.Key)
				textByKey[option.Key] = option.Text
			}
			shuffled := state.ShuffledOptionKeys(seed, question.ID, keys)
			options := make([]ui.QuizOptionView, 0, len(shuffled))
			for position, key := range shuffled {
				options = append(options, ui.QuizOptionView{
					Key:  string(rune('A' + position)),
					Text: textByKey[key],
				})
			}
			question.Options = options
		}
		out = append(out, question)
	}
	for position := range out {
		out[position].DisplayNumber = position + 1
	}
	return out
}

// selectActiveExam picks the exam shown in the kiosk. An explicit ?subject=
// (the schedule ID in the lobby link) wins, but only while that schedule is
// READY; a WAITING or SUBMITTED id must never open a paper, so anything else
// falls back to the first READY schedule.
func selectActiveExam(schedules []ui.ExamScheduleView, requestedID string) (active ui.ExamScheduleView, hasReady bool, completed int) {
	for _, sc := range schedules {
		if sc.Status == "SUBMITTED" {
			completed++
		}
	}
	for _, sc := range schedules {
		if sc.Status != "READY" {
			continue
		}
		if !hasReady {
			active, hasReady = sc, true
		}
		if requestedID != "" && sc.ID == requestedID {
			return sc, true, completed
		}
	}
	return active, hasReady, completed
}

// buildExamSchedules renders the school's exam schedule rows for the student
// lobby. Status and score come from server data; nothing is invented when the
// school has not published a schedule yet.
func buildExamSchedules(doc map[string]any, submittedScores map[string]int) []ui.ExamScheduleView {
	schedules := make([]ui.ExamScheduleView, 0, len(asMapSlice(doc["examSchedules"])))
	for _, item := range asMapSlice(doc["examSchedules"]) {
		id := strVal(item, "id")
		if id == "" {
			continue
		}
		status := strVal(item, "status")
		badge := strVal(item, "statusBadge")
		class := strVal(item, "badgeClass")
		score := 0
		actionURL := ""
		if sc, done := submittedScores[id]; done {
			status, badge, class, score = "SUBMITTED", "Selesai", "badge-teal", sc
		} else if status == "READY" {
			actionURL = "/student/exam-kiosk?subject=" + url.QueryEscape(id)
			if badge == "" {
				badge = "Bisa Dikerjakan"
			}
			if class == "" {
				class = "badge-success"
			}
		}
		schedules = append(schedules, ui.ExamScheduleView{
			ID:            id,
			SubjectName:   strVal(item, "subjectName"),
			TeacherName:   strVal(item, "teacherName"),
			DateLabel:     strVal(item, "dateLabel"),
			TimeSlot:      strVal(item, "timeSlot"),
			DurationMin:   intVal(item, "durationMin"),
			QuestionCount: intVal(item, "questionCount"),
			Room:          strVal(item, "room"),
			SessionNumber: intVal(item, "sessionNumber"),
			Status:        status,
			StatusBadge:   badge,
			BadgeClass:    class,
			Score:         score,
			ActionURL:     actionURL,
			Note:          strVal(item, "note"),
		})
	}
	return schedules
}
