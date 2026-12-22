// Package technique is the ways of deducing a sudoku's next step.
package technique

import (
	"slices"

	"github.com/madschade/nook/pkg/sudoku/models"
)

// Technique finds steps of one kind. Implementations are comparable, and a
// step they find follows from the grid without guessing.
type Technique interface {
	Name() string
	// Find is a step that changes the grid, or false if there is none.
	Find(g *models.Grid) (Step, bool)
}

// Step is what one deduction settles.
type Step struct {
	Place  []Placement
	Remove []Removal
}

// Placement is a digit that belongs in a cell.
type Placement struct {
	Cell  models.Cell
	Digit models.Digit
}

// Removal is candidates a cell cannot hold.
type Removal struct {
	Cell   models.Cell
	Digits models.Digits
}

// Apply makes the step's changes to a grid.
func (s Step) Apply(g *models.Grid) {
	for _, p := range s.Place {
		g.Place(p.Cell, p.Digit)
	}
	for _, r := range s.Remove {
		g.Remove(r.Cell, r.Digits)
	}
}

func place(c models.Cell, d models.Digit) Step {
	return Step{Place: []Placement{{Cell: c, Digit: d}}}
}

// removeFrom is the step taking digits from the unit's cells other than keep.
func removeFrom(g *models.Grid, u models.Unit, digits models.Digits, keep ...models.Cell) (Step, bool) {
	var step Step
	for _, c := range u {
		if gone := g.Candidates[c] & digits; gone != 0 && !slices.Contains(keep, c) {
			step.Remove = append(step.Remove, Removal{Cell: c, Digits: gone})
		}
	}
	return step, len(step.Remove) > 0
}

// All is every technique, easiest first.
func All() []Technique {
	return []Technique{NakedSingle{}, HiddenSingle{}, LockedCandidates{}, NakedPair{}}
}
