package day08

import "testing"

func TestSolver(t *testing.T) {
	solver := Solver{}
	if solver.PartOne == nil || solver.PartTwo == nil {
		t.Fatalf("solver not implemented")
	}
}
