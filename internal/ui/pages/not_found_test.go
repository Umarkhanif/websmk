package pages

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"wesmk/internal/ui"
)

func TestNotFoundPageShowsPathAndExits(t *testing.T) {
	var buffer bytes.Buffer
	page := ui.NotFoundPage{Path: "/student/tidak-ada", HomeHref: "/student/dashboard"}
	if err := NotFound(page).Render(context.Background(), &buffer); err != nil {
		t.Fatalf("render: %v", err)
	}

	html := buffer.String()
	for _, want := range []string{"404", page.Path, page.HomeHref, "/verify", "/contact"} {
		if !strings.Contains(html, want) {
			t.Fatalf("404 page is missing %q", want)
		}
	}
}
