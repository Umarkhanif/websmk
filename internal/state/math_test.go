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