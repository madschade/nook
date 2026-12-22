package session_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/madschade/nook/pkg/save"
	"github.com/madschade/nook/pkg/sudoku/models"
	"github.com/madschade/nook/pkg/sudoku/session"
	"github.com/madschade/nook/pkg/sudoku/solver"
	"github.com/madschade/nook/pkg/sudoku/technique"
)

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func solve(t *testing.T, s *session.Session) {
	t.Helper()
	solved := solver.Solver{Techniques: technique.All()}.Solve(s.Game().Puzzle).Board
	for c := range models.Cell(models.Cells) {
		if !s.Game().Given(c) {
			must(t, s.Enter(c, solved[c]))
		}
	}
	if !s.Game().Board.Solved() {
		t.Fatal("not solved")
	}
}

func TestGameSurvivesReopening(t *testing.T) {
	dir := save.Dir(filepath.Join(t.TempDir(), "saves"))
	s := session.New(dir)
	must(t, s.Load())
	if s.Started() {
		t.Fatal("a game before the first")
	}
	must(t, s.Start(models.Hard))
	c := models.Cell(0)
	for s.Game().Given(c) {
		c++
	}
	must(t, s.Note(c, 3))
	must(t, s.Enter(c, 4))

	again := session.New(dir)
	must(t, again.Load())
	if !again.Started() || again.Game().Level != models.Hard || again.Game().Board[c] != 4 {
		t.Fatal("the game is not as it was")
	}
	must(t, again.Undo())
	if again.Game().Board[c] != models.Empty || !again.Game().Notes[c].Has(3) {
		t.Fatal("undo does not work across reopening")
	}
}

func TestSolvingRecordsOneTimeForTheLevel(t *testing.T) {
	dir := save.Dir(t.TempDir())
	s := session.New(dir)
	must(t, s.Start(models.Medium))
	solve(t, s)
	if s.Place() != 1 {
		t.Errorf("place %d, want 1", s.Place())
	}
	must(t, s.Undo())
	if !s.Game().Board.Solved() {
		t.Error("a solved game changes")
	}

	again := session.New(dir)
	must(t, again.Load())
	again.Resume()
	must(t, again.Pause())
	for _, level := range models.Levels() {
		want := 0
		if level == models.Medium {
			want = 1
		}
		if n := len(again.Scores(level)); n != want {
			t.Errorf("%s has %d scores, want %d", level, n, want)
		}
	}
	if best := again.Scores(models.Medium); len(best) == 1 && best[0].At.IsZero() {
		t.Error("the score has no date")
	}
}

func TestDamagedGameLeavesTheScores(t *testing.T) {
	dir := t.TempDir()
	s := session.New(save.Dir(dir))
	must(t, s.Start(models.Easy))
	solve(t, s)
	must(t, os.WriteFile(filepath.Join(dir, "sudoku.json"), []byte("{"), 0o600))

	again := session.New(save.Dir(dir))
	if again.Load() == nil {
		t.Error("a damaged game loads")
	}
	if again.Started() || len(again.Scores(models.Easy)) != 1 {
		t.Error("the scores are gone")
	}
	must(t, again.Start(models.Easy))
}

func TestPausingBeforeAnyGameSavesNothing(t *testing.T) {
	dir := t.TempDir()
	s := session.New(save.Dir(dir))
	s.Resume()
	must(t, s.Pause())
	if files, err := os.ReadDir(dir); err != nil || len(files) != 0 {
		t.Errorf("%v, %v", files, err)
	}
}

func firstEmpty(s *session.Session) models.Cell {
	c := models.Cell(0)
	for s.Game().Given(c) {
		c++
	}
	return c
}

func TestOptionsSurviveReopening(t *testing.T) {
	dir := save.Dir(t.TempDir())
	s := session.New(dir)
	must(t, s.Load())
	if s.Options() != models.DefaultOptions() {
		t.Errorf("a new player has %+v", s.Options())
	}
	want := models.Options{AutoNotes: models.NotesManual, CheckMistakes: true, DigitFirst: true}
	must(t, s.SetOptions(want))
	again := session.New(dir)
	must(t, again.Load())
	if again.Options() != want {
		t.Errorf("got %+v, want %+v", again.Options(), want)
	}
}

func TestFullNotesFillNowAndInNewGames(t *testing.T) {
	s := session.New(save.Dir(t.TempDir()))
	must(t, s.Start(models.Easy))
	c := firstEmpty(s)
	must(t, s.SetOptions(models.Options{AutoNotes: models.NotesFull}))
	if s.Game().Notes[c] != s.Game().Board.Candidates(c) || len(s.Game().History) != 1 {
		t.Error("turning full notes on does not fill them")
	}
	must(t, s.Start(models.Easy))
	c = firstEmpty(s)
	if s.Game().Notes[c] != s.Game().Board.Candidates(c) || len(s.Game().History) != 0 {
		t.Error("a new game does not start with full notes")
	}
}

func TestCheckingFlagsDigitsThatOnlyDifferFromTheSolution(t *testing.T) {
	dir := save.Dir(t.TempDir())
	s := session.New(dir)
	must(t, s.Start(models.Hard))
	solution, _ := solver.Solution(s.Game().Puzzle)
	// A wrong digit that repeats nowhere.
	var cell models.Cell
	var wrong models.Digit
	for c := range models.Cell(models.Cells) {
		left := s.Game().Board.Candidates(c).Without(models.DigitsOf(solution[c]))
		if !s.Game().Given(c) && left != 0 {
			cell, wrong = c, left.Lowest()
			break
		}
	}
	must(t, s.Enter(cell, wrong))
	if s.Flagged(cell) {
		t.Error("flagged without checking")
	}
	must(t, s.SetOptions(models.Options{CheckMistakes: true}))
	again := session.New(dir)
	must(t, again.Load())
	if !s.Flagged(cell) || !again.Flagged(cell) {
		t.Error("not flagged when checking")
	}
	must(t, again.Enter(cell, solution[cell]))
	if again.Flagged(cell) {
		t.Error("the right digit is flagged")
	}
}
