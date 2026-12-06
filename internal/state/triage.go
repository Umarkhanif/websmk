package state

import (
	"strings"
	"time"
)

// TriageDeadline returns the latest triage time for a peer report based on
// severity (FR-BLY-05): physical/sexual violence or threats must be triaged
// within 4 hours; everything else within one school day (24h).
func TriageDeadline(category string, now time.Time) time.Time {
	category = strings.ToUpper(strings.TrimSpace(category))
	urgent := false
	for _, marker := range []string{"VIOLENCE", "KEKERASAN", "SEKSUAL", "SEXUAL", "THREAT", "ANCAM", "SENJATA", "WEAPON"} {
		if strings.Contains(category, marker) {
			urgent = true
			break
		}
	}
	if urgent {
		return now.Add(4 * time.Hour)
	}
	return now.Add(24 * time.Hour)
}

// TriageBreached reports whether a report has passed its triage deadline without
// being triaged (status still BARU).
func TriageBreached(category, status string, now, createdAt time.Time) bool {
	if status != "BARU" {
		return false
	}
	return now.After(TriageDeadline(category, createdAt))
}