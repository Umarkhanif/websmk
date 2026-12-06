package state

import (
	"testing"
	"time"
)

func TestLinkChildToParent(t *testing.T) {
	doc := map[string]any{}
	now := time.Date(2026, 12, 6, 8, 0, 0, 0, time.UTC)
	if err := LinkChildToParent(doc, "usr-ortu", "std-1", now); err != nil {
		t.Fatalf("link 1: %v", err)
	}
	if err := LinkChildToParent(doc, "usr-ortu", "std-2", now); err != nil {
		t.Fatalf("link 2: %v", err)
	}
	// Idempotent.
	if err := LinkChildToParent(doc, "usr-ortu", "std-1", now); err != nil {
		t.Fatalf("link dup: %v", err)
	}
	children := ChildrenOfParent(doc, "usr-ortu")
	if len(children) != 2 || children[0] != "std-1" || children[1] != "std-2" {
		t.Fatalf("children = %+v, want [std-1 std-2]", children)
	}
	if err := LinkChildToParent(doc, "", "std-1", now); err != ErrInvalid {
		t.Fatalf("empty parent err = %v, want ErrInvalid", err)
	}
}
