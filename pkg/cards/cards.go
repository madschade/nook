// Package cards is a standard deck.
package cards

import "math/rand/v2"

// Suit is one of four.
type Suit uint8

// The suits.
const (
	Clubs Suit = iota
	Diamonds
	Hearts
	Spades
)

// Suits is how many suits there are.
const Suits = 4

// Red reports whether the suit is diamonds or hearts.
func (s Suit) Red() bool { return s == Diamonds || s == Hearts }

// Rank is 1 for an ace to 13 for a king.
type Rank uint8

// The ends of a suit.
const (
	Ace  Rank = 1
	King Rank = 13
)

// Card is 0 to 51: each suit in turn, ace to king.
type Card uint8

// Of is the card with a rank and suit.
func Of(r Rank, s Suit) Card { return Card(uint8(s)*uint8(King) + uint8(r-Ace)) }

// Suit is the card's suit.
func (c Card) Suit() Suit { return Suit(uint8(c) / uint8(King)) }

// Rank is the card's rank.
func (c Card) Rank() Rank { return Rank(uint8(c)%uint8(King)) + Ace }

// Deck is every card, in some order.
type Deck [52]Card

// Shuffled is a deck in random order.
func Shuffled(r *rand.Rand) Deck {
	var d Deck
	for i, c := range r.Perm(len(d)) {
		d[i] = Card(c)
	}
	return d
}

// Whole reports whether the deck has every card once.
func (d Deck) Whole() bool {
	var seen [len(d)]bool
	for _, c := range d {
		if int(c) >= len(d) || seen[c] {
			return false
		}
		seen[c] = true
	}
	return true
}
