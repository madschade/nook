package generator_test

import (
	"math/rand/v2"
	"testing"

	"github.com/madschade/nook/pkg/sudoku/generator"
	"github.com/madschade/nook/pkg/sudoku/models"
	"github.com/madschade/nook/pkg/sudoku/solver"
	"github.com/madschade/nook/pkg/sudoku/technique"
)

func random(seed uint64) *rand.Rand { return rand.New(rand.NewPCG(seed, 0)) }

func TestPuzzlesFitTheirLevel(t *testing.T) {
	singles := solver.Solver{Techniques: []technique.Technique{technique.NakedSingle{}, technique.HiddenSingle{}}}
	for _, level := range models.Levels() {
		t.Run(level.String(), func(t *testing.T) {
			recipe := generator.ForLevel(level)
			for seed := range uint64(100) {
				b := recipe.Generate(random(seed))
				if n := solver.CountSolutions(b, 2); n != 1 {
					t.Fatalf("seed %d: %d solutions: %s", seed, n, b)
				}
				if n := b.Filled(); n < recipe.MinGivens || n > recipe.MaxGivens {
					t.Fatalf("seed %d: %d givens: %s", seed, n, b)
				}
				if got, want := singles.Solve(b).Solved, level != models.Hard; got != want {
					t.Fatalf("seed %d: solvable with singles is %t: %s", seed, got, b)
				}
				for c := range b {
					if (b[c] == models.Empty) != (b[models.Cells-1-c] == models.Empty) {
						t.Fatalf("seed %d: not symmetric: %s", seed, b)
					}
				}
			}
		})
	}
}

// Each technique in All is checked here against solved puzzles.
func TestEveryTechniqueIsSoundAndUsed(t *testing.T) {
	s := solver.Solver{Techniques: technique.All()}
	used := map[technique.Technique]bool{}
	for seed := range uint64(100) {
		result := s.Solve(generator.ForLevel(models.Hard).Generate(random(seed)))
		if !result.Solved {
			t.Fatalf("seed %d: not solved", seed)
		}
		for _, move := range result.Moves {
			used[move.Technique] = true
			for _, p := range move.Step.Place {
				if result.Board[p.Cell] != p.Digit {
					t.Fatalf("seed %d: %s places a wrong digit", seed, move.Technique.Name())
				}
			}
			for _, r := range move.Step.Remove {
				if r.Digits.Has(result.Board[r.Cell]) {
					t.Fatalf("seed %d: %s removes the answer", seed, move.Technique.Name())
				}
			}
		}
	}
	for _, technique := range technique.All() {
		if !used[technique] {
			t.Errorf("%s is never used", technique.Name())
		}
	}
}

func BenchmarkGenerate(b *testing.B) {
	for _, level := range models.Levels() {
		b.Run(level.String(), func(b *testing.B) {
			r := random(1)
			for b.Loop() {
				generator.ForLevel(level).Generate(r)
			}
		})
	}
}
