package state

import (
	"math"
	"testing"
)

func TestAttitudeMAD(t *testing.T) {
	// Consistent responses: low MAD.
	consistent := AttitudeMAD([]int{4, 4, 4, 4})
	if consistent.MAD != 0 || consistent.Mean != 4 {
		t.Fatalf("consistent = %+v, want MAD 0 mean 4", consistent)
	}
	// Inconsistent: high MAD.
	mixed := AttitudeMAD([]int{1, 5, 1, 5})
	if math.Abs(mixed.MAD-2) > 1e-9 {
		t.Fatalf("mixed MAD = %v, want 2", mixed.MAD)
	}
	if empty := AttitudeMAD(nil); empty.Responses != 0 {
		t.Fatalf("empty = %+v, want 0 responses", empty)
	}
}
