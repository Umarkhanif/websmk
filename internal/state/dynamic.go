package state

import (
	"crypto/sha256"
	"encoding/binary"
	"strings"
)

// ExamJoinCode derives a short, deterministic 6-character join code for an exam
// from a seed (FR-CBT-10). The code is stable for the same seed so a proctor can
// read it out and a student can re-enter it, but it is not guessable without the
// seed. No client input is trusted.
func ExamJoinCode(seed string) string {
	sum := sha256.Sum256([]byte("join|" + strings.TrimSpace(seed)))
	const alphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	out := make([]byte, 6)
	for i := 0; i < 6; i++ {
		out[i] = alphabet[int(sum[i])%len(alphabet)]
	}
	return string(out)
}

// StudentVars derives deterministic per-student question variables from a seed
// (the student id) so the same template renders different, but stable, numbers
// for each student (FR-CBT-09). No client input is trusted.
func StudentVars(seed string) map[string]int {
	sum := sha256.Sum256([]byte(strings.TrimSpace(seed)))
	vars := map[string]int{}
	// Derive a few stable values in a friendly range from the digest.
	for i, name := range []string{"a", "b", "c", "d"} {
		chunk := binary.BigEndian.Uint32(sum[i*4 : i*4+4])
		vars[name] = 1 + int(chunk%20)
	}
	return vars
}
