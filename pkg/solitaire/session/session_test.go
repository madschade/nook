package session_test

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/madschade/nook/pkg/save"
	"github.com/madschade/nook/pkg/solitaire/models"
	"github.com/madschade/nook/pkg/solitaire/session"
	"github.com/madschade/nook/pkg/solitaire/solver"
)

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestWinnableDealsAreWonAndRecorded(t *testing.T) {
	for _, draw := range []models.DrawCount{models.DrawOne, models.DrawThree} {
		dir := save.Dir(t.TempDir())
		s := session.New(dir)
		must(t, s.SetOptions(models.Options{Draw: draw, WinnableOnly: true}))
		must(t, s.Start())
		moves, ok := solver.Solve(s.Game().Table(), 2000)
		if !ok {
			t.Fatal("not winnable")
		}
		for _, m := range moves {
			must(t, s.Move(m))
		}
		if !s.Game().Table().Won() || s.Place() != 1 {
			t.Errorf("won %t, place %d", s.Game().Table().Won(), s.Place())
		}
		must(t, s.Undo())
		if !s.Game().Table().Won() {
			t.Error("a won game changes")
		}
		again := session.New(dir)
		must(t, again.Load())
		if len(again.Scores(draw)) != 1 || len(again.Scores(4-draw)) != 0 {
			t.Error("the time is not kept for its way to play")
		}
	}
}

func TestGameSurvivesReopening(t *testing.T) {
	dir := save.Dir(t.TempDir())
	s := session.New(dir)
	must(t, s.Load())
	if s.Started() {
		t.Fatal("a game before the first")
	}
	must(t, s.Start())
	must(t, s.Move(models.Draw))
	must(t, s.Move(models.Draw))
	again := session.New(dir)
	must(t, again.Load())
	if !reflect.DeepEqual(again.Game().Table(), s.Game().Table()) {
		t.Error("the table is not as it was")
	}
	must(t, again.Undo())
	if n := len(again.Game().Table().Waste); n != 1 {
		t.Errorf("%d cards in the waste after undo, want 1", n)
	}
}

func TestDamagedGames(t *testing.T) {
	for _, bad := range []string{"{", "{}", `{"Deck":[1,1],"Draw":1}`} {
		dir := t.TempDir()
		must(t, os.WriteFile(filepath.Join(dir, "solitaire.json"), []byte(bad), 0o600))
		s := session.New(save.Dir(dir))
		if s.Load() == nil || s.Started() {
			t.Errorf("%s loads", bad)
		}
		must(t, s.Start())
	}
}
