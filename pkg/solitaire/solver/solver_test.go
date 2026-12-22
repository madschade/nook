package solver_test

import (
	"math/rand/v2"
	"testing"

	"github.com/madschade/nook/pkg/cards"
	"github.com/madschade/nook/pkg/solitaire/models"
	"github.com/madschade/nook/pkg/solitaire/solver"
)

func TestSolutionsWin(t *testing.T) {
	for _, draw := range []models.DrawCount{models.DrawOne, models.DrawThree} {
		r := rand.New(rand.NewPCG(1, 0))
		found := 0
		for range 40 {
			deck := cards.Shuffled(r)
			moves, ok := solver.Solve(models.Deal(deck, draw), 2000)
			if !ok {
				continue
			}
			found++
			table := models.Deal(deck, draw)
			for _, m := range moves {
				if err := table.Apply(m); err != nil {
					t.Fatal(err)
				}
			}
			if !table.Won() {
				t.Fatal("the solution does not win")
			}
		}
		t.Logf("draw %d: solved %d of 40", draw, found)
		if found == 0 {
			t.Errorf("draw %d: solves nothing", draw)
		}
	}
}

func BenchmarkSolve(b *testing.B) {
	for _, limit := range []int{500, 2000, 8000} {
		for _, draw := range []models.DrawCount{models.DrawOne, models.DrawThree} {
			b.Run("", func(b *testing.B) {
				r := rand.New(rand.NewPCG(1, 0))
				solved := 0
				for range b.N {
					if _, ok := solver.Solve(models.Deal(cards.Shuffled(r), draw), limit); ok {
						solved++
					}
				}
				b.ReportMetric(float64(limit), "limit")
				b.ReportMetric(float64(draw), "draw")
				b.ReportMetric(float64(solved)/float64(b.N), "solved/op")
			})
		}
	}
}
