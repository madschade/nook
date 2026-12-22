// Package models is the types every solitaire package shares.
package models

import "github.com/madschade/nook/pkg/cards"

// Pile is a place on the table that holds cards.
type Pile int

// The piles: four foundations from FirstFoundation in suit order, and seven
// columns from FirstColumn.
const (
	Stock Pile = iota
	Waste
	FirstFoundation
	FirstColumn = FirstFoundation + cards.Suits
	Piles       = FirstColumn + Columns
)

// Columns is how many columns there are.
const Columns = 7

// Foundation is the pile a suit builds up on.
func Foundation(s cards.Suit) Pile { return FirstFoundation + Pile(s) }

// Column is the pile of a column, from 0.
func Column(i int) Pile { return FirstColumn + Pile(i) }

// IsFoundation reports whether the pile is a foundation.
func (p Pile) IsFoundation() bool { return p >= FirstFoundation && p < FirstColumn }

// IsColumn reports whether the pile is a column.
func (p Pile) IsColumn() bool { return p >= FirstColumn && p < Piles }

// Move takes Count cards from the top of one pile to another. From Stock to
// Waste it is a draw, or turns the waste over when the stock is empty.
type Move struct {
	From, To Pile
	Count    int
}

// Draw is the move that turns up cards from the stock.
var Draw = Move{From: Stock, To: Waste}

// DrawCount is how many cards a draw turns up.
type DrawCount int

// The two ways to play.
const (
	DrawOne   DrawCount = 1
	DrawThree DrawCount = 3
)

// Options is how a player likes to play.
type Options struct {
	Draw DrawCount
	// WinnableOnly deals only games known to have a way to win.
	WinnableOnly bool
}

// DefaultOptions is the options of a new player.
func DefaultOptions() Options { return Options{Draw: DrawOne, WinnableOnly: true} }
