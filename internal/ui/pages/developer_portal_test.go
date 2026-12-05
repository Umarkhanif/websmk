package pages

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"wesmk/internal/ui"
)

func TestDeveloperSystemTabReflectsRealChecks(t *testing.T) {
	var buffer bytes.Buffer
	page := ui.DeveloperPortalPage{
		Shell:      ui.RoleShell{Role: "developer", CSRFToken: "csrf"},
		Tab:        "system",
		Env:        "production",
		DatabaseOK: false,
		RedisOK:    true,
		CheckedAt:  "05 Des 2026 10:00 WIB",
	}
	if err := DeveloperPortal(page).Render(context.Background(), &buffer); err != nil {
		t.Fatalf("render: %v", err)
	}

	html := buffer.String()
	if strings.Contains(html, "ONLINE (Produksi)") {
		t.Fatal("system status must not be hardcoded as online")
	}
	for _, want := range []string{"DEGRADED", "DOWN", "production", page.CheckedAt} {
		if !strings.Contains(html, want) {
			t.Fatalf("system tab is missing %q", want)
		}
	}
}
