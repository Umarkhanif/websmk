package state

import (
	"math"
	"sort"
)

// RaporWeights is the 360° report weighting for one academic year, in percent.
// The weights must add up to 100 so a report can always be reproduced.
type RaporWeights struct {
	CBT        int `json:"cbt"`
	Quiz       int `json:"quiz"`
	Attitude   int `json:"attitude"`
	Attendance int `json:"attendance"`
}

// DefaultRaporWeights is the locked default from BR-04.
var DefaultRaporWeights = RaporWeights{CBT: 35, Quiz: 25, Attitude: 25, Attendance: 15}

// Valid reports whether every weight is non-negative and the total is 100.
func (w RaporWeights) Valid() bool {
	if w.CBT < 0 || w.Quiz < 0 || w.Attitude < 0 || w.Attendance < 0 {
		return false
	}
	return w.CBT+w.Quiz+w.Attitude+w.Attendance == 100
}

// CalculateHolisticScore computes the 360° Holistic Report score with the
// default weights (35/25/25/15).
func CalculateHolisticScore(cbt, quiz, attitude, attendance float64) float64 {
	return CalculateHolisticScoreWeighted(cbt, quiz, attitude, attendance, DefaultRaporWeights)
}

// CalculateHolisticScoreWeighted applies the weights configured for the
// academic year. Invalid weights fall back to DefaultRaporWeights so a bad row
// can never silently produce a wrong report.
func CalculateHolisticScoreWeighted(cbt, quiz, attitude, attendance float64, w RaporWeights) float64 {
	if !w.Valid() {
		w = DefaultRaporWeights
	}
	raw := (float64(w.CBT)*cbt + float64(w.Quiz)*quiz + float64(w.Attitude)*attitude + float64(w.Attendance)*attendance) / 100
	return math.Round(raw*10) / 10
}

// FilterOutlierAttitudeRatings implements the Median Absolute Deviation (MAD)
// Outlier Consensus Filter so a single unfair low rating without a violation
// record gets down-weighted to 0.15.
func FilterOutlierAttitudeRatings(scores []float64, hasViolation []bool) (filtered, median, mad, threshold float64, outlierCount int) {
	if len(scores) == 0 {
		return 100, 100, 0, 100, 0
	}
	median = calcMedian(scores)
	devs := make([]float64, len(scores))
	for i, s := range scores {
		devs[i] = math.Abs(s - median)
	}
	mad = calcMedian(devs)
	if mad < 2.0 {
		mad = 2.0
	}
	threshold = math.Round((median-2.5*mad)*10) / 10

	var totalWeighted, totalWeight float64
	for i, s := range scores {
		hasViol := i < len(hasViolation) && hasViolation[i]
		isOutlier := s < threshold && !hasViol
		weight := 1.0
		if isOutlier {
			weight = 0.15
			outlierCount++
		}
		totalWeighted += s * weight
		totalWeight += weight
	}
	if totalWeight > 0 {
		filtered = math.Round((totalWeighted/totalWeight)*10) / 10
	} else {
		filtered = median
	}
	return filtered, median, mad, threshold, outlierCount
}

func calcMedian(nums []float64) float64 {
	if len(nums) == 0 {
		return 0
	}
	cp := append([]float64(nil), nums...)
	sort.Float64s(cp)
	mid := len(cp) / 2
	if len(cp)%2 == 1 {
		return cp[mid]
	}
	return (cp[mid-1] + cp[mid]) / 2
}

// CalculateTeacherImpactScore computes the objective teacher rating.
func CalculateTeacherImpactScore(growth, invConfusion, leaderVal, badgeNorm, bonus float64) float64 {
	base := 0.45*growth + 0.25*invConfusion + 0.15*leaderVal + 0.15*badgeNorm + bonus
	if base > 100 {
		base = 100
	}
	return math.Round(base*10) / 10
}

