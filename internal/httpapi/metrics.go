package httpapi

import (
	"fmt"
	"net/http"
	"sync/atomic"
	"time"
)

// httpMetrics keeps scrapeable counters without pulling in a metrics library.
// Labels stay coarse on purpose: route-level labels would leak portal structure
// to an unauthenticated scrape.
type httpMetrics struct {
	total        atomic.Int64
	inFlight     atomic.Int64
	serverErrors atomic.Int64
	latencyNanos atomic.Int64

	reconciliationRuns   atomic.Int64
	reconciliationIssues atomic.Int64
}

func (m *httpMetrics) middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/metrics" {
			next.ServeHTTP(w, r)
			return
		}
		m.total.Add(1)
		m.inFlight.Add(1)
		start := time.Now()
		recorder := &statusRecorder{ResponseWriter: w}
		defer func() {
			m.inFlight.Add(-1)
			m.latencyNanos.Add(time.Since(start).Nanoseconds())
			if recorder.status >= 500 {
				m.serverErrors.Add(1)
			}
		}()
		next.ServeHTTP(recorder, r)
	})
}

func (s *Server) handleMetrics(w http.ResponseWriter, _ *http.Request) {
	m := s.metrics
	w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	write := func(format string, args ...any) { _, _ = fmt.Fprintf(w, format+"\n", args...) }
	write("# HELP wesmk_http_requests_total Requests handled since process start.")
	write("# TYPE wesmk_http_requests_total counter")
	write("wesmk_http_requests_total %d", m.total.Load())
	write("# HELP wesmk_http_in_flight Requests currently being handled.")
	write("# TYPE wesmk_http_in_flight gauge")
	write("wesmk_http_in_flight %d", m.inFlight.Load())
	write("# HELP wesmk_http_server_errors_total Responses with status 5xx.")
	write("# TYPE wesmk_http_server_errors_total counter")
	write("wesmk_http_server_errors_total %d", m.serverErrors.Load())
	write("# HELP wesmk_http_request_duration_seconds Request latency.")
	write("# TYPE wesmk_http_request_duration_seconds summary")
	write("wesmk_http_request_duration_seconds_sum %.6f", float64(m.latencyNanos.Load())/float64(time.Second))
	write("wesmk_http_request_duration_seconds_count %d", m.total.Load())
	write("# HELP wesmk_reconciliation_runs_total Daily ledger reconciliation runs since process start.")
	write("# TYPE wesmk_reconciliation_runs_total counter")
	write("wesmk_reconciliation_runs_total %d", m.reconciliationRuns.Load())
	write("# HELP wesmk_reconciliation_issues Invoice/ledger differences in the last run; -1 means no run yet, otherwise must be 0.")
	write("# TYPE wesmk_reconciliation_issues gauge")
	issues := m.reconciliationIssues.Load()
	if m.reconciliationRuns.Load() == 0 {
		issues = -1
	}
	write("wesmk_reconciliation_issues %d", issues)
}
