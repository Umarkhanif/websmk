package httpapi

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net/http"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/a-h/templ"

	"wesmk/internal/auth"
	"wesmk/internal/model"
	"wesmk/internal/state"
	"wesmk/internal/store"
	"wesmk/internal/ui"
	"wesmk/internal/ui/assets"
	"wesmk/internal/ui/layout"
	"wesmk/internal/ui/pages"
)

func (s *Server) registerUIRoutes() {
	s.mux.HandleFunc("GET /ui-assets/", s.handleUIAsset)
	s.mux.HandleFunc("GET /favicon.ico", s.handleFavicon)

	// Auth & Demo Switcher
	s.mux.HandleFunc("GET /login", s.handleLoginPage)
	s.mux.HandleFunc("POST /login", s.handleLoginForm)
	s.mux.HandleFunc("GET /login/mfa", s.handleMFAPage)
	s.mux.HandleFunc("POST /login/mfa", s.handleMFAVerifyForm)
	s.mux.HandleFunc("POST /login/mfa/cancel", s.handleMFACancelForm)
	s.mux.HandleFunc("GET /security", s.handleSecurityPage)
	s.mux.HandleFunc("POST /security/password", s.handleSecurityPasswordForm)
	s.mux.HandleFunc("POST /security/whatsapp/consent", s.handleWAConsentForm)
	s.mux.HandleFunc("POST /security/whatsapp/handshake/start", s.handleWAHandshakeStartForm)
	s.mux.HandleFunc("POST /security/whatsapp/handshake/verify", s.handleWAHandshakeVerifyForm)
	s.mux.HandleFunc("POST /security/totp/start", s.handleTOTPStartForm)
	s.mux.HandleFunc("POST /security/totp/confirm", s.handleTOTPConfirmForm)
	s.mux.HandleFunc("POST /security/totp/disable", s.handleTOTPDisableForm)
	s.mux.HandleFunc("POST /security/recovery/regenerate", s.handleRecoveryRegenerateForm)
	s.mux.HandleFunc("GET /forgot-password", s.handleForgotPasswordPage)
	s.mux.HandleFunc("POST /forgot-password", s.handleForgotPasswordForm)
	s.mux.HandleFunc("POST /reset-password", s.handleResetPasswordForm)
	s.mux.HandleFunc("POST /login/magic", s.handleMagicLinkForm)
	s.mux.HandleFunc("GET /login/magic/{token}", s.handleMagicLinkConfirmUI)
	s.mux.HandleFunc("POST /login/magic/{token}", s.handleMagicLinkConsumeUI)
	s.mux.HandleFunc("POST /logout", s.handleLogoutForm)
	s.mux.HandleFunc("POST /state/reset", s.handleResetStateForm)

	// Public Verify & DUDI Supervisor
	s.mux.HandleFunc("GET /verify", s.handlePublicVerifyPage)
	s.mux.HandleFunc("GET /verify/{hash}", s.handlePublicVerifyPage)
	s.mux.HandleFunc("GET /pkl/approve/{token}", s.handlePublicDudiPage)
	s.mux.HandleFunc("POST /verify/dudi-approve", s.handlePublicDudiApprove)

	// Student Routes
	s.mux.HandleFunc("GET /student", s.handleStudentRedirect)
	s.mux.HandleFunc("GET /student/{tab}", s.handleStudentPage)
	s.mux.HandleFunc("POST /student/leader-validation", s.handleStudentLeaderValidation)
	s.mux.HandleFunc("POST /student/quiz", s.handleStudentQuizForm)
	s.mux.HandleFunc("POST /student/quiz/start", s.handleStudentQuizStartForm)
	s.mux.HandleFunc("POST /student/exam/draft", s.handleStudentExamDraftForm)
	s.mux.HandleFunc("POST /student/exam/heartbeat", s.handleStudentExamHeartbeatForm)
	s.mux.HandleFunc("POST /student/reflection", s.handleStudentReflectionForm)
	s.mux.HandleFunc("POST /student/peer-report", s.handleStudentPeerReportForm)
	s.mux.HandleFunc("POST /student/proctor-status", s.handleStudentProctorStatusForm)
	s.mux.HandleFunc("POST /student/exam", s.handleStudentExamForm)
	s.mux.HandleFunc("GET /document/{blobID}", s.handleDocumentFile)
	s.mux.HandleFunc("GET /receipts/{id}/pdf", s.handleReceiptPDF)
	s.mux.HandleFunc("GET /letters/{id}/pdf", s.handleLetterPDF)
	s.mux.HandleFunc("POST /student/task/submit", s.handleStudentTaskSubmitForm)
	s.mux.HandleFunc("POST /student/pkl/checkin", s.handleStudentPklCheckinForm)
	s.mux.HandleFunc("POST /student/pkl/journal", s.handleStudentPklJournalForm)
	s.mux.HandleFunc("POST /student/bmw", s.handleStudentBmwForm)
	s.mux.HandleFunc("POST /student/bkk/apply", s.handleStudentBkkApplyForm)
	s.mux.HandleFunc("POST /student/expense/add", s.handleStudentExpenseAddForm)

	// Parent Routes
	s.mux.HandleFunc("GET /parent", s.handleParentRedirect)
	s.mux.HandleFunc("GET /parent/{tab}", s.handleParentPage)
	s.mux.HandleFunc("POST /parent/consultation", s.handleParentConsultationForm)
	s.mux.HandleFunc("POST /parent/leave", s.handleParentLeaveForm)

	// Treasurer Routes
	s.mux.HandleFunc("GET /treasurer", s.handleTreasurerRedirect)
	s.mux.HandleFunc("GET /treasurer/{tab}", s.handleTreasurerPage)
	s.mux.HandleFunc("POST /treasurer/scholarship", s.handleTreasurerScholarshipForm)
	s.mux.HandleFunc("POST /treasurer/tariff", s.handleTreasurerTariffForm)
	s.mux.HandleFunc("POST /treasurer/invoices/generate", s.handleTreasurerGenerateInvoicesForm)
	s.mux.HandleFunc("POST /treasurer/wa-reminder", s.handleTreasurerWaReminderForm)
	s.mux.HandleFunc("POST /treasurer/cash-payment", s.handleTreasurerCashPaymentForm)
	s.mux.HandleFunc("POST /treasurer/dispensation", s.handleTreasurerDispensationForm)
	s.mux.HandleFunc("POST /treasurer/reversal", s.handleTreasurerReversalForm)
	s.mux.HandleFunc("GET /treasurer/export/cash.csv", s.handleFinanceExportCashCSV)
	s.mux.HandleFunc("GET /treasurer/export/arrears.csv", s.handleFinanceExportArrearsCSV)

	// Teacher Routes
	s.mux.HandleFunc("GET /teacher", s.handleTeacherRedirect)
	s.mux.HandleFunc("GET /teacher/{tab}", s.handleTeacherPage)
	s.mux.HandleFunc("GET /teacher/exam-control/proctor", s.handleTeacherProctorFragment)
	s.mux.HandleFunc("POST /teacher/resit-schedule", s.handleTeacherResitForm)
	s.mux.HandleFunc("POST /teacher/impact-note", s.handleTeacherImpactNoteForm)
	s.mux.HandleFunc("POST /teacher/attitude-survey", s.handleTeacherAttitudeSurveyForm)
	s.mux.HandleFunc("POST /teacher/essay-draft", s.handleTeacherEssayDraftForm)
	s.mux.HandleFunc("POST /teacher/journal/approve", s.handleTeacherJournalApproveForm)
	s.mux.HandleFunc("POST /headmaster/impact-note/review", s.handleHeadmasterImpactReviewForm)
	s.mux.HandleFunc("POST /teacher/alert-piket", s.handleTeacherAlertPiketForm)
	s.mux.HandleFunc("POST /teacher/journal", s.handleTeacherJournalForm)
	s.mux.HandleFunc("POST /teacher/task/grade", s.handleTeacherTaskGradeForm)
	s.mux.HandleFunc("POST /teacher/assignment/create", s.handleTeacherCreateAssignmentForm)
	s.mux.HandleFunc("POST /teacher/attendance/toggle", s.handleTeacherToggleAlpaForm)
	s.mux.HandleFunc("POST /teacher/question/add", s.handleTeacherAddQuestionForm)
	s.mux.HandleFunc("POST /teacher/question/delete", s.handleTeacherDeleteQuestionForm)
	s.mux.HandleFunc("POST /teacher/proctor/unlock", s.handleTeacherProctorUnlockForm)
	s.mux.HandleFunc("POST /teacher/proctor/mass-unlock", s.handleTeacherProctorMassUnlockForm)
	s.mux.HandleFunc("POST /teacher/proctor/emergency-ticket", s.handleTeacherEmergencyTicketForm)
	s.mux.HandleFunc("POST /teacher/proctor/reset-exam", s.handleTeacherProctorResetExamForm)
	s.mux.HandleFunc("POST /teacher/proctor/bulk-reset", s.handleTeacherProctorBulkResetForm)
	s.mux.HandleFunc("POST /teacher/essay/grade", s.handleTeacherEssayGradeForm)
	s.mux.HandleFunc("POST /teacher/homeroom/attitude", s.handleTeacherHomeroomAttitudeForm)
	s.mux.HandleFunc("POST /teacher/pkl/bulk-approve", s.handleTeacherBulkApprovePklForm)

	// Discipline Routes
	s.mux.HandleFunc("GET /discipline", s.handleDisciplineRedirect)
	s.mux.HandleFunc("GET /discipline/{tab}", s.handleDisciplinePage)
	s.mux.HandleFunc("POST /discipline/violation/add", s.handleDisciplineAddViolationForm)
	s.mux.HandleFunc("POST /discipline/violation/summon", s.handleDisciplineSummonForm)
	s.mux.HandleFunc("POST /discipline/peer-report/resolve", s.handleDisciplineResolvePeerForm)
	s.mux.HandleFunc("POST /discipline/peer-message", s.handleDisciplinePeerMessageForm)
	s.mux.HandleFunc("POST /verify/peer-message", s.handlePublicPeerMessageForm)
	s.mux.HandleFunc("POST /discipline/consultation/schedule", s.handleDisciplineScheduleConsultForm)
	s.mux.HandleFunc("POST /discipline/counseling/update", s.handleDisciplineCounselingUpdateForm)
	s.mux.HandleFunc("POST /discipline/counseling/create", s.handleDisciplineCounselingCreateForm)

	// Piket Routes
	s.mux.HandleFunc("GET /piket", s.handlePiketRedirect)
	s.mux.HandleFunc("GET /piket/{tab}", s.handlePiketPage)
	s.mux.HandleFunc("POST /piket/assign-inval", s.handlePiketAssignInvalForm)
	s.mux.HandleFunc("POST /piket/gate-log", s.handlePiketGateLogForm)
	s.mux.HandleFunc("POST /piket/leave/decision", s.handlePiketLeaveDecisionForm)

	// Admin TU Routes
	s.mux.HandleFunc("GET /admin", s.handleAdminRedirect)
	s.mux.HandleFunc("GET /admin/erapor/export.csv", s.handleAdminExportCSV)
	s.mux.HandleFunc("POST /admin/erapor/import", s.handleAdminImportGradesXLSX)
	s.mux.HandleFunc("POST /admin/dapodik/import", s.handleAdminImportDapodikForm)
	s.mux.HandleFunc("GET /admin/attendance/export.csv", s.handleAdminAttendanceExportCSV)
	s.mux.HandleFunc("GET /admin/rapor/{studentID}", s.handleRaporPage)
	s.mux.HandleFunc("POST /admin/rapor/weights", s.handleAdminRaporWeightsForm)
	s.mux.HandleFunc("GET /admin/{tab}", s.handleAdminPage)
	s.mux.HandleFunc("POST /admin/document/verify", s.handleAdminVerifyDocForm)
	s.mux.HandleFunc("POST /admin/student/add", s.handleAdminAddStudentForm)
	s.mux.HandleFunc("POST /admin/student/update", s.handleAdminUpdateStudentForm)
	s.mux.HandleFunc("POST /admin/student/status", s.handleAdminStudentStatusForm)
	s.mux.HandleFunc("POST /admin/teacher/create", s.handleAdminCreateTeacherForm)
	s.mux.HandleFunc("POST /admin/teacher/update", s.handleAdminUpdateTeacherForm)
	s.mux.HandleFunc("POST /admin/master/academic-year", s.handleAdminCreateAcademicYearForm)
	s.mux.HandleFunc("POST /admin/master/academic-year/activate", s.handleAdminActivateAcademicYearForm)
	s.mux.HandleFunc("POST /admin/master/rollover", s.handleAdminRolloverForm)
	s.mux.HandleFunc("POST /admin/master/classroom", s.handleAdminCreateClassroomForm)
	s.mux.HandleFunc("POST /admin/master/classroom/update", s.handleAdminUpdateClassroomForm)
	s.mux.HandleFunc("POST /admin/master/classroom/delete", s.handleAdminDeleteClassroomForm)
	s.mux.HandleFunc("POST /admin/master/schedule", s.handleAdminCreateScheduleForm)
	s.mux.HandleFunc("POST /admin/master/schedule/update", s.handleAdminUpdateScheduleForm)
	s.mux.HandleFunc("POST /admin/master/schedule/delete", s.handleAdminDeleteScheduleForm)
	s.mux.HandleFunc("POST /admin/school-profile", s.handleAdminSchoolProfileForm)
	s.mux.HandleFunc("POST /admin/master/major", s.handleAdminCreateMajorForm)
	s.mux.HandleFunc("POST /admin/master/major/update", s.handleAdminUpdateMajorForm)
	s.mux.HandleFunc("POST /admin/master/major/delete", s.handleAdminDeleteMajorForm)
	s.mux.HandleFunc("POST /admin/master/subject", s.handleAdminCreateSubjectForm)
	s.mux.HandleFunc("POST /admin/master/subject/update", s.handleAdminUpdateSubjectForm)
	s.mux.HandleFunc("POST /admin/master/subject/delete", s.handleAdminDeleteSubjectForm)
	s.mux.HandleFunc("POST /admin/dapodik/sync", s.handleAdminDapodikSyncForm)
	s.mux.HandleFunc("POST /admin/letter/create", s.handleAdminCreateLetterForm)
	s.mux.HandleFunc("POST /admin/pkl/add", s.handleAdminAddPklForm)
	s.mux.HandleFunc("POST /admin/bkk/add", s.handleAdminAddBkkForm)
	s.mux.HandleFunc("POST /admin/account/create", s.handleAdminCreateAccountForm)
	s.mux.HandleFunc("POST /admin/students/import", s.handleAdminImportStudentsForm)
	s.mux.HandleFunc("POST /admin/account/password", s.handleAdminResetPasswordForm)
	s.mux.HandleFunc("POST /admin/account/mfa-reset", s.handleAdminResetMFAForm)
	s.mux.HandleFunc("POST /admin/account/status", s.handleAdminAccountStatusForm)
	s.mux.HandleFunc("POST /admin/account/revoke", s.handleAdminRevokeSessionsForm)
	s.mux.HandleFunc("POST /admin/account/role", s.handleAdminRoleForm)

	// Headmaster Routes
	s.mux.HandleFunc("GET /headmaster", s.handleHeadmasterRedirect)
	s.mux.HandleFunc("GET /headmaster/{tab}", s.handleHeadmasterPage)
	s.mux.HandleFunc("POST /headmaster/esign", s.handleHeadmasterESignForm)
	s.mux.HandleFunc("POST /headmaster/otp", s.handleHeadmasterOTPForm)
	s.mux.HandleFunc("POST /headmaster/ai-advisor", s.handleHeadmasterAIAdvisorForm)

	// Developer Routes
	s.mux.HandleFunc("GET /developer", s.handleDeveloperRedirect)
	s.mux.HandleFunc("GET /developer/{tab}", s.handleDeveloperPage)
	s.mux.HandleFunc("POST /developer/bugs/update-status", s.handleDeveloperBugStatusForm)

	// Contact & Bug Report Routes
	s.mux.HandleFunc("GET /privacy", s.handlePrivacyPage)
	s.mux.HandleFunc("GET /terms", s.handleTermsPage)
	s.mux.HandleFunc("GET /contact", s.handleContactPage)
	s.mux.HandleFunc("GET /program/{code}", s.handleProgramPage)
	s.mux.HandleFunc("GET /nilai/{slug}", s.handleNilaiPage)
	s.mux.HandleFunc("GET /mitra", s.handlePublicListPage("mitra"))
	s.mux.HandleFunc("GET /ekstrakurikuler", s.handlePublicListPage("eskul"))
	s.mux.HandleFunc("POST /contact/report-bug", s.handleContactReportBugForm)

	// Root entrypoint
	s.mux.HandleFunc("/", s.handleRootUI)
	s.mux.HandleFunc("GET /audit", s.handleAuditPage)
	s.mux.HandleFunc("GET /inbox", s.handleInboxPage)
}

// roleTabExists reports whether tab is a real navigation target inside the
// role's own portal. Cross-portal links such as /inbox and /audit are excluded,
// so an unknown /teacher/... URL renders the 404 page instead of an empty shell.
func roleTabExists(role, tab string) bool {
	prefix := map[string]string{
		"student": "/student/", "parent": "/parent/", "treasurer": "/treasurer/",
		"teacher": "/teacher/", "discipline": "/discipline/", "admin_tu": "/admin/",
		"developer": "/developer/", "piket": "/piket/", "headmaster": "/headmaster/",
	}[role]
	if prefix == "" {
		return true
	}
	for _, item := range ui.NavFor(role) {
		if item.ID == tab && strings.HasPrefix(item.Href, prefix) {
			return true
		}
	}
	return false
}

func renderInternalError(w http.ResponseWriter, _ *http.Request) {
	http.Error(w, "Terjadi kesalahan pada server.", http.StatusInternalServerError)
}

func renderComponent(w http.ResponseWriter, r *http.Request, status int, comp templ.Component) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_ = comp.Render(r.Context(), w)
}

func redirectWithFlash(w http.ResponseWriter, r *http.Request, targetPath, msg, kind string) {
	u := targetPath
	sep := "?"
	if strings.Contains(u, "?") {
		sep = "&"
	}
	if msg != "" {
		u += sep + "flash=" + url.QueryEscape(msg) + "&kind=" + url.QueryEscape(kind)
	}
	webRedirect(w, r, u)
}

// webRedirect keeps a plain browser POST a normal 303, while an htmx request
// asks the client to navigate instead of swapping a full page into a fragment
// target (for example when a session expires or a mutation is rejected).
func webRedirect(w http.ResponseWriter, r *http.Request, target string) {
	if r.Header.Get("HX-Request") == "true" {
		w.Header().Set("HX-Redirect", target)
		w.WriteHeader(http.StatusNoContent)
		return
	}
	http.Redirect(w, r, target, http.StatusSeeOther)
}

func requireWebRole(w http.ResponseWriter, r *http.Request, roles ...string) (requestAuth, bool) {
	authVal, ok := currentAuth(r)
	if !ok {
		webRedirect(w, r, "/login")
		return requestAuth{}, false
	}
	for _, role := range roles {
		if authVal.user.Role == role {
			return authVal, true
		}
	}
	webRedirect(w, r, ui.RoleHome(authVal.user.Role))
	return requestAuth{}, false
}

func (s *Server) handleUIAsset(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, "/ui-assets/")
	switch name {
	case "htmx.min.js":
		name = "vendor/htmx.min.js"
		w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
	case "alpine.min.js":
		name = "vendor/alpine.min.js"
		w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
	case "app.js":
		w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache, must-revalidate")
	case "app.css":
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache, must-revalidate")
	case "landing.css":
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache, must-revalidate")
	case "favicon.svg":
		w.Header().Set("Content-Type", "image/svg+xml")
	case "manifest.webmanifest":
		w.Header().Set("Content-Type", "application/manifest+json; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache, must-revalidate")
	case "icon-192.png", "icon-512.png", "apple-touch-icon.png":
		w.Header().Set("Content-Type", "image/png")
	default:
		if strings.HasPrefix(name, "images/") {
			switch filepath.Ext(name) {
			case ".jpg":
				w.Header().Set("Content-Type", "image/jpeg")
				break
			case ".png":
				w.Header().Set("Content-Type", "image/png")
				break
			}
			if w.Header().Get("Content-Type") != "" {
				break
			}
		}
		if strings.HasPrefix(name, "fonts/") && filepath.Ext(name) == ".woff2" {
			w.Header().Set("Content-Type", "font/woff2")
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
			break
		}
		http.NotFound(w, r)
		return
	}
	data, err := fs.ReadFile(assets.Files, name)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	if name != "app.js" && name != "app.css" && name != "landing.css" && name != "manifest.webmanifest" && !strings.HasPrefix(name, "fonts/") {
		w.Header().Set("Cache-Control", "public, max-age=3600")
	}
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

func (s *Server) handleFavicon(w http.ResponseWriter, r *http.Request) {
	data, err := fs.ReadFile(assets.Files, "favicon.svg")
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "image/svg+xml")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

func (s *Server) handleRootUI(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		s.renderNotFoundUI(w, r)
		return
	}
	if authVal, ok := currentAuth(r); ok {
		http.Redirect(w, r, ui.RoleHome(authVal.user.Role), http.StatusFound)
		return
	}
	s.renderHomePage(w, r)
}

// renderNotFoundUI keeps an unknown page inside the school's identity instead
// of a bare "404 page not found" text response.
func (s *Server) renderNotFoundUI(w http.ResponseWriter, r *http.Request) {
	home := "/"
	if authVal, ok := currentAuth(r); ok {
		home = ui.RoleHome(authVal.user.Role)
	}
	renderComponent(w, r, http.StatusNotFound, pages.NotFound(ui.NotFoundPage{
		Path:     r.URL.Path,
		HomeHref: home,
	}))
}

// texarMajorPhotos maps each concentration to its landing/detail workshop
// photo (frame of the official profile video, ?v= busts the image cache).
var texarMajorPhotos = map[string]struct{ src, alt string }{
	"TKRO": {"/ui-assets/images/texar-tkro-card.jpg?v=20261216r", "Siswa Teknik Kendaraan Ringan Otomotif melakukan scanning mobil dengan diagnostic tool di bengkel SMKS Texar Karawang"},
	"TBO":  {"/ui-assets/images/texar-tbo-card.jpg?v=20261216r", "Tangan siswa Teknik Bodi Otomotif mengaduk bahan dempul bodi mobil di bengkel SMKS Texar Karawang"},
	"RPL":  {"/ui-assets/images/texar-rpl-card.jpg?v=20261216r", "Layar komputer berisi kode program dan keyboard di laboratorium Rekayasa Perangkat Lunak SMKS Texar Karawang"},
	"TMI":  {"/ui-assets/images/texar-tmi-card.jpg?v=20261216r", "Siswa Teknik Mekanik Industri mengelas di bengkel mesin SMKS Texar Karawang"},
	"TM":   {"/ui-assets/images/texar-mekatronika-card.jpg?v=20261216r", "Lengan robot pada trainer laboratorium Mekatronika SMKS Texar Karawang"},
}

// texarMajorPages is the public catalogue behind /program/{code}: what the
// concentration teaches, its per-level syllabus outline, and example career
// fields. Syllabus/careers are programme-level outlines, not a timetable.
var texarMajorPages = map[string]ui.MajorPage{
	"TKRO": {
		Code: "TKRO", Name: "Teknik Kendaraan Ringan Otomotif", Room: "Bengkel Teknik Kendaraan Ringan",
		Photo: "/ui-assets/images/texar-tkro-wide.jpg", PhotoAlt: "Siswa Teknik Kendaraan Ringan Otomotif melakukan scanning mobil dengan diagnostic tool di bengkel SMKS Texar Karawang",
		Description: "Belajar perawatan dan perbaikan kendaraan ringan: mesin, sistem pemindahan tenaga, kelistrikan bodi, dan diagnosa kerusakan dengan alat ukur serta diagnostic tool, dikerjakan langsung pada kendaraan di bengkel sekolah.",
		Syllabus: []ui.MajorLevel{
			{Title: "Kelas X — Dasar otomotif", Items: []string{"Dasar otomotif dan keselamatan kerja bengkel", "Perawatan mesin berkala", "Sistem kelistrikan dasar kendaraan", "Kerja bangku dan penggunaan alat ukur"}},
			{Title: "Kelas XI — Spesialisasi", Items: []string{"Tune-up dan diagnosa injeksi elektronik dengan scanner", "Sistem rem, suspensi, dan kemudi", "Transmisi manual dan otomatis", "Perawatan AC kendaraan"}},
			{Title: "Kelas XII — Industri", Items: []string{"Perbaikan mesin dan overhaul", "Diagnosa kerusakan lanjutan", "PKL di bengkel dan industri otomotif", "Uji kompetensi keahlian"}},
		},
		Careers: []string{"Teknisi kendaraan di bengkel resmi dan umum", "Teknisi diagnostik dan tune-up", "Teknisi kelistrikan kendaraan", "Montir industri otomotif", "Wirausaha jasa bengkel dan perawatan kendaraan"},
	},
	"TBO": {
		Code: "TBO", Name: "Teknik Bodi Otomotif", Room: "Bengkel Teknik Bodi Otomotif",
		Photo: "/ui-assets/images/texar-tbo-wide.jpg", PhotoAlt: "Tangan siswa Teknik Bodi Otomotif mengaduk bahan dempul bodi mobil di bengkel SMKS Texar Karawang",
		Description: "Belajar perbaikan bodi dan rangka kendaraan: kerja plat dan pengelasan bodi, pendempulan, pengamplasan, sampai pengecatan ulang hingga panel siap pakai.",
		Syllabus: []ui.MajorLevel{
			{Title: "Kelas X — Dasar bodi", Items: []string{"Dasar bodi otomotif dan keselamatan kerja", "Kerja plat dan pengelasan dasar", "Pengenalan peralatan bodi", "Persiapan permukaan bodi"}},
			{Title: "Kelas XI — Perbaikan dan cat", Items: []string{"Perbaikan kerusakan bodi ringan sampai sedang", "Pendempulan dan pengamplasan", "Masking dan pengecatan dasar", "Perakitan panel bodi"}},
			{Title: "Kelas XII — Industri", Items: []string{"Perbaikan dan pengecatan lanjutan", "Restorasi panel bodi", "PKL di bengkel bodi dan karoseri", "Uji kompetensi keahlian"}},
		},
		Careers: []string{"Teknisi bodi dan cat di bengkel karoseri", "Painter otomotif", "Teknisi perbaikan bodi untuk dealer dan asuransi", "Staff produksi karoseri", "Wirausaha bengkel bodi dan cat"},
	},
	"RPL": {
		Code: "RPL", Name: "Rekayasa Perangkat Lunak", Room: "Lab. Komputer",
		Photo: "/ui-assets/images/texar-rpl-wide.jpg", PhotoAlt: "Layar komputer berisi kode program dan keyboard di laboratorium Rekayasa Perangkat Lunak SMKS Texar Karawang",
		Description: "Belajar merancang dan membuat perangkat lunak: pemrograman web dan mobile, basis data, pengujian aplikasi, dan kerja proyek perangkat lunak di laboratorium komputer.",
		Syllabus: []ui.MajorLevel{
			{Title: "Kelas X — Dasar pemrograman", Items: []string{"Dasar pemrograman", "Algoritma dan struktur data", "Perakitan komputer dan sistem operasi", "Dasar jaringan komputer"}},
			{Title: "Kelas XI — Pengembangan aplikasi", Items: []string{"Pemrograman web front-end dan back-end", "Basis data", "Pemrograman berorientasi objek", "Dasar UI/UX"}},
			{Title: "Kelas XII — Industri", Items: []string{"Proyek perangkat lunak", "Pengujian dan deployment aplikasi", "PKL di perusahaan IT", "Uji kompetensi keahlian"}},
		},
		Careers: []string{"Web developer", "Mobile developer", "Software tester / QA", "Staff database dan IT support", "Freelance dan wirausaha digital"},
	},
	"TMI": {
		Code: "TMI", Name: "Teknik Mekanik Industri", Room: "Bengkel Teknik Mesin",
		Photo: "/ui-assets/images/texar-tmi-wide.jpg", PhotoAlt: "Siswa Teknik Mekanik Industri mengelas di bengkel mesin SMKS Texar Karawang",
		Description: "Belajar pemesinan dan manufaktur: pembubutan, pengefraisan, pengelasan, dan pemesinan CNC untuk membuat komponen mesin sesuai gambar teknik.",
		Syllabus: []ui.MajorLevel{
			{Title: "Kelas X — Dasar pemesinan", Items: []string{"Gambar teknik dan metrologi", "Kerja bangku", "Bubut dan frais dasar", "Keselamatan kerja bengkel mesin"}},
			{Title: "Kelas XI — Manufaktur", Items: []string{"Pemesinan bubut dan frais lanjutan", "Pengelasan dan penyambungan logam", "Pemesinan CNC dasar", "Perawatan mesin produksi"}},
			{Title: "Kelas XII — Industri", Items: []string{"Pemesinan presisi dan CNC", "Pembuatan komponen sesuai gambar kerja", "PKL di industri manufaktur", "Uji kompetensi keahlian"}},
		},
		Careers: []string{"Operator dan programmer CNC", "Teknisi mesin produksi", "Teknisi maintenance industri", "Inspector kualitas komponen manufaktur", "Wirausaha jasa pemesinan"},
	},
	"TM": {
		Code: "TM", Name: "Mekatronika", Room: "Lab. Mekatronika",
		Photo: "/ui-assets/images/texar-mekatronika-wide.jpg", PhotoAlt: "Lengan robot pada trainer laboratorium Mekatronika SMKS Texar Karawang",
		Description: "Belajar otomasi produksi: menggabungkan mekanik, elektronika, pneumatik, pemrograman PLC, dan robotik pada trainer laboratorium mekatronika.",
		Syllabus: []ui.MajorLevel{
			{Title: "Kelas X — Dasar otomasi", Items: []string{"Dasar elektronika dan mekanika", "Sensor dan aktuator", "Pneumatik dasar", "Pemrograman komputer dasar"}},
			{Title: "Kelas XI — Sistem kontrol", Items: []string{"PLC dan sistem kontrol", "Hidrolik dan pneumatik lanjutan", "Robotik dan otomasi produksi", "Dasar jaringan industri"}},
			{Title: "Kelas XII — Industri", Items: []string{"Integrasi sistem otomasi", "Troubleshooting sistem produksi", "PKL di industri manufaktur dan otomasi", "Uji kompetensi keahlian"}},
		},
		Careers: []string{"Teknisi otomasi dan PLC", "Teknisi maintenance sistem produksi", "Teknisi robotik industri", "Programmer otomasi", "Staff engineering manufaktur"},
	},
}

