package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"wesmk/internal/auth"
	"wesmk/internal/store"
)

func TestReceiptPDFOnlyForOwner(t *testing.T) {
	ts, pool, storeDB := setupIDORServer(t)
	ctx := context.Background()
	suffix := time.Now().UnixNano() % 10000000
	studentA := fmt.Sprintf("std-rp-a-%d", suffix)
	studentB := fmt.Sprintf("std-rp-b-%d", suffix)
	nisnA := fmt.Sprintf("555%07d", suffix)
	nisnB := fmt.Sprintf("666%07d", suffix)
	nisnP := fmt.Sprintf("777%07d", suffix)
	nisnAdmin := fmt.Sprintf("888%07d", suffix)

	seedUser(t, pool, fmt.Sprintf("usr-rp-a-%d", suffix), nisnA, "student", "rahasia-siswa-a", studentA)
	seedUser(t, pool, fmt.Sprintf("usr-rp-b-%d", suffix), nisnB, "student", "rahasia-siswa-b", studentB)
	seedUser(t, pool, fmt.Sprintf("usr-rp-p-%d", suffix), nisnP, "parent", "rahasia-ortu", studentA)
	adminID := fmt.Sprintf("usr-rp-tu-%d", suffix)
	seedUser(t, pool, adminID, nisnAdmin, "admin_tu", "rahasia-admin", "")
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM users WHERE identifier = ANY($1)`,
			[]string{nisnA, nisnB, nisnP, nisnAdmin})
	})

	seedState(t, pool, map[string]any{
		"invoices": []any{
			map[string]any{
				"id": "inv-rp-1", "invoiceNumber": "INV/2026/12/9001", "studentId": studentA,
				"studentName": "Siswa A", "periodMonthYear": "Desember 2026",
				"baseAmount": 350000, "finalAmount": 350000, "paidAmount": 350000, "status": "PAID",
			},
		},
		"ledger": []any{
			map[string]any{
				"id": 1, "invoiceId": "inv-rp-1", "receiptNumber": "KWT-CASH-20261206-ab",
				"txType": "PAYMENT_CASH", "amountDelta": 350000, "studentName": "Siswa A",
				"actorName": "Bendahara", "signatureHmac": "hmac-receipt-1",
				"createdAt": "2026-12-06T03:04:05Z",
			},
		},
	})

	owner := loginClient(t, ts, nisnA, "rahasia-siswa-a")
	resp, err := owner.Get(ts.URL + "/receipts/1/pdf")
	if err != nil {
		t.Fatalf("owner download: %v", err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("owner status = %d, want 200", resp.StatusCode)
	}
	if got := resp.Header.Get("Content-Type"); got != "application/pdf" {
		t.Fatalf("content type = %q, want application/pdf", got)
	}
	if !strings.HasPrefix(string(body), "%PDF-1.4") {
		t.Fatal("owner download is not a PDF")
	}

	parent := loginClient(t, ts, nisnP, "rahasia-ortu")
	resp, err = parent.Get(ts.URL + "/receipts/1/pdf")
	if err != nil {
		t.Fatalf("parent download: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("parent status = %d, want 200", resp.StatusCode)
	}

	other := loginClient(t, ts, nisnB, "rahasia-siswa-b")
	resp, err = other.Get(ts.URL + "/receipts/1/pdf")
	if err != nil {
		t.Fatalf("foreign download: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("foreign status = %d, want 403", resp.StatusCode)
	}

	admin := loginStaffMFA(t, ts, storeDB, adminID, nisnAdmin, "rahasia-admin")
	resp, err = admin.Get(ts.URL + "/receipts/1/pdf")
	if err != nil {
		t.Fatalf("admin download: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("admin status = %d, want 200", resp.StatusCode)
	}
}

func TestLetterPDFOnlyForStaff(t *testing.T) {
	ts, pool, storeDB := setupIDORServer(t)
	ctx := context.Background()
	suffix := time.Now().UnixNano() % 10000000
	nisnStudent := fmt.Sprintf("999%07d", suffix)
	nisnAdmin := fmt.Sprintf("121%07d", suffix)
	seedUser(t, pool, fmt.Sprintf("usr-lp-s-%d", suffix), nisnStudent, "student", "rahasia-siswa", "std-lp")
	adminID := fmt.Sprintf("usr-lp-tu-%d", suffix)
	seedUser(t, pool, adminID, nisnAdmin, "admin_tu", "rahasia-admin", "")
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM users WHERE identifier = ANY($1)`,
			[]string{nisnStudent, nisnAdmin})
	})

	seedState(t, pool, map[string]any{
		"officialLetters": []any{
			map[string]any{
				"id": "ltr-1", "letterNumber": "421.5/101/SMK/XII/2026",
				"letterType": "SURAT_KETERANGAN_AKTIF", "studentName": "Siswa A",
				"recipient": "Orang Tua", "issueDate": "2026-12-06",
				"schoolName": "SMK Negeri 1 Rekayasa", "schoolNPSN": "12345678",
				"signerName": "Kepala Sekolah", "signerNIP": "19800101",
				"signerRole": "Kepala Sekolah", "hmacHash": "hmac-letter-1",
			},
		},
	})

	admin := loginStaffMFA(t, ts, storeDB, adminID, nisnAdmin, "rahasia-admin")
	resp, err := admin.Get(ts.URL + "/letters/ltr-1/pdf")
	if err != nil {
		t.Fatalf("admin letter download: %v", err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("admin status = %d, want 200", resp.StatusCode)
	}
	if !strings.HasPrefix(string(body), "%PDF-1.4") {
		t.Fatal("letter download is not a PDF")
	}
	if !strings.Contains(string(body), "SURAT KETERANGAN SISWA AKTIF") {
		t.Fatal("letter title missing from PDF")
	}

	student := loginClient(t, ts, nisnStudent, "rahasia-siswa")
	resp, err = student.Get(ts.URL + "/letters/ltr-1/pdf")
	if err != nil {
		t.Fatalf("student letter download: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode == http.StatusOK {
		t.Fatal("student must not download staff letters")
	}
}

// loginStaffMFA enrolls TOTP for a privileged test user and completes the real
// password + MFA flow, because staff roles never get a session from password
// alone.
func loginStaffMFA(t *testing.T, ts *httptest.Server, storeDB *store.Postgres, userID, identifier, password string) *http.Client {
	t.Helper()
	secret, err := auth.GenerateTOTPSecret()
	if err != nil {
		t.Fatalf("generate totp secret: %v", err)
	}
	if ok, err := storeDB.SetTOTP(context.Background(), userID, secret, true); err != nil || !ok {
		t.Fatalf("enroll totp: ok=%v err=%v", ok, err)
	}
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatalf("cookie jar: %v", err)
	}
	client := &http.Client{Jar: jar, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	body, _ := json.Marshal(map[string]string{"identifier": identifier, "password": password})
	resp, err := client.Post(ts.URL+"/api/auth/login", "application/json", strings.NewReader(string(body)))
	if err != nil {
		t.Fatalf("staff login: %v", err)
	}
	var loginBody struct {
		Challenge string `json:"challenge"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&loginBody)
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized || loginBody.Challenge == "" {
		t.Fatalf("staff login status = %d, want an MFA challenge", resp.StatusCode)
	}
	code, err := auth.TOTPCode(secret, time.Now())
	if err != nil {
		t.Fatalf("totp code: %v", err)
	}
	mfaBody, _ := json.Marshal(map[string]string{"challenge": loginBody.Challenge, "code": code})
	resp, err = client.Post(ts.URL+"/api/auth/mfa", "application/json", strings.NewReader(string(mfaBody)))
	if err != nil {
		t.Fatalf("mfa verify: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("mfa verify status = %d, want 200", resp.StatusCode)
	}
	return client
}
