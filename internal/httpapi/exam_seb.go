package httpapi

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"net/http"
	"net/url"
	"os"
	"strings"
)

const sebConfigKeyHeader = "X-SafeExamBrowser-ConfigKeyHash"

// examSEBAbsoluteURL reconstructs the URL the client requested. SEB hashes the
// complete URL without its fragment, so it must match byte for byte.
func (s *Server) examSEBAbsoluteURL(r *http.Request) string {
	origin := ""
	if raw := strings.TrimSpace(os.Getenv("APP_URL")); raw != "" {
		if parsed, err := url.Parse(raw); err == nil && parsed.Scheme != "" && parsed.Host != "" {
			origin = parsed.Scheme + "://" + parsed.Host
		}
	}
	if origin == "" {
		origin = requestSiteURL(r, s.cfg.TrustProxy)
	}
	return strings.TrimRight(origin, "/") + r.URL.RequestURI()
}

// examSEBRequestValid verifies the Config Key header SEB adds to every request
// when "Use Browser & Config Keys (send in HTTP header)" is enabled.
func (s *Server) examSEBRequestValid(r *http.Request) bool {
	if r == nil {
		return false
	}
	key := strings.ToLower(strings.TrimSpace(s.cfg.ExamSEBConfigKey))
	if key == "" {
		return false
	}
	received := strings.ToLower(strings.Trim(strings.TrimSpace(r.Header.Get(sebConfigKeyHeader)), ";"))
	if len(received) != 64 {
		return false
	}
	fullURL := s.examSEBAbsoluteURL(r)
	if i := strings.IndexByte(fullURL, '#'); i >= 0 {
		fullURL = fullURL[:i]
	}
	sum := sha256.Sum256([]byte(fullURL + key))
	want := hex.EncodeToString(sum[:])
	return subtle.ConstantTimeCompare([]byte(want), []byte(received)) == 1
}

// requireExamSEB blocks non-SEB clients from exam endpoints when the strict
// gate is on. API/fetch calls receive JSON; plain form posts go back to lobby.
func (s *Server) requireExamSEB(w http.ResponseWriter, r *http.Request) bool {
	if !s.cfg.ExamSEBRequired {
		return true
	}
	if s.examSEBRequestValid(r) {
		return true
	}
	message := "Ujian wajib dibuka lewat Safe Exam Browser. Hubungi guru pengawas untuk file konfigurasi ujian."
	isAPI := strings.HasPrefix(r.URL.Path, "/api/") ||
		r.Header.Get("HX-Request") == "true" ||
		strings.EqualFold(r.Header.Get("X-Requested-With"), "XMLHttpRequest")
	if isAPI {
		writeError(w, http.StatusForbidden, message)
		return false
	}
	redirectWithFlash(w, r, "/student/exam-lobby", message, "danger")
	return false
}
