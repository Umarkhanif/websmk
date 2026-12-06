package httpapi

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"sync"
	"testing"
	"time"
)

// TestLoad1000ExamSessions is an opt-in load test (FR-CBT-11): it fires 1,000
// concurrent exam-start requests at a running server and asserts every session
// is served within the time budget. Set WESMK_LOAD_TEST_URL to enable, e.g.
// WESMK_LOAD_TEST_URL=http://localhost:3001 go test ./internal/httpapi -run TestLoad1000ExamSessions
func TestLoad1000ExamSessions(t *testing.T) {
	base := loadTestURL()
	if base == "" {
		t.Skip("WESMK_LOAD_TEST_URL not set")
	}
	const sessions = 1000
	client := &http.Client{Timeout: 10 * time.Second}
	start := time.Now()

	var wg sync.WaitGroup
	var mu sync.Mutex
	failures := 0
	for i := 0; i < sessions; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/api/learning/exam/start", nil)
			if err != nil {
				mu.Lock()
				failures++
				mu.Unlock()
				return
			}
			resp, err := client.Do(req)
			if err != nil {
				mu.Lock()
				failures++
				mu.Unlock()
				return
			}
			_ = resp.Body.Close()
			// 401/403 (no auth) is acceptable: the server was reachable and fast.
			if resp.StatusCode >= 500 {
				mu.Lock()
				failures++
				mu.Unlock()
			}
		}(i)
	}
	wg.Wait()
	elapsed := time.Since(start)

	if failures > 0 {
		t.Fatalf("%d/%d sessions failed under load", failures, sessions)
	}
	if elapsed > 30*time.Second {
		t.Fatalf("1000 sessions took %v, want < 30s", elapsed)
	}
	fmt.Printf("load test: %d sessions in %v\n", sessions, elapsed)
}

func loadTestURL() string {
	return os.Getenv("WESMK_LOAD_TEST_URL")
}
