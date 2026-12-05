package httpapi

import "testing"

func TestPklApprovalTokenBindsJournalAndSecret(t *testing.T) {
	doc := map[string]any{"pklJournals": []any{
		map[string]any{"id": "jrn-1"},
		map[string]any{"id": "jrn-2"},
	}}
	token := pklApprovalToken("secret-uji", "jrn-1")
	if len(token) != 32 {
		t.Fatalf("token length = %d, want 32", len(token))
	}
	if got := pklJournalIDFromApprovalToken("secret-uji", doc, token); got != "jrn-1" {
		t.Fatalf("resolved journal = %q, want jrn-1", got)
	}
	if got := pklJournalIDFromApprovalToken("secret-lain", doc, token); got != "" {
		t.Fatalf("token accepted with a different secret: %q", got)
	}
	if got := pklJournalIDFromApprovalToken("secret-uji", doc, "jrn-1"); got != "" {
		t.Fatalf("raw journal ID accepted as a token: %q", got)
	}
	if pklApprovalToken("secret-uji", "jrn-1") == pklApprovalToken("secret-uji", "jrn-2") {
		t.Fatal("tokens must differ per journal")
	}
}
