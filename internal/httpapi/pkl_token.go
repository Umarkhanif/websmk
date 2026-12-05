package httpapi

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"strings"
)

// pklApprovalToken derives a per-journal capability token. A supervisor needs
// both this token and the placement PIN, so a guessed journal ID is not enough
// to open the approval form.
func pklApprovalToken(secret, journalID string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte("pkl-approve:" + journalID))
	return hex.EncodeToString(mac.Sum(nil))[:32]
}

func pklJournalIDFromApprovalToken(secret string, doc map[string]any, token string) string {
	token = strings.TrimSpace(token)
	if len(token) != 32 {
		return ""
	}
	for _, item := range asMapSlice(doc["pklJournals"]) {
		id := strVal(item, "id")
		if id == "" {
			continue
		}
		expected := pklApprovalToken(secret, id)
		if subtle.ConstantTimeCompare([]byte(expected), []byte(token)) == 1 {
			return id
		}
	}
	return ""
}
