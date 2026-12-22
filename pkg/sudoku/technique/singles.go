package technique

import "github.com/madschade/nook/pkg/sudoku/models"

// NakedSingle is a cell with one candidate.
type NakedSingle struct{}

// Name is "naked single".
func (NakedSingle) Name() string { return "naked single" }

// Find is the first such cell.
func (NakedSingle) Find(g *models.Grid) (Step, bool) {
	for c := range models.Cell(models.Cells) {
		if left := g.Candidates[c]; left.Count() == 1 {
			return place(c, left.Lowest()), true
		}
	}
	return Step{}, false
}

// HiddenSingle is a digit with one place left in a unit.
type HiddenSingle struct{}

// Name is "hidden single".
func (HiddenSingle) Name() string { return "hidden single" }

// Find is the first such digit.
func (HiddenSingle) Find(g *models.Grid) (Step, bool) {
	for _, unit := range models.Units() {
		for d := models.Digit(1); d <= 9; d++ {
			if cells := g.Where(unit, d); len(cells) == 1 {
				return place(cells[0], d), true
			}
		}
	}
	return Step{}, false
}