// handleProgramPage serves the public detail page of one concentration
// (/program/tkro etc.), the tap target of a landing program card.
func (s *Server) handleProgramPage(w http.ResponseWriter, r *http.Request) {
	page, ok := texarMajorPages[strings.ToUpper(r.PathValue("code"))]
	if !ok {
		s.renderNotFoundUI(w, r)
		return
	}
	if page.Photo == "" {
		if photo, ok := texarMajorPhotos[page.Code]; ok {
			page.Photo, page.PhotoAlt = photo.src, photo.alt
		}
	}
	if s.storeDB != nil {
		ctx := r.Context()
		if classes, err := s.storeDB.ListClassrooms(ctx); err == nil {
			for _, class := range classes {
				if class.MajorCode == page.Code {
					page.Classes++
					page.Students += class.StudentCount
				}
			}
		}
		if profile, err := s.storeDB.SchoolProfile(ctx); err == nil {
			page.Address = strings.TrimSpace(profile.Address + " " + profile.City)
			page.Phone = strings.TrimSpace(profile.Phone)
			page.Email = strings.TrimSpace(profile.Email)
		}
	}
	for _, code := range []string{"TKRO", "TBO", "RPL", "TMI", "TM"} {
		if other, ok := texarMajorPages[code]; ok && code != page.Code {
			page.Others = append(page.Others, ui.HomeMajor{Code: other.Code, Name: other.Name, Detail: other.Room})
		}
	}
	renderComponent(w, r, http.StatusOK, pages.Program(page))
}

// texarNilaiPages is the public catalogue behind /nilai/{slug}: the routines
// behind each landing value card and how each routine is carried out (when,
// by whom, in what steps). Outlines describe the school's routines, not a
// timetable.
var texarNilaiPages = map[string]ui.NilaiPage{
	"karakter-imtaq": {
		Slug: "karakter-imtaq", Title: "Karakter & IMTAQ", Eyebrow: "Pembiasaan sekolah",
		Intro: "Karakter unggul, cerdas, berprestasi dalam IPTEK, dan peduli lingkungan tidak diajarkan sebagai teori saja — ia dibentuk lewat rutinitas pagi, ibadah bersama, disiplin, dan keteladanan guru setiap hari.",
		Photo: "/ui-assets/images/texar-karakter.jpg", PhotoAlt: "Siswa SMKS Texar Karawang bersalaman dengan guru saat tiba di gerbang sekolah",
		Sections: []ui.NilaiSection{
			{Heading: "Salam dan sapa di gerbang sekolah", Body: "Rutinitas pagi sebelum pelajaran dimulai: siswa disambut guru di gerbang sekolah.", Items: []string{
				"Siswa tiba, mengucapkan salam, dan bersalaman dengan guru yang menyambut di gerbang", "Sapa sopan dan senyuman sebagai pembuka hari", "Kerapian seragam dan ketertiban antre masuk diperhatikan sebelum masuk kelas"}},
			{Heading: "Ibadah dan pembinaan rohani", Body: "Musholla sekolah dipakai untuk pembinaan keimanan secara berjamaah.", Items: []string{
				"Sholat berjamaah dan kegiatan keagamaan di musholla sekolah", "Doa dan pembinaan rohani bersama sebelum kegiatan belajar", "Nasihat dan motivasi dari guru dan pembina keagamaan"}},
			{Heading: "Disiplin dan tanggung jawab", Body: "Keteraturan dibangun lewat rutinitas resmi dan tugas bersama.", Items: []string{
				"Upacara bendera sebagai latihan kedisiplinan dan nasionalisme", "Piket kelas, kebersihan lingkungan sekolah, dan perawatan fasilitas bersama", "Datang tepat waktu dan menyelesaikan tugas sesuai tenggat"}},
			{Heading: "Keteladanan dan pembinaan guru", Body: "Guru menjadi teladan sikap, lalu membina siswa lewat wali kelas dan pembinaan rutin.", Items: []string{
				"Guru memberi teladan disiplin, sopan, dan peduli lingkungan", "Wali kelas memantau perkembangan sikap dan karakter siswa", "Siswa dibiasakan berprestasi dalam IPTEK sekaligus peduli lingkungan dan berwirausaha"}},
		},
	},
	"belajar-praktik": {
		Slug: "belajar-praktik", Title: "Belajar lewat Praktik", Eyebrow: "Cara belajar di Texar",
		Intro: "Di SMKS Texar Karawang, materi tidak berhenti di papan tulis: siswa mengerjakan pekerjaan nyata dengan alat dan bahan di laboratorium dan bengkel keahlian, didampingi guru sesuai langkah kerja industri.",
		Photo: "/ui-assets/images/texar-praktik.jpg", PhotoAlt: "Siswa merakit motherboard komputer pada praktik perakitan di lab SMKS Texar Karawang",
		Sections: []ui.NilaiSection{
			{Heading: "Satu sesi praktik, dari briefing sampai pemeriksaan", Body: "Setiap sesi praktik mengikuti alur kerja yang sama agar siswa terbiasa dengan budaya industri.", Items: []string{
				"Briefing tujuan pembelajaran dan keselamatan kerja (K3) sebelum alat dinyalakan", "Demonstrasi guru memakai alat trainer dan bahan praktik", "Siswa praktik berkelompok mengikuti langkah kerja/job sheet", "Guru memeriksa hasil kerja dan memberi umpan balik langsung"}},
			{Heading: "Ruang praktik yang dipakai setiap hari", Body: "Tiap jurusan belajar di ruangnya sendiri:", Items: []string{
				"Lab. Komputer dan Lab. Perakitan serta Lab. AutoCAD", "Lab. Bahasa Inggris dan Lab. Mekatronika", "Bengkel Teknik Kendaraan Ringan, Bengkel Teknik Mesin, dan Bengkel Teknik Bodi Otomotif"}},
			{Heading: "Belajar berbasis pekerjaan nyata", Body: "Hasil praktik dinilai dari proses dan produk, bukan hanya jawaban di atas kertas.", Items: []string{
				"Tugas praktik berbasis produk atau layanan yang bisa diperiksa hasilnya", "Penilaian kinerja: ketepatan proses, keselamatan kerja, dan mutu hasil", "Presentasi dan refleksi kelompok setelah pekerjaan selesai"}},
			{Heading: "Menghubungkan sekolah dengan industri", Body: "Kurikulum dikembangkan bersama IDUKA (industri, dunia usaha, dan dunia kerja).", Items: []string{
				"Budaya kerja dan standar industri dibiasakan sejak di bengkel sekolah", "Kelas industri dan pengembangan kurikulum bersama mitra", "PKL di perusahaan mitra menguji keterampilan di tempat kerja nyata"}},
		},
	},
	"pendukung-belajar": {
		Slug: "pendukung-belajar", Title: "Pendukung Belajar", Eyebrow: "Fasilitas sekolah",
		Intro: "Belajar juga ditopang fasilitas di luar kelas: tempat ibadah, membaca, bertransaksi, berolahraga, mengakses informasi, berobat ringan, dan makan — semuanya berada di dalam kompleks sekolah.",
		Photo: "/ui-assets/images/texar-kelas.jpg", PhotoAlt: "Ruang kelas SMKS Texar Karawang saat pelajaran berlangsung",
		Sections: []ui.NilaiSection{
			{Heading: "Musholla dan perpustakaan", Body: "Dua ruang pembiasaan dan literasi yang dipakai bergantian sepanjang hari.", Items: []string{
				"Musholla untuk sholat berjamaah dan kegiatan keagamaan siswa", "Perpustakaan untuk membaca, meminjam buku, dan mencari referensi tugas"}},
			{Heading: "Koperasi siswa dan kantin", Body: "Tempat siswa belajar bertransaksi dan memenuhi kebutuhan istirahat.", Items: []string{
				"Koperasi siswa dikelola sebagai latihan wirausaha dan pelayanan siswa", "Kantin sekolah untuk makan dan minum saat istirahat"}},
			{Heading: "Lapangan olahraga dan aula", Body: "Ruang gerak dan berkumpul untuk kegiatan jasmani dan acara sekolah.", Items: []string{
				"Lapangan olahraga untuk pembelajaran olahraga dan ekstrakurikuler", "Aula sekolah untuk upacara, pertemuan, dan kegiatan bersama"}},
			{Heading: "Hotspot area dan poliklinik", Body: "Fasilitas pendukung kesehatan dan akses informasi di lingkungan sekolah.", Items: []string{
				"Hotspot area untuk mengakses materi dan informasi belajar secara digital", "Poliklinik sekolah untuk pertolongan pertama dan siswa yang sakit saat di sekolah"}},
		},
	},
	"kesiswaan-aktif": {
		Slug: "kesiswaan-aktif", Title: "Kesiswaan Aktif", Eyebrow: "Kehidupan siswa",
		Intro: "Di luar jam pelajaran, siswa menyalurkan bakat dan tanggung jawab lewat organisasi dan ekstrakurikuler — ruang siswa untuk berprestasi dan peduli lingkungan di bawah pembinaan guru pembina.",
		Photo: "/ui-assets/images/texar-ekskul.jpg", PhotoAlt: "Siswa mengoperasikan kamera video pada kegiatan ekstrakurikuler SMKS Texar Karawang",
		Sections: []ui.NilaiSection{
			{Heading: "OSIS", Body: "Organisasi siswa yang melatih kepemimpinan dan tanggung jawab.", Items: []string{
				"Musyawarah dan penyusunan program kerja organisasi siswa", "Menggerakkan dan membantu pelaksanaan kegiatan sekolah", "Belajar memimpin, bekerja sama, dan bertanggung jawab atas amanah"}},
			{Heading: "Paskibra dan PMP", Body: "Pasukan siswa yang dilatih disiplin, kekompakan, dan ketertiban.", Items: []string{
				"Latihan baris-berbaris dan keteraturan sebagai pasukan", "Bertugas pada upacara dan kegiatan resmi sekolah", "Menjaga sikap disiplin dan ketertiban di lingkungan sekolah"}},
			{Heading: "Pramuka", Body: "Kegiatan kepramukaan melatih kemandirian dan gotong royong.", Items: []string{
				"Latihan keterampilan kepramukaan dan kegiatan luar ruang", "Kedisiplinan, kemandirian, dan kerja sama tim", "Kepedulian terhadap lingkungan dan sesama"}},
			{Heading: "Olahraga dan ekstrakurikuler lain", Body: "Latihan rutin di luar jam pelajaran bersama guru pembina.", Items: []string{
				"Latihan olahraga dan ekstrakurikuler secara rutin di lapangan dan ruang sekolah", "Mengikuti pertandingan dan kegiatan antar-sekolah", "Melatih sportivitas, kerja sama, dan prestasi"}},
		},
	},
}

// handleNilaiPage serves the public detail page behind a landing value card
// (/nilai/karakter-imtaq etc.): routines behind the card and how they run.
func (s *Server) handleNilaiPage(w http.ResponseWriter, r *http.Request) {
	page, ok := texarNilaiPages[r.PathValue("slug")]
	if !ok {
		s.renderNotFoundUI(w, r)
		return
	}
	if s.storeDB != nil {
		ctx := r.Context()
		if profile, err := s.storeDB.SchoolProfile(ctx); err == nil {
			page.Address = strings.TrimSpace(profile.Address + " " + profile.City)
			page.Phone = strings.TrimSpace(profile.Phone)
			page.Email = strings.TrimSpace(profile.Email)
		}
	}
	for _, slug := range []string{"karakter-imtaq", "belajar-praktik", "pendukung-belajar", "kesiswaan-aktif"} {
		if other, ok := texarNilaiPages[slug]; ok && slug != page.Slug {
			page.Others = append(page.Others, ui.NilaiLink{Slug: other.Slug, Title: other.Title})
		}
	}
	renderComponent(w, r, http.StatusOK, pages.Nilai(page))
}

// handlePublicListPage serves the dedicated public pages for the full lists
// behind the landing menu (all PKL partners or all extracurriculars), so the
// landing itself stays short. Data is read-only: a public visitor must never
// create school data as a side effect of opening the page.
func (s *Server) handlePublicListPage(kind string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		page := ui.PublicListPage{}
		switch kind {
		case "mitra":
			page.Title = "Mitra industri & PKL"
			page.Intro = "Perusahaan yang menerima siswa PKL. Nama pembimbing dan nomor kontak tetap di dalam portal."
		default:
			page.Title = "Ekstrakurikuler"
			page.Intro = "Kegiatan pengembangan diri di luar jam pelajaran."
		}
		if s.storeDB != nil {
			if raw, err := s.storeDB.GetState(r.Context()); err == nil && len(raw) > 0 {
				if doc, err := decodeState(raw); err == nil {
					if kind == "mitra" {
						for _, partner := range publicPartnersFromDoc(doc) {
							page.Items = append(page.Items, ui.PublicListItem{Name: partner.Name, Detail: partner.Sector, Icon: "building"})
						}
					} else {
						for _, eskul := range publicEskulsFromDoc(doc) {
							page.Items = append(page.Items, ui.PublicListItem{Name: eskul.Name, Detail: eskul.Field, Icon: eskul.Icon})
						}
					}
				}
			}
			if profile, err := s.storeDB.SchoolProfile(r.Context()); err == nil {
				page.Address = strings.TrimSpace(strings.Trim(profile.Address+", "+profile.City, ", "))
				page.Phone = strings.TrimSpace(profile.Phone)
				page.Email = strings.TrimSpace(profile.Email)
			}
		}
		renderComponent(w, r, http.StatusOK, pages.PublicList(page))
	}
}

// eskulIcon maps a free-text extracurricular field to a placeholder icon
// drawn by the landing page (no real photos exist for activities).
func eskulIcon(field string) string {
	f := strings.ToLower(field)
	switch {
	case strings.Contains(f, "olahraga"), strings.Contains(f, "bela diri"):
		return "sport"
	case strings.Contains(f, "seni"), strings.Contains(f, "musik"), strings.Contains(f, "kreatif"):
		return "art"
	case strings.Contains(f, "keagamaan"):
		return "faith"
	case strings.Contains(f, "teknologi"):
		return "tech"
	case strings.Contains(f, "kesehatan"):
		return "health"
	case strings.Contains(f, "bahasa"):
		return "language"
	default:
		return "group"
	}
}

// publicPartnersFromDoc lists unique PKL partner companies from the state
// document. Only the company name and sector are public; supervisor names,
// phone numbers, and PINs stay inside the portal.
func publicPartnersFromDoc(doc map[string]any) []ui.HomePartner {
	seen := map[string]bool{}
	partners := make([]ui.HomePartner, 0, 8)
	for _, placement := range asMapSlice(doc["pklPlacements"]) {
		name := strings.TrimSpace(strVal(placement, "companyName"))
		if name == "" || seen[name] {
			continue
		}
		seen[name] = true
		partners = append(partners, ui.HomePartner{
			Name:   name,
			Sector: strings.TrimSpace(strVal(placement, "industrySector")),
		})
	}
	return partners
}

// publicEskulsFromDoc lists extracurriculars from the state document, read-only.
func publicEskulsFromDoc(doc map[string]any) []ui.HomeEskul {
	eskuls := make([]ui.HomeEskul, 0, 16)
	for _, eskul := range asMapSlice(doc["extracurriculars"]) {
		name := strings.TrimSpace(strVal(eskul, "name"))
		if name == "" {
			continue
		}
		eskuls = append(eskuls, ui.HomeEskul{
			Name:  name,
			Field: strings.TrimSpace(strVal(eskul, "field")),
			Icon:  eskulIcon(strVal(eskul, "field")),
		})
	}
	return eskuls
}

// renderHomePage builds the public landing page from normalized master data.
// It never seeds app_state: a public visitor must not create school data as a
// side effect of opening the homepage.
func (s *Server) renderHomePage(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	page := ui.HomePage{AcademicYear: s.activeAcademicYearLabel(ctx)}
	pklPartners := 0

	if s.storeDB != nil {
		if classes, err := s.storeDB.ListClassrooms(ctx); err == nil && len(classes) > 0 {
			students := 0
			majors := make([]ui.HomeMajor, 0, 4)
			majorIndex := map[string]int{}
			for _, class := range classes {
				students += class.StudentCount
				if class.MajorCode == "" {
					continue
				}
				idx, seen := majorIndex[class.MajorCode]
				if !seen {
					idx = len(majors)
					majorIndex[class.MajorCode] = idx
					majors = append(majors, ui.HomeMajor{Code: class.MajorCode, Name: class.MajorName})
				}
				majors[idx].Classes++
				majors[idx].Students += class.StudentCount
			}
			if students > 0 {
				page.Stats = append(page.Stats, ui.HomeStat{Label: "Siswa aktif", Value: strconv.Itoa(students)})
			}
			page.Stats = append(page.Stats, ui.HomeStat{Label: "Kelas aktif", Value: strconv.Itoa(len(classes))})
			if len(majors) > 0 {
				page.Stats = append(page.Stats, ui.HomeStat{Label: "Program keahlian", Value: strconv.Itoa(len(majors))})
				page.Majors = majors
			}
		}
	}

	// The state document carries the details classrooms cannot: workshop rooms,
	// heads of programme, and the industry partners that already host PKL.
	// Read-only: a public page must never seed demo data as a side effect.
	// This deployment serves SMKS Texar Karawang only (docs/PROFIL-SMKS-TEXAR.md
	// S3): the landing shows its five official concentrations. State entries
	// outside the catalogue (TKJ/AKL demo data) are never published.
	type texarMajor struct{ name, room string }
	texarCatalogue := map[string]texarMajor{
		"TKRO": {"Teknik Kendaraan Ringan Otomotif", "Bengkel Teknik Kendaraan Ringan"},
		"TBO":  {"Teknik Bodi Otomotif", "Bengkel Teknik Bodi Otomotif"},
		"RPL":  {"Rekayasa Perangkat Lunak", "Lab. Komputer"},
		"TMI":  {"Teknik Mekanik Industri", "Bengkel Teknik Mesin"},
		"TM":   {"Mekatronika", "Lab. Mekatronika"},
	}
	catalogueOrder := []string{"TKRO", "TBO", "RPL", "TMI", "TM"}
	classCounts := make(map[string]struct{ classes, students int })
	for _, major := range page.Majors {
		if _, ok := texarCatalogue[major.Code]; ok {
			classCounts[major.Code] = struct{ classes, students int }{major.Classes, major.Students}
		}
	}
	filtered := make([]ui.HomeMajor, 0, len(classCounts))
	for _, code := range catalogueOrder {
		if count, ok := classCounts[code]; ok {
			filtered = append(filtered, ui.HomeMajor{
				Code: code, Name: texarCatalogue[code].name, Detail: texarCatalogue[code].room,
				Classes: count.classes, Students: count.students,
			})
		}
	}
	page.Majors = filtered
	// The five official concentrations are published even before Admin TU
	// creates classrooms: names/rooms come from docs/PROFIL-SMKS-TEXAR.md S4,
	// never from demo state. Class/student counts stay zero until real data.
	if len(page.Majors) == 0 {
		for _, code := range catalogueOrder {
			entry := texarCatalogue[code]
			page.Majors = append(page.Majors, ui.HomeMajor{Code: code, Name: entry.name, Detail: entry.room})
		}
	}
	if s.storeDB != nil {
		if raw, err := s.storeDB.GetState(ctx); err == nil && len(raw) > 0 {
			if doc, err := decodeState(raw); err == nil {
				index := make(map[string]int, len(page.Majors))
				for i, major := range page.Majors {
					index[major.Code] = i
				}
				for _, major := range asMapSlice(doc["majors"]) {
					code := strings.TrimSpace(strVal(major, "code"))
					name := strings.TrimSpace(strVal(major, "name"))
					if code == "" || name == "" {
						continue
					}
					detail := strings.TrimSpace(strVal(major, "workshopRoom"))
					head := strings.TrimSpace(strVal(major, "headOfMajor"))
					partners := intVal(major, "dudiPartnerCount")
					if i, ok := index[code]; ok {
						if page.Majors[i].Detail == "" {
							page.Majors[i].Detail = detail
						}
						page.Majors[i].Head = head
						page.Majors[i].Partners = partners
						continue
					}
					if _, ok := texarCatalogue[code]; !ok {
						continue
					}
					index[code] = len(page.Majors)
					page.Majors = append(page.Majors, ui.HomeMajor{
						Code:     code,
						Name:     name,
						Detail:   detail,
						Head:     head,
						Partners: partners,
					})
				}

				// Only the company name and sector are public; supervisor names,
				// phone numbers, and PINs stay inside the portal.
				pklPartners = len(publicPartnersFromDoc(doc))
			}
		}
	}

	texarPhotos := texarMajorPhotos
	for i := range page.Majors {
		if photo, ok := texarPhotos[page.Majors[i].Code]; ok {
			page.Majors[i].Photo = photo.src
			page.Majors[i].PhotoAlt = photo.alt
		}
	}

	// Keep the proof strip meaningful while classrooms are still empty: the
	// number of programmes is real master data, not a placeholder figure.
	if len(page.Majors) > 0 && !hasHomeStat(page.Stats, "Program keahlian") {
		page.Stats = append(page.Stats, ui.HomeStat{Label: "Program keahlian", Value: strconv.Itoa(len(page.Majors))})
	}
	if pklPartners > 0 {
		page.Stats = append(page.Stats, ui.HomeStat{Label: "Mitra PKL", Value: strconv.Itoa(pklPartners)})
	}

	// The head of school is a real account, not a stock photo caption. Skip the
	// role suffix some accounts carry so the page does not read twice.
	// When the active headmaster account differs from the official letterhead
	// (school_profiles, migration 034), the letterhead wins: it is the name
	// Admin TU maintains and the school officially publishes.
	if s.storeDB != nil {
		if users, err := s.storeDB.ListUsers(ctx); err == nil {
			for _, user := range users {
				if user.Role != "headmaster" || !user.IsActive {
					continue
				}
				page.Headmaster = strings.TrimSpace(strings.TrimSuffix(
					strings.TrimSpace(user.FullName), "(Kepala Sekolah)"))
				break
			}
		}
	}

	if s.storeDB != nil {
		if profile, err := s.storeDB.SchoolProfile(ctx); err == nil {
			if name := strings.TrimSpace(profile.HeadmasterName); name != "" {
				page.Headmaster = name
			}
			page.Address = strings.TrimSpace(profile.Address + " " + profile.City)
			page.Phone = strings.TrimSpace(profile.Phone)
			page.Email = strings.TrimSpace(profile.Email)
		}
	}

	page.SiteURL = requestSiteURL(r, s.cfg.TrustProxy)
	page.JSONLD = homeJSONLD(page)

	renderComponent(w, r, http.StatusOK, pages.Home(page))
}

// requestSiteURL reconstructs the absolute origin for canonical and OG URLs.
func requestSiteURL(r *http.Request, trustProxy bool) string {
	scheme := "http"
	if r.TLS != nil || (trustProxy && strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https")) {
		scheme = "https"
	}
	return scheme + "://" + r.Host
}

// homeJSONLD describes the school for search engines.
func homeJSONLD(page ui.HomePage) string {
	doc := map[string]any{
		"@context":    "https://schema.org",
		"@type":       "EducationalOrganization",
		"name":        ui.SchoolName(),
		"url":         page.SiteURL + "/",
		"inLanguage":  "id-ID",
		"description": "Portal layanan sekolah: akademik, keuangan, PKL, dan komunikasi untuk siswa, guru, orang tua, dan staf.",
	}
	raw, err := json.Marshal(doc)
	if err != nil {
		return "{}"
	}
	return string(raw)
}

// hasHomeStat keeps the proof strip from printing the same label twice when
// both normalized tables and the state document can supply it.
func hasHomeStat(stats []ui.HomeStat, label string) bool {
	for _, stat := range stats {
		if stat.Label == label {
			return true
		}
	}
	return false
}

func (s *Server) handleLoginPage(w http.ResponseWriter, r *http.Request) {
	if authVal, ok := currentAuth(r); ok {
		http.Redirect(w, r, ui.RoleHome(authVal.user.Role), http.StatusFound)
		return
	}
	tab := r.URL.Query().Get("tab")
	if tab != "parent" {
		tab = "staff"
	}
	errMsg := r.URL.Query().Get("error")
	if r.URL.Query().Get("auth") == "magic_invalid" {
		errMsg = "Tautan masuk WhatsApp sudah tidak berlaku atau kedaluwarsa."
	}
	page := ui.LoginPage{
		Tab:          tab,
		Error:        errMsg,
		Notice:       r.URL.Query().Get("notice"),
		CSRFToken:    s.csrfTokenFor("login"),
		AcademicYear: s.activeAcademicYearLabel(r.Context()),
	}
	renderComponent(w, r, http.StatusOK, pages.Login(page))
}

func (s *Server) handleForgotPasswordPage(w http.ResponseWriter, r *http.Request) {
	if authVal, ok := currentAuth(r); ok {
		http.Redirect(w, r, ui.RoleHome(authVal.user.Role), http.StatusFound)
		return
	}
	renderComponent(w, r, http.StatusOK, pages.ForgotPassword(ui.ForgotPasswordPage{
		Step:      "request",
		CSRFToken: s.csrfTokenFor("forgot"),
	}))
}

func (s *Server) handleForgotPasswordForm(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseForm()
	phone := strings.TrimSpace(r.FormValue("phone"))
	page := ui.ForgotPasswordPage{
		Step:      "verify",
		Phone:     phone,
		CSRFToken: s.csrfTokenFor("forgot"),
		Notice:    "Jika nomor terdaftar di sekolah, kode OTP 6 digit telah dikirim ke WhatsApp Anda.",
	}
	// Fail closed for every number so the response cannot reveal whether the
	// account exists while delivery is unavailable.
	if s.cfg.Env == "production" && s.cfg.WANotifyURL == "" {
		page.Step = "request"
		page.Notice = ""
		page.Error = "Pemulihan kata sandi via WhatsApp belum tersedia. Hubungi Admin TU."
		renderComponent(w, r, http.StatusServiceUnavailable, pages.ForgotPassword(page))
		return
	}

	code, issued, err := s.authSvc.RequestPasswordReset(r.Context(), phone, s.clientIP(r))
	if err != nil {
		page.Step = "request"
		page.Notice = ""
		status := http.StatusBadRequest
		var authErr *auth.Error
		if errors.As(err, &authErr) {
			page.Error = authErr.Message
			if authErr.Code == auth.CodeRateLimited {
				status = http.StatusTooManyRequests
			}
		} else {
			log.Printf("[auth] permintaan reset sandi gagal: %v", err)
			page.Error = "Terjadi kesalahan pada server."
			status = http.StatusInternalServerError
		}
		renderComponent(w, r, status, pages.ForgotPassword(page))
		return
	}
	if issued {
		if err := s.sendPasswordResetCode(r.Context(), phone, code); err != nil {
			// Delivery failures are logged, never shown, because only existing
			// accounts reach this branch.
			log.Printf("[auth] kirim kode reset sandi gagal: %v", err)
		}
	}
	renderComponent(w, r, http.StatusOK, pages.ForgotPassword(page))
}

func (s *Server) handleResetPasswordForm(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseForm()
	phone := strings.TrimSpace(r.FormValue("phone"))
	code := strings.TrimSpace(r.FormValue("code"))
	newPassword := r.FormValue("new_password")
	page := ui.ForgotPasswordPage{
		Step:      "verify",
		Phone:     phone,
		CSRFToken: s.csrfTokenFor("forgot"),
	}
	if len(newPassword) < 8 {
		page.Error = "Kata sandi baru minimal 8 karakter."
		renderComponent(w, r, http.StatusBadRequest, pages.ForgotPassword(page))
		return
	}
	if newPassword != r.FormValue("confirm_password") {
		page.Error = "Konfirmasi kata sandi baru tidak sama."
		renderComponent(w, r, http.StatusBadRequest, pages.ForgotPassword(page))
		return
	}

	user, err := s.authSvc.ResetPasswordWithOTP(r.Context(), phone, code, newPassword)
	if err != nil {
		status := http.StatusBadRequest
		var authErr *auth.Error
		if errors.As(err, &authErr) {
			page.Error = authErr.Message
			if authErr.Code == auth.CodeRateLimited {
				status = http.StatusTooManyRequests
			}
		} else {
			log.Printf("[auth] reset sandi gagal: %v", err)
			page.Error = "Terjadi kesalahan pada server."
			status = http.StatusInternalServerError
		}
		renderComponent(w, r, status, pages.ForgotPassword(page))
		return
	}

	s.auditAccount(r.Context(), requestAuth{user: user}, "account.password_reset_otp", user.ID, user.Role, map[string]any{"via": "whatsapp_otp"})
	http.Redirect(w, r, "/login?notice="+url.QueryEscape("Kata sandi berhasil diperbarui. Silakan masuk dengan kata sandi baru."), http.StatusSeeOther)
}

