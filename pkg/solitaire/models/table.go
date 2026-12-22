package models

import (
	"errors"
	"slices"

	"github.com/madschade/nook/pkg/cards"
)

// ErrIllegal is a move the rules don't allow.
var ErrIllegal = errors.New("illegal move")

// Table is where every card is. The top of a pile is its last card.
type Table struct {
	Draw         DrawCount
	Stock, Waste []cards.Card
	// Foundations is how many cards of each suit are up, from the ace.
	Foundations [cards.Suits]cards.Rank
	Columns     [Columns]Stack
}

// Stack is a column's cards, face down and then face up.
type Stack struct {
	Down, Up []cards.Card
}

// Deal lays out a deck.
func Deal(deck cards.Deck, draw DrawCount) *Table {
	t := &Table{Draw: draw}
	left := deck[:]
	for i := range t.Columns {
		t.Columns[i] = Stack{Down: slices.Clone(left[:i]), Up: slices.Clone(left[i : i+1])}
		left = left[i+1:]
	}
	t.Stock = slices.Clone(left)
	return t
}

// Clone is a separate copy.
func (t *Table) Clone() *Table {
	c := *t
	all := make([]cards.Card, 0, len(cards.Deck{}))
	own := func(s []cards.Card) []cards.Card {
		start := len(all)
		all = append(all, s...)
		return all[start:len(all):len(all)]
	}
	c.Stock, c.Waste = own(t.Stock), own(t.Waste)
	for i, s := range t.Columns {
		c.Columns[i] = Stack{Down: own(s.Down), Up: own(s.Up)}
	}
	return &c
}

// Won reports whether every card is on the foundations.
func (t *Table) Won() bool {
	return !slices.ContainsFunc(t.Foundations[:], func(top cards.Rank) bool { return top != cards.King })
}

// FaceDown is how many cards in the columns are face down.
func (t *Table) FaceDown() int {
	n := 0
	for _, s := range t.Columns {
		n += len(s.Down)
	}
	return n
}

// Top is the count cards on top of a pile that can move together, or false.
func (t *Table) Top(p Pile, count int) ([]cards.Card, bool) {
	switch {
	case count < 1:
		return nil, false
	case p == Waste && count == 1 && len(t.Waste) > 0:
		return t.Waste[len(t.Waste)-1:], true
	case p.IsFoundation() && count == 1:
		suit := cards.Suit(p - FirstFoundation)
		if top := t.Foundations[suit]; top > 0 {
			return []cards.Card{cards.Of(top, suit)}, true
		}
	case p.IsColumn():
		if up := t.Columns[p-FirstColumn].Up; count <= len(up) {
			return up[len(up)-count:], true
		}
	}
	return nil, false
}

// Legal reports whether the rules allow a move.
func (t *Table) Legal(m Move) bool {
	if m == Draw {
		return len(t.Stock)+len(t.Waste) > 0
	}
	moving, ok := t.Top(m.From, m.Count)
	if !ok || m.From == m.To {
		return false
	}
	c := moving[0]
	switch {
	case m.To.IsFoundation():
		return m.Count == 1 && m.To == Foundation(c.Suit()) && c.Rank() == t.Foundations[c.Suit()]+1
	case m.To.IsColumn():
		up := t.Columns[m.To-FirstColumn].Up
		if len(up) == 0 {
			return c.Rank() == cards.King
		}
		on := up[len(up)-1]
		return on.Suit().Red() != c.Suit().Red() && on.Rank() == c.Rank()+1
	}
	return false
}

// Apply makes a move, and turns up a column's next card when its face-up
// cards are gone.
func (t *Table) Apply(m Move) error {
	if !t.Legal(m) {
		return ErrIllegal
	}
	if m == Draw {
		t.draw()
		return nil
	}
	moving, _ := t.Top(m.From, m.Count)
	moving = slices.Clone(moving)
	switch {
	case m.From == Waste:
		t.Waste = t.Waste[:len(t.Waste)-1]
	case m.From.IsFoundation():
		t.Foundations[m.From-FirstFoundation]--
	default:
		s := &t.Columns[m.From-FirstColumn]
		s.Up = s.Up[:len(s.Up)-m.Count]
		if last := len(s.Down) - 1; len(s.Up) == 0 && last >= 0 {
			s.Up = []cards.Card{s.Down[last]}
			s.Down = s.Down[:last]
		}
	}
	if m.To.IsFoundation() {
		t.Foundations[m.To-FirstFoundation]++
		return nil
	}
	s := &t.Columns[m.To-FirstColumn]
	s.Up = slices.Concat(s.Up, moving)
	return nil
}

func (t *Table) draw() {
	if len(t.Stock) == 0 {
		t.Stock, t.Waste = t.Waste, nil
		slices.Reverse(t.Stock)
		return
	}
	left := max(len(t.Stock)-int(t.Draw), 0)
	drawn := slices.Clone(t.Stock[left:])
	slices.Reverse(drawn)
	t.Stock, t.Waste = t.Stock[:left], slices.Concat(t.Waste, drawn)
}
