package scores_test

import (
	"testing"
	"time"

	"github.com/madschade/nook/pkg/sudoku/models"
	"github.com/madschade/nook/pkg/sudoku/scores"
)

func TestAddRanksAndKeepsTheFastest(t *testing.T) {
	s := scores.Scores{}
	add := func(seconds int) int {
		return s.Add(models.Easy, scores.Score{Time: time.Duration(seconds) * time.Second})
	}
	for i, test := range []struct{ seconds, place int }{{50, 1}, {30, 1}, {40, 2}, {40, 3}, {90, 5}} {
		if place := add(test.seconds); place != test.place {
			t.Errorf("score %d: place %d, want %d", i, place, test.place)
		}
	}
	for range scores.Kept {
		add(20)
	}
	if place := add(60); place != 0 {
		t.Errorf("a slow time takes place %d", place)
	}
	if n := len(s[models.Easy]); n != scores.Kept {
		t.Errorf("keeps %d", n)
	}
	if len(s[models.Hard]) != 0 {
		t.Error("levels share scores")
	}
}
