package state

import (
	"crypto/sha256"
	"encoding/binary"
	"strings"
)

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
