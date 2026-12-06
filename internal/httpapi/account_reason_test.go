package httpapi

import (
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestRequireAdminReasonRejectsMissingOrShort(t *testing.T) {
	for _, reason := range []string{"", "dua"} {
		form := url.Values{"reason": {reason}}
		request := httptest.NewRequest("POST", "/admin/account/revoke", strings.NewReader(form.Encode()))
		request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		recorder := httptest.NewRecorder()
		if _, ok := requireAdminReason(recorder, request); ok {
			t.Fatalf("reason %q should be rejected", reason)
		}
		if recorder.Code != 303 {
			t.Fatalf("reason %q status = %d, want redirect", reason, recorder.Code)
		}
	}

	form := url.Values{"reason": {"perangkat pengguna hilang"}}
	request := httptest.NewRequest("POST", "/admin/account/revoke", strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	reason, ok := requireAdminReason(httptest.NewRecorder(), request)
	if !ok || reason != "perangkat pengguna hilang" {
		t.Fatalf("valid reason = %q, %v", reason, ok)
	}
}
