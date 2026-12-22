// Package models is the types every sudoku package shares.
package models

import "slices"

// Cells is how many cells a board has.
const Cells = 81

// Cell is a position on the board, numbered row by row from the top left.
type Cell int

// Row is the cell's row, from 0.
func (c Cell) Row() int { return int(c) / 9 }

// Column is the cell's column, from 0.
func (c Cell) Column() int { return int(c) % 9 }

// Box is the cell's 3×3 box, from 0, row by row.
func (c Cell) Box() int { return c.Row()/3*3 + c.Column()/3 }

// Peers is the 20 other cells in the cell's row, column and box.
func (c Cell) Peers() []Cell { return peers[c] }

// Unit is nine cells that hold each digit once: a row, a column or a box.
type Unit [9]Cell

// Units is the 27 units: rows, then columns, then boxes.
func Units() []Unit { return units[:] }

// Contains reports whether every one of cells is in the unit.
func (u Unit) Contains(cells ...Cell) bool {
	return !slices.ContainsFunc(cells, func(c Cell) bool { return !slices.Contains(u[:], c) })
}

var (
	units [27]Unit
	peers [Cells][]Cell
)

func init() {
	var size [27]int
	for c := range Cell(Cells) {
		for _, unit := range []int{c.Row(), 9 + c.Column(), 18 + c.Box()} {
			units[unit][size[unit]] = c
			size[unit]++
		}
		for p := range Cell(Cells) {
			if p != c && (p.Row() == c.Row() || p.Column() == c.Column() || p.Box() == c.Box()) {
				peers[c] = append(peers[c], p)
			}
		}
	}
}
