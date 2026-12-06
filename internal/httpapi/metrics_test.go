package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestMetricsEndpointReportsCounters(t *testing.T) {
	s := &Server{metrics: &httpMetrics{}}
	handler := s.metrics.middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/boom" {
			http.Error(w, "boom", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/ok", nil))
	handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/boom", nil))

	rec := httptest.NewRecorder()
	s.handleMetrics(rec, httptest.NewRequest(http.MethodGet, "/api/metrics", nil))
	body := rec.Body.String()
	if rec.Code != http.StatusOK || !strings.Contains(body, "wesmk_http_requests_total 2") ||
		!strings.Contains(body, "wesmk_http_server_errors_total 1") {
		t.Fatalf("unexpected metrics: %d %s", rec.Code, body)
	}

	// The scrape endpoint must not count itself.
	handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/api/metrics", nil))
	rec = httptest.NewRecorder()
	s.handleMetrics(rec, httptest.NewRequest(http.MethodGet, "/api/metrics", nil))
	if !strings.Contains(rec.Body.String(), "wesmk_http_requests_total 2") {
		t.Fatalf("metrics endpoint counted itself: %s", rec.Body.String())
	}
}
