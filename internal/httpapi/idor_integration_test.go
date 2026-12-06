package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"wesmk/internal/auth"
	"wesmk/internal/config"
	"wesmk/internal/db"
	"wesmk/internal/payments"
	"wesmk/internal/store"
)

// setupIDORServer boots the real router against Postgres/Redis so cross-user
// requests go through the same session, CSRF, and scoping code as production.
func setupIDORServer(t *testing.T) (*httptest.Server, *pgxpool.Pool, *store.Postgres) {
	t.Helper()
	dsn := os.Getenv("WESMK_TEST_DATABASE_URL")
	redisURL := os.Getenv("WESMK_TEST_REDIS_URL")
	if dsn == "" || redisURL == "" {
		t.Skip("WESMK_TEST_DATABASE_URL/WESMK_TEST_REDIS_URL not set")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	t.Cleanup(cancel)
	pool, err := db.Open(ctx, dsn)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(pool.Close)
	if err := db.Migrate(ctx, pool); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	storeDB := store.NewPostgres(pool)
	cache, err := store.OpenCache(ctx, redisURL)
	if err != nil {
		t.Fatalf("open cache: %v", err)
	}
	authSvc := auth.New(storeDB, cache, auth.Options{SessionTTL: time.Hour})
	if err := authSvc.Init(); err != nil {
		t.Fatalf("init auth: %v", err)
	}
	cfg := config.Config{
		Env:           "test",
		ReceiptSecret: "idor-test-receipt-secret-32-chars",
		MFAKey:        "idor-test-mfa-key-32-chars",
	}
	srv := New(cfg, authSvc, storeDB, cache, nil, payments.NewFake())
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)
	return ts, pool, storeDB
}

// seedUser inserts a login user with a real Argon2id hash so the login endpoint
// (not a test shortcut) issues the session.
func seedUser(t *testing.T, pool *pgxpool.Pool, id, identifier, role, password, profileID string) {
	t.Helper()
	hash, err := auth.HashPassword(password)
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}
	if _, err := pool.Exec(context.Background(), `
		INSERT INTO users (id, identifier, full_name, role, password_hash, is_active, student_profile_id)
		VALUES ($1, $2, $3, $4, $5, TRUE, NULLIF($6, ''))
		ON CONFLICT (id) DO UPDATE SET identifier = EXCLUDED.identifier,
			password_hash = EXCLUDED.password_hash, student_profile_id = EXCLUDED.student_profile_id
	`, id, identifier, "Uji "+id, role, hash, profileID); err != nil {
		t.Fatalf("insert user %s: %v", id, err)
	}
}

func loginClient(t *testing.T, ts *httptest.Server, identifier, password string) *http.Client {
	t.Helper()
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatalf("cookie jar: %v", err)
	}
	client := &http.Client{Jar: jar, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	body, _ := json.Marshal(map[string]string{"identifier": identifier, "password": password})
	resp, err := client.Post(ts.URL+"/api/auth/login", "application/json", strings.NewReader(string(body)))
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("login %s status = %d, want 200", identifier, resp.StatusCode)
	}
	return client
}

func seedState(t *testing.T, pool *pgxpool.Pool, state map[string]any) {
	t.Helper()
	raw, _ := json.Marshal(state)
	if _, err := pool.Exec(context.Background(), `
		INSERT INTO app_state (id, data) VALUES (1, $1)
		ON CONFLICT (id) DO UPDATE SET data = EXCLUDED.data
	`, raw); err != nil {
		t.Fatalf("seed app_state: %v", err)
	}
}

