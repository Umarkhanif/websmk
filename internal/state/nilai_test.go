package state

import (
	"testing"
	"time"
)

func TestComputeNilaiRaporReproducible(t *testing.T) {
	doc := map[string]any{
		"examSubmissions": []any{
			map[string]any{"id": "exam-1", "studentId": "std-1", "mcqScore": 80, "submittedAt": "2026-12-01T08:00:00Z"},
			map[string]any{"id": "exam-2", "studentId": "std-1", "mcqScore": 90, "submittedAt": "2026-12-02T08:00:00Z"},
			map[string]any{"id": "exam-x", "studentId": "std-2", "mcqScore": 10, "submittedAt": "2026-12-01T08:00:00Z"},
		},
		"quizAttempts": []any{
			map[string]any{"id": "quiz-1", "studentId": "std-1", "score": 70, "submittedAt": "2026-12-01T09:00:00Z"},
		},
	}
	a := ComputeNilaiRapor(doc, "std-1")
	b := ComputeNilaiRapor(doc, "std-1")
	if a.ReproHash == "" || a.ReproHash != b.ReproHash {
		t.Fatalf("hash not reproducible: %q vs %q", a.ReproHash, b.ReproHash)
	}
	if len(a.Components) != 3 {
		t.Fatalf("components = %d, want 3 (2 exams + 1 quiz, no std-2)", len(a.Components))
	}
	// Deterministic order by submittedAt.
	if a.Components[0].ID != "exam-1" || a.Components[2].ID != "exam-2" {
		t.Fatalf("order not deterministic: %+v", a.Components)
	}
}
func TestGenerateRaporVersionedReproducible(t *testing.T) {
	doc := map[string]any{
		"students": []any{map[string]any{"id": "std-1", "fullName": "Budi", "cbtScore": 80, "dailyQuizAvg": 70, "attitudeScore": 90, "attendanceConductScore": 85}},
		"examSubmissions": []any{
			map[string]any{"id": "exam-1", "studentId": "std-1", "mcqScore": 80, "submittedAt": "2026-12-01T08:00:00Z"},
		},
	}
	now := time.Date(2026, 12, 6, 8, 0, 0, 0, time.UTC)
	a := GenerateRapor(doc, "std-1", RaporConfig{SchoolName: "SMK", AcademicYear: "2026/2027"}, now)
	b := GenerateRapor(doc, "std-1", RaporConfig{SchoolName: "SMK", AcademicYear: "2026/2027"}, now)
	if a.Version == "" || a.ReproHash != b.ReproHash || a.Holistic <= 0 {
		t.Fatalf("rapor not reproducible: %+v vs %+v", a, b)
	}
}
