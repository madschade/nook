// Package scores is the best sudoku times.
package scores

import (
	"slices"
	"time"

	"github.com/madschade/nook/pkg/sudoku/models"
)

// Kept is how many times each level keeps.
const Kept = 10

// Score is one solved puzzle.
type Score struct {
	Time time.Duration
	At   time.Time
}

// Scores is each level's best, fastest first.
type Scores map[models.Level][]Score

// Add enters a score and returns its place from 1, or 0 if it is too slow to
// keep. Equal times rank in the order they were set.
func (s Scores) Add(level models.Level, score Score) int {
	best := s[level]
	i := slices.IndexFunc(best, func(b Score) bool { return score.Time < b.Time })
	if i < 0 {
		i = len(best)
	}
	if i >= Kept {
		return 0
	}
	best = slices.Insert(best, i, score)
	s[level] = best[:min(len(best), Kept)]
	return i + 1
}
