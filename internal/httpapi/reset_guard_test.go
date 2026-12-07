package httpapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"wesmk/internal/config"
	"wesmk/internal/model"
)

func adminResetRequest(t *testing.T, method, path string) *http.Request {
	t.Helper()
	request := httptest.NewRequest(method, path, nil)
	return request.WithContext(context.WithValue(request.Context(), authContextKey{}, requestAuth{
		user:  &model.User{ID: "usr-admin", Role: "admin_tu"},
		token: "session-token",
	}))
}

func TestDemoResetAPIIsBlockedInProduction(t *testing.T) {
	server := &Server{cfg: config.Config{Env: "production"}}
	recorder := httptest.NewRecorder()
	server.handleResetState(recorder, adminResetRequest(t, http.MethodPost, "/api/state/reset"))

	if recorder.Code != http.StatusForbidden {
		t.Fatalf("production reset status = %d, want %d", recorder.Code, http.StatusForbidden)
	}
}

func TestDemoResetFormIsBlockedInProduction(t *testing.T) {
	server := &Server{cfg: config.Config{Env: "production"}}
	recorder := httptest.NewRecorder()
	server.handleResetStateForm(recorder, adminResetRequest(t, http.MethodPost, "/state/reset"))

	if recorder.Code != http.StatusSeeOther {
		t.Fatalf("production reset form status = %d, want %d", recorder.Code, http.StatusSeeOther)
	}
	if location := recorder.Header().Get("Location"); !strings.Contains(location, "kind=danger") {
		t.Fatalf("production reset form location = %q, want a danger flash redirect", location)
	}
}
