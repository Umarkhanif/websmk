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

// SLARecap summarizes the peer-report triage SLA for the headmaster escalation
// view (FR-BLY-12): totals plus how many breached and how many are urgent.
type SLARecap struct {
	Total    int
	Breached int
	Urgent   int
}

// PeerReportSLA scans the peer reports and returns the SLA recap plus the list
// of breached reports that need escalation.
func PeerReportSLA(doc map[string]any, now time.Time) (SLARecap, []map[string]any) {
	recap := SLARecap{}
	breached := make([]map[string]any, 0)
	for _, item := range asList(doc["peerReports"]) {
		report := asMap(item)
		if report == nil {
			continue
		}
		recap.Total++
		category := text(report["articleCategory"])
		createdAt, err := time.Parse(time.RFC3339, text(report["createdAt"]))
		if err != nil {
			continue
		}
		if TriageDeadline(category, createdAt).Sub(createdAt) <= 4*time.Hour {
			recap.Urgent++
		}
		if TriageBreached(category, text(report["status"]), now, createdAt) {
			recap.Breached++
			breached = append(breached, report)
		}
	}
	return recap, breached
}