func TestIDORDocumentFilesRejectCrossUserAccess(t *testing.T) {
	ts, pool, storeDB := setupIDORServer(t)
	ctx := context.Background()
	suffix := time.Now().UnixNano() % 10000000
	studentA := fmt.Sprintf("std-idor-a-%d", suffix)
	studentB := fmt.Sprintf("std-idor-b-%d", suffix)
	nisnA := fmt.Sprintf("111%07d", suffix)
	nisnB := fmt.Sprintf("222%07d", suffix)
	nisnP := fmt.Sprintf("333%07d", suffix)
	nisnT := fmt.Sprintf("444%07d", suffix)

	seedUser(t, pool, fmt.Sprintf("usr-idor-a-%d", suffix), nisnA, "student", "rahasia-siswa-a", studentA)
	seedUser(t, pool, fmt.Sprintf("usr-idor-b-%d", suffix), nisnB, "student", "rahasia-siswa-b", studentB)
	seedUser(t, pool, fmt.Sprintf("usr-idor-p-%d", suffix), nisnP, "parent", "rahasia-ortu", studentA)
	seedUser(t, pool, fmt.Sprintf("usr-idor-t-%d", suffix), nisnT, "teacher", "rahasia-guru", "")
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM users WHERE identifier = ANY($1)`, []string{nisnA, nisnB, nisnP, nisnT})
	})

	blobA, err := storeDB.PutDocumentBlob(ctx, "application/pdf", []byte("%PDF-1.4 dokumen A"))
	if err != nil {
		t.Fatalf("put blob A: %v", err)
	}
	blobB, err := storeDB.PutDocumentBlob(ctx, "application/pdf", []byte("%PDF-1.4 dokumen B"))
	if err != nil {
		t.Fatalf("put blob B: %v", err)
	}
	t.Cleanup(func() {
		_ = storeDB.DeleteDocumentBlob(ctx, blobA)
		_ = storeDB.DeleteDocumentBlob(ctx, blobB)
	})

	seedState(t, pool, map[string]any{
		"studentDocuments": []any{
			map[string]any{"id": "doc-a", "studentId": studentA, "blobId": blobA, "fileName": "a.pdf"},
			map[string]any{"id": "doc-b", "studentId": studentB, "blobId": blobB, "fileName": "b.pdf"},
		},
		"students": []any{
			map[string]any{"id": studentA, "fullName": "Siswa A", "classroomName": "X TKJ 1"},
			map[string]any{"id": studentB, "fullName": "Siswa B", "classroomName": "X TKJ 2"},
		},
	})

	clientA := loginClient(t, ts, nisnA, "rahasia-siswa-a")
	clientParent := loginClient(t, ts, nisnP, "rahasia-ortu")
	clientTeacher := loginClient(t, ts, nisnT, "rahasia-guru")

	cases := []struct {
		name   string
		client *http.Client
		blob   string
		want   int
	}{
		{"siswa membuka berkas sendiri", clientA, blobA, http.StatusOK},
		{"siswa membuka berkas siswa lain", clientA, blobB, http.StatusForbidden},
		{"ortu membuka berkas anak lain", clientParent, blobB, http.StatusForbidden},
		{"guru membuka dokumen identitas siswa", clientTeacher, blobA, http.StatusForbidden},
	}
	for _, tc := range cases {
		resp, err := tc.client.Get(ts.URL + "/document/" + tc.blob)
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		resp.Body.Close()
		if resp.StatusCode != tc.want {
			t.Fatalf("%s: status = %d, want %d", tc.name, resp.StatusCode, tc.want)
		}
	}
}

func TestIDORPklJournalIgnoresForeignStudentID(t *testing.T) {
	ts, pool, storeDB := setupIDORServer(t)
	ctx := context.Background()
	suffix := time.Now().UnixNano() % 10000000
	studentA := fmt.Sprintf("std-pkl-a-%d", suffix)
	studentB := fmt.Sprintf("std-pkl-b-%d", suffix)
	nisnA := fmt.Sprintf("555%07d", suffix)
	userA := fmt.Sprintf("usr-pkl-a-%d", suffix)

	seedUser(t, pool, userA, nisnA, "student", "rahasia-siswa-a", studentA)
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM users WHERE id = $1`, userA)
	})

	seedState(t, pool, map[string]any{
		"students": []any{
			map[string]any{"id": studentA, "fullName": "Siswa A"},
			map[string]any{"id": studentB, "fullName": "Siswa B"},
		},
		"pklPlacements": []any{
			map[string]any{"id": "pkl-a", "studentId": studentA, "companyName": "PT A"},
			map[string]any{"id": "pkl-b", "studentId": studentB, "companyName": "PT B"},
		},
		"classJournal": map[string]any{"id": "jrn-idor"},
	})

	clientA := loginClient(t, ts, nisnA, "rahasia-siswa-a")
	form := url.Values{
		"_csrf":          {fetchCSRF(t, clientA, ts.URL+"/student/academic")},
		"student_id":     {studentB},
		"activity_title": {"Menyusup ke jurnal siswa lain"},
		"competency":     {"IDOR"},
	}
	resp, err := clientA.PostForm(ts.URL+"/student/pkl/journal", form)
	if err != nil {
		t.Fatalf("post journal: %v", err)
	}
	resp.Body.Close()

	stateRaw, err := storeDB.GetState(ctx)
	if err != nil {
		t.Fatalf("get state: %v", err)
	}
	var doc map[string]any
	if err := json.Unmarshal(stateRaw, &doc); err != nil {
		t.Fatalf("decode state: %v", err)
	}
	journals, _ := doc["pklJournals"].([]any)
	if len(journals) != 1 {
		t.Fatalf("journals = %d, want 1", len(journals))
	}
	journal := journals[0].(map[string]any)
	if journal["studentId"] != studentA {
		t.Fatalf("journal written for %v, want the logged-in student %s", journal["studentId"], studentA)
	}
}

// fetchCSRF reads the per-session token from a rendered page so the POST goes
// through the real CSRF middleware instead of bypassing it.
func fetchCSRF(t *testing.T, client *http.Client, pageURL string) string {
	t.Helper()
	resp, err := client.Get(pageURL)
	if err != nil {
		t.Fatalf("get %s: %v", pageURL, err)
	}
	defer resp.Body.Close()
	var sb strings.Builder
	if _, err := io.Copy(&sb, resp.Body); err != nil {
		t.Fatalf("read page: %v", err)
	}
	match := regexp.MustCompile(`name="_csrf" value="([^"]+)"`).FindStringSubmatch(sb.String())
	if len(match) != 2 {
		t.Fatalf("no CSRF token found on %s (status %d)", pageURL, resp.StatusCode)
	}
	return match[1]
}
