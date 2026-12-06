package httpapi

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"wesmk/internal/store"
)

func TestPasswordResetOTPFlowDoesNotEnumerate(t *testing.T) {
	ts, pool, _ := setupIDORServer(t)
	ctx := t.Context()
	suffix := time.Now().UnixNano() % 10000000
	identifier := fmt.Sprintf("reset-%d", suffix)
	phone := fmt.Sprintf("0813%07d", suffix)
	oldPassword := "sandi-lama-uji"
	seedUser(t, pool, fmt.Sprintf("usr-reset-%d", suffix), identifier, "teacher", oldPassword, "")
	if _, err := pool.Exec(ctx, `UPDATE users SET phone_wa = $2 WHERE identifier = $1`, identifier, phone); err != nil {
		t.Fatalf("set phone: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM users WHERE identifier = $1`, identifier)
	})

	cache, err := store.OpenCache(ctx, os.Getenv("WESMK_TEST_REDIS_URL"))
	if err != nil {
		t.Fatalf("open cache: %v", err)
	}
	t.Cleanup(func() { _ = cache.Close() })
	t.Cleanup(func() { _ = cache.DeletePasswordResetCode(context.Background(), phone) })

	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	csrfToken := fetchCSRF(t, client, ts.URL+"/forgot-password")
	requestCode := func(phone string) string {
		t.Helper()
		form := url.Values{"_csrf": {csrfToken}, "phone": {phone}}
		resp, err := client.PostForm(ts.URL+"/forgot-password", form)
		if err != nil {
			t.Fatalf("request code: %v", err)
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("request code for %s status = %d", phone, resp.StatusCode)
		}
		return string(body)
	}

	unknownBody := requestCode("081399990000")
	knownBody := requestCode(phone)
	const notice = "Jika nomor terdaftar di sekolah"
	if !strings.Contains(unknownBody, notice) || !strings.Contains(knownBody, notice) {
		t.Fatalf("both responses must show the same neutral notice")
	}
	if strings.Contains(knownBody, "belum terdaftar") || strings.Contains(unknownBody, "belum terdaftar") {
		t.Fatal("response reveals account existence")
	}

	code := "123456"
	sum := sha256.Sum256([]byte(code))
	if err := cache.StorePasswordResetCode(ctx, phone, hex.EncodeToString(sum[:]), 5*time.Minute); err != nil {
		t.Fatalf("seed code: %v", err)
	}
	submitReset := func(code, password string) *http.Response {
		t.Helper()
		form := url.Values{
			"_csrf":            {csrfToken},
			"phone":            {phone},
			"code":             {code},
			"new_password":     {password},
			"confirm_password": {password},
		}
		resp, err := client.PostForm(ts.URL+"/reset-password", form)
		if err != nil {
			t.Fatalf("submit reset: %v", err)
		}
		resp.Body.Close()
		return resp
	}

	if resp := submitReset("000000", "Sandi#Baru123"); resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("wrong code status = %d, want 400", resp.StatusCode)
	}
	loginClient(t, ts, identifier, oldPassword)

	if resp := submitReset(code, "Sandi#Baru123"); resp.StatusCode != http.StatusSeeOther {
		t.Fatalf("valid reset status = %d, want 303", resp.StatusCode)
	}
	if resp := submitReset(code, "Sandi#Lain123"); resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("reused code status = %d, want 400", resp.StatusCode)
	}

	body, _ := json.Marshal(map[string]string{"identifier": identifier, "password": oldPassword})
	resp, err := http.Post(ts.URL+"/api/auth/login", "application/json", strings.NewReader(string(body)))
	if err != nil {
		t.Fatalf("login old password: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("old password status = %d, want 401", resp.StatusCode)
	}
	loginClient(t, ts, identifier, "Sandi#Baru123")
}
