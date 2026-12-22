// Package scores is a game's best times.
package scores

import (
	"slices"
	"time"
)

// Kept is how many times each kind of game keeps.
const Kept = 10

// Score is one won game.
type Score struct {
	Time time.Duration
	At   time.Time
}

// Scores is the best of each kind of game, fastest first.
type Scores[Kind comparable] map[Kind][]Score

// Add enters a score and returns its place from 1, or 0 if it is too slow to
// keep. Equal times rank in the order they were set.
func (s Scores[Kind]) Add(kind Kind, score Score) int {
	best := s[kind]
	i := slices.IndexFunc(best, func(b Score) bool { return score.Time < b.Time })
	if i < 0 {
		i = len(best)
	}
	if i >= Kept {
		return 0
	}
	best = slices.Insert(best, i, score)
	s[kind] = best[:min(len(best), Kept)]
	return i + 1
}
