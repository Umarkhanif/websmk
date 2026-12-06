package state

import "testing"

func TestTeacherImpactFromSamplesThreshold(t *testing.T) {
	// Below the minimum sample: not enough, zero score (no misleading number).
	if score, enough := TeacherImpactFromSamples(80, 70, 60, 50, 0, 3, 5); enough || score != 0 {
		t.Fatalf("below threshold = (%v,%v), want (0,false)", score, enough)
	}
	// At/above threshold: a real score, still no ranking (single value).
	score, enough := TeacherImpactFromSamples(80, 70, 60, 50, 0, 5, 5)
	if !enough || score <= 0 {
		t.Fatalf("at threshold = (%v,%v), want a positive score and true", score, enough)
	}
}
func TestComputeTeacherImpactComponents(t *testing.T) {
	res := ComputeTeacherImpact(TeacherImpactInput{
		ExamGrowthAvg: 80, ExamSamples: 6,
		ConfusionDropAvg: 70, ConfusionSamples: 6,
		LeaderValidation: 60, LeaderSamples: 6,
		JournalCompletePct: 90, InvalidContrib: 1, SubstituteBonus: 5,
	})
	if !res.Enough || res.Score <= 0 {
		t.Fatalf("enough=%v score=%v, want enough and positive", res.Enough, res.Score)
	}
	if res.Components["examGrowth"] != 80 || res.Components["journalComplete"] != 90 {
		t.Fatalf("components wrong: %+v", res.Components)
	}
	// Below threshold: not enough.
	low := ComputeTeacherImpact(TeacherImpactInput{ExamGrowthAvg: 80, ExamSamples: 2})
	if low.Enough || low.Score != 0 {
		t.Fatalf("low sample enough=%v score=%v, want false/0", low.Enough, low.Score)
	}
}
