package state

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
)

// NilaiComponent is one reproducible score component (exam or quiz).
type NilaiComponent struct {
	ID          string
	Kind        string // EXAM | QUIZ
	Score       int
	SubmittedAt string
}

// RaporRecap is a deterministic per-student score recap (FR-AKD-05). ReproHash
// is a digest of the sorted components: identical inputs always yield the same
// hash, so a report can be reproduced and verified later.
type RaporRecap struct {
	StudentID  string
	Components []NilaiComponent
	ReproHash  string
}

// ComputeNilaiRapor builds the sorted, reproducible recap from the stored exam
// and quiz results for one student.
func ComputeNilaiRapor(doc map[string]any, studentID string) RaporRecap {
	recap := RaporRecap{StudentID: studentID, Components: make([]NilaiComponent, 0)}
	for _, item := range asList(doc["examSubmissions"]) {
		m := asMap(item)
		if m == nil || text(m["studentId"]) != studentID {
			continue
		}
		score, _ := number(m["mcqScore"])
		recap.Components = append(recap.Components, NilaiComponent{
			ID: text(m["id"]), Kind: "EXAM", Score: int(score), SubmittedAt: text(m["submittedAt"]),
		})
	}
	for _, item := range asList(doc["quizAttempts"]) {
		m := asMap(item)
		if m == nil || text(m["studentId"]) != studentID {
			continue
		}
		score, _ := number(m["score"])
		recap.Components = append(recap.Components, NilaiComponent{
			ID: text(m["id"]), Kind: "QUIZ", Score: int(score), SubmittedAt: text(m["submittedAt"]),
		})
	}
	sort.Slice(recap.Components, func(i, j int) bool {
		a, b := recap.Components[i], recap.Components[j]
		if a.SubmittedAt != b.SubmittedAt {
			return a.SubmittedAt < b.SubmittedAt
		}
		return a.ID < b.ID
	})
	recap.ReproHash = nilaiDigest(recap.Components)
	return recap
}

// RaporConfig holds the configurable identity for a rapor snapshot.
type RaporConfig struct {
	SchoolName   string
	AcademicYear string
}

// RaporSnapshot is a versioned, reproducible holistic report (FR-AKD-07).
type RaporSnapshot struct {
	StudentID   string
	Version     string
	GeneratedAt string
	ReproHash   string
	Holistic    float64
	Weights     RaporWeights
	Nilai       []NilaiComponent
}

// RaporWeightsForYear returns the weights stored for an academic year, falling
// back to the default when the year has no valid row. One row is kept per year
// so changing next year's policy never rewrites an already published report.
func RaporWeightsForYear(doc map[string]any, academicYear string) RaporWeights {
	academicYear = strings.TrimSpace(academicYear)
	for _, item := range asList(doc["raporWeights"]) {
		row := asMap(item)
		if row == nil || strings.TrimSpace(text(row["academicYear"])) != academicYear {
			continue
		}
		cbt, _ := number(row["cbt"])
		quiz, _ := number(row["quiz"])
		attitude, _ := number(row["attitude"])
		attendance, _ := number(row["attendance"])
		weights := RaporWeights{CBT: int(cbt), Quiz: int(quiz), Attitude: int(attitude), Attendance: int(attendance)}
		if weights.Valid() {
			return weights
		}
	}
	return DefaultRaporWeights
}

// SetRaporWeights stores the weighting for one academic year. The total must be
// exactly 100 and no component may be negative (BR-04). Existing reports keep
// their own stored weights because GenerateRapor resolves weights by year.
func SetRaporWeights(doc map[string]any, academicYear string, weights RaporWeights, actorID string, now time.Time) error {
	academicYear = strings.TrimSpace(academicYear)
	if academicYear == "" {
		return fmt.Errorf("%w: tahun ajaran aktif belum diatur", ErrInvalid)
	}
	if !weights.Valid() {
		return fmt.Errorf("%w: total bobot harus 100 dan tidak boleh negatif", ErrInvalid)
	}
	entry := map[string]any{
		"academicYear": academicYear,
		"cbt":          weights.CBT,
		"quiz":         weights.Quiz,
		"attitude":     weights.Attitude,
		"attendance":   weights.Attendance,
		"updatedAt":    now.UTC().Format(time.RFC3339),
		"updatedBy":    actorID,
	}
	rows := asList(doc["raporWeights"])
	for i, item := range rows {
		row := asMap(item)
		if row != nil && strings.TrimSpace(text(row["academicYear"])) == academicYear {
			rows[i] = entry
			doc["raporWeights"] = rows
			return nil
		}
	}
	doc["raporWeights"] = append(rows, entry)
	return nil
}

// GenerateRapor builds a versioned rapor snapshot from the reproducible recap
// plus the student's holistic components. The repro hash lets the same inputs be
// re-verified later.
func GenerateRapor(doc map[string]any, studentID string, cfg RaporConfig, now time.Time) RaporSnapshot {
	recap := ComputeNilaiRapor(doc, studentID)
	student := findStudent(doc, studentID)
	if strings.TrimSpace(cfg.AcademicYear) == "" {
		cfg.AcademicYear = text(doc["academicYear"])
	}
	weights := RaporWeightsForYear(doc, cfg.AcademicYear)
	holistic := 0.0
	if student != nil {
		cbt, _ := number(student["cbtScore"])
		quiz, _ := number(student["dailyQuizAvg"])
		attitude, _ := number(student["attitudeScore"])
		conduct, _ := number(student["attendanceConductScore"])
		holistic = CalculateHolisticScoreWeighted(cbt, quiz, attitude, conduct, weights)
	}
	snap := RaporSnapshot{
		StudentID:   studentID,
		Version:     now.UTC().Format("20060102T150405"),
		GeneratedAt: now.UTC().Format(time.RFC3339),
		Holistic:    holistic,
		Weights:     weights,
		Nilai:       recap.Components,
	}
	snap.ReproHash = nilaiDigest(recap.Components) + "|" + weights.digest() + "|" + strconv.Itoa(int(holistic))
	return snap
}

// digest serialises the weights into the reproduction hash so two reports with
// the same scores but different weight policies are visibly different.
func (w RaporWeights) digest() string {
	return fmt.Sprintf("%d/%d/%d/%d", w.CBT, w.Quiz, w.Attitude, w.Attendance)
}

func nilaiDigest(components []NilaiComponent) string {
	var b strings.Builder
	for _, c := range components {
		b.WriteString(c.Kind)
		b.WriteString("|")
		b.WriteString(c.ID)
		b.WriteString("|")
		b.WriteString(strconv.Itoa(c.Score))
		b.WriteString("|")
		b.WriteString(c.SubmittedAt)
		b.WriteString("\n")
	}
	sum := sha256.Sum256([]byte(b.String()))
	return hex.EncodeToString(sum[:])
}
