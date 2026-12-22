// Package solver completes sudoku boards, by technique or by search.
package solver

import (
	"slices"

	"github.com/madschade/nook/pkg/sudoku/models"
	"github.com/madschade/nook/pkg/sudoku/technique"
)

// Solver deduces with its techniques, preferring earlier ones.
type Solver struct {
	Techniques []technique.Technique
}

// Move is a step and the technique that found it.
type Move struct {
	Technique technique.Technique
	Step      technique.Step
}

// Result is how far a solver got. A solved board is the puzzle's only solution.
type Result struct {
	Board  models.Board
	Solved bool
	Moves  []Move
}

// Used reports whether at least one of the techniques made a move.
func (r Result) Used(techniques ...technique.Technique) bool {
	return slices.ContainsFunc(r.Moves, func(m Move) bool { return slices.Contains(techniques, m.Technique) })
}

// Next is the first move the techniques find.
func (s Solver) Next(g *models.Grid) (Move, bool) {
	for _, t := range s.Techniques {
		if step, ok := t.Find(g); ok {
			return Move{Technique: t, Step: step}, true
		}
	}
	return Move{}, false
}

// Solve makes moves until none are left. Later techniques are only tried when
// earlier ones find nothing.
func (s Solver) Solve(b models.Board) Result {
	g := models.NewGrid(b)
	var moves []Move
	for move, ok := s.Next(g); ok; move, ok = s.Next(g) {
		move.Step.Apply(g)
		moves = append(moves, move)
	}
	return Result{Board: g.Board, Solved: g.Board.Solved(), Moves: moves}
}
