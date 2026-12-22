package game_test

import (
	"testing"
	"time"

	"github.com/madschade/nook/pkg/sudoku/game"
)

func TestClockCountsOnlyWhileRunning(t *testing.T) {
	at := func(seconds int) time.Time { return time.Unix(1000+int64(seconds), 0) }
	g := &game.Game{}
	g.Tick(at(5))
	g.Resume(at(10))
	g.Resume(at(12))
	g.Tick(at(15))
	g.Pause(at(20))
	g.Pause(at(50))
	g.Resume(at(100))
	g.Pause(at(103))
	if g.Time != 13*time.Second {
		t.Errorf("time is %s, want 13s", g.Time)
	}
}
