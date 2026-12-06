package state

import "testing"

func TestStudentVarsDeterministicPerStudent(t *testing.T) {
	a1 := StudentVars("std-1")
	a2 := StudentVars("std-1")
	b := StudentVars("std-2")
	if a1["a"] != a2["a"] || a1["a"] < 1 || a1["a"] > 20 {
		t.Fatalf("vars not deterministic/in range: %+v vs %+v", a1, a2)
	}
	// Different students should (almost surely) differ on at least one var.
	same := a1["a"] == b["a"] && a1["b"] == b["b"] && a1["c"] == b["c"] && a1["d"] == b["d"]
	if same {
		t.Fatalf("std-1 and std-2 produced identical vars: %+v", a1)
	}
}
