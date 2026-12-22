package technique_test

import (
	"reflect"
	"testing"

	"github.com/madschade/nook/pkg/sudoku/models"
	"github.com/madschade/nook/pkg/sudoku/technique"
)

func open() *models.Grid { return models.NewGrid(models.Board{}) }

func TestFind(t *testing.T) {
	tests := []struct {
		technique technique.Technique
		setup     func(g *models.Grid)
		want      technique.Step
	}{
		{
			technique.NakedSingle{},
			func(g *models.Grid) { g.Candidates[40] = models.DigitsOf(7) },
			technique.Step{Place: []technique.Placement{{Cell: 40, Digit: 7}}},
		},
		{
			technique.HiddenSingle{},
			func(g *models.Grid) {
				for c := range models.Cell(8) {
					g.Candidates[c] = g.Candidates[c].Without(models.DigitsOf(4))
				}
			},
			technique.Step{Place: []technique.Placement{{Cell: 8, Digit: 4}}},
		},
		{
			// In the top row, 4 fits only in the first box.
			technique.LockedCandidates{},
			func(g *models.Grid) {
				for c := models.Cell(2); c < 9; c++ {
					g.Candidates[c] = g.Candidates[c].Without(models.DigitsOf(4))
				}
			},
			technique.Step{Remove: []technique.Removal{
				{Cell: 9, Digits: models.DigitsOf(4)}, {Cell: 10, Digits: models.DigitsOf(4)},
				{Cell: 11, Digits: models.DigitsOf(4)}, {Cell: 18, Digits: models.DigitsOf(4)},
				{Cell: 19, Digits: models.DigitsOf(4)}, {Cell: 20, Digits: models.DigitsOf(4)},
			}},
		},
		{
			technique.NakedPair{},
			func(g *models.Grid) {
				for c := range models.Cell(9) {
					g.Candidates[c] = models.DigitsOf(1, 5, 6)
				}
				g.Candidates[0], g.Candidates[8] = models.DigitsOf(1, 2), models.DigitsOf(1, 2)
				g.Candidates[4] = models.DigitsOf(2, 3)
			},
			technique.Step{Remove: []technique.Removal{
				{Cell: 1, Digits: models.DigitsOf(1)}, {Cell: 2, Digits: models.DigitsOf(1)},
				{Cell: 3, Digits: models.DigitsOf(1)}, {Cell: 4, Digits: models.DigitsOf(2)},
				{Cell: 5, Digits: models.DigitsOf(1)}, {Cell: 6, Digits: models.DigitsOf(1)},
				{Cell: 7, Digits: models.DigitsOf(1)},
			}},
		},
	}
	for _, test := range tests {
		t.Run(test.technique.Name(), func(t *testing.T) {
			if step, ok := test.technique.Find(open()); ok {
				t.Fatalf("finds %v on an empty board", step)
			}
			g := open()
			test.setup(g)
			step, ok := test.technique.Find(g)
			if !ok || !reflect.DeepEqual(step, test.want) {
				t.Fatalf("finds %v, want %v", step, test.want)
			}
		})
	}
}
