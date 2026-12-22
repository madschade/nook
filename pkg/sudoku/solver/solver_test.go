package solver_test

import (
	"testing"

	"github.com/madschade/nook/pkg/sudoku/models"
	"github.com/madschade/nook/pkg/sudoku/solver"
)

func TestCountSolutions(t *testing.T) {
	if n := solver.CountSolutions(models.Board{}, 5); n != 5 {
		t.Errorf("empty board: %d solutions, want the limit", n)
	}
	if n := solver.CountSolutions(models.Board{1, 1}, 5); n != 0 {
		t.Errorf("conflicting board: %d solutions, want 0", n)
	}
}

func TestNoTechniquesSolveNothing(t *testing.T) {
	if r := (solver.Solver{}).Solve(models.Board{}); r.Solved || len(r.Moves) != 0 {
		t.Errorf("got %v", r)
	}
}
