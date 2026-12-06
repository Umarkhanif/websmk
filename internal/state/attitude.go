package state

import "math"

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
