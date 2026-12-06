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

func TestExamJoinCode(t *testing.T) {
	a := ExamJoinCode("exam-1")
	b := ExamJoinCode("exam-1")
	c := ExamJoinCode("exam-2")
	if len(a) != 6 || a != b {
		t.Fatalf("code = %q vs %q, want stable 6 chars", a, b)
	}
	if a == c {
		t.Fatalf("different seeds produced the same code: %q", a)
	}
}
