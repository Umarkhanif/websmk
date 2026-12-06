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
func TestPeerReportSLA(t *testing.T) {
	now := time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)
	doc := map[string]any{
		"peerReports": []any{
			map[string]any{"id": "p1", "articleCategory": "Kekerasan", "status": "BARU", "createdAt": now.Add(-5 * time.Hour).Format(time.RFC3339)},
			map[string]any{"id": "p2", "articleCategory": "Bullying", "status": "TRIASE", "createdAt": now.Add(-30 * time.Hour).Format(time.RFC3339)},
		},
	}
	recap, breached := PeerReportSLA(doc, now)
	if recap.Total != 2 || recap.Urgent != 1 || recap.Breached != 1 || len(breached) != 1 {
		t.Fatalf("recap = %+v breached=%d, want total2 urgent1 breached1", recap, len(breached))
	}
}