const mfaCookieName = "wesmk_mfa"

func (s *Server) setMFAChallengeCookie(w http.ResponseWriter, challenge string) {
	http.SetCookie(w, &http.Cookie{
		Name:     mfaCookieName,
		Value:    challenge,
		Path:     "/login/mfa",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   s.cfg.SecureCookie,
		MaxAge:   300,
	})
}

func (s *Server) clearMFAChallengeCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     mfaCookieName,
		Value:    "",
		Path:     "/login/mfa",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   s.cfg.SecureCookie,
		MaxAge:   -1,
	})
}

func mfaChallengeFromRequest(r *http.Request) string {
	cookie, err := r.Cookie(mfaCookieName)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(cookie.Value)
}

func (s *Server) handleMFAPage(w http.ResponseWriter, r *http.Request) {
	if mfaChallengeFromRequest(r) == "" {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	renderComponent(w, r, http.StatusOK, pages.MFA(ui.MFAPage{CSRFToken: s.csrfTokenFor("login")}))
}

func (s *Server) handleMFAVerifyForm(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseForm()
	challenge := mfaChallengeFromRequest(r)
	if challenge == "" {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	session, err := s.authSvc.VerifyMFA(r.Context(), challenge, r.FormValue("code"))
	if err != nil {
		userID, reason := authErrorDetails(err)
		s.recordLoginEvent(r, userID, "", "", "mfa", false, reason)
		renderComponent(w, r, http.StatusUnauthorized, pages.MFA(ui.MFAPage{
			Error:     err.Error(),
			CSRFToken: s.csrfTokenFor("login"),
		}))
		return
	}
	s.clearMFAChallengeCookie(w)
	s.setSessionCookie(w, session.Token)
	s.rememberSession(r, session.Token, session.User.ID)
	s.recordLoginEvent(r, session.User.ID, session.User.Username, session.User.Role, session.Method, true, "")
	http.Redirect(w, r, ui.RoleHome(session.User.Role), http.StatusSeeOther)
}

func (s *Server) handleMFACancelForm(w http.ResponseWriter, r *http.Request) {
	s.clearMFAChallengeCookie(w)
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func (s *Server) handleSecurityPage(w http.ResponseWriter, r *http.Request) {
	// Every role may manage its own password here, so this page cannot be
	// limited to privileged accounts.
	authVal, ok := currentAuth(r)
	if !ok {
		webRedirect(w, r, "/login")
		return
	}
	user, err := s.storeDB.UserByID(r.Context(), authVal.user.ID)
	if err != nil || user == nil {
		http.Redirect(w, r, ui.RoleHome(authVal.user.Role), http.StatusSeeOther)
		return
	}
	s.renderSecurityPage(w, r, authVal, user, nil, "", "", r.URL.Query().Get("error"))
}

func (s *Server) securityWAContact(ctx context.Context, user *model.User) (store.WAContact, bool) {
	if user == nil || user.Role != "parent" || s.storeDB == nil {
		return store.WAContact{}, false
	}
	contact, ok, err := s.storeDB.WAContact(ctx, user.ID)
	if err != nil || !ok {
		return store.WAContact{UserID: user.ID, Phone: user.PhoneWA}, user.PhoneWA != ""
	}
	if contact.Phone == "" {
		contact.Phone = user.PhoneWA
	}
	return contact, true
}

func (s *Server) renderSecurityPage(w http.ResponseWriter, r *http.Request, authVal requestAuth, user *model.User, recoveryCodes []string, notice, kind, errMsg string) {
	shell := s.buildRoleShell(r.Context(), authVal, "", notice, kind)
	shell.PageTitle = "Keamanan Akun"
	data := ui.SecurityPage{
		Shell:         shell,
		Enabled:       user.TOTPEnabled,
		Required:      auth.RequiresMFA(user),
		RecoveryCodes: recoveryCodes,
		Error:         errMsg,
	}
	if !user.TOTPEnabled && user.TOTPSecret != "" {
		data.Secret = user.TOTPSecret
		data.OTPAuthURI = auth.TOTPURI(user.TOTPSecret, user.Username, "WESMK "+ui.SchoolName())
	}
	data.Session.IP = s.clientIP(r)
	data.Session.UserAgent = r.UserAgent()
	data.Session.StartedAt = time.Now()
	data.Session.ExpiresAt = time.Now().Add(s.authSvc.SessionTTL())
	if s.cache != nil {
		if info, err := s.cache.SessionInfo(r.Context(), authVal.token); err == nil {
			if info.IP != "" {
				data.Session.IP = info.IP
			}
			if info.UserAgent != "" {
				data.Session.UserAgent = info.UserAgent
			}
			if !info.CreatedAt.IsZero() {
				data.Session.StartedAt = info.CreatedAt
			}
		}
		if ttl, err := s.cache.SessionTTL(r.Context(), authVal.token); err == nil && ttl > 0 {
			data.Session.ExpiresAt = time.Now().Add(ttl)
		}
	}
	if user.TOTPEnabled {
		if count, err := s.storeDB.CountUnusedRecoveryCodes(r.Context(), user.ID); err == nil {
			data.RecoveryCount = count
		}
	}
	if events, err := s.storeDB.LoginEventsForUser(r.Context(), user.ID, 12); err == nil {
		data.LoginEvents = securityLoginEvents(events)
	}
	if contact, ok := s.securityWAContact(r.Context(), user); ok {
		data.WAPhone = contact.Phone
		data.WAVerified = contact.Verified
		data.WAOptedOut = contact.OptedOut
		data.WAConsentVersion = contact.ConsentVersion
	}
	if user.Role == "admin_tu" || user.Role == "developer" {
		data.ShowAdmin = true
		if events, err := s.storeDB.RecentLoginEvents(r.Context(), 20); err == nil {
			data.AdminEvents = securityLoginEvents(events)
		}
	}
	renderComponent(w, r, http.StatusOK, layout.Base(shell, pages.Security(data)))
}

func securityLoginEvents(events []model.LoginEvent) []ui.SecurityLoginEvent {
	items := make([]ui.SecurityLoginEvent, 0, len(events))
	for _, event := range events {
		items = append(items, ui.SecurityLoginEvent{
			CreatedAt: event.CreatedAt, Identifier: event.Identifier, Role: event.Role,
			Method: event.Method, Success: event.Success, Reason: event.Reason,
			IP: event.IP, UserAgent: event.UserAgent,
		})
	}
	return items
}

func (s *Server) handleSecurityPasswordForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := currentAuth(r)
	if !ok {
		webRedirect(w, r, "/login")
		return
	}
	_ = r.ParseForm()
	current := r.FormValue("current_password")
	next := r.FormValue("new_password")
	confirm := r.FormValue("confirm_password")
	user, err := s.storeDB.UserByID(r.Context(), authVal.user.ID)
	if err != nil || user == nil {
		redirectWithFlash(w, r, "/security", "Akun tidak ditemukan.", "danger")
		return
	}
	if !auth.VerifyPassword(current, user.PasswordHash) {
		redirectWithFlash(w, r, "/security", "Kata sandi saat ini salah.", "danger")
		return
	}
	if len(next) < 8 {
		redirectWithFlash(w, r, "/security", "Kata sandi baru minimal 8 karakter.", "danger")
		return
	}
	if next != confirm {
		redirectWithFlash(w, r, "/security", "Konfirmasi kata sandi baru tidak sama.", "danger")
		return
	}
	if next == current {
		redirectWithFlash(w, r, "/security", "Kata sandi baru harus berbeda dari kata sandi saat ini.", "danger")
		return
	}
	hash, err := auth.HashPassword(next)
	if err != nil {
		redirectWithFlash(w, r, "/security", "Kata sandi gagal diproses.", "danger")
		return
	}
	found, err := s.storeDB.SetUserPasswordHash(r.Context(), user.ID, hash)
	if err != nil || !found {
		redirectWithFlash(w, r, "/security", "Kata sandi gagal disimpan.", "danger")
		return
	}
	s.auditAccount(r.Context(), authVal, "account.password_change", user.ID, user.Role, nil)
	redirectWithFlash(w, r, "/security", "Kata sandi diperbarui. Gunakan kata sandi baru pada login berikutnya.", "success")
}

func (s *Server) handleWAConsentForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := currentAuth(r)
	if !ok {
		webRedirect(w, r, "/login")
		return
	}
	if authVal.user.Role != "parent" {
		redirectWithFlash(w, r, ui.RoleHome(authVal.user.Role), "Consent WhatsApp hanya untuk akun wali.", "danger")
		return
	}
	_ = r.ParseForm()
	phone := strings.TrimSpace(r.FormValue("phone"))
	if phone == "" {
		phone = authVal.user.PhoneWA
	}
	optIn := r.FormValue("consent") == "on"
	if err := s.storeDB.SaveWAConsent(r.Context(), authVal.user.ID, phone, ui.PolicyVersion, optIn); err != nil {
		redirectWithFlash(w, r, "/security", "Preferensi WhatsApp gagal disimpan: "+err.Error(), "danger")
		return
	}
	s.auditAccount(r.Context(), authVal, "wa.consent", authVal.user.ID, authVal.user.Role, map[string]any{
		"opt_in": optIn, "version": ui.PolicyVersion,
	})
	if optIn {
		redirectWithFlash(w, r, "/security", "Nomor WhatsApp disetujui. Lakukan verifikasi PIN agar pengingat bisa dikirim.", "success")
		return
	}
	redirectWithFlash(w, r, "/security", "Pesan non-darurat dihentikan. Pesan darurat tetap dicatat sesuai kebutuhan sekolah.", "success")
}

func (s *Server) handleWAHandshakeStartForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := currentAuth(r)
	if !ok {
		webRedirect(w, r, "/login")
		return
	}
	contact, found := s.securityWAContact(r.Context(), authVal.user)
	if !found || contact.Phone == "" || contact.OptedOut {
		redirectWithFlash(w, r, "/security", "Setujui nomor WhatsApp terlebih dahulu sebelum verifikasi.", "danger")
		return
	}
	buf := make([]byte, 4)
	if _, err := rand.Read(buf); err != nil {
		renderInternalError(w, r)
		return
	}
	n := (uint32(buf[0])<<24 | uint32(buf[1])<<16 | uint32(buf[2])<<8 | uint32(buf[3])) % 1000000
	code := fmt.Sprintf("%06d", n)
	if err := s.storeDB.SetWAHandshakePIN(r.Context(), authVal.user.ID, code, time.Now().Add(10*time.Minute)); err != nil {
		redirectWithFlash(w, r, "/security", "PIN verifikasi gagal dibuat.", "danger")
		return
	}
	if err := s.sendWA(r.Context(), contact.Phone, "Kode verifikasi nomor WhatsApp WESMK: "+code+" (berlaku 10 menit)."); err != nil {
		redirectWithFlash(w, r, "/security", "PIN gagal dikirim: "+err.Error(), "danger")
		return
	}
	if s.cfg.WANotifyURL == "" && s.cfg.Env != "production" {
		log.Printf("[wa] mode demo: PIN handshake untuk %s: %s", maskPhone(contact.Phone), code)
	}
	redirectWithFlash(w, r, "/security", "PIN verifikasi dikirim ke WhatsApp Anda. Masukkan 6 digit untuk mengaktifkan.", "success")
}

func (s *Server) handleWAHandshakeVerifyForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := currentAuth(r)
	if !ok {
		webRedirect(w, r, "/login")
		return
	}
	_ = r.ParseForm()
	verified, err := s.storeDB.VerifyWAHandshake(r.Context(), authVal.user.ID, r.FormValue("pin"))
	if err != nil || !verified {
		redirectWithFlash(w, r, "/security", "PIN salah atau kedaluwarsa. Minta PIN baru.", "danger")
		return
	}
	s.auditAccount(r.Context(), authVal, "wa.handshake_verified", authVal.user.ID, authVal.user.Role, nil)
	redirectWithFlash(w, r, "/security", "Nomor WhatsApp terverifikasi. Pengingat non-darurat dapat dikirim.", "success")
}

func (s *Server) handleTOTPStartForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "admin_tu", "treasurer", "headmaster", "developer")
	if !ok {
		return
	}
	current, err := s.storeDB.UserByID(r.Context(), authVal.user.ID)
	if err != nil || current == nil {
		redirectWithFlash(w, r, "/security", "Akun tidak ditemukan.", "danger")
		return
	}
	if current.TOTPEnabled {
		redirectWithFlash(w, r, "/security", "MFA sudah aktif. Nonaktifkan dulu untuk mendaftar perangkat baru.", "info")
		return
	}
	secret, err := auth.GenerateTOTPSecret()
	if err != nil {
		redirectWithFlash(w, r, "/security", "Secret MFA gagal dibuat.", "danger")
		return
	}
	if _, err := s.storeDB.SetTOTP(r.Context(), authVal.user.ID, secret, false); err != nil {
		redirectWithFlash(w, r, "/security", "Secret MFA gagal disimpan.", "danger")
		return
	}
	redirectWithFlash(w, r, "/security", "Secret dibuat. Pindai atau salin, lalu konfirmasi kode 6 digit.", "success")
}

func (s *Server) handleTOTPConfirmForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "admin_tu", "treasurer", "headmaster", "developer")
	if !ok {
		return
	}
	_ = r.ParseForm()
	user, err := s.storeDB.UserByID(r.Context(), authVal.user.ID)
	if err != nil || user == nil {
		redirectWithFlash(w, r, "/security", "Akun tidak ditemukan.", "danger")
		return
	}
	if user.TOTPEnabled {
		redirectWithFlash(w, r, "/security", "MFA sudah aktif.", "info")
		return
	}
	if user.TOTPSecret == "" || !auth.ValidateTOTP(user.TOTPSecret, r.FormValue("code"), time.Now()) {
		redirectWithFlash(w, r, "/security", "Kode MFA salah. Coba lagi dengan kode terbaru.", "danger")
		return
	}
	if _, err := s.storeDB.SetTOTP(r.Context(), user.ID, user.TOTPSecret, true); err != nil {
		redirectWithFlash(w, r, "/security", "MFA gagal diaktifkan.", "danger")
		return
	}
	user.TOTPEnabled = true
	s.auditAccount(r.Context(), authVal, "account.mfa_enabled", user.ID, user.Role, nil)
	codes, hashes, err := newRecoveryCodes(user.ID)
	if err != nil {
		s.renderSecurityPage(w, r, authVal, user, nil, "MFA aktif, tetapi recovery code gagal dibuat. Gunakan tombol regenerate.", "warning", "")
		return
	}
	if err := s.storeDB.ReplaceRecoveryCodes(r.Context(), user.ID, hashes); err != nil {
		s.renderSecurityPage(w, r, authVal, user, nil, "MFA aktif, tetapi recovery code gagal disimpan. Gunakan tombol regenerate.", "warning", "")
		return
	}
	s.auditAccount(r.Context(), authVal, "account.recovery_codes_generated", user.ID, user.Role, map[string]any{"count": len(codes)})
	s.renderSecurityPage(w, r, authVal, user, codes, "MFA aktif. Simpan recovery code sekarang; kode ini tidak ditampilkan lagi.", "success", "")
}

func (s *Server) handleRecoveryRegenerateForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "admin_tu", "treasurer", "headmaster", "developer")
	if !ok {
		return
	}
	_ = r.ParseForm()
	user, err := s.storeDB.UserByID(r.Context(), authVal.user.ID)
	if err != nil || user == nil {
		redirectWithFlash(w, r, "/security", "Akun tidak ditemukan.", "danger")
		return
	}
	if !user.TOTPEnabled {
		redirectWithFlash(w, r, "/security", "Aktifkan MFA terlebih dahulu.", "info")
		return
	}
	if !auth.ValidateTOTP(user.TOTPSecret, r.FormValue("code"), time.Now()) {
		s.renderSecurityPage(w, r, authVal, user, nil, "", "", "Kode autentikator salah. Recovery code lama tetap berlaku.")
		return
	}
	codes, hashes, err := newRecoveryCodes(user.ID)
	if err != nil {
		s.renderSecurityPage(w, r, authVal, user, nil, "", "", "Recovery code gagal dibuat.")
		return
	}
	if err := s.storeDB.ReplaceRecoveryCodes(r.Context(), user.ID, hashes); err != nil {
		s.renderSecurityPage(w, r, authVal, user, nil, "", "", "Recovery code gagal disimpan.")
		return
	}
	s.auditAccount(r.Context(), authVal, "account.recovery_codes_generated", user.ID, user.Role, map[string]any{"count": len(codes)})
	s.renderSecurityPage(w, r, authVal, user, codes, "Recovery code baru dibuat. Kode lama tidak berlaku lagi.", "success", "")
}

func newRecoveryCodes(userID string) ([]string, []string, error) {
	codes, err := auth.GenerateRecoveryCodes()
	if err != nil {
		return nil, nil, err
	}
	hashes := make([]string, 0, len(codes))
	for _, code := range codes {
		hashes = append(hashes, auth.RecoveryCodeHash(userID, code))
	}
	return codes, hashes, nil
}

func (s *Server) handleTOTPDisableForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "admin_tu", "treasurer", "headmaster", "developer")
	if !ok {
		return
	}
	_ = r.ParseForm()
	user, err := s.storeDB.UserByID(r.Context(), authVal.user.ID)
	if err != nil || user == nil {
		redirectWithFlash(w, r, "/security", "Akun tidak ditemukan.", "danger")
		return
	}
	if !user.TOTPEnabled {
		redirectWithFlash(w, r, "/security", "MFA belum aktif.", "info")
		return
	}
	if auth.RequiresMFA(user) {
		redirectWithFlash(w, r, "/security", "MFA wajib untuk peran ini dan tidak dapat dinonaktifkan sendiri. Hubungi Admin TU bila perangkat hilang.", "danger")
		return
	}
	if !auth.VerifyPassword(r.FormValue("password"), user.PasswordHash) {
		redirectWithFlash(w, r, "/security", "Kata sandi salah. MFA tidak dinonaktifkan.", "danger")
		return
	}
	if !auth.ValidateTOTP(user.TOTPSecret, r.FormValue("code"), time.Now()) {
		redirectWithFlash(w, r, "/security", "Kode MFA salah. MFA tidak dinonaktifkan.", "danger")
		return
	}
	if _, err := s.storeDB.SetTOTP(r.Context(), user.ID, "", false); err != nil {
		redirectWithFlash(w, r, "/security", "MFA gagal dinonaktifkan.", "danger")
		return
	}
	_ = s.storeDB.DeleteRecoveryCodes(r.Context(), user.ID)
	s.auditAccount(r.Context(), authVal, "account.mfa_disabled", user.ID, user.Role, nil)
	redirectWithFlash(w, r, "/security", "MFA dinonaktifkan.", "success")
}

func (s *Server) handleLoginForm(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseForm()
	identifier := strings.TrimSpace(r.FormValue("identifier"))
	password := r.FormValue("password")
	session, err := s.authSvc.Login(r.Context(), identifier, password, s.clientIP(r))
	if err != nil {
		var authErr *auth.Error
		if errors.As(err, &authErr) && authErr.Code == auth.CodeMFARequired && authErr.Challenge != "" {
			s.setMFAChallengeCookie(w, authErr.Challenge)
			http.Redirect(w, r, "/login/mfa", http.StatusSeeOther)
			return
		}
		userID, reason := authErrorDetails(err)
		s.recordLoginEvent(r, userID, identifier, "", "password", false, reason)
		page := ui.LoginPage{
			Tab:          "staff",
			Identifier:   identifier,
			Error:        err.Error(),
			CSRFToken:    s.csrfTokenFor("login"),
			AcademicYear: s.activeAcademicYearLabel(r.Context()),
		}
		renderComponent(w, r, http.StatusUnauthorized, pages.Login(page))
		return
	}
	s.setSessionCookie(w, session.Token)
	s.rememberSession(r, session.Token, session.User.ID)
	s.recordLoginEvent(r, session.User.ID, identifier, session.User.Role, session.Method, true, "")
	target := ui.RoleHome(session.User.Role)
	if auth.RequiresMFA(session.User) && !session.User.TOTPEnabled {
		target = "/security?required=1"
	}
	http.Redirect(w, r, target, http.StatusSeeOther)
}

func (s *Server) handleMagicLinkForm(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseForm()
	phone := strings.TrimSpace(r.FormValue("phone"))
	token, issued, err := s.authSvc.RequestMagicLink(r.Context(), phone, s.clientIP(r))
	page := ui.LoginPage{
		Tab:          "parent",
		ParentWA:     phone,
		CSRFToken:    s.csrfTokenFor("login"),
		AcademicYear: s.activeAcademicYearLabel(r.Context()),
	}
	if err != nil {
		page.Error = err.Error()
		renderComponent(w, r, http.StatusBadRequest, pages.Login(page))
		return
	}
	page.Notice = "Jika nomor terdaftar, tautan masuk sekali pakai telah dikirim ke WhatsApp Anda."
	if issued {
		if err := s.sendMagicLink(r.Context(), phone, token); err != nil {
			page.Error = err.Error()
			renderComponent(w, r, http.StatusServiceUnavailable, pages.Login(page))
			return
		}
	}
	renderComponent(w, r, http.StatusAccepted, pages.Login(page))
}

// The link preview fetcher (WhatsApp, email scanner) must not burn the token;
// GET only shows a confirmation page and POST performs the login.
func (s *Server) handleMagicLinkConfirmUI(w http.ResponseWriter, r *http.Request) {
	token := r.PathValue("token")
	if token == "" {
		http.Redirect(w, r, "/login?tab=parent&auth=magic_invalid", http.StatusSeeOther)
		return
	}
	csrfSeed := "login"
	if authVal, ok := currentAuth(r); ok {
		csrfSeed = authVal.token
	}
	renderComponent(w, r, http.StatusOK, pages.MagicLink(ui.MagicLinkPage{
		Token:     token,
		CSRFToken: s.csrfTokenFor(csrfSeed),
	}))
}

func (s *Server) handleMagicLinkConsumeUI(w http.ResponseWriter, r *http.Request) {
	token := r.PathValue("token")
	session, _ := s.authSvc.ConsumeMagicToken(r.Context(), token)
	if session == nil {
		http.Redirect(w, r, "/login?tab=parent&auth=magic_invalid", http.StatusFound)
		return
	}
	s.setSessionCookie(w, session.Token)
	s.rememberSession(r, session.Token, session.User.ID)
	s.recordLoginEvent(r, session.User.ID, session.User.Username, session.User.Role, "magic", true, "")
	http.Redirect(w, r, ui.RoleHome(session.User.Role), http.StatusFound)
}

func (s *Server) handleLogoutForm(w http.ResponseWriter, r *http.Request) {
	token := ""
	if authVal, ok := currentAuth(r); ok {
		token = authVal.token
	} else if c, err := r.Cookie(sessionCookieName); err == nil {
		token = c.Value
	}
	_ = s.authSvc.Logout(r.Context(), token)
	s.clearSessionCookie(w)
	// Back to the public landing page: signing out should not drop the visitor
	// straight into the login form (and in demo mode /login bounces to a portal).
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (s *Server) handleResetStateForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "admin_tu", "headmaster")
	if !ok {
		return
	}
	// The embedded default is demo data. Replacing real school data with it in
	// production would also desync the blob from the normalized finance tables.
	if s.cfg.Env == "production" {
		redirectWithFlash(w, r, ui.RoleHome(authVal.user.Role), "Reset ke data demo dinonaktifkan di lingkungan produksi.", "danger")
		return
	}
	if err := s.storeDB.PutState(r.Context(), state.DefaultStateBytes()); err != nil {
		log.Printf("reset state failed: %v", err)
		redirectWithFlash(w, r, ui.RoleHome(authVal.user.Role), "Reset data gagal disimpan. Coba lagi.", "danger")
		return
	}
	_ = s.storeDB.RecordStateAudit(r.Context(), store.StateAudit{
		ActorID: authVal.user.ID, Role: authVal.user.Role, Action: "state.reset",
	})
	redirectWithFlash(w, r, ui.RoleHome(authVal.user.Role), "Seluruh data sekolah berhasil direset ke data awal.", "success")
}

// Public Verify & DUDI handlers
func (s *Server) handlePublicDudiPage(w http.ResponseWriter, r *http.Request) {
	token := strings.TrimSpace(r.PathValue("token"))
	doc, _ := s.loadOrSeedState(r.Context())
	journalID := pklJournalIDFromApprovalToken(s.cfg.ReceiptSecret, doc, token)
	if journalID == "" {
		http.Redirect(w, r, "/verify?tab=dudi&error="+url.QueryEscape("Tautan persetujuan jurnal tidak valid atau sudah diganti."), http.StatusSeeOther)
		return
	}
	journal := findJournalByID(doc, journalID)
	if journal == nil {
		http.Redirect(w, r, "/verify?tab=dudi&error="+url.QueryEscape("Jurnal tidak ditemukan."), http.StatusSeeOther)
		return
	}
	view := parsePklJournal(journal)
	renderComponent(w, r, http.StatusOK, pages.PublicVerify(ui.PublicVerifyPage{
		ActiveTab:       "dudi",
		SelectedJournal: &view,
		ApprovalToken:   token,
		Notice:          r.URL.Query().Get("notice"),
		Error:           r.URL.Query().Get("error"),
		CSRFToken:       s.csrfTokenFor("verify"),
	}))
}

func (s *Server) handlePublicVerifyPage(w http.ResponseWriter, r *http.Request) {
	doc, _ := s.loadOrSeedState(r.Context())
	tab := r.URL.Query().Get("tab")
	if tab != "dudi" {
		tab = "verify"
	}
	q := strings.TrimSpace(r.PathValue("hash"))
	if q == "" {
		q = strings.TrimSpace(r.URL.Query().Get("q"))
	}

	page := ui.PublicVerifyPage{
		ActiveTab: tab,
		Query:     q,
		Notice:    r.URL.Query().Get("notice"),
		Error:     r.URL.Query().Get("error"),
		CSRFToken: s.csrfTokenFor("verify"),
	}

	// Only the exact code supplied by the visitor is resolved; the page never
	// receives the school-wide list of letters, receipts, or journals.
	if q != "" {
		if tab == "dudi" {
			if journal := findJournalByID(doc, q); journal != nil {
				view := parsePklJournal(journal)
				page.SelectedJournal = &view
			} else {
				page.NotFound = true
			}
		} else {
			letter, receipt, byHash := findVerifiedDocument(doc, q)
			if byHash {
				// A QR scan only answers valid/invalid; scrub every personal field so
				// a shared scan never reveals names or recipients.
				if letter != nil {
					letter.StudentName = "Diverifikasi via QR"
					letter.Recipient = "-"
				}
				if receipt != nil {
					receipt.StudentName = "Diverifikasi via QR"
					receipt.ActorName = "-"
				}
			}
			page.VerifiedLetter, page.VerifiedReceipt = letter, receipt
			page.NotFound = page.VerifiedLetter == nil && page.VerifiedReceipt == nil
		}
	}

	renderComponent(w, r, http.StatusOK, pages.PublicVerify(page))
}

func findJournalByID(doc map[string]any, journalID string) map[string]any {
	for _, item := range asMapSlice(doc["pklJournals"]) {
		if strVal(item, "id") == journalID {
			return item
		}
	}
	return nil
}

// findVerifiedDocument resolves a single letter or receipt by its exact code, so
// the public page never needs the full ledger.
func findVerifiedDocument(doc map[string]any, code string) (*ui.LetterView, *ui.LedgerEntryView, bool) {
	query := strings.ToLower(code)
	for _, item := range asMapSlice(doc["officialLetters"]) {
		view := parseLetter(item)
		if strings.ToLower(view.HmacHash) == query {
			return &view, nil, true
		}
		if strings.ToLower(view.LetterNumber) == query {
			return &view, nil, false
		}
	}
	for _, item := range asMapSlice(doc["ledger"]) {
		view := parseLedgerEntry(item)
		if strings.ToLower(view.SignatureHmac) == query {
			return nil, &view, true
		}
		if strings.ToLower(view.ReceiptNumber) == query {
			return nil, &view, false
		}
	}
	return nil, nil, false
}

