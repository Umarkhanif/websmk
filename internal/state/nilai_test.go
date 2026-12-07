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

func TestRaporWeightsPerAcademicYear(t *testing.T) {
	doc := map[string]any{"academicYear": "2026/2027"}
	if got := RaporWeightsForYear(doc, "2026/2027"); got != DefaultRaporWeights {
		t.Fatalf("default weights = %+v, want %+v", got, DefaultRaporWeights)
	}
	now := time.Date(2026, 12, 7, 8, 0, 0, 0, time.UTC)
	custom := RaporWeights{CBT: 50, Quiz: 20, Attitude: 20, Attendance: 10}
	if err := SetRaporWeights(doc, "2026/2027", custom, "usr-admin", now); err != nil {
		t.Fatalf("set weights: %v", err)
	}
	if got := RaporWeightsForYear(doc, "2026/2027"); got != custom {
		t.Fatalf("stored weights = %+v, want %+v", got, custom)
	}
	// A different year keeps the default until it is configured.
	if got := RaporWeightsForYear(doc, "2027/2028"); got != DefaultRaporWeights {
		t.Fatalf("other year weights = %+v, want default", got)
	}
	// Updating the same year replaces the row instead of adding a duplicate.
	if err := SetRaporWeights(doc, "2026/2027", RaporWeights{CBT: 40, Quiz: 30, Attitude: 20, Attendance: 10}, "usr-admin", now); err != nil {
		t.Fatalf("update weights: %v", err)
	}
	if rows := asList(doc["raporWeights"]); len(rows) != 1 {
		t.Fatalf("weight rows = %d, want 1", len(rows))
	}
}

func TestSetRaporWeightsRejectsInvalid(t *testing.T) {
	now := time.Now()
	cases := []struct {
		name string
		year string
		w    RaporWeights
	}{
		{"sum below 100", "2026/2027", RaporWeights{CBT: 35, Quiz: 25, Attitude: 25, Attendance: 10}},
		{"sum above 100", "2026/2027", RaporWeights{CBT: 50, Quiz: 30, Attitude: 20, Attendance: 10}},
		{"negative weight", "2026/2027", RaporWeights{CBT: 110, Quiz: 10, Attitude: -10, Attendance: -10}},
		{"empty year", "", RaporWeights{CBT: 35, Quiz: 25, Attitude: 25, Attendance: 15}},
	}
	for _, tc := range cases {
		doc := map[string]any{"academicYear": "2026/2027"}
		if err := SetRaporWeights(doc, tc.year, tc.w, "usr-admin", now); err == nil {
			t.Fatalf("%s: expected error", tc.name)
		}
	}
}

func TestGenerateRaporUsesYearWeights(t *testing.T) {
	doc := map[string]any{
		"academicYear": "2026/2027",
		"students": []any{map[string]any{
			"id": "std-1", "fullName": "Budi",
			"cbtScore": 100, "dailyQuizAvg": 0, "attitudeScore": 0, "attendanceConductScore": 0,
		}},
	}
	now := time.Date(2026, 12, 7, 8, 0, 0, 0, time.UTC)
	if err := SetRaporWeights(doc, "2026/2027", RaporWeights{CBT: 100, Quiz: 0, Attitude: 0, Attendance: 0}, "usr-admin", now); err != nil {
		t.Fatalf("set weights: %v", err)
	}
	snap := GenerateRapor(doc, "std-1", RaporConfig{}, now)
	if snap.Holistic != 100 || snap.Weights.CBT != 100 {
		t.Fatalf("custom weights not applied: holistic=%v weights=%+v", snap.Holistic, snap.Weights)
	}
	otherYear := GenerateRapor(doc, "std-1", RaporConfig{AcademicYear: "2027/2028"}, now)
	if otherYear.Holistic != 35 {
		t.Fatalf("default weights for other year = %v, want 35", otherYear.Holistic)
	}
	if snap.ReproHash == otherYear.ReproHash {
		t.Fatal("repro hash must include the weight policy")
	}
}
