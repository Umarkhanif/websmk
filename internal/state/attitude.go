package state

import (
	"math"
	"strings"
	"time"
)

// AttitudeStats is the mean and mean absolute deviation of a student's attitude
// questionnaire responses (FR-AKD-06). A high MAD flags inconsistent answers
// (e.g. straight-lining or contradictory ratings) for review, not a verdict.
type AttitudeStats struct {
	Responses int
	Mean      float64
	MAD       float64
}

// AttitudeMAD computes the mean and mean absolute deviation from the responses.
func AttitudeMAD(responses []int) AttitudeStats {
	stats := AttitudeStats{Responses: len(responses)}
	if len(responses) == 0 {
		return stats
	}
	sum := 0
	for _, r := range responses {
		sum += r
	}
	stats.Mean = float64(sum) / float64(len(responses))
	absDev := 0.0
	for _, r := range responses {
		absDev += math.Abs(float64(r) - stats.Mean)
	}
	stats.MAD = absDev / float64(len(responses))
	return stats
}

// RecordAttitudeSurvey stores a student's attitude questionnaire responses and
// the computed MAD so inconsistency can be reviewed (FR-AKD-06).
func RecordAttitudeSurvey(doc map[string]any, studentID string, responses []int, now time.Time) (AttitudeStats, error) {
	if findStudent(doc, studentID) == nil {
		return AttitudeStats{}, ErrNotFound
	}
	stats := AttitudeMAD(responses)
	entry := map[string]any{
		"id":        "as-" + now.UTC().Format("20060102150405"),
		"studentId": studentID,
		"mean":      stats.Mean,
		"mad":       stats.MAD,
		"responses": responses,
		"createdAt": now.UTC().Format(time.RFC3339),
	}
	doc["attitudeSurveys"] = append(asList(doc["attitudeSurveys"]), entry)
	return stats, nil
}

// ParseAttitudeResponses parses a comma/space separated list of 1..5 ratings.
func ParseAttitudeResponses(s string) ([]int, bool) {
	fields := strings.FieldsFunc(s, func(r rune) bool { return r == ',' || r == ' ' || r == ';' })
	out := make([]int, 0, len(fields))
	for _, f := range fields {
		n := 0
		for _, r := range strings.TrimSpace(f) {
			if r < '0' || r > '9' {
				return nil, false
			}
			n = n*10 + int(r-'0')
		}
		if n < 1 || n > 5 {
			return nil, false
		}
		out = append(out, n)
	}
	return out, len(out) > 0
}
