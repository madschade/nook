package mobile_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/madschade/nook/pkg/mobile"
	"github.com/madschade/nook/pkg/sudoku/models"
	"github.com/madschade/nook/pkg/sudoku/solver"
	"github.com/madschade/nook/pkg/sudoku/technique"
)

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestGameSurvivesReopening(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "saves")
	s := mobile.NewSudoku(dir)
	must(t, s.Load())
	if s.Started() {
		t.Fatal("a game before the first")
	}
	must(t, s.Start(2))
	cell := 0
	for s.Given(cell) {
		cell++
	}
	must(t, s.Note(cell, 3))
	must(t, s.Enter(cell, 4))

	again := mobile.NewSudoku(dir)
	must(t, again.Load())
	if !again.Started() || again.Digit(cell) != 4 {
		t.Fatal("the entered digit is gone")
	}
	must(t, again.Undo())
	if again.Digit(cell) != 0 || !again.Noted(cell, 3) {
		t.Fatal("undo does not work across reopening")
	}
}

func TestDamagedSaveIsAnErrorNotACrash(t *testing.T) {
	dir := t.TempDir()
	must(t, os.WriteFile(filepath.Join(dir, "sudoku.json"), []byte("{"), 0o600))
	s := mobile.NewSudoku(dir)
	if s.Load() == nil {
		t.Fatal("a damaged save loads")
	}
	must(t, s.Start(0))
}

func solve(t *testing.T, s *mobile.Sudoku) {
	t.Helper()
	var b models.Board
	for c := range b {
		b[c] = models.Digit(s.Digit(c))
	}
	solved := solver.Solver{Techniques: technique.All()}.Solve(b).Board
	for c := range b {
		if !s.Given(c) {
			must(t, s.Enter(c, int(solved[c])))
		}
	}
	if !s.Solved() {
		t.Fatal("not solved")
	}
}

func TestSolvingRecordsOneTimeForTheLevel(t *testing.T) {
	dir := t.TempDir()
	s := mobile.NewSudoku(dir)
	must(t, s.Start(1))
	solve(t, s)
	if s.Place() != 1 {
		t.Errorf("place %d, want 1", s.Place())
	}
	must(t, s.Undo())
	if !s.Solved() {
		t.Error("a solved game changes")
	}

	again := mobile.NewSudoku(dir)
	must(t, again.Load())
	again.Resume()
	must(t, again.Pause())
	if again.Scores(0) != 0 || again.Scores(1) != 1 || again.Scores(2) != 0 {
		t.Errorf("scores are %d, %d, %d", again.Scores(0), again.Scores(1), again.Scores(2))
	}
	if again.ScoreDate(1, 0) == 0 {
		t.Error("the score has no date")
	}
}

func TestPausingBeforeAnyGameSavesNothing(t *testing.T) {
	dir := t.TempDir()
	s := mobile.NewSudoku(dir)
	s.Resume()
	must(t, s.Pause())
	if files, err := os.ReadDir(dir); err != nil || len(files) != 0 {
		t.Errorf("%v, %v", files, err)
	}
}
