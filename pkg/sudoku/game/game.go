// Package game is a sudoku being played.
package game

import (
	"math/rand/v2"
	"time"

	"github.com/madschade/nook/pkg/clock"
	"github.com/madschade/nook/pkg/sudoku/generator"
	"github.com/madschade/nook/pkg/sudoku/models"
)

// Game is a puzzle and the player's moves on it. Its fields are the saved form.
type Game struct {
	Level   models.Level
	Puzzle  models.Board
	Board   models.Board
	Notes   [models.Cells]models.Digits
	History []Move
	clock.Clock
}

// Move is what each cell it changed held before.
type Move []Before

// Before is what a cell held before a move.
type Before struct {
	Cell  models.Cell
	Digit models.Digit
	Notes models.Digits
}

// New starts a freshly generated puzzle.
func New(r *rand.Rand, level models.Level) *Game {
	puzzle := generator.ForLevel(level).Generate(r)
	return &Game{Level: level, Puzzle: puzzle, Board: puzzle}
}

// Resume starts the clock, unless the game is solved.
func (g *Game) Resume(now time.Time) {
	if !g.Board.Solved() {
		g.Clock.Resume(now)
	}
}

// Given reports whether a cell is part of the puzzle, and so fixed.
func (g *Game) Given(c models.Cell) bool { return g.Puzzle[c] != models.Empty }

// Left is how many of a digit are still to be placed.
func (g *Game) Left(d models.Digit) int { return max(9-g.Board.Count(d), 0) }

func (g *Game) before(c models.Cell) Before {
	return Before{Cell: c, Digit: g.Board[c], Notes: g.Notes[c]}
}

// Enter puts a digit in a cell. Entering the digit already there clears it.
func (g *Game) Enter(c models.Cell, d models.Digit, auto models.AutoNotes) {
	if g.Board[c] == d {
		g.Erase(c, auto)
		return
	}
	if !g.Given(c) {
		g.set(c, d, auto)
	}
}

// Note toggles a pencil mark in an empty cell.
func (g *Game) Note(c models.Cell, d models.Digit) {
	if g.Board[c] != models.Empty {
		return
	}
	g.History = append(g.History, Move{g.before(c)})
	g.Notes[c] = g.Notes[c].Toggle(d)
}

// Erase clears a cell's digit and notes.
func (g *Game) Erase(c models.Cell, auto models.AutoNotes) {
	if !g.Given(c) && (g.Board[c] != models.Empty || g.Notes[c] != 0) {
		g.set(c, models.Empty, auto)
	}
}

func (g *Game) set(c models.Cell, d models.Digit, auto models.AutoNotes) {
	old := g.Board[c]
	freed := auto == models.NotesFull && old != models.Empty
	move := Move{g.before(c)}
	g.Board[c], g.Notes[c] = d, 0
	if freed && d == models.Empty {
		g.Notes[c] = g.Board.Candidates(c)
	}
	for _, p := range c.Peers() {
		if g.Board[p] != models.Empty {
			continue
		}
		notes := g.Notes[p]
		if auto != models.NotesManual && d != models.Empty {
			notes = notes.Without(models.DigitsOf(d))
		}
		if freed && g.Board.Candidates(p).Has(old) {
			notes = notes.With(models.DigitsOf(old))
		}
		if notes != g.Notes[p] {
			move = append(move, g.before(p))
			g.Notes[p] = notes
		}
	}
	g.History = append(g.History, move)
}

// FillNotes pencils in every candidate, in place of the notes there.
func (g *Game) FillNotes() {
	var move Move
	for c := range models.Cell(models.Cells) {
		if g.Board[c] != models.Empty {
			continue
		}
		if notes := g.Board.Candidates(c); notes != g.Notes[c] {
			move = append(move, g.before(c))
			g.Notes[c] = notes
		}
	}
	if len(move) > 0 {
		g.History = append(g.History, move)
	}
}

// Undo takes back the last move, if there is one.
func (g *Game) Undo() {
	if len(g.History) == 0 {
		return
	}
	last := len(g.History) - 1
	for _, b := range g.History[last] {
		g.Board[b.Cell], g.Notes[b.Cell] = b.Digit, b.Notes
	}
	g.History = g.History[:last]
}
