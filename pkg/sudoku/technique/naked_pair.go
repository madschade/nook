package technique

import "github.com/madschade/nook/pkg/sudoku/models"

// NakedPair is two cells of a unit with the same two candidates, which use up
// both digits there.
type NakedPair struct{}

// Name is "naked pair".
func (NakedPair) Name() string { return "naked pair" }

// Find is the first such pair that rules something out.
func (NakedPair) Find(g *models.Grid) (Step, bool) {
	for _, unit := range models.Units() {
		for i, a := range unit {
			pair := g.Candidates[a]
			if pair.Count() != 2 {
				continue
			}
			for _, b := range unit[i+1:] {
				if g.Candidates[b] != pair {
					continue
				}
				if step, ok := removeFrom(g, unit, pair, a, b); ok {
					return step, true
				}
			}
		}
	}
	return Step{}, false
}
