package state

import (
	"testing"
	"time"
)

func TestTriageDeadline(t *testing.T) {
	now := time.Date(2026, 12, 6, 8, 0, 0, 0, time.UTC)
	if got := TriageDeadline("Kekerasan fisik", now); got.Sub(now) != 4*time.Hour {
		t.Fatalf("urgent deadline = %v, want 4h", got.Sub(now))
	}
	if got := TriageDeadline("Bullying ringan", now); got.Sub(now) != 24*time.Hour {
		t.Fatalf("normal deadline = %v, want 24h", got.Sub(now))
	}
	// Breach only while still BARU and past the deadline.
	if !TriageBreached("Kekerasan", "BARU", now.Add(5*time.Hour), now) {
		t.Fatalf("expected breach after 4h for urgent BARU report")
	}
	if TriageBreached("Kekerasan", "TRIASE", now.Add(5*time.Hour), now) {
		t.Fatalf("triaged report must not be breached")
	}
}