func (s *Server) handlePublicDudiApprove(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseForm()
	// The PIN is the only credential on this public endpoint, so guesses must be
	// bounded per client address.
	if s.cache != nil {
		attempts, err := s.cache.IncrementCounter(r.Context(), "ratelimit:dudi:"+s.clientIP(r), 10*time.Minute)
		if err != nil {
			http.Redirect(w, r, "/verify?tab=dudi&error="+url.QueryEscape("Layanan verifikasi sedang sibuk. Coba lagi nanti."), http.StatusSeeOther)
			return
		}
		if attempts > 20 {
			http.Redirect(w, r, "/verify?tab=dudi&error="+url.QueryEscape("Terlalu banyak percobaan PIN. Coba lagi nanti."), http.StatusSeeOther)
			return
		}
	}
	token := strings.TrimSpace(r.FormValue("token"))
	pin := strings.TrimSpace(r.FormValue("pin"))
	doc, _ := s.loadOrSeedState(r.Context())
	journalID := pklJournalIDFromApprovalToken(s.cfg.ReceiptSecret, doc, token)
	if journalID == "" {
		http.Redirect(w, r, "/verify?tab=dudi&error="+url.QueryEscape("Tautan persetujuan jurnal tidak valid. Minta tautan resmi dari sekolah."), http.StatusSeeOther)
		return
	}
	err := s.mutateStateDoc(r.Context(), func(doc map[string]any) error {
		return state.ApprovePklJournalByDudi(doc, journalID, pin, time.Now())
	})
	if err != nil {
		http.Redirect(w, r, "/pkl/approve/"+token+"?error="+url.QueryEscape(err.Error()), http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/pkl/approve/"+token+"?notice="+url.QueryEscape("Jurnal magang siswa berhasil disahkan oleh Supervisor DUDI dengan PIN resmi!"), http.StatusSeeOther)
}

// Student Handlers
func (s *Server) handleStudentRedirect(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/student/dashboard", http.StatusFound)
}

func (s *Server) handleStudentPage(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "student")
	if !ok {
		return
	}
	tab := r.PathValue("tab")
	if tab == "" {
		tab = "dashboard"
	}
	if !roleTabExists("student", tab) {
		s.renderNotFoundUI(w, r)
		return
	}
	doc, _ := s.loadOrSeedState(r.Context())
	shell := s.buildRoleShellWithDoc(r.Context(), authVal, tab, r.URL.Query().Get("flash"), r.URL.Query().Get("kind"), doc)
	if tab == "exam-kiosk" && s.cfg.ExamSEBRequired && !s.examSEBRequestValid(r) {
		renderComponent(w, r, http.StatusForbidden, layout.Base(shell, pages.ExamSEBRequired()))
		return
	}
	if tab == "dashboard" {
		data := s.buildStudentDashboard(r.Context(), doc, shell, authVal.user)
		renderComponent(w, r, http.StatusOK, layout.Base(shell, pages.StudentDashboardPage(data)))
		return
	}
	data := s.buildStudentPortal(r.Context(), doc, shell, authVal.user, tab, r.URL.Query().Get("subject"))
	renderComponent(w, r, http.StatusOK, layout.Base(shell, pages.StudentPortal(data)))
}

func (s *Server) handleStudentLeaderValidation(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "student")
	if !ok {
		return
	}
	_ = r.ParseForm()
	status := strings.TrimSpace(r.FormValue("status"))
	studentID := authVal.user.StudentProfileID
	if studentID == "" {
		redirectWithFlash(w, r, "/", "Akun ini belum terhubung ke profil siswa. Hubungi Admin TU.", "danger")
		return
	}
	if err := s.mutateStateDoc(r.Context(), func(doc map[string]any) error {
		return state.UpdateLeaderValidation(doc, studentID, status, time.Now())
	}); err != nil {
		redirectWithFlash(w, r, "/student/dashboard", "Gagal menyimpan validasi: "+err.Error(), "danger")
		return
	}
	if r.Header.Get("HX-Request") == "true" {
		doc, _ := s.loadOrSeedState(r.Context())
		shell := s.buildRoleShellWithDoc(r.Context(), authVal, "dashboard", "", "", doc)
		data := s.buildStudentDashboard(r.Context(), doc, shell, authVal.user)
		data.LeaderFeedback = "Status validasi kelas berhasil diperbarui ke server (" + ui.StatusLabel(status) + ")."
		renderComponent(w, r, http.StatusOK, pages.LeaderPanel(data))
		return
	}
	redirectWithFlash(w, r, "/student/dashboard", "Validasi kehadiran mengajar guru berhasil disimpan.", "success")
}

// handleStudentQuizStartForm records the server-side quiz start time so the
// per-question timer is enforced by the server, not JS (FR-AKD-14).
func (s *Server) handleStudentQuizStartForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "student")
	if !ok {
		return
	}
	studentID := authVal.user.StudentProfileID
	if studentID == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	if err := s.mutateStateDoc(r.Context(), func(doc map[string]any) error {
		return state.StartQuiz(doc, studentID, time.Now())
	}); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusOK)
}

// handleStudentExamDraftForm autosaves in-progress CBT answers (FR-CBT-03).
func (s *Server) handleStudentExamDraftForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "student")
	if !ok {
		return
	}
	if !s.requireExamSEB(w, r) {
		return
	}
	_ = r.ParseForm()
	studentID := authVal.user.StudentProfileID
	if studentID == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	var answers []state.ExamAnswer
	for k, vals := range r.PostForm {
		if strings.HasPrefix(k, "exam_q_") && len(vals) > 0 {
			num, err := strconv.Atoi(strings.TrimPrefix(k, "exam_q_"))
			if err != nil {
				continue
			}
			answers = append(answers, state.ExamAnswer{QuestionNumber: num, Answer: vals[0]})
		}
	}
	subjectID := r.FormValue("exam_id")
	if err := s.mutateStateDoc(r.Context(), func(doc map[string]any) error {
		return state.SaveExamDraft(doc, studentID, subjectID, answers, time.Now())
	}); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusOK)
}

// handleStudentExamHeartbeatForm records a server-side kiosk heartbeat (FR-CBT-05).
func (s *Server) handleStudentExamHeartbeatForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "student")
	if !ok {
		return
	}
	if !s.requireExamSEB(w, r) {
		return
	}
	studentID := authVal.user.StudentProfileID
	if studentID == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	if err := s.mutateStateDoc(r.Context(), func(doc map[string]any) error {
		state.RecordExamHeartbeat(doc, studentID, time.Now())
		return nil
	}); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func (s *Server) handleStudentQuizForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "student")
	if !ok {
		return
	}
	_ = r.ParseForm()
	var answers []state.QuizAnswer
	for k, vals := range r.PostForm {
		if strings.HasPrefix(k, "q_") && len(vals) > 0 {
			answers = append(answers, state.QuizAnswer{
				QuestionID: strings.TrimPrefix(k, "q_"),
				OptionKey:  vals[0],
			})
		}
	}
	studentID := authVal.user.StudentProfileID
	if studentID == "" {
		redirectWithFlash(w, r, "/", "Akun ini belum terhubung ke profil siswa. Hubungi Admin TU.", "danger")
		return
	}
	var res state.QuizResult
	if err := s.mutateStateDoc(r.Context(), func(doc map[string]any) error {
		var err error
		res, err = state.SubmitQuiz(doc, studentID, answers, time.Now())
		return err
	}); err != nil {
		redirectWithFlash(w, r, "/student/quiz", "Perubahan gagal disimpan: "+err.Error(), "danger")
		return
	}
	if r.Header.Get("HX-Request") == "true" {
		view := ui.QuizResultView{
			Score:   res.Score,
			Correct: res.CorrectCount,
			Total:   res.QuestionCount,
			Already: res.AlreadySubmitted,
		}
		renderComponent(w, r, http.StatusOK, pages.QuizResult(view))
		return
	}
	redirectWithFlash(w, r, "/student/quiz", fmt.Sprintf("Kuis harian selesai dinilai di server. Skor Anda: %d/100.", res.Score), "success")
}

func (s *Server) handleStudentReflectionForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "student")
	if !ok {
		return
	}
	_ = r.ParseForm()
	studentID := authVal.user.StudentProfileID
	if studentID == "" {
		redirectWithFlash(w, r, "/", "Akun ini belum terhubung ke profil siswa. Hubungi Admin TU.", "danger")
		return
	}
	if err := s.mutateStateDoc(r.Context(), func(doc map[string]any) error {
		return state.SubmitReflection(doc, studentID, r.FormValue("level"), r.FormValue("complaint"), time.Now())
	}); err != nil {
		redirectWithFlash(w, r, "/student/classroom", "Perubahan gagal disimpan: "+err.Error(), "danger")
		return
	}
	redirectWithFlash(w, r, "/student/voice", "Umpan balik Radar Pemahaman berhasil disimpan secara anonim.", "success")
}

func (s *Server) handleStudentPeerReportForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "student")
	if !ok {
		return
	}
	_ = r.ParseForm()
	// FR-BLY-03: keep only a one-way hash in the case file; encrypt the identity
	// separately so the readable report never contains who reported.
	reporterHash := ""
	identityEnc := ""
	if s.caseCipher != nil && authVal.user.ID != "" {
		mac := hmac.New(sha256.New, []byte(s.cfg.CaseKey))
		mac.Write([]byte(authVal.user.ID))
		reporterHash = hex.EncodeToString(mac.Sum(nil))
		identityEnc, _ = s.caseCipher.Encrypt(authVal.user.ID)
	}
	var reportID, trackingCode string
	if err := s.mutateStateDoc(r.Context(), func(doc map[string]any) error {
		var err error
		reportID, trackingCode, err = state.SubmitPeerReport(doc, r.FormValue("category"), r.FormValue("location"), r.FormValue("target_name"), r.FormValue("description"), reporterHash, r.FormValue("evidence_blob_id"), time.Now())
		return err
	}); err != nil {
		redirectWithFlash(w, r, "/student/voice", "Perubahan gagal disimpan: "+err.Error(), "danger")
		return
	}
	if identityEnc != "" && reportID != "" && s.storeDB != nil {
		_ = s.storeDB.PutPeerReportIdentity(r.Context(), reportID, identityEnc)
	}
	// Render the confirmation instead of redirecting with the code in the query
	// string: the code is the reporter's only credential on the public thread.
	renderComponent(w, r, http.StatusOK, pages.PeerReportReceived(trackingCode, s.csrfTokenFor("verify")))
}

func (s *Server) handleStudentProctorStatusForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "student")
	if !ok {
		return
	}
	if !s.requireExamSEB(w, r) {
		return
	}
	_ = r.ParseForm()
	studentID := authVal.user.StudentProfileID
	if studentID == "" {
		redirectWithFlash(w, r, "/", "Akun ini belum terhubung ke profil siswa. Hubungi Admin TU.", "danger")
		return
	}
	status := strings.TrimSpace(r.FormValue("status"))
	reason := strings.TrimSpace(r.FormValue("reason"))

	if err := s.mutateStateDoc(r.Context(), func(doc map[string]any) error {
		return state.UpdateProctorStatus(doc, studentID, status, reason, time.Now())
	}); err != nil {
		redirectWithFlash(w, r, "/student/exam-kiosk", err.Error(), "danger")
		return
	}
	if r.FormValue("async") == "1" || r.Header.Get("X-Requested-With") == "XMLHttpRequest" {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	redirectWithFlash(w, r, "/student/exam-kiosk", "Sistem Anti-Curang mendeteksi pelanggaran fokus layar. Sesi ujian dikunci sementara.", "danger")
}

func (s *Server) handleStudentExamForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "student")
	if !ok {
		return
	}
	if !s.requireExamSEB(w, r) {
		return
	}
	_ = r.ParseForm()
	var answers []state.ExamAnswer
	for k, vals := range r.PostForm {
		if strings.HasPrefix(k, "exam_q_") && len(vals) > 0 && strings.TrimSpace(vals[0]) != "" {
			num, _ := strconv.Atoi(strings.TrimPrefix(k, "exam_q_"))
			if num > 0 {
				answers = append(answers, state.ExamAnswer{
					QuestionNumber: num,
					Answer:         vals[0],
				})
			}
		}
	}
	if len(answers) == 0 {
		// Never fabricate an answer on the student's behalf.
		redirectWithFlash(w, r, "/student/exam-kiosk", "Tidak ada jawaban yang dipilih. Jawab minimal satu soal sebelum mengumpulkan.", "danger")
		return
	}
	studentID := authVal.user.StudentProfileID
	if studentID == "" {
		redirectWithFlash(w, r, "/", "Akun ini belum terhubung ke profil siswa. Hubungi Admin TU.", "danger")
		return
	}
	examID := strings.TrimSpace(r.FormValue("exam_id"))
	subjectName := strings.TrimSpace(r.FormValue("subject_name"))
	var res state.ExamResult
	err := s.mutateStateDoc(r.Context(), func(doc map[string]any) error {
		var err error
		res, err = state.SubmitExamForSubject(doc, studentID, examID, subjectName, answers, time.Now())
		return err
	})
	if err != nil {
		redirectWithFlash(w, r, "/student/exam-kiosk", fmt.Sprintf("Gagal mengumpulkan ujian: %v", err), "danger")
		return
	}
	_ = res
	redirectWithFlash(w, r, "/student/exam-lobby", "Jawaban ujian berhasil dikumpulkan dan tersimpan di server.", "success")
}

// handleDocumentFile serves a stored upload only to Admin TU, the headmaster,
// or the student/parent who owns the document record.
func (s *Server) handleDocumentFile(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "student", "parent", "treasurer", "teacher", "discipline", "piket", "admin_tu", "headmaster", "developer")
	if !ok {
		return
	}
	blobID := r.PathValue("blobID")
	if !s.canReadDocument(r.Context(), authVal, blobID) {
		writeError(w, http.StatusForbidden, "Akses berkas ditolak.")
		return
	}
	mimeType, data, err := s.storeDB.DocumentBlob(r.Context(), blobID)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", mimeType)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Disposition", `inline; filename="dokumen"`)
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(data)
}

func (s *Server) canReadDocument(ctx context.Context, auth requestAuth, blobID string) bool {
	if auth.user.Role == "admin_tu" || auth.user.Role == "headmaster" {
		return true
	}
	if auth.user.Role != "student" && auth.user.Role != "parent" && auth.user.Role != "teacher" {
		return false
	}
	raw, err := s.storeDB.GetState(ctx)
	if err != nil || raw == nil {
		return false
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		return false
	}
	// Teachers may open submitted task files, never student identity documents.
	if auth.user.Role != "teacher" {
		for _, item := range asMapSlice(doc["studentDocuments"]) {
			if strVal(item, "blobId") != blobID {
				continue
			}
			return strVal(item, "studentId") == auth.user.StudentProfileID
		}
	}
	for _, item := range asMapSlice(doc["taskSubmissions"]) {
		if strVal(item, "blobId") != blobID {
			continue
		}
		if auth.user.Role == "teacher" {
			return true
		}
		return strVal(item, "studentId") == auth.user.StudentProfileID
	}
	return false
}

const maxTaskBytes = 10 << 20

func (s *Server) handleStudentTaskSubmitForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "student")
	if !ok {
		return
	}
	studentID := authVal.user.StudentProfileID
	if studentID == "" {
		redirectWithFlash(w, r, "/", "Akun ini belum terhubung ke profil siswa. Hubungi Admin TU.", "danger")
		return
	}
	fail := func(message string) {
		redirectWithFlash(w, r, "/student/tasks", message, "danger")
	}
	if err := r.ParseMultipartForm(maxTaskBytes); err != nil {
		fail("Berkas terlalu besar atau tidak dapat dibaca (maksimal 10 MB).")
		return
	}
	taskTitle := strings.TrimSpace(r.FormValue("task_title"))
	assignmentID := strings.TrimSpace(r.FormValue("assignment_id"))
	if taskTitle == "" && assignmentID == "" {
		fail("Pilih tugas dari guru atau isi judul tugas.")
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		fail("Pilih berkas tugas terlebih dahulu.")
		return
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, maxTaskBytes+1))
	if err != nil {
		fail("Gagal membaca berkas tugas.")
		return
	}
	if len(data) == 0 || len(data) > maxTaskBytes {
		fail("Ukuran berkas harus antara 1 byte dan 10 MB.")
		return
	}
	sample := data
	if len(sample) > 512 {
		sample = sample[:512]
	}
	mimeType := http.DetectContentType(sample)
	if !map[string]bool{"application/pdf": true, "image/jpeg": true, "image/png": true}[mimeType] {
		fail("Jenis berkas tugas harus PDF, JPG, atau PNG.")
		return
	}
	blobID, err := s.storeDB.PutDocumentBlob(r.Context(), mimeType, data)
	if err != nil {
		fail("Gagal menyimpan berkas tugas di server.")
		return
	}
	fileName := filepath.Base(header.Filename)
	if fileName == "" || fileName == "." {
		fail("Nama berkas tugas tidak terbaca. Silakan pilih ulang berkas.")
		return
	}
	fileSizeKB := (len(data) + 1023) / 1024
	if err := s.mutateStateDoc(r.Context(), func(doc map[string]any) error {
		return state.SubmitStudentTask(doc, studentID, assignmentID, taskTitle, fileName, blobID, mimeType, fileSizeKB, time.Now())
	}); err != nil {
		if deleteErr := s.storeDB.DeleteDocumentBlob(r.Context(), blobID); deleteErr != nil {
			log.Printf("delete orphan task blob failed: %v", deleteErr)
		}
		fail("Berkas tersimpan tetapi gagal dicatat: " + err.Error())
		return
	}
	redirectWithFlash(w, r, "/student/tasks", "Tugas praktik berhasil diunggah dan dikirim ke Guru Mapel.", "success")
}

func (s *Server) handleStudentPklCheckinForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "student")
	if !ok {
		return
	}
	studentID := authVal.user.StudentProfileID
	if studentID == "" {
		redirectWithFlash(w, r, "/", "Akun ini belum terhubung ke profil siswa. Hubungi Admin TU.", "danger")
		return
	}
	_ = r.ParseForm()
	lat, errLat := strconv.ParseFloat(r.FormValue("lat"), 64)
	lng, errLng := strconv.ParseFloat(r.FormValue("lng"), 64)
	if errLat != nil || errLng != nil {
		redirectWithFlash(w, r, "/student/academic", "Lokasi GPS tidak terbaca. Aktifkan izin lokasi lalu coba lagi.", "danger")
		return
	}
	if err := s.mutateStateDoc(r.Context(), func(doc map[string]any) error {
		return state.AddPklCheckin(doc, studentID, lat, lng, time.Now())
	}); err != nil {
		redirectWithFlash(w, r, "/student/academic", "Presensi gagal dicatat: "+err.Error(), "danger")
		return
	}
	redirectWithFlash(w, r, "/student/academic", "Presensi lokasi tercatat dan jarak ke titik mitra sudah dihitung server.", "success")
}

func (s *Server) handleStudentPklJournalForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "student")
	if !ok {
		return
	}
	_ = r.ParseForm()
	studentID := authVal.user.StudentProfileID
	if studentID == "" {
		redirectWithFlash(w, r, "/", "Akun ini belum terhubung ke profil siswa. Hubungi Admin TU.", "danger")
		return
	}
	if err := s.mutateStateDoc(r.Context(), func(doc map[string]any) error {
		return state.AddPklJournal(doc, studentID, r.FormValue("activity_title"), r.FormValue("competency"), r.FormValue("photo_blob_id"), time.Now())
	}); err != nil {
		redirectWithFlash(w, r, "/student/academic", "Perubahan gagal disimpan: "+err.Error(), "danger")
		return
	}
	redirectWithFlash(w, r, "/student/academic", "Jurnal kegiatan harian PKL berhasil disimpan dan menunggu persetujuan PIN DUDI.", "success")
}

func (s *Server) handleStudentBmwForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "student")
	if !ok {
		return
	}
	_ = r.ParseForm()
	studentID := authVal.user.StudentProfileID
	if studentID == "" {
		redirectWithFlash(w, r, "/", "Akun ini belum terhubung ke profil siswa. Hubungi Admin TU.", "danger")
		return
	}
	if err := s.mutateStateDoc(r.Context(), func(doc map[string]any) error {
		return state.UpdateBmwChoice(doc, studentID, r.FormValue("choice"))
	}); err != nil {
		redirectWithFlash(w, r, "/student/academic", "Perubahan gagal disimpan: "+err.Error(), "danger")
		return
	}
	redirectWithFlash(w, r, "/student/academic", "Pilihan jalur karir masa depan BMW berhasil diperbarui.", "success")
}

func (s *Server) handleStudentBkkApplyForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "student")
	if !ok {
		return
	}
	_ = r.ParseForm()
	studentID := authVal.user.StudentProfileID
	if studentID == "" {
		redirectWithFlash(w, r, "/", "Akun ini belum terhubung ke profil siswa. Hubungi Admin TU.", "danger")
		return
	}
	if err := s.mutateStateDoc(r.Context(), func(doc map[string]any) error {
		return state.ApplyBkkJob(doc, studentID, r.FormValue("job_id"), time.Now())
	}); err != nil {
		redirectWithFlash(w, r, "/student/academic", "Perubahan gagal disimpan: "+err.Error(), "danger")
		return
	}
	redirectWithFlash(w, r, "/student/academic", "Lamaran kerja BKK beserta portofolio Rapor Holistik 360° berhasil dikirim.", "success")
}

func (s *Server) handleStudentExpenseAddForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "student")
	if !ok {
		return
	}
	_ = r.ParseForm()
	amt, _ := strconv.Atoi(r.FormValue("amount"))
	studentID := authVal.user.StudentProfileID
	if studentID == "" {
		redirectWithFlash(w, r, "/", "Akun ini belum terhubung ke profil siswa. Hubungi Admin TU.", "danger")
		return
	}
	if err := s.mutateStateDoc(r.Context(), func(doc map[string]any) error {
		return state.AddStudentExpense(doc, studentID, "ALAT_PRAKTIK", r.FormValue("title"), amt, r.FormValue("note"), time.Now())
	}); err != nil {
		redirectWithFlash(w, r, "/student/academic", "Perubahan gagal disimpan: "+err.Error(), "danger")
		return
	}
	redirectWithFlash(w, r, "/student/academic", "Catatan pengeluaran alat praktik berhasil ditambahkan.", "success")
}

// Parent Handlers
func (s *Server) handleParentRedirect(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/parent/dashboard", http.StatusFound)
}

func (s *Server) handleParentPage(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "parent")
	if !ok {
		return
	}
	tab := r.PathValue("tab")
	if tab == "" {
		tab = "dashboard"
	}
	if !roleTabExists("parent", tab) {
		s.renderNotFoundUI(w, r)
		return
	}
	doc, _ := s.loadOrSeedState(r.Context())
	shell := s.buildRoleShell(r.Context(), authVal, tab, r.URL.Query().Get("flash"), r.URL.Query().Get("kind"))
	user := authVal.user
	// FR-IDN-02: a parent may follow several children; switch the active child.
	if childID := strings.TrimSpace(r.URL.Query().Get("child")); childID != "" {
		for _, c := range state.ChildrenOfParent(doc, authVal.user.ID) {
			if c == childID {
				u := *authVal.user
				u.StudentProfileID = childID
				user = &u
				break
			}
		}
	}
	data := s.buildParentPortal(r.Context(), doc, shell, user, tab)
	renderComponent(w, r, http.StatusOK, layout.Base(shell, pages.ParentPortal(data)))
}

func (s *Server) handleParentConsultationForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "parent")
	if !ok {
		return
	}
	_ = r.ParseForm()
	studentID := authVal.user.StudentProfileID
	if studentID == "" {
		redirectWithFlash(w, r, "/", "Akun ini belum terhubung ke profil siswa. Hubungi Admin TU.", "danger")
		return
	}
	if err := s.mutateStateDoc(r.Context(), func(doc map[string]any) error {
		return state.BookCareerConsultation(doc, studentID, r.FormValue("chosen_path"), r.FormValue("topic_note"), time.Now())
	}); err != nil {
		redirectWithFlash(w, r, "/parent/future-plan", "Perubahan gagal disimpan: "+err.Error(), "danger")
		return
	}
	redirectWithFlash(w, r, "/parent/future-plan", "Permohonan jadwal konsultasi karir BMW telah dikirim ke Guru BK.", "success")
}

func (s *Server) handleParentLeaveForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "parent")
	if !ok {
		return
	}
	_ = r.ParseForm()
	studentID := authVal.user.StudentProfileID
	if studentID == "" {
		redirectWithFlash(w, r, "/parent/services", "Akun wali belum terhubung ke profil siswa.", "danger")
		return
	}
	leaveDate, err := time.Parse("2006-01-02", strings.TrimSpace(r.FormValue("leave_date")))
	if err != nil {
		redirectWithFlash(w, r, "/parent/services", "Tanggal izin tidak valid.", "danger")
		return
	}
	if strings.TrimSpace(r.FormValue("leave_note")) == "" {
		redirectWithFlash(w, r, "/parent/services", "Keterangan izin wajib diisi.", "danger")
		return
	}
	if _, err := s.storeDB.CreateParentLeaveRequest(r.Context(), studentID,
		r.FormValue("leave_type"), leaveDate, r.FormValue("leave_note")); err != nil {
		redirectWithFlash(w, r, "/parent/services", "Izin gagal disimpan: "+err.Error(), "danger")
		return
	}
	redirectWithFlash(w, r, "/parent/services", "Permohonan izin tersimpan dan menunggu verifikasi guru piket. Presensi berubah setelah disetujui.", "success")
}

// Treasurer Handlers
func (s *Server) handleTreasurerRedirect(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/treasurer/dashboard", http.StatusFound)
}

func (s *Server) handleTreasurerPage(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "treasurer")
	if !ok {
		return
	}
	tab := r.PathValue("tab")
	if tab == "" {
		tab = "dashboard"
	}
	if !roleTabExists("treasurer", tab) {
		s.renderNotFoundUI(w, r)
		return
	}
	doc, _ := s.loadStateForRole(r.Context(), authVal.user.Role)
	shell := s.buildRoleShell(r.Context(), authVal, tab, r.URL.Query().Get("flash"), r.URL.Query().Get("kind"))
	data := s.buildTreasurerPortal(r.Context(), doc, shell, authVal.user, tab)
	renderComponent(w, r, http.StatusOK, layout.Base(shell, pages.TreasurerPortal(data)))
}

func (s *Server) handleTreasurerScholarshipForm(w http.ResponseWriter, r *http.Request) {
	_, ok := requireWebRole(w, r, "treasurer")
	if !ok {
		return
	}
	_ = r.ParseForm()
	pct, _ := strconv.Atoi(r.FormValue("discount_percent"))
	if err := s.mutateStateDoc(r.Context(), func(doc map[string]any) error {
		return state.UpdateScholarship(doc, r.FormValue("student_id"), r.FormValue("scholarship_type"), pct)
	}); err != nil {
		redirectWithFlash(w, r, "/treasurer/dashboard", "Perubahan gagal disimpan: "+err.Error(), "danger")
		return
	}
	redirectWithFlash(w, r, "/treasurer/dashboard", "Potongan beasiswa siswa dan nominal tagihan SPP berhasil dihitung ulang.", "success")
}

func (s *Server) handleTreasurerTariffForm(w http.ResponseWriter, r *http.Request) {
	_, ok := requireWebRole(w, r, "treasurer")
	if !ok {
		return
	}
	_ = r.ParseForm()
	amount, _ := strconv.ParseInt(r.FormValue("amount"), 10, 64)
	dueDay, _ := strconv.Atoi(r.FormValue("due_day"))
	if err := s.mutateStateDoc(r.Context(), func(doc map[string]any) error {
		return state.UpsertFeeTariff(doc, r.FormValue("fee_type"), r.FormValue("major_code"),
			r.FormValue("grade_level"), amount, dueDay, time.Now())
	}); err != nil {
		redirectWithFlash(w, r, "/treasurer/billing", "Tarif gagal disimpan: "+err.Error(), "danger")
		return
	}
	redirectWithFlash(w, r, "/treasurer/billing", "Tarif resmi tersimpan. Tagihan lama tidak diubah.", "success")
}

func (s *Server) handleTreasurerGenerateInvoicesForm(w http.ResponseWriter, r *http.Request) {
	_, ok := requireWebRole(w, r, "treasurer")
	if !ok {
		return
	}
	_ = r.ParseForm()
	period := strings.TrimSpace(r.FormValue("period"))
	var result state.InvoiceRunResult
	if err := s.mutateStateDoc(r.Context(), func(doc map[string]any) error {
		value, err := state.GenerateMonthlyInvoices(doc, period, time.Now())
		result = value
		return err
	}); err != nil {
		redirectWithFlash(w, r, "/treasurer/billing", "Gagal membuat tagihan: "+err.Error(), "danger")
		return
	}
	redirectWithFlash(w, r, "/treasurer/billing", fmt.Sprintf(
		"Tagihan %s: %d dibuat, %d sudah ada, %d tanpa tarif, %d beasiswa penuh.",
		result.Period, result.Created, result.Skipped, result.NoTariff, result.Discounted), "success")
}

