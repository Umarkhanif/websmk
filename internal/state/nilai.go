package state

import (
	"crypto/sha256"
	"encoding/hex"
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
	Nilai       []NilaiComponent
}

// GenerateRapor builds a versioned rapor snapshot from the reproducible recap
// plus the student's holistic components. The repro hash lets the same inputs be
// re-verified later.
func GenerateRapor(doc map[string]any, studentID string, cfg RaporConfig, now time.Time) RaporSnapshot {
	recap := ComputeNilaiRapor(doc, studentID)
	student := findStudent(doc, studentID)
	holistic := 0.0
	if student != nil {
		cbt, _ := number(student["cbtScore"])
		quiz, _ := number(student["dailyQuizAvg"])
		attitude, _ := number(student["attitudeScore"])
		conduct, _ := number(student["attendanceConductScore"])
		holistic = CalculateHolisticScore(cbt, quiz, attitude, conduct)
	}
	snap := RaporSnapshot{
		StudentID:   studentID,
		Version:     now.UTC().Format("20060102T150405"),
		GeneratedAt: now.UTC().Format(time.RFC3339),
		Holistic:    holistic,
		Nilai:       recap.Components,
	}
	snap.ReproHash = nilaiDigest(recap.Components) + "|" + strconv.Itoa(int(holistic))
	return snap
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
