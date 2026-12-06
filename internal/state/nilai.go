package state

import (
	"crypto/sha256"
	"encoding/hex"
	"sort"
	"strconv"
	"strings"
)

// NilaiComponent is one reproducible score component (exam or quiz).
type NilaiComponent struct {
	ID        string
	Kind      string // EXAM | QUIZ
	Score     int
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