func (s *Server) handleTreasurerWaReminderForm(w http.ResponseWriter, r *http.Request) {
	_, ok := requireWebRole(w, r, "treasurer")
	if !ok {
		return
	}
	_ = r.ParseForm()
	invoiceID := strings.TrimSpace(r.FormValue("invoice_id"))
	doc, err := s.loadOrSeedState(r.Context())
	if err != nil {
		redirectWithFlash(w, r, "/treasurer/dashboard", "Data tagihan gagal dibaca.", "danger")
		return
	}
	var studentID, studentName, period string
	var finalAmount, paidAmount int
	found := false
	for _, item := range asMapSlice(doc["invoices"]) {
		if strVal(item, "id") == invoiceID {
			studentID = strVal(item, "studentId")
			studentName = strVal(item, "studentName")
			period = strVal(item, "periodMonthYear")
			finalAmount = intVal(item, "finalAmount")
			paidAmount = intVal(item, "paidAmount")
			found = true
			break
		}
	}
	if !found {
		redirectWithFlash(w, r, "/treasurer/dashboard", "Tagihan tidak ditemukan.", "danger")
		return
	}
	contact, hasParent, err := s.storeDB.ParentWAContact(r.Context(), studentID)
	if err != nil || !hasParent || !contact.WAAllowed() {
		_ = s.storeDB.EnqueueNotification(r.Context(), contact.Phone, "Pengingat SPP untuk "+studentName, "SKIPPED_NO_CONSENT", "wali belum verifikasi atau opt-out")
		redirectWithFlash(w, r, "/treasurer/dashboard", "Pengingat tidak dikirim: wali belum memverifikasi WhatsApp atau memilih berhenti.", "danger")
		return
	}
	message := fmt.Sprintf("Pengingat pembayaran SPP %s periode %s: tagihan Rp%d, terbayar Rp%d. Mohon selesaikan sesuai ketentuan sekolah.", studentName, period, finalAmount, paidAmount)
	jobID, err := s.storeDB.EnqueueOutgoingNotification(r.Context(), contact.Phone, message)
	if err != nil {
		redirectWithFlash(w, r, "/treasurer/dashboard", "Pengingat gagal diantrekan: "+err.Error(), "danger")
		return
	}
	if err := s.cache.SignalNotification(r.Context(), jobID); err != nil {
		log.Printf("[wa] signal queue %s: %v (sweep akan mengambilnya)", jobID, err)
	}
	if err := s.mutateStateDoc(r.Context(), func(doc map[string]any) error {
		return state.SendWaBillingReminder(doc, invoiceID, time.Now())
	}); err != nil {
		redirectWithFlash(w, r, "/treasurer/dashboard", "Pesan terkirim tetapi timestamp gagal disimpan: "+err.Error(), "warning")
		return
	}
	redirectWithFlash(w, r, "/treasurer/dashboard", "Pengingat pembayaran SPP diantrekan ke WhatsApp Orang Tua; status terlihat di antrean notifikasi.", "success")
}

func (s *Server) handleTreasurerCashPaymentForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "treasurer")
	if !ok {
		return
	}
	_ = r.ParseForm()
	// A 6-digit PIN is guessable, so wrong attempts are throttled per treasurer
	// account instead of being retried without limit.
	pinKey := "pinfail:cash:" + authVal.user.ID
	if s.cache != nil {
		failures, err := s.cache.LoginFailureCount(r.Context(), pinKey)
		if err != nil {
			redirectWithFlash(w, r, "/treasurer/billing", "Layanan otorisasi sedang sibuk. Coba lagi nanti.", "danger")
			return
		}
		if failures >= 5 {
			redirectWithFlash(w, r, "/treasurer/billing", "Terlalu banyak percobaan PIN. Tunggu 10 menit sebelum mencoba lagi.", "danger")
			return
		}
	}
	amt, _ := strconv.ParseInt(r.FormValue("amount"), 10, 64)
	err := s.mutateStateDoc(r.Context(), func(doc map[string]any) error {
		return state.RecordCashPayment(doc, r.FormValue("invoice_id"), amt, r.FormValue("pin"), s.cfg.TreasurerPin, authVal.user.ID, authVal.user.FullName, s.cfg.ReceiptSecret, time.Now())
	})
	if err != nil {
		if s.cache != nil {
			_, _ = s.cache.RecordLoginFailure(r.Context(), pinKey, 10*time.Minute)
		}
		redirectWithFlash(w, r, "/treasurer/billing", err.Error(), "danger")
		return
	}
	if s.cache != nil {
		_ = s.cache.ClearLoginFailures(r.Context(), pinKey)
	}
	redirectWithFlash(w, r, "/treasurer/billing", "Pembayaran tunai berhasil diverifikasi PIN 6-digit dan dibukukan ke Buku Kas Append-Only.", "success")
}

func (s *Server) handleTreasurerDispensationForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "treasurer")
	if !ok {
		return
	}
	_ = r.ParseForm()
	if err := s.mutateStateDoc(r.Context(), func(doc map[string]any) error {
		return state.GrantDispensation(doc, r.FormValue("student_id"), r.FormValue("reason"), authVal.user.FullName, time.Now())
	}); err != nil {
		redirectWithFlash(w, r, "/treasurer/exam-clearance", "Perubahan gagal disimpan: "+err.Error(), "danger")
		return
	}
	redirectWithFlash(w, r, "/treasurer/exam-clearance", "Dispensasi Ujian 7 Hari berhasil diterbitkan. Pintu ujian CBT siswa kini terbuka.", "success")
}

func (s *Server) handleTreasurerReversalForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "treasurer")
	if !ok {
		return
	}
	_ = r.ParseForm()
	if s.cache != nil {
		attempts, err := s.cache.IncrementCounter(r.Context(), "ratelimit:reversal:"+authVal.user.ID, 10*time.Minute)
		if err != nil {
			redirectWithFlash(w, r, "/treasurer/reports", "Layanan otorisasi sedang sibuk. Coba lagi nanti.", "danger")
			return
		}
		if attempts > 10 {
			redirectWithFlash(w, r, "/treasurer/reports", "Terlalu banyak percobaan OTP. Minta kode baru kepada Kepala Sekolah.", "danger")
			return
		}
	}
	ledgerID, _ := strconv.ParseInt(r.FormValue("ledger_id"), 10, 64)
	err := s.mutateStateDoc(r.Context(), func(doc map[string]any) error {
		return state.ExecuteReversal(doc, ledgerID, r.FormValue("reason"), r.FormValue("otp"), authVal.user.ID, authVal.user.FullName, s.cfg.ReceiptSecret, time.Now())
	})
	if err != nil {
		redirectWithFlash(w, r, "/treasurer/reports", err.Error(), "danger")
		return
	}
	redirectWithFlash(w, r, "/treasurer/reports", "Jurnal Pembalik (Reversal Void) berhasil diposting ke Buku Kas dengan otorisasi OTP Kepala Sekolah.", "success")
}

// Teacher Handlers
func (s *Server) handleTeacherRedirect(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/teacher/dashboard", http.StatusFound)
}

// handleTeacherProctorFragment renders the live proctor table for polling (FR-CBT-08).
func (s *Server) handleTeacherProctorFragment(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "teacher")
	if !ok {
		return
	}
	doc, _ := s.loadStateForRole(r.Context(), "teacher")
	shell := s.buildRoleShell(r.Context(), authVal, "exam-control", "", "")
	data := s.buildTeacherPortal(r.Context(), doc, shell, authVal.user, "exam-control", "")
	renderComponent(w, r, http.StatusOK, pages.ProctorTable(data.ProctorStudents, data.Shell.CSRFToken))
}

// handleTeacherResitForm schedules a remedial/supplementary exam (FR-CBT-14).
func (s *Server) handleTeacherResitForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "teacher")
	if !ok {
		return
	}
	_ = r.ParseForm()
	studentID := strings.TrimSpace(r.FormValue("student_id"))
	doc, _ := s.loadStateForRole(r.Context(), authVal.user.Role)
	if !s.teacherCanViewStudentRapor(r.Context(), authVal.user, doc, studentID) {
		redirectWithFlash(w, r, "/teacher/exam-control", "Siswa ini bukan di kelas yang Anda ampu.", "danger")
		return
	}
	maxAttempts, _ := strconv.Atoi(r.FormValue("max_attempts"))
	if err := s.mutateStateDoc(r.Context(), func(doc map[string]any) error {
		_, err := state.ScheduleResitExam(doc, studentID, r.FormValue("subject_id"),
			r.FormValue("reason"), r.FormValue("grading_policy"), maxAttempts, time.Now())
		return err
	}); err != nil {
		redirectWithFlash(w, r, "/teacher/exam-control", "Jadwal susulan gagal: "+err.Error(), "danger")
		return
	}
	redirectWithFlash(w, r, "/teacher/exam-control", "Jadwal ujian susulan/remedial tersimpan.", "success")
}

// handleTeacherImpactNoteForm records a teacher's right-of-reply note (FR-TCH-05).
func (s *Server) handleTeacherImpactNoteForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "teacher")
	if !ok {
		return
	}
	_ = r.ParseForm()
	note := strings.TrimSpace(r.FormValue("note"))
	if len(note) < 5 {
		redirectWithFlash(w, r, "/teacher/dashboard", "Catatan wajib diisi (min. 5 karakter).", "danger")
		return
	}
	if err := s.mutateStateDoc(r.Context(), func(doc map[string]any) error {
		return state.AddTeacherImpactNote(doc, authVal.user.FullName, note, time.Now())
	}); err != nil {
		redirectWithFlash(w, r, "/teacher/dashboard", "Catatan gagal disimpan: "+err.Error(), "danger")
		return
	}
	redirectWithFlash(w, r, "/teacher/dashboard", "Catatan hak jawab terkirim; menunggu tinjauan kepsek.", "success")
}

// handleTeacherAttitudeSurveyForm records an attitude questionnaire and its MAD (FR-AKD-06).
func (s *Server) handleTeacherAttitudeSurveyForm(w http.ResponseWriter, r *http.Request) {
	_, ok := requireWebRole(w, r, "teacher")
	if !ok {
		return
	}
	_ = r.ParseForm()
	responses, valid := state.ParseAttitudeResponses(r.FormValue("responses"))
	if !valid {
		redirectWithFlash(w, r, "/teacher/classroom", "Jawaban harus 1..5 dipisah koma (mis. 4,5,4,3).", "danger")
		return
	}
	var stats state.AttitudeStats
	if err := s.mutateStateDoc(r.Context(), func(doc map[string]any) error {
		var err error
		stats, err = state.RecordAttitudeSurvey(doc, r.FormValue("student_id"), responses, time.Now())
		return err
	}); err != nil {
		redirectWithFlash(w, r, "/teacher/classroom", "Gagal: "+err.Error(), "danger")
		return
	}
	redirectWithFlash(w, r, "/teacher/classroom", fmt.Sprintf("Kuesioner tersimpan. MAD=%.2f (mean=%.2f).", stats.MAD, stats.Mean), "success")
}

// handleTeacherEssayDraftForm generates an AI draft for an essay (FR-CBT-06).
// The draft is never final; the teacher reviews and finalizes the grade.
func (s *Server) handleTeacherEssayDraftForm(w http.ResponseWriter, r *http.Request) {
	_, ok := requireWebRole(w, r, "teacher")
	if !ok {
		return
	}
	_ = r.ParseForm()
	studentID := strings.TrimSpace(r.FormValue("student_id"))
	question := strings.TrimSpace(r.FormValue("question"))
	answer := strings.TrimSpace(r.FormValue("answer"))
	if studentID == "" || question == "" || answer == "" {
		redirectWithFlash(w, r, "/teacher/exam-control", "ID siswa, soal, dan jawaban wajib diisi.", "danger")
		return
	}
	if s.aiClient == nil || !s.aiClient.Enabled() {
		redirectWithFlash(w, r, "/teacher/exam-control", "AI belum dikonfigurasi (WESMK_AI_API_KEY).", "danger")
		return
	}
	prompt := "Nilai jawaban esai berikut secara objektif dengan rubrik. Soal: " + question + "\nJawaban: " + answer
	draft, err := s.aiClient.Analyze(r.Context(), "essay", prompt)
	if err != nil || strings.TrimSpace(draft) == "" {
		redirectWithFlash(w, r, "/teacher/exam-control", "Draf AI gagal dibuat.", "danger")
		return
	}
	if err := s.mutateStateDoc(r.Context(), func(doc map[string]any) error {
		return state.SaveEssayDraft(doc, studentID, question, answer, draft, time.Now())
	}); err != nil {
		redirectWithFlash(w, r, "/teacher/exam-control", "Gagal menyimpan draf: "+err.Error(), "danger")
		return
	}
	redirectWithFlash(w, r, "/teacher/exam-control", "Draf AI tersimpan (bukan nilai final). Silakan tinjau dan sahkan.", "success")
}

// handleTeacherJournalApproveForm records a pengurus approval of a class journal
// and reports whether the two-pengurus threshold is met (FR-AKD-13).
func (s *Server) handleTeacherJournalApproveForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "teacher", "piket", "discipline")
	if !ok {
		return
	}
	_ = r.ParseForm()
	classroomID := strings.TrimSpace(r.FormValue("classroom_id"))
	dateStr := strings.TrimSpace(r.FormValue("date"))
	if classroomID == "" || dateStr == "" {
		redirectWithFlash(w, r, "/teacher/classroom", "Kelas dan tanggal wajib diisi.", "danger")
		return
	}
	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		redirectWithFlash(w, r, "/teacher/classroom", "Format tanggal tidak valid.", "danger")
		return
	}
	if err := s.storeDB.AddJournalApproval(r.Context(), classroomID, date, authVal.user.ID); err != nil {
		redirectWithFlash(w, r, "/teacher/classroom", "Gagal menyimpan persetujuan: "+err.Error(), "danger")
		return
	}
	count, _ := s.storeDB.JournalApprovalCount(r.Context(), classroomID, date)
	s.auditAccount(r.Context(), authVal, "journal.approve", classroomID, "", map[string]any{"date": dateStr, "approvals": count})
	if count >= 2 {
		redirectWithFlash(w, r, "/teacher/classroom", "Jurnal tervalidasi oleh 2 pengurus.", "success")
	} else {
		redirectWithFlash(w, r, "/teacher/classroom", "Persetujuan tersimpan (1 pengurus). Butuh 1 pengurus lagi.", "success")
	}
}

// handleHeadmasterImpactReviewForm marks a teacher note as reviewed (FR-TCH-05).
func (s *Server) handleHeadmasterImpactReviewForm(w http.ResponseWriter, r *http.Request) {
	_, ok := requireWebRole(w, r, "headmaster")
	if !ok {
		return
	}
	_ = r.ParseForm()
	if err := s.mutateStateDoc(r.Context(), func(doc map[string]any) error {
		return state.ReviewTeacherImpactNote(doc, r.FormValue("teacher_name"), r.FormValue("note_id"), time.Now())
	}); err != nil {
		redirectWithFlash(w, r, "/headmaster/executive", "Tinjauan gagal: "+err.Error(), "danger")
		return
	}
	redirectWithFlash(w, r, "/headmaster/executive", "Catatan guru ditandai telah ditinjau.", "success")
}

func (s *Server) handleTeacherPage(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "teacher")
	if !ok {
		return
	}
	tab := r.PathValue("tab")
	if tab == "" {
		tab = "dashboard"
	}
	if !roleTabExists("teacher", tab) {
		s.renderNotFoundUI(w, r)
		return
	}
	doc, _ := s.loadStateForRole(r.Context(), authVal.user.Role)
	shell := s.buildRoleShell(r.Context(), authVal, tab, r.URL.Query().Get("flash"), r.URL.Query().Get("kind"))
	data := s.buildTeacherPortal(r.Context(), doc, shell, authVal.user, tab, r.URL.Query().Get("classroom"))
	renderComponent(w, r, http.StatusOK, layout.Base(shell, pages.TeacherPortal(data)))
}

func (s *Server) handleTeacherAlertPiketForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "teacher")
	if !ok {
		return
	}
	if err := s.mutateStateDoc(r.Context(), func(doc map[string]any) error {
		return state.AlertPiketAbsent(doc, authVal.user.FullName)
	}); err != nil {
		redirectWithFlash(w, r, "/teacher/dashboard", "Perubahan gagal disimpan: "+err.Error(), "danger")
		return
	}
	redirectWithFlash(w, r, "/teacher/dashboard", "Sinyal izin darurat berhasil dikirim ke Radar Guru Piket untuk penugasan Guru Inval.", "warning")
}

func (s *Server) handleTeacherJournalForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "teacher")
	if !ok {
		return
	}
	_ = r.ParseForm()
	scheduleID := strings.TrimSpace(r.FormValue("schedule_id"))
	if scheduleID == "" {
		redirectWithFlash(w, r, "/teacher/classroom", "Pilih slot jadwal hari ini sebelum menyimpan agenda.", "danger")
		return
	}
	if err := s.storeDB.SaveClassJournal(r.Context(), scheduleID, authVal.user.ID, schoolDate(),
		r.FormValue("topic"), r.FormValue("notes"), r.FormValue("ai_notes")); err != nil {
		redirectWithFlash(w, r, "/teacher/classroom", "Agenda gagal disimpan: "+err.Error(), "danger")
		return
	}
	redirectWithFlash(w, r, "/teacher/classroom", "Agenda tersimpan untuk slot jadwal dan tanggal ini.", "success")
}

func (s *Server) handleTeacherCreateAssignmentForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "teacher")
	if !ok {
		return
	}
	_ = r.ParseForm()
	classroomID := strings.TrimSpace(r.FormValue("classroom_id"))
	if classroomID == "" {
		redirectWithFlash(w, r, "/teacher/classroom", "Pilih kelas yang Anda ampu.", "danger")
		return
	}
	allowed, err := s.storeDB.TeacherTeachesClassroom(r.Context(), authVal.user.ID, classroomID)
	if err != nil || !allowed {
		redirectWithFlash(w, r, "/teacher/classroom", "Anda tidak mengampu kelas tersebut.", "danger")
		return
	}
	class, err := s.storeDB.ClassroomByID(r.Context(), classroomID)
	if err != nil {
		redirectWithFlash(w, r, "/teacher/classroom", "Kelas tidak ditemukan.", "danger")
		return
	}
	if err := s.mutateStateDoc(r.Context(), func(doc map[string]any) error {
		return state.CreateAssignment(doc, authVal.user.ID, authVal.user.FullName,
			class.Name, r.FormValue("subject_name"),
			r.FormValue("title"), r.FormValue("description"), r.FormValue("due_date"), time.Now())
	}); err != nil {
		redirectWithFlash(w, r, "/teacher/classroom", "Tugas gagal dibuat: "+err.Error(), "danger")
		return
	}
	redirectWithFlash(w, r, "/teacher/classroom", "Tugas baru dipublikasikan ke kelas.", "success")
}

func (s *Server) handleTeacherTaskGradeForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "teacher")
	if !ok {
		return
	}
	_ = r.ParseForm()
	score, err := strconv.Atoi(r.FormValue("score"))
	if err != nil || score < 0 || score > 100 {
		redirectWithFlash(w, r, "/teacher/classroom", "Nilai harus berupa angka 0-100.", "danger")
		return
	}
	taskID := r.FormValue("task_id")
	doc, _ := s.loadStateForRole(r.Context(), authVal.user.Role)
	if !s.teacherOwnsTask(r.Context(), authVal.user, doc, taskID) {
		redirectWithFlash(w, r, "/teacher/classroom", "Tugas ini bukan milik kelas yang Anda ampu.", "danger")
		return
	}
	if err := s.mutateStateDoc(r.Context(), func(doc map[string]any) error {
		return state.GradeTaskSubmission(doc, taskID, score, time.Now())
	}); err != nil {
		redirectWithFlash(w, r, "/teacher/classroom", "Nilai gagal disimpan: "+err.Error(), "danger")
		return
	}
	redirectWithFlash(w, r, "/teacher/classroom", "Nilai tugas berhasil disimpan dan terlihat oleh siswa.", "success")
}

func (s *Server) handleTeacherToggleAlpaForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "teacher")
	if !ok {
		return
	}
	_ = r.ParseForm()
	classroomID := strings.TrimSpace(r.FormValue("classroom_id"))
	studentID := strings.TrimSpace(r.FormValue("student_id"))
	if classroomID == "" || studentID == "" {
		redirectWithFlash(w, r, "/teacher/classroom", "Data siswa/kelas tidak lengkap.", "danger")
		return
	}
	allowed, err := s.storeDB.TeacherCanManageClassroom(r.Context(), authVal.user.ID, classroomID, schoolDate())
	if err != nil || !allowed {
		redirectWithFlash(w, r, "/teacher/classroom", "Anda tidak berhak mengubah presensi kelas ini.", "danger")
		return
	}
	current := ""
	roster, err := s.storeDB.ClassroomRoster(r.Context(), classroomID, schoolDate())
	if err != nil {
		redirectWithFlash(w, r, "/teacher/classroom", "Presensi gagal dibaca: "+err.Error(), "danger")
		return
	}
	for _, row := range roster {
		if row.StudentAppID == studentID {
			current = row.Status
			break
		}
	}
	status := "ALPA_BOLOS"
	source := "Koreksi guru dari portal"
	if current == "ALPA_BOLOS" {
		status = "HADIR_GERBANG"
	}
	if _, err := s.storeDB.UpsertStudentAttendance(r.Context(), studentID, schoolDate(), status, source); err != nil {
		redirectWithFlash(w, r, "/teacher/classroom", "Presensi gagal disimpan: "+err.Error(), "danger")
		return
	}
	redirectWithFlash(w, r, "/teacher/classroom", "Status kehadiran siswa di kelas berhasil diperbarui.", "success")
}

func (s *Server) handleTeacherAddQuestionForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "teacher")
	if !ok {
		return
	}
	_ = r.ParseForm()
	subjectName := strings.TrimSpace(r.FormValue("subject_name"))
	if subjectName == "" {
		redirectWithFlash(w, r, "/teacher/question-bank", "Pilih mata pelajaran sebelum menyimpan soal.", "danger")
		return
	}
	if err := s.mutateStateDoc(r.Context(), func(doc map[string]any) error {
		return state.AddExamQuestion(doc, authVal.user.ID, subjectName, r.FormValue("kd_code"), r.FormValue("question_type"), r.FormValue("question_text"), r.FormValue("opt_a"), r.FormValue("opt_b"), r.FormValue("opt_c"), r.FormValue("opt_d"), r.FormValue("correct_key"), r.FormValue("essay_rubric"), time.Now())
	}); err != nil {
		redirectWithFlash(w, r, "/teacher/question-bank", "Perubahan gagal disimpan: "+err.Error(), "danger")
		return
	}
	redirectWithFlash(w, r, "/teacher/question-bank", "Soal baru berhasil ditambahkan ke Bank Soal Kejuruan di server.", "success")
}

func (s *Server) handleTeacherDeleteQuestionForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "teacher")
	if !ok {
		return
	}
	_ = r.ParseForm()
	questionID := strings.TrimSpace(r.FormValue("question_id"))
	deleted := false
	if err := s.mutateStateDoc(r.Context(), func(doc map[string]any) error {
		deleted = state.DeleteExamQuestion(doc, questionID, authVal.user.ID)
		return nil
	}); err != nil {
		redirectWithFlash(w, r, "/teacher/question-bank", "Perubahan gagal disimpan: "+err.Error(), "danger")
		return
	}
	if !deleted {
		redirectWithFlash(w, r, "/teacher/question-bank", "Soal tidak ditemukan atau bukan milik Anda.", "danger")
		return
	}
	s.auditAccount(r.Context(), authVal, "exam_question.delete", questionID, "", nil)
	redirectWithFlash(w, r, "/teacher/question-bank", "Soal berhasil dihapus dan nomor urut telah disesuaikan.", "success")
}

func (s *Server) handleTeacherProctorUnlockForm(w http.ResponseWriter, r *http.Request) {
	_, ok := requireWebRole(w, r, "teacher")
	if !ok {
		return
	}
	_ = r.ParseForm()
	studentID := strings.TrimSpace(r.FormValue("student_id"))
	token := strings.TrimSpace(r.FormValue("unlock_token"))
	unlocked := false
	if err := s.mutateStateDoc(r.Context(), func(doc map[string]any) error {
		unlocked = state.UnlockProctorStudentWithToken(doc, studentID, token)
		return nil
	}); err != nil {
		redirectWithFlash(w, r, "/teacher/exam-control", "Perubahan gagal disimpan: "+err.Error(), "danger")
		return
	}
	if !unlocked {
		redirectWithFlash(w, r, "/teacher/exam-control", "Token unlock tidak valid. Minta siswa menunjukkan kode token.", "danger")
		return
	}
	redirectWithFlash(w, r, "/teacher/exam-control", "Kunci layar ujian CBT siswa berhasil dibuka oleh Pengawas.", "success")
}

func (s *Server) handleTeacherProctorMassUnlockForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "teacher")
	if !ok {
		return
	}
	doc, _ := s.loadStateForRole(r.Context(), authVal.user.Role)
	allowed := s.supervisedStudentIDs(r.Context(), authVal.user, doc)
	unlocked := 0
	if err := s.mutateStateDoc(r.Context(), func(doc map[string]any) error {
		unlocked = state.MassUnlockProctor(doc, allowed, authVal.user.FullName)
		return nil
	}); err != nil {
		redirectWithFlash(w, r, "/teacher/exam-control", "Perubahan gagal disimpan: "+err.Error(), "danger")
		return
	}
	if unlocked == 0 {
		redirectWithFlash(w, r, "/teacher/exam-control", "Tidak ada peserta ujian di kelas yang Anda awasi.", "danger")
		return
	}
	s.auditAccount(r.Context(), authVal, "proctor.mass_unlock", "", "", map[string]any{"students": unlocked})
	redirectWithFlash(w, r, "/teacher/exam-control", fmt.Sprintf("Mass Unlock dijalankan untuk %d peserta di kelas yang Anda awasi.", unlocked), "success")
}

// supervisedStudentIDs lists students whose class this teacher supervises today,
// so a proctor action can never reach another teacher's room.
func (s *Server) supervisedStudentIDs(ctx context.Context, user *model.User, doc map[string]any) map[string]bool {
	// Use "classes this teacher teaches" rather than today's daily schedule: an
	// exam proctor is often not the class's teacher on that time slot.
	classes := s.teacherManagedClassIDs(ctx, user)
	out := map[string]bool{}
	for _, item := range asMapSlice(doc["students"]) {
		if id := strVal(item, "id"); studentInManagedClasses(doc, id, classes) {
			out[id] = true
		}
	}
	return out
}

func (s *Server) handleTeacherEmergencyTicketForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "teacher")
	if !ok {
		return
	}
	_ = r.ParseForm()
	studentID := strings.TrimSpace(r.FormValue("student_id"))
	doc, _ := s.loadStateForRole(r.Context(), authVal.user.Role)
	if !s.teacherCanViewStudentRapor(r.Context(), authVal.user, doc, studentID) {
		redirectWithFlash(w, r, "/teacher/exam-control", "Siswa ini bukan di kelas yang Anda ampu.", "danger")
		return
	}
	if err := s.mutateStateDoc(r.Context(), func(doc map[string]any) error {
		state.GrantEmergency2hTicket(doc, studentID, authVal.user.FullName, time.Now())
		return nil
	}); err != nil {
		redirectWithFlash(w, r, "/teacher/exam-control", "Perubahan gagal disimpan: "+err.Error(), "danger")
		return
	}
	redirectWithFlash(w, r, "/teacher/exam-control", "Tiket Darurat 2 Jam berhasil diterbitkan untuk membuka akses ujian siswa.", "success")
}

func (s *Server) handleTeacherProctorResetExamForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "teacher")
	if !ok {
		return
	}
	_ = r.ParseForm()
	studentID := strings.TrimSpace(r.FormValue("student_id"))
	reason := strings.TrimSpace(r.FormValue("reason"))
	subjectID := strings.TrimSpace(r.FormValue("subject_id"))
	if reason == "" {
		reason = "Kendala teknis / izin pengawas ruangan"
	}
	doc, _ := s.loadStateForRole(r.Context(), authVal.user.Role)
	if !s.teacherCanViewStudentRapor(r.Context(), authVal.user, doc, studentID) {
		redirectWithFlash(w, r, "/teacher/exam-control", "Siswa ini bukan di kelas yang Anda ampu.", "danger")
		return
	}
	if err := s.mutateStateDoc(r.Context(), func(doc map[string]any) error {
		return state.ResetStudentExam(doc, studentID, subjectID, authVal.user.ID, authVal.user.FullName, reason, time.Now())
	}); err != nil {
		redirectWithFlash(w, r, "/teacher/exam-control", "Perubahan gagal disimpan: "+err.Error(), "danger")
		return
	}
	redirectWithFlash(w, r, "/teacher/exam-control", fmt.Sprintf("Sesi ujian CBT siswa %s berhasil di-reset untuk mulai ulang.", studentID), "success")
}

func (s *Server) handleTeacherProctorBulkResetForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "teacher")
	if !ok {
		return
	}
	_ = r.ParseForm()
	studentIDs := r.Form["student_ids"]
	reason := strings.TrimSpace(r.FormValue("reason"))
	subjectID := strings.TrimSpace(r.FormValue("subject_id"))
	if reason == "" {
		reason = "Reset massal pengawas lab komputer"
	}
	resetAll := r.FormValue("reset_all") == "1"
	allowed := s.teacherManagedClassIDs(r.Context(), authVal.user)
	if len(allowed) == 0 {
		redirectWithFlash(w, r, "/teacher/exam-control", "Anda belum memiliki kelas yang diampu hari ini.", "danger")
		return
	}
	count := 0
	if err := s.mutateStateDoc(r.Context(), func(doc map[string]any) error {
		targets := make([]string, 0, len(studentIDs))
		if resetAll {
			for _, sm := range asMapSlice(doc["students"]) {
				studentID := strVal(sm, "id")
				if studentInManagedClasses(doc, studentID, allowed) {
					targets = append(targets, studentID)
				}
			}
		} else {
			for _, studentID := range studentIDs {
				if studentInManagedClasses(doc, strings.TrimSpace(studentID), allowed) {
					targets = append(targets, strings.TrimSpace(studentID))
				}
			}
		}
		var err error
		count, err = state.BulkResetStudentExams(doc, targets, subjectID, authVal.user.ID, authVal.user.FullName, reason, time.Now())
		return err
	}); err != nil {
		redirectWithFlash(w, r, "/teacher/exam-control", "Perubahan gagal disimpan: "+err.Error(), "danger")
		return
	}
	if count == 0 {
		redirectWithFlash(w, r, "/teacher/exam-control", "Tidak ada peserta dari kelas Anda yang direset. Pilih siswa di kelas yang Anda ampu.", "warning")
		return
	}
	redirectWithFlash(w, r, "/teacher/exam-control", fmt.Sprintf("Reset ujian massal berhasil dijalankan untuk %d peserta di kelas Anda.", count), "success")
}

func (s *Server) handleTeacherEssayGradeForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "teacher")
	if !ok {
		return
	}
	_ = r.ParseForm()
	score, err := strconv.Atoi(strings.TrimSpace(r.FormValue("score")))
	if err != nil || score < 0 || score > 100 {
		redirectWithFlash(w, r, "/teacher/exam-control", "Nilai esai harus berupa angka 0-100.", "danger")
		return
	}
	studentID := strings.TrimSpace(r.FormValue("student_id"))
	doc, _ := s.loadStateForRole(r.Context(), authVal.user.Role)
	if !s.teacherCanViewStudentRapor(r.Context(), authVal.user, doc, studentID) {
		redirectWithFlash(w, r, "/teacher/exam-control", "Siswa ini bukan di kelas yang Anda ampu.", "danger")
		return
	}
	if err := s.mutateStateDoc(r.Context(), func(doc map[string]any) error {
		return state.GradeEssayToRapor(doc, studentID, score)
	}); err != nil {
		redirectWithFlash(w, r, "/teacher/exam-control", "Perubahan gagal disimpan: "+err.Error(), "danger")
		return
	}
	redirectWithFlash(w, r, "/teacher/exam-control", "Nilai akhir CBT & Esai berhasil disahkan ke Rapor Holistik 360°.", "success")
}

func (s *Server) handleTeacherHomeroomAttitudeForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "teacher")
	if !ok {
		return
	}
	_ = r.ParseForm()
	var scores []float64
	for _, key := range []string{"s1", "s2", "s3", "s4", "s5"} {
		v, err := strconv.ParseFloat(strings.TrimSpace(r.FormValue(key)), 64)
		if err != nil || v < 0 || v > 100 {
			redirectWithFlash(w, r, "/teacher/homeroom-pkl", "Setiap nilai sikap harus berupa angka 0-100.", "danger")
			return
		}
		scores = append(scores, v)
	}
	studentID := strings.TrimSpace(r.FormValue("student_id"))
	doc, _ := s.loadStateForRole(r.Context(), authVal.user.Role)
	if !s.teacherCanViewStudentRapor(r.Context(), authVal.user, doc, studentID) {
		redirectWithFlash(w, r, "/teacher/homeroom-pkl", "Siswa ini bukan di kelas yang Anda ampu.", "danger")
		return
	}
	var filtered float64
	if err := s.mutateStateDoc(r.Context(), func(doc map[string]any) error {
		var err error
		filtered, err = state.UpdateHomeroomAttitude(doc, studentID, scores, r.FormValue("homeroom_note"))
		return err
	}); err != nil {
		redirectWithFlash(w, r, "/teacher/homeroom-pkl", "Perubahan gagal disimpan: "+err.Error(), "danger")
		return
	}
	redirectWithFlash(w, r, "/teacher/homeroom-pkl", fmt.Sprintf("Outlier Consensus Filter (MAD) selesai dihitung. Skor sikap terlindungi di %.1f/100.", filtered), "success")
}

func (s *Server) handleTeacherBulkApprovePklForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "teacher")
	if !ok {
		return
	}
	allowed := s.teacherManagedClassIDs(r.Context(), authVal.user)
	if len(allowed) == 0 {
		redirectWithFlash(w, r, "/teacher/homeroom-pkl", "Anda belum memiliki kelas yang diampu hari ini.", "danger")
		return
	}
	approved := 0
	if err := s.mutateStateDoc(r.Context(), func(doc map[string]any) error {
		approved = state.BulkApprovePklJournals(doc, allowed)
		return nil
	}); err != nil {
		redirectWithFlash(w, r, "/teacher/homeroom-pkl", "Perubahan gagal disimpan: "+err.Error(), "danger")
		return
	}
	if approved == 0 {
		redirectWithFlash(w, r, "/teacher/homeroom-pkl", "Tidak ada jurnal PKL siswa di kelas Anda yang menunggu ACC.", "warning")
		return
	}
	redirectWithFlash(w, r, "/teacher/homeroom-pkl", fmt.Sprintf("%d jurnal PKL siswa di kelas Anda berhasil di-ACC oleh Guru Pembimbing.", approved), "success")
}

// Discipline Handlers
func (s *Server) handleDisciplineRedirect(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/discipline/violations", http.StatusFound)
}

func (s *Server) handleDisciplinePage(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "discipline")
	if !ok {
		return
	}
	tab := r.PathValue("tab")
	if tab == "" {
		tab = "violations"
	}
	if !roleTabExists("discipline", tab) {
		s.renderNotFoundUI(w, r)
		return
	}
	doc, _ := s.loadStateForRole(r.Context(), authVal.user.Role)
	s.hydrateViolations(r.Context(), doc)
	applyDisciplineFilters(doc, r.URL.Query().Get("status"), r.URL.Query().Get("kategori"))
	shell := s.buildRoleShell(r.Context(), authVal, tab, r.URL.Query().Get("flash"), r.URL.Query().Get("kind"))
	data := s.buildDisciplinePortal(doc, shell, tab)
	renderComponent(w, r, http.StatusOK, layout.Base(shell, pages.DisciplinePortal(data)))
}

func (s *Server) handleDisciplineAddViolationForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "discipline")
	if !ok {
		return
	}
	_ = r.ParseForm()
	studentID := strings.TrimSpace(r.FormValue("student_id"))
	if studentID == "" {
		redirectWithFlash(w, r, "/discipline/violations", "Pilih siswa dari daftar sebelum mencatat pelanggaran.", "danger")
		return
	}
	pts, _ := strconv.Atoi(r.FormValue("points"))
	if err := s.mutateStateDoc(r.Context(), func(doc map[string]any) error {
		return state.AddManualViolation(doc, studentID, r.FormValue("article_code"), r.FormValue("article_title"), pts, time.Now())
	}); err != nil {
		redirectWithFlash(w, r, "/discipline/violations", "Perubahan gagal disimpan: "+err.Error(), "danger")
		return
	}
	s.auditAccount(r.Context(), authVal, "violation.add", studentID, "", map[string]any{
		"points": pts, "article": r.FormValue("article_code"),
	})
	redirectWithFlash(w, r, "/discipline/violations", "Catatan pelanggaran tata tertib berhasil disimpan.", "success")
}

func (s *Server) handleDisciplineSummonForm(w http.ResponseWriter, r *http.Request) {
	_, ok := requireWebRole(w, r, "discipline")
	if !ok {
		return
	}
	_ = r.ParseForm()
	profile, err := s.storeDB.SchoolProfile(r.Context())
	if err != nil || !profile.LetterReady() {
		redirectWithFlash(w, r, "/discipline/violations", "Surat panggilan belum bisa diterbitkan: minta Admin TU melengkapi Profil Sekolah.", "danger")
		return
	}
	head := letterheadFromStore(profile)
	var hash string
	if err := s.mutateStateDoc(r.Context(), func(doc map[string]any) error {
		var err error
		hash, err = state.IssueSummonLetter(doc, r.FormValue("violation_id"), head, s.cfg.ReceiptSecret, time.Now())
		return err
	}); err != nil {
		redirectWithFlash(w, r, "/discipline/violations", "Perubahan gagal disimpan: "+err.Error(), "danger")
		return
	}
	redirectWithFlash(w, r, "/discipline/violations", "Surat Panggilan Orang Tua bersegel HMAC ("+hash+") berhasil diterbitkan.", "success")
}

func (s *Server) handleDisciplineResolvePeerForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "discipline")
	if !ok {
		return
	}
	_ = r.ParseForm()
	reason := strings.TrimSpace(r.FormValue("reason"))
	if len(reason) < 5 {
		redirectWithFlash(w, r, "/discipline/violations", "Alasan keputusan wajib diisi (min. 5 karakter).", "danger")
		return
	}
	if err := s.mutateStateDoc(r.Context(), func(doc map[string]any) error {
		state.ResolvePeerReport(doc, r.FormValue("report_id"), r.FormValue("status"), reason, r.FormValue("follow_up"), authVal.user.FullName, time.Now())
		return nil
	}); err != nil {
		redirectWithFlash(w, r, "/discipline/violations", "Perubahan gagal disimpan: "+err.Error(), "danger")
		return
	}
	redirectWithFlash(w, r, "/discipline/violations", "Keputusan laporan Escrow Perundungan tersimpan beserta alasan.", "success")
}

// handleDisciplinePeerMessageForm lets BK post into a report thread (FR-BLY-06).
func (s *Server) handleDisciplinePeerMessageForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "discipline")
	if !ok {
		return
	}
	_ = r.ParseForm()
	reportID := strings.TrimSpace(r.FormValue("report_id"))
	message := strings.TrimSpace(r.FormValue("message"))
	if reportID == "" || message == "" {
		redirectWithFlash(w, r, "/discipline/violations", "Pesan tidak boleh kosong.", "danger")
		return
	}
	if err := s.storeDB.PostPeerReportMessage(r.Context(), reportID, "BK", message); err != nil {
		redirectWithFlash(w, r, "/discipline/violations", "Pesan gagal dikirim: "+err.Error(), "danger")
		return
	}
	s.auditAccount(r.Context(), authVal, "peer_report.message_bk", reportID, "", nil)
	redirectWithFlash(w, r, "/discipline/violations", "Pesan terkirim ke utas laporan.", "success")
}

// handlePublicPeerMessageForm lets a reporter post anonymously using their
// tracking code (FR-BLY-06). No identity is required or stored.
func (s *Server) handlePublicPeerMessageForm(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseForm()
	// The tracking code is the only credential on this public endpoint; without
	// a throttle it can be enumerated to post into a bullying case thread.
	if s.cache != nil {
		attempts, err := s.cache.IncrementCounter(r.Context(), "ratelimit:peer-msg:"+s.clientIP(r), 10*time.Minute)
		if err != nil {
			redirectWithFlash(w, r, "/verify", "Layanan laporan sedang sibuk. Coba lagi nanti.", "danger")
			return
		}
		if attempts > 20 {
			redirectWithFlash(w, r, "/verify", "Terlalu banyak percobaan kode pelacakan. Coba lagi nanti.", "danger")
			return
		}
	}
	trackingCode := strings.ToUpper(strings.TrimSpace(r.FormValue("tracking_code")))
	message := strings.TrimSpace(r.FormValue("message"))
	if trackingCode == "" || message == "" {
		redirectWithFlash(w, r, "/verify", "Kode dan pesan wajib diisi.", "danger")
		return
	}
	doc, err := s.loadOrSeedState(r.Context())
	if err != nil {
		redirectWithFlash(w, r, "/verify", "Laporan tidak dapat dibaca.", "danger")
		return
	}
	reportID := ""
	for _, item := range asMapSlice(doc["peerReports"]) {
		if strings.EqualFold(strVal(item, "trackingCode"), trackingCode) {
			reportID = strVal(item, "id")
			break
		}
	}
	if reportID == "" {
		redirectWithFlash(w, r, "/verify", "Kode pelacakan tidak ditemukan.", "danger")
		return
	}
	if err := s.storeDB.PostPeerReportMessage(r.Context(), reportID, "REPORTER", message); err != nil {
		redirectWithFlash(w, r, "/verify", "Pesan gagal dikirim: "+err.Error(), "danger")
		return
	}
	redirectWithFlash(w, r, "/verify", "Pesan terkirim secara anonim ke BK.", "success")
}

func (s *Server) handleDisciplineScheduleConsultForm(w http.ResponseWriter, r *http.Request) {
	_, ok := requireWebRole(w, r, "discipline")
	if !ok {
		return
	}
	_ = r.ParseForm()
	if err := s.mutateStateDoc(r.Context(), func(doc map[string]any) error {
		state.ScheduleConsultation(doc, r.FormValue("consult_id"))
		return nil
	}); err != nil {
		redirectWithFlash(w, r, "/discipline/violations", "Perubahan gagal disimpan: "+err.Error(), "danger")
		return
	}
	redirectWithFlash(w, r, "/discipline/violations", "Jadwal konsultasi karir BMW orang tua berhasil dikonfirmasi oleh BK.", "success")
}

func (s *Server) handleDisciplineCounselingCreateForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "discipline")
	if !ok {
		return
	}
	_ = r.ParseForm()
	if err := s.mutateStateDoc(r.Context(), func(doc map[string]any) error {
		_, err := state.AddCounselingSession(doc,
			r.FormValue("student_name"), r.FormValue("counselor_name"), r.FormValue("issue_summary"),
			r.FormValue("start_date"), r.FormValue("end_date"), r.FormValue("notes"), time.Now())
		return err
	}); err != nil {
		redirectWithFlash(w, r, "/discipline/transformation-index", "Sesi konseling gagal dibuat: "+err.Error(), "danger")
		return
	}
	s.auditAccount(r.Context(), authVal, "counseling.create", "", "", map[string]any{"student": r.FormValue("student_name")})
	redirectWithFlash(w, r, "/discipline/transformation-index", "Sesi konseling baru dibuka dan masuk pemantauan.", "success")
}

func (s *Server) handleDisciplineCounselingUpdateForm(w http.ResponseWriter, r *http.Request) {
	_, ok := requireWebRole(w, r, "discipline")
	if !ok {
		return
	}
	_ = r.ParseForm()
	if err := s.mutateStateDoc(r.Context(), func(doc map[string]any) error {
		state.UpdateCounselingSession(doc, r.FormValue("session_id"), r.FormValue("status"), r.FormValue("notes"))
		return nil
	}); err != nil {
		redirectWithFlash(w, r, "/discipline/transformation-index", "Perubahan gagal disimpan: "+err.Error(), "danger")
		return
	}
	redirectWithFlash(w, r, "/discipline/transformation-index", "Progres pembinaan konseling siswa & Indeks Transformasi berhasil diperbarui.", "success")
}

// Piket Handlers
func (s *Server) handlePiketRedirect(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/piket/dashboard", http.StatusFound)
}

func (s *Server) handlePiketPage(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "piket")
	if !ok {
		return
	}
	tab := r.PathValue("tab")
	if tab == "" {
		tab = "dashboard"
	}
	if !roleTabExists("piket", tab) {
		s.renderNotFoundUI(w, r)
		return
	}
	shell := s.buildRoleShell(r.Context(), authVal, tab, r.URL.Query().Get("flash"), r.URL.Query().Get("kind"))
	data := s.buildPiketPortal(r.Context(), shell)
	renderComponent(w, r, http.StatusOK, layout.Base(shell, pages.PiketPortal(data)))
}

func (s *Server) handlePiketAssignInvalForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "piket")
	if !ok {
		return
	}
	_ = r.ParseForm()
	scheduleID := strings.TrimSpace(r.FormValue("schedule_id"))
	teacherID := strings.TrimSpace(r.FormValue("teacher_id"))
	if scheduleID == "" || teacherID == "" {
		redirectWithFlash(w, r, "/piket/dashboard", "Pilih slot jadwal dan guru pengganti.", "danger")
		return
	}
	if _, err := s.storeDB.CreateSubstituteAssignment(r.Context(), scheduleID, teacherID,
		r.FormValue("task_note"), authVal.user.ID, schoolDate()); err != nil {
		redirectWithFlash(w, r, "/piket/dashboard", "Penugasan inval gagal disimpan: "+err.Error(), "danger")
		return
	}
	redirectWithFlash(w, r, "/piket/dashboard", "Guru pengganti tersimpan pada slot jadwal tersebut.", "success")
}

func (s *Server) handlePiketGateLogForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "piket")
	if !ok {
		return
	}
	_ = r.ParseForm()
	nisn := strings.TrimSpace(r.FormValue("nisn"))
	logType := strings.TrimSpace(r.FormValue("log_type"))
	// FR-PKT-03: a leave permit gets a real HMAC-based pass code (not a fake/empty
	// one) so the gate pass can be verified later.
	passCode := ""
	if logType == "IZIN_KELUAR_SEMENTARA" && nisn != "" {
		passCode = gatePassCode(s.cfg.ReceiptSecret, nisn, logType, schoolDate().Format("2006-01-02"))
	}
	if _, err := s.storeDB.CreateGateLog(r.Context(), nisn, logType,
		r.FormValue("reason"), passCode, authVal.user.ID); err != nil {
		redirectWithFlash(w, r, "/piket/dashboard", "Log gerbang gagal disimpan: "+err.Error(), "danger")
		return
	}
	msg := "Log gerbang tersimpan."
	if passCode != "" {
		msg += " Kode pass keluar: " + passCode + "."
	}
	redirectWithFlash(w, r, "/piket/dashboard", msg, "success")
}

// handlePiketLeaveDecisionForm verifies a parent leave request. Only approval
// touches attendance; a request by itself never changes a student's record.
func (s *Server) handlePiketLeaveDecisionForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "piket")
	if !ok {
		return
	}
	_ = r.ParseForm()
	leaveID := strings.TrimSpace(r.FormValue("leave_id"))
	decision := strings.TrimSpace(r.FormValue("decision"))
	entry, err := s.storeDB.DecideParentLeave(r.Context(), leaveID, decision)
	if err != nil {
		redirectWithFlash(w, r, "/piket/dashboard", "Izin gagal diproses: "+err.Error(), "danger")
		return
	}
	s.auditAccount(r.Context(), authVal, "parent_leave."+strings.ToLower(decision), leaveID, "", map[string]any{
		"student_id": entry.StudentID, "date": entry.LeaveDate,
	})
	message := "Izin ditolak; presensi siswa tidak diubah."
	if decision == "DISETUJUI" {
		message = "Izin disetujui dan presensi " + entry.StudentName + " diperbarui."
	}
	redirectWithFlash(w, r, "/piket/dashboard", message, "success")
}

// gatePassCode derives the gate pass code from the log fields and the school
// date (Asia/Jakarta), so it matches the date shown in the log instead of the
// server's own day around midnight UTC.
func gatePassCode(secret, nisn, logType, date string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(nisn + "|" + logType + "|" + date))
	return strings.ToUpper(hex.EncodeToString(mac.Sum(nil))[:8])
}

func (s *Server) teacherOwnsTask(ctx context.Context, user *model.User, doc map[string]any, taskID string) bool {
	if s.storeDB == nil || user == nil || taskID == "" {
		return false
	}
	assignmentID := ""
	for _, item := range asMapSlice(doc["taskSubmissions"]) {
		if strVal(item, "id") == taskID {
			assignmentID = strVal(item, "assignmentId")
			break
		}
	}
	if assignmentID == "" {
		return false
	}
	className := ""
	for _, item := range asMapSlice(doc["assignments"]) {
		if strVal(item, "id") != assignmentID {
			continue
		}
		// New assignments bind to the user ID; older rows only carry a display
		// name, so the name fallback stays for data written before the change.
		owner := strVal(item, "teacherId")
		if owner == user.ID || (owner == "" && sameTeacher(strVal(item, "teacherName"), user.FullName)) {
			className = strVal(item, "className")
		}
		break
	}
	if className == "" {
		return false
	}
	classes, err := s.storeDB.ListClassrooms(ctx)
	if err != nil {
		return false
	}
	for _, class := range classes {
		if class.Name != className {
			continue
		}
		allowed, err := s.storeDB.TeacherCanManageClassroom(ctx, user.ID, class.ID, schoolDate())
		return err == nil && allowed
	}
	return false
}

// Admin TU Handlers
func (s *Server) handleAdminRedirect(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/admin/master-data", http.StatusFound)
}

func (s *Server) handleAdminPage(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "admin_tu")
	if !ok {
		return
	}
	tab := r.PathValue("tab")
	if tab == "" {
		tab = "master-data"
	}
	if !roleTabExists("admin_tu", tab) {
		s.renderNotFoundUI(w, r)
		return
	}
	doc, _ := s.loadStateForRole(r.Context(), authVal.user.Role)
	shell := s.buildRoleShell(r.Context(), authVal, tab, r.URL.Query().Get("flash"), r.URL.Query().Get("kind"))
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	data := s.buildAdminTuPortal(r.Context(), authVal.user, doc, shell, tab,
		r.URL.Query().Get("section"), r.URL.Query().Get("q"), page)
	renderComponent(w, r, http.StatusOK, layout.Base(shell, pages.AdminTuPortal(data)))
}

func (s *Server) handleAdminVerifyDocForm(w http.ResponseWriter, r *http.Request) {
	_, ok := requireWebRole(w, r, "admin_tu")
	if !ok {
		return
	}
	_ = r.ParseForm()
	approved := r.FormValue("decision") == "approve"
	if err := s.mutateStateDoc(r.Context(), func(doc map[string]any) error {
		return state.VerifyStudentDoc(doc, r.FormValue("doc_id"), approved, r.FormValue("reject_reason"))
	}); err != nil {
		redirectWithFlash(w, r, "/admin/master-data", "Perubahan gagal disimpan: "+err.Error(), "danger")
		return
	}
	redirectWithFlash(w, r, "/admin/master-data", "Status verifikasi berkas siswa berhasil diperbarui.", "success")
}

func (s *Server) handleAdminAddStudentForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "admin_tu")
	if !ok {
		return
	}
	_ = r.ParseForm()
	fullName := strings.TrimSpace(r.FormValue("full_name"))
	nisn := strings.TrimSpace(r.FormValue("nisn"))
	classroomID := strings.TrimSpace(r.FormValue("classroom_id"))
	if classroomID == "" {
		redirectWithFlash(w, r, "/admin/master-data?section=classes", "Buat kelas di master data terlebih dahulu, lalu pilih kelas siswa.", "danger")
		return
	}
	class, err := s.storeDB.ClassroomByID(r.Context(), classroomID)
	if err != nil {
		redirectWithFlash(w, r, "/admin/master-data?section=classes", "Kelas yang dipilih tidak ditemukan.", "danger")
		return
	}
	classroom, majorCode := class.Name, class.MajorCode
	parentName := strings.TrimSpace(r.FormValue("parent_name"))
	parentPhone := model.NormalizePhone(r.FormValue("parent_phone"))
	initialPassword := r.FormValue("student_password")
	if fullName == "" || classroom == "" || majorCode == "" || parentName == "" {
		redirectWithFlash(w, r, "/admin/master-data", "Nama siswa, kelas, jurusan, dan nama wali wajib diisi.", "danger")
		return
	}
	if len(nisn) != 10 {
		redirectWithFlash(w, r, "/admin/master-data", "NISN harus tepat 10 digit angka.", "danger")
		return
	}
	if len(initialPassword) < 8 {
		redirectWithFlash(w, r, "/admin/master-data", "Kata sandi awal siswa minimal 8 karakter.", "danger")
		return
	}
	if len(parentPhone) < 10 {
		redirectWithFlash(w, r, "/admin/master-data", "Nomor WhatsApp wali tidak valid. Gunakan format 08xxxxxxxxxx.", "danger")
		return
	}
	if r.FormValue("parent_consent") != "on" {
		redirectWithFlash(w, r, "/admin/master-data", "Persetujuan wali atas Kebijakan Privasi versi "+ui.PolicyVersion+" wajib dicatat sebelum akun wali dibuat.", "danger")
		return
	}

	studentPasswordHash, err := auth.HashPassword(initialPassword)
	if err != nil {
		renderInternalError(w, r)
		return
	}
	parentSecret := make([]byte, 16)
	if _, err := rand.Read(parentSecret); err != nil {
		renderInternalError(w, r)
		return
	}
	parentPasswordHash, err := auth.HashPassword(hex.EncodeToString(parentSecret))
	if err != nil {
		renderInternalError(w, r)
		return
	}

	suffix := make([]byte, 6)
	if _, err := rand.Read(suffix); err != nil {
		renderInternalError(w, r)
		return
	}
	studentID := "std-" + hex.EncodeToString(suffix)
	studentUserID := "usr-std-" + hex.EncodeToString(suffix)
	parentUserID := "usr-prt-" + hex.EncodeToString(suffix)

	if err := s.storeDB.CreateStudentWithAccounts(r.Context(), store.StudentOnboarding{
		StudentID: studentID, StudentUserID: studentUserID, ParentUserID: parentUserID,
		FullName: fullName, NISN: nisn, ClassroomID: classroomID, ClassroomName: classroom, MajorCode: majorCode,
		ParentName: parentName, ParentPhone: parentPhone,
		StudentPasswordHash: studentPasswordHash, ParentPasswordHash: parentPasswordHash,
		ConsentVersion: ui.PolicyVersion,
	}); err != nil {
		redirectWithFlash(w, r, "/admin/master-data", "Siswa gagal ditambahkan: "+err.Error(), "danger")
		return
	}

	input := state.NewStudentInput{
		ID: studentID, UserID: studentUserID, ParentUserID: parentUserID,
		FullName: fullName, NISN: nisn, ClassroomID: classroomID, Classroom: classroom, MajorCode: majorCode,
		ParentName: parentName, ParentPhone: parentPhone,
	}
	if err := s.mutateStateDoc(r.Context(), func(doc map[string]any) error {
		return state.AddNewStudent(doc, input, time.Now())
	}); err != nil {
		_ = s.storeDB.DeleteStudentOnboarding(r.Context(), studentUserID, parentUserID)
		redirectWithFlash(w, r, "/admin/master-data", "Data siswa gagal disimpan: "+err.Error(), "danger")
		return
	}

	s.auditAccount(r.Context(), authVal, "account.create", studentUserID, "student", map[string]any{"student_id": studentID, "nisn": nisn})
	s.auditAccount(r.Context(), authVal, "account.create", parentUserID, "parent", map[string]any{
		"student_id": studentID, "consent_version": ui.PolicyVersion,
	})
	redirectWithFlash(w, r, "/admin/master-data", "Siswa, akun login, dan akun wali berhasil dibuat. Siswa masuk dengan NISN + kata sandi awal; wali masuk lewat tautan WhatsApp.", "success")
}

func (s *Server) handleAdminUpdateStudentForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "admin_tu")
	if !ok {
		return
	}
	_ = r.ParseForm()
	studentID := strings.TrimSpace(r.FormValue("student_id"))
	fullName := strings.TrimSpace(r.FormValue("full_name"))
	classroomID := strings.TrimSpace(r.FormValue("classroom_id"))
	parentName := strings.TrimSpace(r.FormValue("parent_name"))
	parentPhone := strings.TrimSpace(r.FormValue("parent_phone"))
	if studentID == "" || fullName == "" {
		redirectWithFlash(w, r, "/admin/master-data?section=students", "Nama siswa wajib diisi.", "danger")
		return
	}
	classroomName, majorCode := "", ""
	if classroomID != "" {
		class, err := s.storeDB.ClassroomByID(r.Context(), classroomID)
		if err != nil {
			redirectWithFlash(w, r, "/admin/master-data?section=students", "Kelas yang dipilih tidak ditemukan.", "danger")
			return
		}
		classroomName, majorCode = class.Name, class.MajorCode
	}
	if len(parentPhone) >= 10 {
		parentPhone = model.NormalizePhone(parentPhone)
	}
	if err := s.storeDB.UpdateStudentProfile(r.Context(), studentID, store.StudentProfileUpdate{
		FullName: fullName, ClassroomID: classroomID, ClassroomName: classroomName,
		MajorCode: majorCode, ParentName: parentName, ParentPhone: parentPhone,
	}); err != nil {
		redirectWithFlash(w, r, "/admin/master-data?section=students", "Profil siswa gagal diubah: "+err.Error(), "danger")
		return
	}
	if err := s.mutateStateDoc(r.Context(), func(doc map[string]any) error {
		return state.UpdateStudentRecord(doc, studentID, fullName, classroomName, majorCode, parentName, parentPhone)
	}); err != nil {
		redirectWithFlash(w, r, "/admin/master-data?section=students", "Direktori siswa tersimpan, tetapi snapshot portal gagal diperbarui: "+err.Error(), "warning")
		return
	}
	s.auditAccount(r.Context(), authVal, "student.update", studentID, "student", map[string]any{"classroom": classroomName})
	redirectWithFlash(w, r, "/admin/master-data?section=students", "Profil siswa diperbarui.", "success")
}

func (s *Server) handleAdminStudentStatusForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "admin_tu")
	if !ok {
		return
	}
	_ = r.ParseForm()
	studentID := strings.TrimSpace(r.FormValue("student_id"))
	active := r.FormValue("active") == "true"
	if studentID == "" {
		redirectWithFlash(w, r, "/admin/master-data?section=students", "Siswa tidak dikenali.", "danger")
		return
	}
	changed, err := s.storeDB.SetStudentAccountActive(r.Context(), studentID, active)
	if err != nil || !changed {
		redirectWithFlash(w, r, "/admin/master-data?section=students", "Status akun siswa gagal diubah.", "danger")
		return
	}
	s.auditAccount(r.Context(), authVal, "student.account_status", studentID, "student", map[string]any{"active": active})
	message := "Akun siswa dinonaktifkan; riwayat tetap tersimpan."
	if active {
		message = "Akun siswa diaktifkan kembali."
	}
	redirectWithFlash(w, r, "/admin/master-data?section=students", message, "success")
}

func (s *Server) handleAdminCreateTeacherForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "admin_tu")
	if !ok {
		return
	}
	_ = r.ParseForm()
	fullName := strings.TrimSpace(r.FormValue("full_name"))
	nip := strings.TrimSpace(r.FormValue("nip"))
	phone := strings.TrimSpace(r.FormValue("phone_wa"))
	password := r.FormValue("password")
	if fullName == "" || nip == "" || len(password) < 8 {
		redirectWithFlash(w, r, "/admin/master-data?section=accounts", "Nama, NIP, dan kata sandi minimal 8 karakter wajib diisi.", "danger")
		return
	}
	hash, err := auth.HashPassword(password)
	if err != nil {
		renderInternalError(w, r)
		return
	}
	buf := make([]byte, 8)
	if _, err := rand.Read(buf); err != nil {
		renderInternalError(w, r)
		return
	}
	userID := "usr-" + hex.EncodeToString(buf)
	if err := s.storeDB.CreateTeacherProfile(r.Context(), model.User{
		ID: userID, Username: nip, FullName: fullName, Role: "teacher",
		PhoneWA: phone, PasswordHash: hash, IsActive: true,
	}, nip); err != nil {
		redirectWithFlash(w, r, "/admin/master-data?section=accounts", "Profil guru gagal dibuat: "+err.Error(), "danger")
		return
	}
	s.auditAccount(r.Context(), authVal, "teacher.create", userID, "teacher", map[string]any{"nip": nip})
	redirectWithFlash(w, r, "/admin/master-data?section=accounts", "Profil guru dan akun login berhasil dibuat.", "success")
}

func (s *Server) handleAdminUpdateTeacherForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "admin_tu")
	if !ok {
		return
	}
	_ = r.ParseForm()
	userID := strings.TrimSpace(r.FormValue("user_id"))
	fullName := strings.TrimSpace(r.FormValue("full_name"))
	nip := strings.TrimSpace(r.FormValue("nip"))
	phone := strings.TrimSpace(r.FormValue("phone_wa"))
	changed, err := s.storeDB.UpdateTeacherProfile(r.Context(), userID, fullName, nip, phone)
	if err != nil || !changed {
		redirectWithFlash(w, r, "/admin/master-data?section=accounts", "Profil guru gagal diperbarui.", "danger")
		return
	}
	s.auditAccount(r.Context(), authVal, "teacher.update", userID, "teacher", map[string]any{"nip": nip})
	redirectWithFlash(w, r, "/admin/master-data?section=accounts", "Profil guru diperbarui.", "success")
}

func (s *Server) handleAdminCreateAcademicYearForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "admin_tu")
	if !ok {
		return
	}
	_ = r.ParseForm()
	label := strings.TrimSpace(r.FormValue("label"))
	semester := strings.TrimSpace(r.FormValue("semester"))
	start, startErr := time.Parse("2006-01-02", r.FormValue("start_date"))
	end, endErr := time.Parse("2006-01-02", r.FormValue("end_date"))
	validLabel := len(label) == 9 && label[4] == '/'
	if validLabel {
		for i, char := range label {
			if i != 4 && (char < '0' || char > '9') {
				validLabel = false
				break
			}
		}
	}
	if !validLabel || startErr != nil || endErr != nil || !end.After(start) {
		redirectWithFlash(w, r, masterDataClassesPath, "Tahun ajaran tidak valid. Gunakan format 2027/2028 dan tanggal yang benar.", "danger")
		return
	}
	year, err := s.storeDB.CreateAcademicYear(r.Context(), label, semester, start, end)
	if err != nil {
		redirectWithFlash(w, r, masterDataClassesPath, "Tahun ajaran gagal disimpan: "+err.Error(), "danger")
		return
	}
	s.auditMasterData(r.Context(), authVal, "masterdata.academic_year.create", year.ID, map[string]any{"label": year.Label, "semester": year.Semester})
	redirectWithFlash(w, r, masterDataClassesPath, "Tahun ajaran "+year.Label+" "+year.Semester+" ditambahkan. Aktifkan saat siap dipakai.", "success")
}

func (s *Server) handleAdminActivateAcademicYearForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "admin_tu")
	if !ok {
		return
	}
	_ = r.ParseForm()
	id := strings.TrimSpace(r.FormValue("year_id"))
	if id == "" {
		redirectWithFlash(w, r, masterDataClassesPath, "Tahun ajaran tidak dipilih.", "danger")
		return
	}
	if err := s.storeDB.ActivateAcademicYear(r.Context(), id); err != nil {
		redirectWithFlash(w, r, masterDataClassesPath, "Tahun ajaran gagal diaktifkan: "+err.Error(), "danger")
		return
	}
	s.auditMasterData(r.Context(), authVal, "masterdata.academic_year.activate", id, nil)
	redirectWithFlash(w, r, masterDataClassesPath, "Tahun ajaran aktif diperbarui di seluruh portal.", "success")
}

func (s *Server) handleAdminRolloverForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "admin_tu")
	if !ok {
		return
	}
	_ = r.ParseForm()
	targetYearID := strings.TrimSpace(r.FormValue("target_year_id"))
	classes, err := s.storeDB.ListClassrooms(r.Context())
	if err != nil {
		redirectWithFlash(w, r, masterDataClassesPath, "Kelas gagal dibaca: "+err.Error(), "danger")
		return
	}
	moves := make([]store.RolloverMove, 0)
	graduates := make([]string, 0)
	for _, class := range classes {
		choice := strings.TrimSpace(r.FormValue("target_" + class.ID))
		switch choice {
		case "":
			continue
		case "graduate":
			graduates = append(graduates, class.ID)
		default:
			moves = append(moves, store.RolloverMove{FromClassID: class.ID, ToClassID: choice})
		}
	}
	result, err := s.storeDB.RolloverStudents(r.Context(), targetYearID, moves, graduates)
	if err != nil {
		redirectWithFlash(w, r, masterDataClassesPath, "Kenaikan kelas gagal diproses: "+err.Error(), "danger")
		return
	}
	s.auditMasterData(r.Context(), authVal, "masterdata.academic_year.rollover", result.TargetYear.ID, map[string]any{
		"label": result.TargetYear.Label, "semester": result.TargetYear.Semester,
		"moved": result.MovedStudents, "graduated": result.GraduatedStudents,
		"moves": moves, "graduates": graduates,
	})
	redirectWithFlash(w, r, masterDataClassesPath, fmt.Sprintf(
		"Kenaikan kelas selesai: %d siswa naik kelas, %d siswa lulus. Tahun ajaran %s %s sekarang aktif.",
		result.MovedStudents, result.GraduatedStudents, result.TargetYear.Label, result.TargetYear.Semester), "success")
}

func (s *Server) handleAdminSchoolProfileForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "admin_tu")
	if !ok {
		return
	}
	_ = r.ParseForm()
	profile, err := s.storeDB.UpdateSchoolProfile(r.Context(), store.SchoolProfile{
		Name:           r.FormValue("name"),
		NPSN:           r.FormValue("npsn"),
		LetterCode:     r.FormValue("letter_code"),
		Address:        r.FormValue("address"),
		City:           r.FormValue("city"),
		Phone:          r.FormValue("phone"),
		Email:          r.FormValue("email"),
		Website:        r.FormValue("website"),
		HeadmasterName: r.FormValue("headmaster_name"),
		HeadmasterNIP:  r.FormValue("headmaster_nip"),
	})
	if err != nil {
		redirectWithFlash(w, r, "/admin/master-data?section=profile", "Profil sekolah gagal disimpan: "+err.Error(), "danger")
		return
	}
	s.auditMasterData(r.Context(), authVal, "masterdata.school_profile.update", "school-profile", map[string]any{"name": profile.Name})
	redirectWithFlash(w, r, "/admin/master-data?section=profile", "Profil sekolah diperbarui. Kop surat dan penandatangan memakai data ini.", "success")
}

// letterheadFromStore adapts the saved profile into the snapshot stored on
// each issued letter.
func letterheadFromStore(profile store.SchoolProfile) state.Letterhead {
	return state.Letterhead{
		SchoolName: profile.Name, NPSN: profile.NPSN, LetterCode: profile.LetterCode,
		Address: profile.Address, City: profile.City, Phone: profile.Phone,
		Email: profile.Email, Website: profile.Website,
		HeadmasterName: profile.HeadmasterName, HeadmasterNIP: profile.HeadmasterNIP,
	}
}

func (s *Server) handleAdminCreateMajorForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "admin_tu")
	if !ok {
		return
	}
	_ = r.ParseForm()
	major, err := s.storeDB.CreateMajor(r.Context(), r.FormValue("code"), r.FormValue("name"))
	if err != nil {
		redirectWithFlash(w, r, masterDataClassesPath, "Jurusan gagal disimpan: "+err.Error(), "danger")
		return
	}
	s.auditMasterData(r.Context(), authVal, "masterdata.major.create", major.ID, map[string]any{"code": major.Code, "name": major.Name})
	redirectWithFlash(w, r, masterDataClassesPath, "Jurusan "+major.Code+" berhasil ditambahkan.", "success")
}

func (s *Server) handleAdminUpdateMajorForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "admin_tu")
	if !ok {
		return
	}
	_ = r.ParseForm()
	major, err := s.storeDB.UpdateMajor(r.Context(), strings.TrimSpace(r.FormValue("major_id")), r.FormValue("code"), r.FormValue("name"))
	if err != nil {
		redirectWithFlash(w, r, masterDataClassesPath, "Jurusan gagal diperbarui: "+err.Error(), "danger")
		return
	}
	s.auditMasterData(r.Context(), authVal, "masterdata.major.update", major.ID, map[string]any{"code": major.Code, "name": major.Name})
	redirectWithFlash(w, r, masterDataClassesPath, "Jurusan "+major.Code+" berhasil diperbarui.", "success")
}

func (s *Server) handleAdminDeleteMajorForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "admin_tu")
	if !ok {
		return
	}
	_ = r.ParseForm()
	id := strings.TrimSpace(r.FormValue("major_id"))
	if err := s.storeDB.DeleteMajor(r.Context(), id); err != nil {
		redirectWithFlash(w, r, masterDataClassesPath, "Jurusan gagal dihapus: "+err.Error(), "danger")
		return
	}
	s.auditMasterData(r.Context(), authVal, "masterdata.major.delete", id, nil)
	redirectWithFlash(w, r, masterDataClassesPath, "Jurusan berhasil dihapus.", "success")
}

func (s *Server) handleAdminCreateSubjectForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "admin_tu")
	if !ok {
		return
	}
	_ = r.ParseForm()
	subject, err := s.storeDB.CreateSubject(r.Context(), r.FormValue("code"), r.FormValue("name"))
	if err != nil {
		redirectWithFlash(w, r, masterDataClassesPath, "Mata pelajaran gagal disimpan: "+err.Error(), "danger")
		return
	}
	s.auditMasterData(r.Context(), authVal, "masterdata.subject.create", subject.ID, map[string]any{"code": subject.Code, "name": subject.Name})
	redirectWithFlash(w, r, masterDataClassesPath, "Mata pelajaran "+subject.Code+" berhasil ditambahkan.", "success")
}

func (s *Server) handleAdminUpdateSubjectForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "admin_tu")
	if !ok {
		return
	}
	_ = r.ParseForm()
	subject, err := s.storeDB.UpdateSubject(r.Context(), strings.TrimSpace(r.FormValue("subject_id")), r.FormValue("code"), r.FormValue("name"))
	if err != nil {
		redirectWithFlash(w, r, masterDataClassesPath, "Mata pelajaran gagal diperbarui: "+err.Error(), "danger")
		return
	}
	s.auditMasterData(r.Context(), authVal, "masterdata.subject.update", subject.ID, map[string]any{"code": subject.Code, "name": subject.Name})
	redirectWithFlash(w, r, masterDataClassesPath, "Mata pelajaran "+subject.Code+" berhasil diperbarui.", "success")
}

func (s *Server) handleAdminDeleteSubjectForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "admin_tu")
	if !ok {
		return
	}
	_ = r.ParseForm()
	id := strings.TrimSpace(r.FormValue("subject_id"))
	if err := s.storeDB.DeleteSubject(r.Context(), id); err != nil {
		redirectWithFlash(w, r, masterDataClassesPath, "Mata pelajaran gagal dihapus: "+err.Error(), "danger")
		return
	}
	s.auditMasterData(r.Context(), authVal, "masterdata.subject.delete", id, nil)
	redirectWithFlash(w, r, masterDataClassesPath, "Mata pelajaran berhasil dihapus.", "success")
}

func (s *Server) handleAdminCreateClassroomForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "admin_tu")
	if !ok {
		return
	}
	_ = r.ParseForm()
	grade, err := strconv.Atoi(r.FormValue("grade_level"))
	if err != nil {
		redirectWithFlash(w, r, "/admin/master-data", "Tingkat kelas tidak valid.", "danger")
		return
	}
	class, err := s.storeDB.CreateClassroom(r.Context(), r.FormValue("name"), grade, r.FormValue("major_code"), r.FormValue("homeroom_teacher_id"))
	if err != nil {
		redirectWithFlash(w, r, masterDataClassesPath, "Kelas gagal disimpan: "+err.Error(), "danger")
		return
	}
	s.auditMasterData(r.Context(), authVal, "masterdata.classroom.create", class.ID, map[string]any{"name": class.Name, "major": class.MajorCode})
	redirectWithFlash(w, r, masterDataClassesPath, "Kelas "+class.Name+" berhasil ditambahkan.", "success")
}

const masterDataClassesPath = "/admin/master-data?section=classes"

func (s *Server) handleAdminUpdateClassroomForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "admin_tu")
	if !ok {
		return
	}
	_ = r.ParseForm()
	grade, err := strconv.Atoi(r.FormValue("grade_level"))
	if err != nil {
		redirectWithFlash(w, r, masterDataClassesPath, "Tingkat kelas tidak valid.", "danger")
		return
	}
	class, err := s.storeDB.UpdateClassroom(r.Context(), strings.TrimSpace(r.FormValue("class_id")),
		r.FormValue("name"), grade, r.FormValue("major_code"), r.FormValue("homeroom_teacher_id"))
	if err != nil {
		redirectWithFlash(w, r, masterDataClassesPath, "Kelas gagal diperbarui: "+err.Error(), "danger")
		return
	}
	s.auditMasterData(r.Context(), authVal, "masterdata.classroom.update", class.ID, map[string]any{"name": class.Name, "major": class.MajorCode})
	redirectWithFlash(w, r, masterDataClassesPath, "Kelas "+class.Name+" berhasil diperbarui.", "success")
}

func (s *Server) handleAdminDeleteClassroomForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "admin_tu")
	if !ok {
		return
	}
	_ = r.ParseForm()
	id := strings.TrimSpace(r.FormValue("class_id"))
	if err := s.storeDB.DeleteClassroom(r.Context(), id); err != nil {
		redirectWithFlash(w, r, masterDataClassesPath, "Kelas gagal dihapus: "+err.Error(), "danger")
		return
	}
	s.auditMasterData(r.Context(), authVal, "masterdata.classroom.delete", id, nil)
	redirectWithFlash(w, r, masterDataClassesPath, "Kelas berhasil dihapus.", "success")
}

func (s *Server) handleAdminCreateScheduleForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "admin_tu")
	if !ok {
		return
	}
	_ = r.ParseForm()
	day, err := strconv.Atoi(r.FormValue("day_of_week"))
	if err != nil {
		redirectWithFlash(w, r, "/admin/master-data", "Hari jadwal tidak valid.", "danger")
		return
	}
	classroomID := strings.TrimSpace(r.FormValue("classroom_id"))
	subject := strings.TrimSpace(r.FormValue("subject_id"))
	start, end := r.FormValue("start_time"), r.FormValue("end_time")
	if err := s.storeDB.CreateSchedule(r.Context(), classroomID, subject, r.FormValue("teacher_id"), day, start, end, r.FormValue("room_name")); err != nil {
		redirectWithFlash(w, r, masterDataClassesPath, "Jadwal gagal disimpan: "+err.Error(), "danger")
		return
	}
	s.auditMasterData(r.Context(), authVal, "masterdata.schedule.create", classroomID, map[string]any{"subject": subject, "day": day, "start": start, "end": end})
	redirectWithFlash(w, r, masterDataClassesPath, "Jadwal pelajaran berhasil ditambahkan.", "success")
}

func (s *Server) handleAdminUpdateScheduleForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "admin_tu")
	if !ok {
		return
	}
	_ = r.ParseForm()
	day, err := strconv.Atoi(r.FormValue("day_of_week"))
	if err != nil {
		redirectWithFlash(w, r, masterDataClassesPath, "Hari jadwal tidak valid.", "danger")
		return
	}
	scheduleID := strings.TrimSpace(r.FormValue("schedule_id"))
	classroomID := strings.TrimSpace(r.FormValue("classroom_id"))
	subject := strings.TrimSpace(r.FormValue("subject_id"))
	start, end := r.FormValue("start_time"), r.FormValue("end_time")
	if err := s.storeDB.UpdateSchedule(r.Context(), scheduleID, classroomID, subject,
		r.FormValue("teacher_id"), day, start, end, r.FormValue("room_name")); err != nil {
		redirectWithFlash(w, r, masterDataClassesPath, "Jadwal gagal diperbarui: "+err.Error(), "danger")
		return
	}
	s.auditMasterData(r.Context(), authVal, "masterdata.schedule.update", scheduleID, map[string]any{"classroom_id": classroomID, "subject": subject, "day": day, "start": start, "end": end})
	redirectWithFlash(w, r, masterDataClassesPath, "Jadwal pelajaran berhasil diperbarui.", "success")
}

func (s *Server) handleAdminDeleteScheduleForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "admin_tu")
	if !ok {
		return
	}
	_ = r.ParseForm()
	id := strings.TrimSpace(r.FormValue("schedule_id"))
	if err := s.storeDB.DeleteSchedule(r.Context(), id); err != nil {
		redirectWithFlash(w, r, masterDataClassesPath, "Jadwal gagal dihapus: "+err.Error(), "danger")
		return
	}
	s.auditMasterData(r.Context(), authVal, "masterdata.schedule.delete", id, nil)
	redirectWithFlash(w, r, masterDataClassesPath, "Jadwal pelajaran berhasil dihapus.", "success")
}

func (s *Server) auditMasterData(ctx context.Context, authVal requestAuth, action, targetID string, extra map[string]any) {
	detail := map[string]any{"target_id": targetID}
	for key, value := range extra {
		detail[key] = value
	}
	ram, err := json.Marshal(detail)
	if err != nil {
		return
	}
	_ = s.storeDB.RecordStateAudit(ctx, store.StateAudit{
		ActorID: authVal.user.ID, Role: authVal.user.Role, Action: action, Detail: ram,
	})
}

func (s *Server) handleAdminDapodikSyncForm(w http.ResponseWriter, r *http.Request) {
	_, ok := requireWebRole(w, r, "admin_tu")
	if !ok {
		return
	}
	if err := s.mutateStateDoc(r.Context(), func(doc map[string]any) error {
		state.TriggerDapodikSync(doc, time.Now())
		return nil
	}); err != nil {
		redirectWithFlash(w, r, "/admin/dapodik-erapor", "Perubahan gagal disimpan: "+err.Error(), "danger")
		return
	}
	redirectWithFlash(w, r, "/admin/dapodik-erapor", "Sinkronisasi Dapodik & Nilai e-Rapor 360° selesai dijalankan (100% Sukses).", "success")
}

