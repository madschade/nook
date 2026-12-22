// Package game is a solitaire being played.
package game

import (
	"errors"
	"slices"
	"time"

	"github.com/madschade/nook/pkg/cards"
	"github.com/madschade/nook/pkg/clock"
	"github.com/madschade/nook/pkg/solitaire/models"
)

// Game is a deal and the moves made on it, which are its saved form.
type Game struct {
	Deck  cards.Deck
	Draw  models.DrawCount
	Moves []models.Move
	clock.Clock

	table *models.Table
}

// New deals a deck.
func New(deck cards.Deck, draw models.DrawCount) *Game {
	return &Game{Deck: deck, Draw: draw, table: models.Deal(deck, draw)}
}

// Replay sets the table of a game read from its saved form.
func (g *Game) Replay() error {
	if !g.Deck.Whole() || g.Draw < 1 {
		return errors.New("not a whole deck")
	}
	table := models.Deal(g.Deck, g.Draw)
	for _, m := range g.Moves {
		if err := table.Apply(m); err != nil {
			return err
		}
	}
	g.table = table
	return nil
}

// Table is where the cards are, for reading.
func (g *Game) Table() *models.Table { return g.table }

// Resume starts the clock, unless the game is won.
func (g *Game) Resume(now time.Time) {
	if !g.table.Won() {
		g.Clock.Resume(now)
	}
}

// Move makes a move.
func (g *Game) Move(m models.Move) error {
	if err := g.table.Apply(m); err != nil {
		return err
	}
	g.Moves = append(g.Moves, m)
	return nil
}

// Undo takes back the last move, if there is one.
func (g *Game) Undo() error {
	if len(g.Moves) == 0 {
		return nil
	}
	g.Moves = g.Moves[:len(g.Moves)-1]
	return g.Replay()
}

// Restart takes back every move. The clock keeps its time.
func (g *Game) Restart() error {
	g.Moves = nil
	return g.Replay()
}

// Target is where the top count cards of a pile best go: a foundation, then a
// column with cards, then an empty one. It is false if nowhere is useful.
func (g *Game) Target(from models.Pile, count int) (models.Pile, bool) {
	moving, ok := g.table.Top(from, count)
	if !ok || from.IsFoundation() {
		return 0, false
	}
	to := []models.Pile{models.Foundation(moving[0].Suit())}
	var empty []models.Pile
	for i, s := range g.table.Columns {
		if len(s.Up) > 0 {
			to = append(to, models.Column(i))
		} else {
			empty = append(empty, models.Column(i))
		}
	}
	whole := false
	if from.IsColumn() {
		s := g.table.Columns[from-models.FirstColumn]
		whole = len(s.Down) == 0 && len(s.Up) == count
	}
	if !whole {
		to = append(to, empty...)
	}
	i := slices.IndexFunc(to, func(p models.Pile) bool {
		return g.table.Legal(models.Move{From: from, To: p, Count: count})
	})
	if i < 0 {
		return 0, false
	}
	return to[i], true
}

// CanFinish reports whether only moves to the foundations are left.
func (g *Game) CanFinish() bool {
	t := g.table
	return !t.Won() && len(t.Stock)+len(t.Waste)+t.FaceDown() == 0
}

// Finish moves every card to the foundations, if CanFinish.
func (g *Game) Finish() error {
	for g.CanFinish() {
		for i := range models.Columns {
			from := models.Column(i)
			top, ok := g.table.Top(from, 1)
			if !ok {
				continue
			}
			m := models.Move{From: from, To: models.Foundation(top[0].Suit()), Count: 1}
			if !g.table.Legal(m) {
				continue
			}
			if err := g.Move(m); err != nil {
				return err
			}
		}
	}
	return nil
}
