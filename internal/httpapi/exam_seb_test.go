package httpapi

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http/httptest"
	"testing"

	"wesmk/internal/config"
)

func TestExamSEBRequestValidVerifiesSignedURL(t *testing.T) {
	t.Setenv("APP_URL", "https://sekolah.example")
	key := "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	server := &Server{cfg: config.Config{ExamSEBRequired: true, ExamSEBConfigKey: key}}

	request := httptest.NewRequest("GET", "https://sekolah.example/student/exam-kiosk?subject=matematika", nil)
	sum := sha256.Sum256([]byte("https://sekolah.example/student/exam-kiosk?subject=matematika" + key))
	request.Header.Set(sebConfigKeyHeader, hex.EncodeToString(sum[:]))

	if !server.examSEBRequestValid(request) {
		t.Fatal("valid SEB hash must pass")
	}

	// Wrong URL (the header is bound to the exact request URL).
	other := httptest.NewRequest("GET", "https://sekolah.example/student/exam-kiosk", nil)
	other.Header.Set(sebConfigKeyHeader, hex.EncodeToString(sum[:]))
	if server.examSEBRequestValid(other) {
		t.Fatal("hash from another URL must fail")
	}

	// Plain browser without the header.
	if server.examSEBRequestValid(httptest.NewRequest("GET", "https://sekolah.example/student/exam-kiosk", nil)) {
		t.Fatal("missing SEB header must fail")
	}
}

func TestExamSEBRequiredRejectsWithoutKeyAtBoot(t *testing.T) {
	cfg := config.Config{Env: "development", ExamSEBRequired: true}
	if err := cfg.Validate(); err == nil {
		t.Fatal("required SEB without config key must fail validation")
	}
}