func (s *Server) handleAdminExportCSV(w http.ResponseWriter, r *http.Request) {
	_, ok := requireWebRole(w, r, "admin_tu")
	if !ok {
		return
	}
	doc, _ := s.loadOrSeedState(r.Context())
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="erapor_holistik_360_wesmk.csv"`)
	weights := state.RaporWeightsForYear(doc, strVal(doc, "academicYear"))
	cw := csv.NewWriter(w)
	_ = cw.Write([]string{"NISN", "Nama Lengkap", "Kelas", "Jurusan",
		fmt.Sprintf("CBT (%d%%)", weights.CBT), fmt.Sprintf("Daily Quiz (%d%%)", weights.Quiz),
		fmt.Sprintf("Sikap MAD (%d%%)", weights.Attitude), fmt.Sprintf("Presensi (%d%%)", weights.Attendance),
		"Skor Holistik 360", "Apresiasi Vokasi"})
	for _, sm := range asMapSlice(doc["students"]) {
		cbt := floatVal(sm, "cbtScore")
		quiz := floatVal(sm, "dailyQuizAvg")
		att := floatVal(sm, "attitudeScore")
		pres := floatVal(sm, "attendanceConductScore")
		hol := state.CalculateHolisticScoreWeighted(cbt, quiz, att, pres, weights)
		_ = cw.Write([]string{
			strVal(sm, "nisn"),
			strVal(sm, "fullName"),
			strVal(sm, "classroomName"),
			strVal(sm, "majorCode"),
			fmt.Sprintf("%.0f", cbt),
			fmt.Sprintf("%.0f", quiz),
			fmt.Sprintf("%.0f", att),
			fmt.Sprintf("%.0f", pres),
			fmt.Sprintf("%.1f", hol),
			strVal(sm, "activeBadge"),
		})
	}
	cw.Flush()
}

func (s *Server) handleAdminCreateLetterForm(w http.ResponseWriter, r *http.Request) {
	_, ok := requireWebRole(w, r, "admin_tu")
	if !ok {
		return
	}
	_ = r.ParseForm()
	letterType := strings.TrimSpace(r.FormValue("letter_type"))
	studentName := strings.TrimSpace(r.FormValue("student_name"))
	if letterType == "" || studentName == "" {
		redirectWithFlash(w, r, "/admin/dapodik-erapor", "Jenis surat dan nama siswa wajib diisi sebelum menerbitkan surat.", "danger")
		return
	}
	profile, err := s.storeDB.SchoolProfile(r.Context())
	if err != nil || !profile.LetterReady() {
		redirectWithFlash(w, r, "/admin/dapodik-erapor", "Lengkapi Profil Sekolah (nama sekolah dan kepala sekolah) sebelum menerbitkan surat.", "danger")
		return
	}
	head := letterheadFromStore(profile)
	var hash string
	if err := s.mutateStateDoc(r.Context(), func(doc map[string]any) error {
		ltr := state.CreateOfficialLetter(doc, letterType, studentName, r.FormValue("recipient"), head, s.cfg.ReceiptSecret, time.Now())
		hash = strVal(ltr, "hmacHash")
		return nil
	}); err != nil {
		redirectWithFlash(w, r, "/admin/dapodik-erapor", "Perubahan gagal disimpan: "+err.Error(), "danger")
		return
	}
	redirectWithFlash(w, r, "/admin/dapodik-erapor", "Surat resmi bersegel HMAC-SHA256 ("+hash+") berhasil diterbitkan.", "success")
}

func (s *Server) handleAdminAddPklForm(w http.ResponseWriter, r *http.Request) {
	_, ok := requireWebRole(w, r, "admin_tu")
	if !ok {
		return
	}
	_ = r.ParseForm()
	lat, _ := strconv.ParseFloat(r.FormValue("lat"), 64)
	lng, _ := strconv.ParseFloat(r.FormValue("lng"), 64)
	rad, _ := strconv.Atoi(r.FormValue("radius"))
	if err := s.mutateStateDoc(r.Context(), func(doc map[string]any) error {
		return state.AddPklPlacement(doc, r.FormValue("company_name"), r.FormValue("sector"), r.FormValue("address"), lat, lng, rad, r.FormValue("pin"), time.Now())
	}); err != nil {
		redirectWithFlash(w, r, "/admin/pkl-bkk", err.Error(), "danger")
		return
	}
	redirectWithFlash(w, r, "/admin/pkl-bkk", "Mitra industri DUDI beserta koordinat Geofence dan PIN Supervisor berhasil ditambahkan.", "success")
}

func (s *Server) handleAdminAddBkkForm(w http.ResponseWriter, r *http.Request) {
	_, ok := requireWebRole(w, r, "admin_tu")
	if !ok {
		return
	}
	_ = r.ParseForm()
	rawMajors := strings.Split(r.FormValue("majors"), ",")
	var majors []string
	for _, m := range rawMajors {
		if trimmed := strings.TrimSpace(m); trimmed != "" {
			majors = append(majors, trimmed)
		}
	}
	if err := s.mutateStateDoc(r.Context(), func(doc map[string]any) error {
		return state.AddBkkJob(doc, r.FormValue("company_name"), r.FormValue("job_title"), r.FormValue("salary_range"), majors, time.Now())
	}); err != nil {
		redirectWithFlash(w, r, "/admin/pkl-bkk", "Perubahan gagal disimpan: "+err.Error(), "danger")
		return
	}
	redirectWithFlash(w, r, "/admin/pkl-bkk", "Lowongan kerja Bursa Kerja Khusus (BKK) berhasil dipublikasikan.", "success")
}

func (s *Server) handleAdminCreateAccountForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "admin_tu")
	if !ok {
		return
	}
	_ = r.ParseForm()
	identifier := strings.TrimSpace(r.FormValue("identifier"))
	fullName := strings.TrimSpace(r.FormValue("full_name"))
	role := strings.TrimSpace(r.FormValue("role"))
	password := r.FormValue("password")
	switch role {
	case "teacher", "admin_tu", "treasurer", "headmaster", "discipline", "piket", "developer":
	default:
		redirectWithFlash(w, r, "/admin/master-data", "Peran akun tidak valid.", "danger")
		return
	}
	if !mayGrantRole(authVal.user.Role, role) {
		redirectWithFlash(w, r, "/admin/master-data", "Peran tersebut hanya dapat dibuat oleh Kepala Sekolah atau Developer.", "danger")
		return
	}
	if identifier == "" || fullName == "" || len(password) < 8 {
		redirectWithFlash(w, r, "/admin/master-data", "Nama, identitas, dan kata sandi minimal 8 karakter wajib diisi.", "danger")
		return
	}
	hash, err := auth.HashPassword(password)
	if err != nil {
		redirectWithFlash(w, r, "/admin/master-data", "Kata sandi gagal diproses.", "danger")
		return
	}
	buf := make([]byte, 8)
	_, _ = rand.Read(buf)
	userID := "usr-" + hex.EncodeToString(buf)
	err = s.storeDB.CreateAccount(r.Context(), &model.User{
		ID: userID, Username: identifier, FullName: fullName, Role: role,
		PhoneWA: r.FormValue("phone_wa"), PasswordHash: hash, IsActive: true,
	})
	if err != nil {
		redirectWithFlash(w, r, "/admin/master-data", "Akun gagal dibuat: "+err.Error(), "danger")
		return
	}
	s.auditAccount(r.Context(), authVal, "account.create", userID, role, nil)
	redirectWithFlash(w, r, "/admin/master-data", "Akun "+fullName+" berhasil dibuat. Sampaikan kata sandi awal secara pribadi.", "success")
}

func (s *Server) handleAdminResetMFAForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "admin_tu")
	if !ok {
		return
	}
	_ = r.ParseForm()
	userID := strings.TrimSpace(r.FormValue("user_id"))
	if userID == "" {
		http.NotFound(w, r)
		return
	}
	if userID == authVal.user.ID {
		redirectWithFlash(w, r, "/admin/master-data", "Reset MFA akun sendiri harus lewat halaman Keamanan Akun.", "danger")
		return
	}
	if !s.canManageAccount(r.Context(), authVal.user, userID) {
		redirectWithFlash(w, r, "/admin/master-data", "Akun ini hanya dapat dikelola oleh Kepala Sekolah atau Developer.", "danger")
		return
	}
	reason, ok := requireAdminReason(w, r)
	if !ok {
		return
	}
	found, err := s.storeDB.SetTOTP(r.Context(), userID, "", false)
	if err != nil || !found {
		redirectWithFlash(w, r, "/admin/master-data", "MFA gagal direset.", "danger")
		return
	}
	_ = s.storeDB.DeleteRecoveryCodes(r.Context(), userID)
	if s.cache != nil {
		_ = s.cache.RevokeUserSessions(r.Context(), userID)
	}
	s.auditAccount(r.Context(), authVal, "account.mfa_reset", userID, "", map[string]any{"reason": reason})
	redirectWithFlash(w, r, "/admin/master-data", "MFA direset dan semua sesi akun tersebut dicabut. Pengguna dapat mendaftarkan perangkat baru.", "success")
}

func (s *Server) handleAdminResetPasswordForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "admin_tu")
	if !ok {
		return
	}
	_ = r.ParseForm()
	userID := strings.TrimSpace(r.FormValue("user_id"))
	password := r.FormValue("password")
	if userID == "" || len(password) < 8 {
		redirectWithFlash(w, r, "/admin/master-data", "Kata sandi baru minimal 8 karakter.", "danger")
		return
	}
	if !s.canManageAccount(r.Context(), authVal.user, userID) {
		redirectWithFlash(w, r, "/admin/master-data", "Akun ini hanya dapat dikelola oleh Kepala Sekolah atau Developer.", "danger")
		return
	}
	reason, ok := requireAdminReason(w, r)
	if !ok {
		return
	}
	hash, err := auth.HashPassword(password)
	if err != nil {
		redirectWithFlash(w, r, "/admin/master-data", "Kata sandi gagal diproses.", "danger")
		return
	}
	found, err := s.storeDB.SetUserPasswordHash(r.Context(), userID, hash)
	if err != nil || !found {
		redirectWithFlash(w, r, "/admin/master-data", "Akun tidak ditemukan atau kata sandi gagal disimpan.", "danger")
		return
	}
	if s.cache != nil {
		_ = s.cache.RevokeUserSessions(r.Context(), userID)
	}
	s.auditAccount(r.Context(), authVal, "account.password_reset", userID, "", map[string]any{"reason": reason})
	redirectWithFlash(w, r, "/admin/master-data", "Kata sandi diperbarui dan semua sesi akun tersebut dicabut.", "success")
}

func (s *Server) handleAdminAccountStatusForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "admin_tu")
	if !ok {
		return
	}
	_ = r.ParseForm()
	userID := strings.TrimSpace(r.FormValue("user_id"))
	active := r.FormValue("active") == "true"
	if userID == "" {
		http.NotFound(w, r)
		return
	}
	if userID == authVal.user.ID && !active {
		redirectWithFlash(w, r, "/admin/master-data", "Anda tidak dapat menonaktifkan akun sendiri.", "danger")
		return
	}
	if !s.canManageAccount(r.Context(), authVal.user, userID) {
		redirectWithFlash(w, r, "/admin/master-data", "Akun ini hanya dapat dikelola oleh Kepala Sekolah atau Developer.", "danger")
		return
	}
	reason, ok := requireAdminReason(w, r)
	if !ok {
		return
	}
	found, err := s.storeDB.SetUserActive(r.Context(), userID, active)
	if err != nil || !found {
		redirectWithFlash(w, r, "/admin/master-data", "Status akun gagal disimpan.", "danger")
		return
	}
	if !active && s.cache != nil {
		_ = s.cache.RevokeUserSessions(r.Context(), userID)
	}
	action := "account.deactivate"
	message := "Akun dinonaktifkan dan sesi aktifnya dicabut."
	if active {
		action = "account.activate"
		message = "Akun diaktifkan kembali."
	}
	s.auditAccount(r.Context(), authVal, action, userID, "", map[string]any{"active": active, "reason": reason})
	redirectWithFlash(w, r, "/admin/master-data", message, "success")
}

func (s *Server) handleAdminRevokeSessionsForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "admin_tu")
	if !ok {
		return
	}
	_ = r.ParseForm()
	userID := strings.TrimSpace(r.FormValue("user_id"))
	if userID == "" || s.cache == nil {
		redirectWithFlash(w, r, "/admin/master-data", "Sesi gagal dicabut.", "danger")
		return
	}
	if !s.canManageAccount(r.Context(), authVal.user, userID) {
		redirectWithFlash(w, r, "/admin/master-data", "Akun ini hanya dapat dikelola oleh Kepala Sekolah atau Developer.", "danger")
		return
	}
	reason, ok := requireAdminReason(w, r)
	if !ok {
		return
	}
	if err := s.cache.RevokeUserSessions(r.Context(), userID); err != nil {
		redirectWithFlash(w, r, "/admin/master-data", "Sesi gagal dicabut: "+err.Error(), "danger")
		return
	}
	s.auditAccount(r.Context(), authVal, "account.revoke_sessions", userID, "", map[string]any{"reason": reason})
	redirectWithFlash(w, r, "/admin/master-data", "Semua sesi aktif akun tersebut telah dicabut.", "success")
}

// handleAdminImportStudentsForm imports students from an uploaded CSV (FR-IDN-06).
func (s *Server) handleAdminImportStudentsForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "admin_tu")
	if !ok {
		return
	}
	file, _, err := r.FormFile("csv")
	if err != nil {
		redirectWithFlash(w, r, "/admin/master-data?section=classes", "Berkas CSV wajib diunggah.", "danger")
		return
	}
	defer file.Close()
	valid, failures := state.ParseStudentImportCSV(file)
	classes, _ := s.storeDB.ListClassrooms(r.Context())
	byName := map[string]store.Classroom{}
	for _, c := range classes {
		byName[strings.ToLower(strings.TrimSpace(c.Name))] = c
	}
	created := 0
	for _, row := range valid {
		class, found := byName[strings.ToLower(strings.TrimSpace(row.Classroom))]
		if !found {
			failures = append(failures, state.ImportFailure{Line: 0, Reason: "kelas tidak dikenal: " + row.Classroom})
			continue
		}
		if err := s.createStudentFromImport(r.Context(), authVal, row, class); err != nil {
			failures = append(failures, state.ImportFailure{Line: 0, Reason: row.FullName + ": " + err.Error()})
			continue
		}
		created++
	}
	msg := fmt.Sprintf("Impor selesai: %d siswa dibuat, %d gagal.", created, len(failures))
	if len(failures) > 0 {
		msg += " Kegagalan: " + failures[0].Reason
		if len(failures) > 1 {
			msg += fmt.Sprintf(" (+%d lagi)", len(failures)-1)
		}
	}
	redirectWithFlash(w, r, "/admin/master-data?section=classes", msg, "success")
}

// createStudentFromImport creates one student + login + guardian account.
func (s *Server) createStudentFromImport(ctx context.Context, authVal requestAuth, row state.NewStudentInput, class store.Classroom) error {
	nisn := strings.TrimSpace(row.NISN)
	if len(nisn) != 10 {
		return fmt.Errorf("NISN harus 10 digit")
	}
	phone := model.NormalizePhone(row.ParentPhone)
	if len(phone) < 10 {
		return fmt.Errorf("nomor wali tidak valid")
	}
	studentPasswordHash, err := auth.HashPassword("NISN#2026")
	if err != nil {
		return err
	}
	parentSecret := make([]byte, 16)
	if _, err := rand.Read(parentSecret); err != nil {
		return err
	}
	parentPasswordHash, err := auth.HashPassword(hex.EncodeToString(parentSecret))
	if err != nil {
		return err
	}
	suffix := make([]byte, 6)
	if _, err := rand.Read(suffix); err != nil {
		return err
	}
	studentID := "std-" + hex.EncodeToString(suffix)
	studentUserID := "usr-std-" + hex.EncodeToString(suffix)
	parentUserID := "usr-prt-" + hex.EncodeToString(suffix)
	if err := s.storeDB.CreateStudentWithAccounts(ctx, store.StudentOnboarding{
		StudentID: studentID, StudentUserID: studentUserID, ParentUserID: parentUserID,
		FullName: row.FullName, NISN: nisn, ClassroomID: class.ID, ClassroomName: class.Name,
		MajorCode: class.MajorCode, ParentName: row.ParentName, ParentPhone: phone,
		StudentPasswordHash: studentPasswordHash, ParentPasswordHash: parentPasswordHash,
		ConsentVersion: ui.PolicyVersion,
	}); err != nil {
		return err
	}
	input := state.NewStudentInput{
		ID: studentID, UserID: studentUserID, ParentUserID: parentUserID,
		FullName: row.FullName, NISN: nisn, ClassroomID: class.ID, Classroom: class.Name,
		MajorCode: class.MajorCode, ParentName: row.ParentName, ParentPhone: phone,
	}
	if err := s.mutateStateDoc(ctx, func(doc map[string]any) error {
		return state.AddNewStudent(doc, input, time.Now())
	}); err != nil {
		_ = s.storeDB.DeleteStudentOnboarding(ctx, studentUserID, parentUserID)
		return err
	}
	s.auditAccount(ctx, authVal, "account.import", studentUserID, "student", map[string]any{"student_id": studentID, "nisn": nisn})
	return nil
}

// handleAdminRoleForm changes an account's role (FR-IDN-07). The new role must be
// a staff role; student/parent accounts are created through onboarding. The change
// requires a written reason, revokes active sessions, and is audited.
func (s *Server) handleAdminRoleForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "admin_tu")
	if !ok {
		return
	}
	_ = r.ParseForm()
	userID := strings.TrimSpace(r.FormValue("user_id"))
	newRole := strings.TrimSpace(r.FormValue("role"))
	switch newRole {
	case "student", "parent", "teacher", "admin_tu", "treasurer", "headmaster", "discipline", "piket", "developer":
	default:
		redirectWithFlash(w, r, "/admin/master-data?section=accounts", "Peran tujuan tidak valid.", "danger")
		return
	}
	if !mayGrantRole(authVal.user.Role, newRole) {
		redirectWithFlash(w, r, "/admin/master-data?section=accounts", "Peran tersebut hanya dapat diberikan oleh Kepala Sekolah atau Developer.", "danger")
		return
	}
	if userID == "" {
		http.NotFound(w, r)
		return
	}
	if userID == authVal.user.ID {
		redirectWithFlash(w, r, "/admin/master-data?section=accounts", "Anda tidak dapat mengubah peran akun sendiri.", "danger")
		return
	}
	reason, ok := requireAdminReason(w, r)
	if !ok {
		return
	}
	found, err := s.storeDB.SetUserRole(r.Context(), userID, newRole)
	if err != nil || !found {
		redirectWithFlash(w, r, "/admin/master-data?section=accounts", "Peran gagal diubah.", "danger")
		return
	}
	if s.cache != nil {
		_ = s.cache.RevokeUserSessions(r.Context(), userID)
	}
	s.auditAccount(r.Context(), authVal, "account.role_change", userID, newRole, map[string]any{"reason": reason})
	redirectWithFlash(w, r, "/admin/master-data?section=accounts", "Peran akun diubah dan sesi aktifnya dicabut.", "success")
}

// requireAdminReason enforces a written reason on sensitive account actions so
// the audit log explains why access changed.
func requireAdminReason(w http.ResponseWriter, r *http.Request) (string, bool) {
	reason := strings.TrimSpace(r.FormValue("reason"))
	if len(reason) < 5 {
		redirectWithFlash(w, r, "/admin/master-data?section=accounts", "Alasan tindakan wajib diisi minimal 5 karakter.", "danger")
		return "", false
	}
	return reason, true
}

// privilegedRoles own money, exams, or the whole school snapshot.
var privilegedRoles = map[string]bool{
	"admin_tu": true, "treasurer": true, "headmaster": true, "developer": true,
}

// mayGrantRole keeps role granting inside the hierarchy: Admin TU manages
// teaching and operations accounts, while privileged roles are only handed out
// by the headmaster or a developer.
func mayGrantRole(actorRole, targetRole string) bool {
	if !privilegedRoles[targetRole] {
		return true
	}
	return actorRole == "headmaster" || actorRole == "developer"
}

// canManageAccount blocks Admin TU from touching an account at or above its own
// privilege level, so a TU account cannot reset the headmaster and take over.
func (s *Server) canManageAccount(ctx context.Context, actor *model.User, targetID string) bool {
	if actor.Role == "headmaster" || actor.Role == "developer" {
		return true
	}
	target, err := s.storeDB.UserByID(ctx, targetID)
	if err != nil || target == nil {
		return false
	}
	return !privilegedRoles[target.Role]
}

func (s *Server) auditAccount(ctx context.Context, authVal requestAuth, action, targetID, targetRole string, extra map[string]any) {
	detail := map[string]any{"user_id": targetID}
	if targetRole != "" {
		detail["role"] = targetRole
	}
	for key, value := range extra {
		detail[key] = value
	}
	ram, err := json.Marshal(detail)
	if err != nil {
		return
	}
	_ = s.storeDB.RecordStateAudit(ctx, store.StateAudit{
		ActorID: authVal.user.ID, Role: authVal.user.Role, Action: action, Detail: ram,
	})
}

// Headmaster Handlers
func (s *Server) handleHeadmasterRedirect(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/headmaster/executive", http.StatusFound)
}

func (s *Server) handleHeadmasterPage(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "headmaster")
	if !ok {
		return
	}
	tab := r.PathValue("tab")
	if tab == "" {
		tab = "executive"
	}
	if !roleTabExists("headmaster", tab) {
		s.renderNotFoundUI(w, r)
		return
	}
	doc, _ := s.loadStateForRole(r.Context(), authVal.user.Role)
	shell := s.buildRoleShell(r.Context(), authVal, tab, r.URL.Query().Get("flash"), r.URL.Query().Get("kind"))
	data := s.buildHeadmasterPortal(r.Context(), doc, shell, r.URL.Query().Get("advice"))
	renderComponent(w, r, http.StatusOK, layout.Base(shell, pages.HeadmasterPortal(data)))
}

func (s *Server) handleHeadmasterESignForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "headmaster")
	if !ok {
		return
	}
	now := time.Now().UTC()
	payload := fmt.Sprintf("laporan-eksekutif|%s|%s", authVal.user.ID, now.Format(time.RFC3339Nano))
	sum := sha256.Sum256([]byte(payload))
	documentHash := hex.EncodeToString(sum[:])
	mac := hmac.New(sha256.New, []byte(s.cfg.ReceiptSecret))
	_, _ = mac.Write([]byte(documentHash))
	signature := hex.EncodeToString(mac.Sum(nil))
	if err := s.storeDB.RecordExecutiveSignature(r.Context(), authVal.user.ID, "laporan-eksekutif", documentHash, signature); err != nil {
		redirectWithFlash(w, r, "/headmaster/executive", "Tanda tangan gagal disimpan: "+err.Error(), "danger")
		return
	}
	s.auditAccount(r.Context(), authVal, "executive.esign", authVal.user.ID, authVal.user.Role, map[string]any{
		"document_type": "laporan-eksekutif", "document_hash": documentHash,
	})
	redirectWithFlash(w, r, "/headmaster/executive", "Laporan eksekutif ditandatangani. Hash "+documentHash[:16]+"… tersimpan untuk verifikasi.", "success")
}

func (s *Server) handleHeadmasterOTPForm(w http.ResponseWriter, r *http.Request) {
	_, ok := requireWebRole(w, r, "headmaster")
	if !ok {
		return
	}
	_ = r.ParseForm()
	if err := s.mutateStateDoc(r.Context(), func(doc map[string]any) error {
		if _, err := state.GenerateReversalOTP(doc, r.FormValue("req_id"), time.Now()); err != nil {
			return err
		}
		return nil
	}); err != nil {
		redirectWithFlash(w, r, "/headmaster/executive", "Perubahan gagal disimpan: "+err.Error(), "danger")
		return
	}
	redirectWithFlash(w, r, "/headmaster/executive", "Kode OTP 6-digit berhasil diterbitkan. Kode aktif tampil pada kartu OTP Kepala Sekolah; berikan hanya kepada bendahara.", "success")
}

func (s *Server) handleHeadmasterAIAdvisorForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "headmaster")
	if !ok {
		return
	}
	_ = r.ParseForm()
	q := strings.TrimSpace(r.FormValue("query"))
	advice := ""
	if s.aiClient != nil && s.aiClient.Enabled() && q != "" {
		if textOut, err := s.aiClient.Analyze(r.Context(), "strategic_headmaster", q); err == nil {
			advice = textOut
		}
	}
	if advice == "" {
		// Never invent an analysis: a fabricated diagnosis shown to the
		// headmaster is worse than an honest "unavailable".
		redirectWithFlash(w, r, "/headmaster/executive", "Analisis AI tidak tersedia: layanan belum dikonfigurasi atau gagal dihubungi.", "danger")
		return
	}
	doc, _ := s.loadOrSeedState(r.Context())
	shell := s.buildRoleShell(r.Context(), authVal, "executive", "Analisis strategis selesai dijalankan.", "success")
	data := s.buildHeadmasterPortal(r.Context(), doc, shell, advice)
	renderComponent(w, r, http.StatusOK, layout.Base(shell, pages.HeadmasterPortal(data)))
}

// Developer Portal Handlers
func (s *Server) handleDeveloperRedirect(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/developer/dashboard", http.StatusFound)
}

func (s *Server) handleDeveloperPage(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "developer")
	if !ok {
		return
	}
	tab := r.PathValue("tab")
	if tab == "" {
		tab = "dashboard"
	}
	if !roleTabExists("developer", tab) {
		s.renderNotFoundUI(w, r)
		return
	}
	doc, _ := s.loadStateForRole(r.Context(), authVal.user.Role)
	shell := s.buildRoleShell(r.Context(), authVal, tab, r.URL.Query().Get("flash"), r.URL.Query().Get("kind"))
	data := s.buildDeveloperDashboard(r.Context(), doc, shell, tab, r.URL.Query().Get("status"))
	renderComponent(w, r, http.StatusOK, layout.Base(shell, pages.DeveloperPortal(data)))
}

// handleAuditPage renders the append-only state audit log for admin_tu and
// headmaster (FR-OPS-05).
func (s *Server) handleAuditPage(w http.ResponseWriter, r *http.Request) {
	authVal, ok := currentAuth(r)
	if !ok || (authVal.user.Role != "admin_tu" && authVal.user.Role != "headmaster") {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	shell := s.buildRoleShell(r.Context(), authVal, "", r.URL.Query().Get("flash"), r.URL.Query().Get("kind"))
	entries := make([]ui.AuditEntryView, 0)
	if s.storeDB != nil {
		if rows, err := s.storeDB.ListStateAudit(r.Context(), 200); err == nil {
			for _, e := range rows {
				entries = append(entries, ui.AuditEntryView{
					ActorID: e.ActorID, Role: e.Role, Action: e.Action,
					Detail: e.Detail, CreatedAt: e.CreatedAt,
				})
			}
		}
	}
	renderComponent(w, r, http.StatusOK, layout.Base(shell, pages.Audit(ui.AuditPage{Shell: shell, Entries: entries})))
}

// handleRaporPage renders a versioned, reproducible holistic report (FR-AKD-07).
func (s *Server) handleRaporPage(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "admin_tu", "headmaster", "teacher")
	if !ok {
		return
	}
	studentID := strings.TrimSpace(r.PathValue("studentID"))
	doc, err := s.loadStateForRole(r.Context(), authVal.user.Role)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	if authVal.user.Role == "teacher" && !s.teacherCanViewStudentRapor(r.Context(), authVal.user, doc, studentID) {
		http.NotFound(w, r)
		return
	}
	snap := state.GenerateRapor(doc, studentID, state.RaporConfig{}, time.Now())
	name := ""
	if st := findStudentMap(doc, studentID); st != nil {
		name = strVal(st, "fullName")
	}
	rows := make([]ui.NilaiRowView, 0, len(snap.Nilai))
	for _, c := range snap.Nilai {
		rows = append(rows, ui.NilaiRowView{Kind: c.Kind, Score: c.Score, Date: c.SubmittedAt})
	}
	shell := s.buildRoleShell(r.Context(), authVal, "", r.URL.Query().Get("flash"), r.URL.Query().Get("kind"))
	page := ui.RaporPage{
		Shell: shell, StudentName: name, Version: snap.Version,
		GeneratedAt: snap.GeneratedAt, ReproHash: snap.ReproHash,
		Holistic: snap.Holistic, Rows: rows,
	}
	renderComponent(w, r, http.StatusOK, layout.Base(shell, pages.Rapor(page)))
}

// teacherCanViewStudentRapor keeps the e-Rapor page inside a teacher's own
// classes. Admin TU and the headmaster keep school-wide access.
func (s *Server) teacherCanViewStudentRapor(ctx context.Context, user *model.User, doc map[string]any, studentID string) bool {
	return studentInManagedClasses(doc, studentID, s.teacherManagedClassIDs(ctx, user))
}

// teacherManagedClassIDs collects the classrooms a teacher may manage today,
// keyed by both ID and name so blob records can be matched without extra lookups.
func (s *Server) teacherManagedClassIDs(ctx context.Context, user *model.User) map[string]bool {
	out := map[string]bool{}
	if s.storeDB == nil || user == nil {
		return out
	}
	classes, err := s.storeDB.ListClassrooms(ctx)
	if err != nil {
		return out
	}
	for _, class := range classes {
		if allowed, err := s.storeDB.TeacherTeachesClassroom(ctx, user.ID, class.ID); err == nil && allowed {
			out[class.ID] = true
			out[class.Name] = true
		}
	}
	return out
}

// studentInManagedClasses reports whether the student exists and belongs to one
// of the given classrooms (by ID or name). Unknown IDs are rejected instead of
// falling back to the first student in the document.
func studentInManagedClasses(doc map[string]any, studentID string, classes map[string]bool) bool {
	if studentID == "" || len(classes) == 0 {
		return false
	}
	st := findStudentMap(doc, studentID)
	if st == nil || strVal(st, "id") != studentID {
		return false
	}
	return classes[strVal(st, "classroomId")] || classes[strVal(st, "classroomName")]
}

// handleAdminRaporWeightsForm stores the 360° weighting for the active academic
// year (FR-AKD-07/BR-04). Published reports are not rewritten: GenerateRapor
// resolves the weights of the year the report belongs to.
func (s *Server) handleAdminRaporWeightsForm(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "admin_tu")
	if !ok {
		return
	}
	_ = r.ParseForm()
	parse := func(key string) (int, bool) {
		value, err := strconv.Atoi(strings.TrimSpace(r.FormValue(key)))
		return value, err == nil
	}
	cbt, okCBT := parse("cbt")
	quiz, okQuiz := parse("quiz")
	attitude, okAttitude := parse("attitude")
	attendance, okAttendance := parse("attendance")
	if !okCBT || !okQuiz || !okAttitude || !okAttendance {
		redirectWithFlash(w, r, "/admin/dapodik-erapor", "Bobot rapor harus berupa angka 0-100.", "danger")
		return
	}
	weights := state.RaporWeights{CBT: cbt, Quiz: quiz, Attitude: attitude, Attendance: attendance}
	err := s.mutateStateDoc(r.Context(), func(doc map[string]any) error {
		year := strings.TrimSpace(strVal(doc, "academicYear"))
		return state.SetRaporWeights(doc, year, weights, authVal.user.ID, time.Now())
	})
	if err != nil {
		redirectWithFlash(w, r, "/admin/dapodik-erapor", err.Error(), "danger")
		return
	}
	s.auditAccount(r.Context(), authVal, "rapor.weights", "", "", map[string]any{
		"cbt": cbt, "quiz": quiz, "attitude": attitude, "attendance": attendance,
	})
	redirectWithFlash(w, r, "/admin/dapodik-erapor", "Bobot rapor 360° tahun aktif disimpan.", "success")
}

// handleInboxPage shows the in-app notification inbox for the current user's
// linked phone (FR-OPS-04). Staff without a linked phone see an empty inbox.
func (s *Server) handleInboxPage(w http.ResponseWriter, r *http.Request) {
	authVal, ok := currentAuth(r)
	if !ok {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	shell := s.buildRoleShell(r.Context(), authVal, "inbox", r.URL.Query().Get("flash"), r.URL.Query().Get("kind"))
	entries := make([]ui.InboxEntryView, 0)
	if s.storeDB != nil {
		phone := ""
		if authVal.user.StudentProfileID != "" {
			if contact, found, err := s.storeDB.ParentWAContact(r.Context(), authVal.user.StudentProfileID); err == nil && found {
				phone = contact.Phone
			}
		}
		// Staff receive their operational notifications on their own WhatsApp.
		if phone == "" {
			phone = authVal.user.PhoneWA
		}
		if phone != "" {
			if rows, err := s.storeDB.ListNotificationsByPhone(r.Context(), phone, 50); err == nil {
				for _, e := range rows {
					entries = append(entries, ui.InboxEntryView{Message: e.Message, Status: e.Status, CreatedAt: e.CreatedAt})
				}
			}
		}
	}
	renderComponent(w, r, http.StatusOK, layout.Base(shell, pages.Inbox(ui.InboxPage{Shell: shell, Entries: entries})))
}

func (s *Server) handleDeveloperBugStatusForm(w http.ResponseWriter, r *http.Request) {
	_, ok := requireWebRole(w, r, "developer")
	if !ok {
		return
	}
	_ = r.ParseForm()
	reportID := r.FormValue("report_id")
	status := r.FormValue("status")
	notes := r.FormValue("developer_notes")
	if err := s.mutateStateDoc(r.Context(), func(doc map[string]any) error {
		return state.UpdateBugReportStatus(doc, reportID, status, notes, time.Now())
	}); err != nil {
		redirectWithFlash(w, r, "/developer/dashboard", "Gagal mengubah status laporan: "+err.Error(), "danger")
		return
	}
	redirectWithFlash(w, r, "/developer/dashboard", fmt.Sprintf("Status laporan bug #%s berhasil diubah menjadi %s.", reportID, status), "success")
}

// Contact & Bug Report Handlers
func (s *Server) handlePrivacyPage(w http.ResponseWriter, r *http.Request) {
	renderComponent(w, r, http.StatusOK, pages.Privacy())
}

func (s *Server) handleTermsPage(w http.ResponseWriter, r *http.Request) {
	renderComponent(w, r, http.StatusOK, pages.Terms())
}

func (s *Server) handleContactPage(w http.ResponseWriter, r *http.Request) {
	authVal, loggedIn := currentAuth(r)
	reporterName := ""
	reporterEmail := ""
	reporterRole := "GUEST"
	shell := ui.RoleShell{
		Role:         "guest",
		RoleLabel:    "Pengunjung",
		FullName:     "Pengunjung / Siswa",
		Initials:     "WB",
		SchoolName:   ui.SchoolName(),
		AcademicYear: s.activeAcademicYearLabel(r.Context()),
		ActiveTab:    "contact",
		PageTitle:    "Bantuan & Laporan",
		CSRFToken:    s.csrfTokenFor("contact"),
		Flash:        r.URL.Query().Get("flash"),
		FlashKind:    r.URL.Query().Get("kind"),
	}

	if loggedIn && authVal.user != nil {
		reporterName = authVal.user.FullName
		reporterEmail = authVal.user.PhoneWA
		reporterRole = authVal.user.Role
		shell = s.buildRoleShell(r.Context(), authVal, "contact", r.URL.Query().Get("flash"), r.URL.Query().Get("kind"))
	}

	referer := r.Header.Get("Referer")
	data := s.buildContactPage(shell, reporterName, reporterEmail, reporterRole, referer, r.URL.Query().Get("success"), r.URL.Query().Get("error"))
	if s.storeDB != nil {
		if profile, err := s.storeDB.SchoolProfile(r.Context()); err == nil {
			data.SchoolPhone = strings.TrimSpace(profile.Phone)
			data.SchoolEmail = strings.TrimSpace(profile.Email)
			address := strings.TrimSpace(profile.Address)
			if city := strings.TrimSpace(profile.City); city != "" {
				if address != "" {
					address += ", "
				}
				address += city
			}
			data.SchoolAddress = address
		}
	}
	if wa := ui.SchoolWANumber(); wa != "" {
		school := ui.SchoolName()
		data.WhatsAppAsk = "https://wa.me/" + wa + "?text=" + url.QueryEscape("Halo, saya mau tanya-tanya tentang "+school+".")
		data.WhatsAppRegister = "https://wa.me/" + wa + "?text=" + url.QueryEscape("Halo, saya mau tanya pendaftaran siswa baru di "+school+".")
	}
	renderComponent(w, r, http.StatusOK, layout.Base(shell, pages.Contact(data)))
}

func (s *Server) handleContactReportBugForm(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseForm()
	authVal, loggedIn := currentAuth(r)
	reporterID := "anon"
	reporterName := strings.TrimSpace(r.FormValue("reporter_name"))
	reporterRole := strings.TrimSpace(r.FormValue("reporter_role"))
	if loggedIn && authVal.user != nil {
		reporterID = authVal.user.ID
		if reporterName == "" {
			reporterName = authVal.user.FullName
		}
		if reporterRole == "" {
			reporterRole = authVal.user.Role
		}
	}
	if reporterName == "" {
		reporterName = "Pengguna WESMK"
	}
	if reporterRole == "" {
		reporterRole = "PENGGUNA"
	}

	report := map[string]any{
		"reporterUserId": reporterID,
		"reporterName":   reporterName,
		"reporterRole":   reporterRole,
		"category":       r.FormValue("category"),
		"title":          r.FormValue("title"),
		"description":    r.FormValue("description"),
		"pageUrl":        r.FormValue("page_url"),
		"severity":       r.FormValue("severity"),
	}

	if s.cache != nil {
		attempts, err := s.cache.IncrementCounter(r.Context(), "ratelimit:contact:"+s.clientIP(r), 10*time.Minute)
		if err != nil {
			redirectWithFlash(w, r, "/contact", "Layanan laporan sedang sibuk. Coba lagi nanti.", "danger")
			return
		}
		if attempts > 10 {
			redirectWithFlash(w, r, "/contact", "Terlalu banyak laporan dari perangkat ini. Coba lagi nanti.", "danger")
			return
		}
	}
	title := strings.TrimSpace(r.FormValue("title"))
	description := strings.TrimSpace(r.FormValue("description"))
	if title == "" || description == "" {
		redirectWithFlash(w, r, "/contact", "Judul dan deskripsi laporan wajib diisi.", "danger")
		return
	}
	if len(title) > 140 || len(description) > 4000 {
		redirectWithFlash(w, r, "/contact", "Judul maksimal 140 karakter dan deskripsi maksimal 4.000 karakter.", "danger")
		return
	}

	var reportID string
	if err := s.mutateStateDoc(r.Context(), func(doc map[string]any) error {
		reportID = state.AddBugReport(doc, report, time.Now())
		return nil
	}); err != nil {
		redirectWithFlash(w, r, "/contact", "Gagal mengirim laporan: "+err.Error(), "danger")
		return
	}

	redirectWithFlash(w, r, "/contact", fmt.Sprintf("Laporan (#%s) berhasil dikirim ke tim teknis sekolah. Terima kasih atas bantuan Anda!", reportID), "success")
}
