package httpapi

import (
	"context"
	"testing"

	"wesmk/internal/config"
)

// T1.6 rollback drill: with the cutover flags off (the default), the hydrate
// helpers must be no-ops so the blob stays the single source of truth. Turning a
// flag off is therefore a safe rollback that never touches the blob.
func TestCutoverFlagsOffKeepBlob(t *testing.T) {
	s := &Server{cfg: config.Config{DomainTasks: false, DomainViolations: false}}
	doc := map[string]any{
		"assignments":     []any{map[string]any{"id": "asg-blob"}},
		"taskSubmissions": []any{map[string]any{"id": "tsk-blob"}},
		"violations":      []any{map[string]any{"id": "vio-blob"}},
	}

	s.hydrateAssignments(context.Background(), doc)
	s.hydrateTaskSubmissions(context.Background(), doc, "std-1")
	s.hydrateViolations(context.Background(), doc)

	if got := doc["assignments"].([]any)[0].(map[string]any)["id"]; got != "asg-blob" {
		t.Fatalf("assignments changed with flag off: %v", got)
	}
	if got := doc["taskSubmissions"].([]any)[0].(map[string]any)["id"]; got != "tsk-blob" {
		t.Fatalf("taskSubmissions changed with flag off: %v", got)
	}
	if got := doc["violations"].([]any)[0].(map[string]any)["id"]; got != "vio-blob" {
		t.Fatalf("violations changed with flag off: %v", got)
	}
}