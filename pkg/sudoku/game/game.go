// Package game is a sudoku being played.
package game

import (
	"math/rand/v2"
	"time"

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
	// Time is how long the clock has run.
	Time time.Duration

	running time.Time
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

// Given reports whether a cell is part of the puzzle, and so fixed.
func (g *Game) Given(c models.Cell) bool { return g.Puzzle[c] != models.Empty }

// Left is how many of a digit are still to be placed.
func (g *Game) Left(d models.Digit) int { return max(9-g.Board.Count(d), 0) }

func (g *Game) before(c models.Cell) Before {
	return Before{Cell: c, Digit: g.Board[c], Notes: g.Notes[c]}
}

// Enter puts a digit in a cell and rubs out the notes it rules out. Entering
// the digit already there clears it.
func (g *Game) Enter(c models.Cell, d models.Digit) {
	if g.Given(c) {
		return
	}
	if g.Board[c] == d {
		g.Erase(c)
		return
	}
	move := Move{g.before(c)}
	g.Board[c], g.Notes[c] = d, 0
	for _, p := range c.Peers() {
		if g.Notes[p].Has(d) {
			move = append(move, g.before(p))
			g.Notes[p] = g.Notes[p].Toggle(d)
		}
	}
	g.History = append(g.History, move)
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
func (g *Game) Erase(c models.Cell) {
	if g.Given(c) || g.Board[c] == models.Empty && g.Notes[c] == 0 {
		return
	}
	g.History = append(g.History, Move{g.before(c)})
	g.Board[c], g.Notes[c] = models.Empty, 0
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
