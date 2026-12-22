package models

import (
	"fmt"
	"strings"
)

// Board is the digit in each cell.
type Board [Cells]Digit

// ParseBoard reads 81 characters, row by row, with 0 or . for an empty cell.
func ParseBoard(s string) (Board, error) {
	var b Board
	if len(s) != Cells {
		return b, fmt.Errorf("a board is %d characters, not %d", Cells, len(s))
	}
	for i := range Cells {
		switch c := s[i]; {
		case c == '.':
		case c >= '0' && c <= '9':
			b[i] = Digit(c - '0')
		default:
			return b, fmt.Errorf("cell %d is %q, not a digit", i, c)
		}
	}
	return b, nil
}

func (b Board) String() string {
	var s strings.Builder
	for _, d := range b {
		s.WriteByte('0' + byte(d))
	}
	return s.String()
}

// MarshalText is the form ParseBoard reads.
func (b Board) MarshalText() ([]byte, error) { return []byte(b.String()), nil }

// UnmarshalText is ParseBoard.
func (b *Board) UnmarshalText(text []byte) error {
	parsed, err := ParseBoard(string(text))
	if err != nil {
		return err
	}
	*b = parsed
	return nil
}

// Filled is how many cells have a digit.
func (b *Board) Filled() int { return Cells - b.Count(Empty) }

// Count is how many cells hold d.
func (b *Board) Count(d Digit) int {
	n := 0
	for _, held := range b {
		if held == d {
			n++
		}
	}
	return n
}

// Candidates is the digits a cell's peers leave open to it.
func (b *Board) Candidates(c Cell) Digits {
	left := AllDigits
	for _, p := range c.Peers() {
		left = left.Without(DigitsOf(b[p]))
	}
	return left
}

// Conflict reports whether a cell's digit repeats in its row, column or box.
func (b *Board) Conflict(c Cell) bool {
	return b[c] != Empty && !b.Candidates(c).Has(b[c])
}

// Solved reports whether every cell is filled with no conflicts.
func (b *Board) Solved() bool {
	for c := range Cell(Cells) {
		if b[c] == Empty || b.Conflict(c) {
			return false
		}
	}
	return true
}
