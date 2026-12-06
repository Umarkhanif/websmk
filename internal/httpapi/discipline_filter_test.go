package httpapi

import "testing"

func TestApplyDisciplineFilters(t *testing.T) {
	doc := map[string]any{
		"violations": []any{
			map[string]any{"id": "v1", "status": "TERCATAT", "articleCode": "PASAL-01", "articleTitle": "Terlambat"},
			map[string]any{"id": "v2", "status": "SURAT_PANGGILAN_1", "articleCode": "PASAL-02", "articleTitle": "Membolos"},
		},
	}

	applyDisciplineFilters(doc, "TERCATAT", "")
	if got := len(doc["violations"].([]any)); got != 1 {
		t.Fatalf("status filter kept %d, want 1", got)
	}

	applyDisciplineFilters(doc, "", "pasal-02")
	if got := len(doc["violations"].([]any)); got != 0 {
		t.Fatalf("category filter on already-filtered set kept %d, want 0", got)
	}

	// No params is a no-op.
	full := map[string]any{"violations": []any{
		map[string]any{"id": "v1", "status": "TERCATAT", "articleCode": "PASAL-01", "articleTitle": "X"},
	}}
	applyDisciplineFilters(full, "", "")
	if got := len(full["violations"].([]any)); got != 1 {
		t.Fatalf("empty filter changed the set to %d", got)
	}
}