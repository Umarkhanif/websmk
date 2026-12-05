package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRequestIDGeneratesAndPropagates(t *testing.T) {
	var seen string
	handler := requestID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = requestIDFromContext(r.Context())
	}))

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if seen == "" || rec.Header().Get(requestIDHeader) != seen {
		t.Fatalf("generated id %q, header %q", seen, rec.Header().Get(requestIDHeader))
	}
	if len(seen) != 16 {
		t.Fatalf("generated id = %q, want 16 hex chars", seen)
	}
}

func TestRequestIDHonorsValidClientValue(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set(requestIDHeader, "wa-123_abc")
	rec := httptest.NewRecorder()
	requestID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := requestIDFromContext(r.Context()); got != "wa-123_abc" {
			t.Fatalf("context id = %q", got)
		}
	})).ServeHTTP(rec, req)
	if rec.Header().Get(requestIDHeader) != "wa-123_abc" {
		t.Fatalf("header = %q, want the client id", rec.Header().Get(requestIDHeader))
	}
}

func TestRequestIDRejectsInjectedValue(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set(requestIDHeader, "abc def\ninjected")
	rec := httptest.NewRecorder()
	var seen string
	requestID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = requestIDFromContext(r.Context())
	})).ServeHTTP(rec, req)
	if seen == "abc def\ninjected" || rec.Header().Get(requestIDHeader) == "abc def\ninjected" {
		t.Fatal("untrusted request id must not be echoed")
	}
}
