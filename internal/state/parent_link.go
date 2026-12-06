package state

import (
	"strings"
	"time"
)

// LinkChildToParent associates another child with an existing parent account so
// one guardian can follow several children (FR-IDN-02). The link is idempotent.
func LinkChildToParent(doc map[string]any, parentUserID, studentID string, now time.Time) error {
	parentUserID = strings.TrimSpace(parentUserID)
	studentID = strings.TrimSpace(studentID)
	if parentUserID == "" || studentID == "" {
		return ErrInvalid
	}
	links, _ := doc["parentChildren"].(map[string]any)
	if links == nil {
		links = map[string]any{}
	}
	existing := asList(links[parentUserID])
	for _, item := range existing {
		if text(item) == studentID {
			return nil
		}
	}
	links[parentUserID] = append(existing, studentID)
	doc["parentChildren"] = links
	return nil
}

// ChildrenOfParent returns the student app ids linked to a parent account.
func ChildrenOfParent(doc map[string]any, parentUserID string) []string {
	links, _ := doc["parentChildren"].(map[string]any)
	out := make([]string, 0)
	for _, item := range asList(links[parentUserID]) {
		if id := text(item); id != "" {
			out = append(out, id)
		}
	}
	return out
}
