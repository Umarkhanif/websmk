package httpapi

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

type loadCredential struct {
	Identifier string `json:"identifier"`
	Password   string `json:"password"`
}

// TestLoad1000ExamSessions is the authenticated CBT load test (FR-CBT-11).
//
// It logs in one account per simulated student, then sends one exam-start
// request per account concurrently. That exercises the real path (auth,
// gatekeeper, server deadline, audit) instead of counting an unauthenticated
// 401/403 as a success.
//
// Opt-in because it needs a running server and eligible students:
//
//	WESMK_LOAD_TEST_URL=http://localhost:3001 \
//	WESMK_LOAD_TEST_USERS='[{"identifier":"001","password":"..."}, ...]' \
//	go test ./internal/httpapi -run TestLoad1000ExamSessions -v
//
// Optional:
//
//	WESMK_LOAD_TEST_SESSIONS  number of accounts to use (default: all)
//	WESMK_LOAD_TEST_P95_MS    p95 latency budget (default: 500)
//
// The accounts must be students with no unpaid invoice (or an active
// dispensation), because handleStartExam now enforces the fee gatekeeper.
func TestLoad1000ExamSessions(t *testing.T) {
	base := strings.TrimRight(os.Getenv("WESMK_LOAD_TEST_URL"), "/")
	if base == "" {
		t.Skip("WESMK_LOAD_TEST_URL not set")
	}
	users := loadTestUsers(t)
	if len(users) == 0 {
		t.Skip("WESMK_LOAD_TEST_USERS is empty")
	}
	sessions := len(users)
	if raw := os.Getenv("WESMK_LOAD_TEST_SESSIONS"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 {
			t.Fatalf("WESMK_LOAD_TEST_SESSIONS=%q is not a positive number", raw)
		}
		if n > len(users) {
			t.Fatalf("%d sessions requested but only %d credentials were provided", n, len(users))
		}
		sessions = n
	}
	budget := 500 * time.Millisecond
	if raw := os.Getenv("WESMK_LOAD_TEST_P95_MS"); raw != "" {
		ms, err := strconv.Atoi(raw)
		if err != nil || ms < 1 {
			t.Fatalf("WESMK_LOAD_TEST_P95_MS=%q is not a positive number", raw)
		}
		budget = time.Duration(ms) * time.Millisecond
	}

	client := &http.Client{
		Timeout: 15 * time.Second,
		Transport: &http.Transport{
			MaxIdleConns:        sessions + 50,
			MaxIdleConnsPerHost: sessions + 50,
		},
	}

	// Log in sequentially so the login limiter is not the thing under test.
	cookies := make([]string, sessions)
	for i := 0; i < sessions; i++ {
		body, err := json.Marshal(loadCredential{
			Identifier: users[i].Identifier,
			Password:   users[i].Password,
		})
		if err != nil {
			t.Fatalf("login %d: encode payload: %v", i, err)
		}
		resp, err := client.Post(base+"/api/auth/login", "application/json", bytes.NewReader(body))
		if err != nil {
			t.Fatalf("login %d: %v", i, err)
		}
		_, _ = io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("login %d (%s) returned %d; use an eligible student account", i, users[i].Identifier, resp.StatusCode)
		}
		parts := make([]string, 0, len(resp.Cookies()))
		for _, cookie := range resp.Cookies() {
			parts = append(parts, cookie.Name+"="+cookie.Value)
		}
		cookies[i] = strings.Join(parts, "; ")
	}

	type result struct {
		status  int
		latency time.Duration
		err     error
	}
	results := make([]result, sessions)
	gate := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < sessions; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			<-gate
			req, err := http.NewRequest(http.MethodPost, base+"/api/learning/exam/start", nil)
			if err != nil {
				results[n] = result{err: err}
				return
			}
			req.Header.Set("Cookie", cookies[n])
			start := time.Now()
			resp, err := client.Do(req)
			latency := time.Since(start)
			if err != nil {
				results[n] = result{latency: latency, err: err}
				return
			}
			_, _ = io.Copy(io.Discard, resp.Body)
			_ = resp.Body.Close()
			results[n] = result{status: resp.StatusCode, latency: latency}
		}(i)
	}

	start := time.Now()
	close(gate)
	wg.Wait()
	total := time.Since(start)

	latencies := make([]float64, 0, sessions)
	failures := 0
	for i, r := range results {
		if r.err != nil {
			failures++
			if failures <= 3 {
				t.Logf("session %d error: %v", i, r.err)
			}
			continue
		}
		latencies = append(latencies, float64(r.latency.Milliseconds()))
		if r.status != http.StatusOK {
			failures++
			if failures <= 3 {
				t.Logf("session %d returned %d", i, r.status)
			}
		}
	}
	sort.Float64s(latencies)
	percentile := func(q float64) float64 {
		if len(latencies) == 0 {
			return 0
		}
		index := int(float64(len(latencies)-1) * q)
		return latencies[index]
	}
	fmt.Printf("load test: %d authenticated exam starts in %v · p50=%.0fms p95=%.0fms p99=%.0fms · failures=%d\n",
		sessions, total, percentile(0.50), percentile(0.95), percentile(0.99), failures)

	if failures > 0 {
		t.Fatalf("%d/%d exam starts failed", failures, sessions)
	}
	if p95 := percentile(0.95); p95 > float64(budget.Milliseconds()) {
		t.Fatalf("p95 %.0fms exceeds the %dms budget", p95, budget.Milliseconds())
	}
}

func loadTestUsers(t *testing.T) []loadCredential {
	t.Helper()
	raw := strings.TrimSpace(os.Getenv("WESMK_LOAD_TEST_USERS"))
	if raw == "" {
		return nil
	}
	var users []loadCredential
	if err := json.Unmarshal([]byte(raw), &users); err != nil {
		t.Fatalf("WESMK_LOAD_TEST_USERS is not a JSON array of {identifier,password}: %v", err)
	}
	return users
}
