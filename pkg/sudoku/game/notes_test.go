package game_test

import (
	"testing"

	"github.com/madschade/nook/pkg/sudoku/game"
	"github.com/madschade/nook/pkg/sudoku/models"
)

func TestManualNotesStay(t *testing.T) {
	g := &game.Game{}
	g.Note(1, 5)
	g.Enter(0, 5, models.NotesManual)
	if !g.Notes[1].Has(5) {
		t.Error("the note is gone")
	}
}

func checkFull(t *testing.T, g *game.Game) {
	t.Helper()
	for c := range models.Cell(models.Cells) {
		want := models.Digits(0)
		if g.Board[c] == models.Empty {
			want = g.Board.Candidates(c)
		}
		if g.Notes[c] != want {
			t.Fatalf("cell %d has notes %b, want %b", c, g.Notes[c], want)
		}
	}
}

func TestFullNotesFollowEveryDigit(t *testing.T) {
	g := game.New(random(3), models.Medium)
	g.FillNotes()
	checkFull(t, g)
	r := random(4)
	for range 500 {
		c, d := models.Cell(r.IntN(models.Cells)), models.Digit(r.IntN(9)+1)
		if g.Board[c] == models.Empty || r.IntN(2) == 0 {
			g.Enter(c, d, models.NotesFull)
		} else {
			g.Erase(c, models.NotesFull)
		}
		checkFull(t, g)
	}
	for len(g.History) > 1 {
		g.Undo()
		checkFull(t, g)
	}
}

func TestFullNotesKeepOtherMarksThePlayerRemoved(t *testing.T) {
	g := &game.Game{}
	g.FillNotes()
	g.Note(1, 7)
	g.Enter(0, 5, models.NotesFull)
	g.Erase(0, models.NotesFull)
	if g.Notes[1].Has(7) || !g.Notes[1].Has(5) {
		t.Error("the wrong marks are back")
	}
}

func TestFillNotesIsOneMove(t *testing.T) {
	g := &game.Game{}
	g.Note(0, 5)
	g.FillNotes()
	g.FillNotes()
	if len(g.History) != 2 {
		t.Fatalf("%d moves, want 2", len(g.History))
	}
	g.Undo()
	if g.Notes[0] != models.DigitsOf(5) || g.Notes[1] != 0 {
		t.Error("undo does not bring back the earlier notes")
	}
}
