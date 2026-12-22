package game_test

import (
	"math/rand/v2"
	"testing"

	"github.com/madschade/nook/pkg/sudoku/game"
	"github.com/madschade/nook/pkg/sudoku/models"
)

func random(seed uint64) *rand.Rand { return rand.New(rand.NewPCG(seed, 0)) }

func TestGivensAreFixed(t *testing.T) {
	g := game.New(random(1), models.Easy)
	for c := range models.Cell(models.Cells) {
		if g.Given(c) {
			g.Enter(c, g.Board[c]%9+1, models.NotesRemove)
			g.Erase(c, models.NotesRemove)
			g.Note(c, 1)
		}
	}
	if g.Board != g.Puzzle || len(g.History) != 0 {
		t.Error("a given changed")
	}
}

func TestEnterClearsPeerNotesAndUndoRestoresThem(t *testing.T) {
	g := &game.Game{}
	g.Note(0, 5)
	g.Note(1, 5)
	g.Note(80, 5)
	g.Enter(0, 5, models.NotesRemove)
	if g.Board[0] != 5 || g.Notes[0].Has(5) || g.Notes[1].Has(5) || !g.Notes[80].Has(5) {
		t.Fatal("entering a digit leaves the wrong notes")
	}
	g.Undo()
	if g.Board[0] != models.Empty || !g.Notes[0].Has(5) || !g.Notes[1].Has(5) {
		t.Fatal("undo does not restore the notes")
	}
}

func TestEnteringTheSameDigitClearsIt(t *testing.T) {
	g := &game.Game{}
	g.Enter(0, 5, models.NotesRemove)
	g.Enter(0, 5, models.NotesRemove)
	if g.Board[0] != models.Empty || g.Left(5) != 9 {
		t.Error("the digit is still there")
	}
}

func TestUndoEverything(t *testing.T) {
	g := game.New(random(2), models.Hard)
	for c := range models.Cell(models.Cells) {
		g.Note(c, models.Digit(c%9+1))
		g.Enter(c, models.Digit(c%7+1), models.NotesRemove)
	}
	for len(g.History) > 0 {
		g.Undo()
	}
	if g.Board != g.Puzzle || g.Notes != (game.Game{}).Notes {
		t.Error("undoing every move is not the start")
	}
}
