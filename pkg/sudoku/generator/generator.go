// Package generator makes sudoku puzzles.
package generator

import (
	"math/rand/v2"

	"github.com/madschade/nook/pkg/sudoku/models"
	"github.com/madschade/nook/pkg/sudoku/solver"
	"github.com/madschade/nook/pkg/sudoku/technique"
)

// Recipe is what a puzzle must be like.
type Recipe struct {
	// Techniques are enough to solve it, easiest first.
	Techniques []technique.Technique
	// Needs, unless empty, is techniques of which solving takes at least one.
	Needs []technique.Technique
	// MinGivens and MaxGivens bound how many cells are filled.
	MinGivens, MaxGivens int
}

// ForLevel is a level's recipe.
func ForLevel(level models.Level) Recipe {
	singles := []technique.Technique{technique.NakedSingle{}, technique.HiddenSingle{}}
	eliminations := []technique.Technique{technique.LockedCandidates{}, technique.NakedPair{}}
	switch level {
	case models.Medium:
		return Recipe{Techniques: singles, MinGivens: 29, MaxGivens: 32}
	case models.Hard:
		return Recipe{
			Techniques: append(singles, eliminations...),
			Needs:      eliminations,
			MinGivens:  17,
			MaxGivens:  30,
		}
	default:
		return Recipe{Techniques: singles, MinGivens: 38, MaxGivens: 39}
	}
}

// Generate makes a puzzle with exactly one solution, its givens symmetric
// about the centre. It runs until a puzzle fits the recipe.
func (recipe Recipe) Generate(r *rand.Rand) models.Board {
	s := solver.Solver{Techniques: recipe.Techniques}
	for {
		b := carve(r, s, recipe.MinGivens)
		if b.Filled() > recipe.MaxGivens {
			continue
		}
		if len(recipe.Needs) == 0 || s.Solve(b).Used(recipe.Needs...) {
			return b
		}
	}
}

func carve(r *rand.Rand, s solver.Solver, minGivens int) models.Board {
	b := solver.RandomSolution(r)
	for _, cell := range r.Perm(models.Cells/2 + 1) {
		if b.Filled()-2 < minGivens {
			break
		}
		without := b
		without[cell], without[models.Cells-1-cell] = models.Empty, models.Empty
		if s.Solve(without).Solved {
			b = without
		}
	}
	return b
}
