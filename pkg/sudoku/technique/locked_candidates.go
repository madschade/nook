package technique

import "github.com/madschade/nook/pkg/sudoku/models"

// LockedCandidates is a digit whose places in one unit all lie in a second,
// so it goes nowhere else in the second.
type LockedCandidates struct{}

// Name is "locked candidates".
func (LockedCandidates) Name() string { return "locked candidates" }

// Find is the first such digit that rules something out.
func (LockedCandidates) Find(g *models.Grid) (Step, bool) {
	for _, unit := range models.Units() {
		for d := models.Digit(1); d <= 9; d++ {
			cells := g.Where(unit, d)
			if len(cells) < 2 || len(cells) > 3 {
				continue
			}
			for _, other := range models.Units() {
				if other == unit || !other.Contains(cells...) {
					continue
				}
				if step, ok := removeFrom(g, other, models.DigitsOf(d), cells...); ok {
					return step, true
				}
			}
		}
	}
	return Step{}, false
}
