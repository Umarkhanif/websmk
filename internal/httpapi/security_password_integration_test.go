package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"wesmk/internal/auth"
)

// TestSelfServicePasswordChangeForEveryRole proves /security is reachable by
// non-privileged roles and that the password form verifies the old password
// before replacing it.
func TestSelfServicePasswordChangeForEveryRole(t *testing.T) {
	ts, pool, _ := setupIDORServer(t)
	suffix := time.Now().UnixNano() % 10000000
	password := "sandi-lama-uji"

	roles := []string{"student", "parent", "teacher", "discipline", "piket"}
	identifiers := map[string]string{}
	for _, role := range roles {
		identifier := fmt.Sprintf("pwd-%s-%d", role, suffix)
		identifiers[role] = identifier
		seedUser(t, pool, fmt.Sprintf("usr-pwd-%s-%d", role, suffix), identifier, role, password, "")
	}
	t.Cleanup(func() {
		ids := make([]string, 0, len(roles))
		for _, role := range roles {
			ids = append(ids, fmt.Sprintf("usr-pwd-%s-%d", role, suffix))
		}
		_, _ = pool.Exec(t.Context(), `DELETE FROM users WHERE id = ANY($1)`, ids)
	})

	clients := map[string]*http.Client{}
	for _, role := range roles {
		client := loginClient(t, ts, identifiers[role], password)
		clients[role] = client
		resp, err := client.Get(ts.URL + "/security")
		if err != nil {
			t.Fatalf("%s membuka /security: %v", role, err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("%s membuka /security: status = %d, want 200", role, resp.StatusCode)
		}
	}

	client := clients["student"]
	changePassword := func(current, next string) *http.Response {
		t.Helper()
		form := url.Values{
			"_csrf":            {fetchCSRF(t, client, ts.URL+"/security")},
			"current_password": {current},
			"new_password":     {next},
			"confirm_password": {next},
		}
		resp, err := client.PostForm(ts.URL+"/security/password", form)
		if err != nil {
			t.Fatalf("post password: %v", err)
		}
		resp.Body.Close()
		return resp
	}

	studentUserID := fmt.Sprintf("usr-pwd-student-%d", suffix)
	assertStoredPassword := func(password string, want bool) {
		t.Helper()
		var hash string
		if err := pool.QueryRow(t.Context(), `SELECT password_hash FROM users WHERE id = $1`, studentUserID).Scan(&hash); err != nil {
			t.Fatalf("read password hash: %v", err)
		}
		if got := auth.VerifyPassword(password, hash); got != want {
			t.Fatalf("stored password accepts %q = %v, want %v", password, got, want)
		}
	}

	if resp := changePassword("sandi-salah", "sandi-baru-uji"); resp.StatusCode != http.StatusSeeOther {
		t.Fatalf("wrong current password status = %d, want 303", resp.StatusCode)
	}
	assertStoredPassword(password, true)

	if resp := changePassword(password, "pendek"); resp.StatusCode != http.StatusSeeOther {
		t.Fatalf("short password status = %d, want 303", resp.StatusCode)
	}
	assertStoredPassword(password, true)

	newPassword := "sandi-baru-uji"
	if resp := changePassword(password, newPassword); resp.StatusCode != http.StatusSeeOther {
		t.Fatalf("valid change status = %d, want 303", resp.StatusCode)
	}
	assertStoredPassword(newPassword, true)
	// The current session survives the change.
	if resp, err := client.Get(ts.URL + "/security"); err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("session after change: %v status=%v", err, resp)
	} else {
		resp.Body.Close()
	}

	body, _ := json.Marshal(map[string]string{"identifier": identifiers["student"], "password": password})
	resp, err := http.Post(ts.URL+"/api/auth/login", "application/json", strings.NewReader(string(body)))
	if err != nil {
		t.Fatalf("login with old password: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("old password status = %d, want 401", resp.StatusCode)
	}
	loginClient(t, ts, identifiers["student"], newPassword)
}