// TeacherImpactFromSamples computes a private teacher impact score only when the
// minimum sample threshold is met (FR-TCH-04). Below the threshold it returns
// enough=false and a zero score so the UI shows "data belum cukup" instead of a
// misleading number. There is no ranking (FR-TCH-02): the score is per teacher.
// TeacherImpactInput holds the real component measurements for one teacher,
// gathered from tables (exam growth, radar confusion, leader validation, journal
// completeness, invalid contributions) plus the substitute bonus (FR-TCH-01).
type TeacherImpactInput struct {
	ExamGrowthAvg      float64
	ExamSamples        int
	ConfusionDropAvg   float64
	ConfusionSamples   int
	LeaderValidation   float64
	LeaderSamples      int
	JournalCompletePct float64
	InvalidContrib     int
	SubstituteBonus    float64
}

// TeacherImpactResult is the private, no-ranking impact summary for one teacher.
type TeacherImpactResult struct {
	Enough      bool
	Score       float64
	SampleCount int
	MinSample   int
	Components  map[string]float64
}

// ComputeTeacherImpact derives the impact components from real measurements and
// applies the minimum-sample threshold (FR-TCH-01/04). It never ranks teachers
// (FR-TCH-02); callers show one teacher at a time.
func ComputeTeacherImpact(in TeacherImpactInput) TeacherImpactResult {
	samples := in.ExamSamples
	if in.ConfusionSamples > samples {
		samples = in.ConfusionSamples
	}
	if in.LeaderSamples > samples {
		samples = in.LeaderSamples
	}
	res := TeacherImpactResult{
		MinSample:   5,
		SampleCount: samples,
		Components: map[string]float64{
			"examGrowth":       in.ExamGrowthAvg,
			"confusionDrop":    in.ConfusionDropAvg,
			"leaderValidation": in.LeaderValidation,
			"journalComplete":  in.JournalCompletePct,
			"invalidContrib":   float64(in.InvalidContrib),
		},
	}
	score, enough := TeacherImpactFromSamples(
		in.ExamGrowthAvg, in.ConfusionDropAvg, in.LeaderValidation,
		in.JournalCompletePct, in.SubstituteBonus, samples, res.MinSample,
	)
	res.Score, res.Enough = score, enough
	return res
}

func TeacherImpactFromSamples(growth, invConfusion, leaderVal, badgeNorm, bonus float64, sampleCount, minSample int) (score float64, enough bool) {
	if minSample <= 0 {
		minSample = 5
	}
	if sampleCount < minSample {
		return 0, false
	}
	return CalculateTeacherImpactScore(growth, invConfusion, leaderVal, badgeNorm, bonus), true
}

// CalculateHaversineMeters returns the distance in meters between two GPS points.
func CalculateHaversineMeters(lat1, lon1, lat2, lon2 float64) int {
	const R = 6371000.0
	phi1 := lat1 * math.Pi / 180
	phi2 := lat2 * math.Pi / 180
	dPhi := (lat2 - lat1) * math.Pi / 180
	dLam := (lon2 - lon1) * math.Pi / 180

	a := math.Sin(dPhi/2)*math.Sin(dPhi/2) +
		math.Cos(phi1)*math.Cos(phi2)*math.Sin(dLam/2)*math.Sin(dLam/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	return int(math.Round(R * c))
}

// CalculateTransformationIndex computes the discipline recovery score and trend.
func CalculateTransformationIndex(activeCases, recovered, relapsed int) (float64, string) {
	total := recovered + relapsed
	if total <= 0 {
		return 75.0, "STABIL"
	}
	recRatio := float64(recovered) / float64(total)
	penalty := (float64(relapsed) / float64(total)) * 30.0
	score := math.Round((50.0+recRatio*50.0-penalty)*10) / 10
	if score < 0 {
		score = 0
	}
	if score > 100 {
		score = 100
	}
	trend := "STABIL"
	if score >= 75 {
		trend = "NAIK"
	} else if score < 60 {
		trend = "TURUN"
	}
	return score, trend
}
