package models

// Grid is a board and the digits each empty cell may still hold.
type Grid struct {
	Board      Board
	Candidates [Cells]Digits
}

// NewGrid has the candidates the board's digits leave open.
func NewGrid(b Board) *Grid {
	g := &Grid{Board: b}
	for c := range Cell(Cells) {
		if b[c] == Empty {
			g.Candidates[c] = b.Candidates(c)
		}
	}
	return g
}

// Place puts a digit in a cell and rules it out for the cell's peers.
func (g *Grid) Place(c Cell, d Digit) {
	g.Board[c], g.Candidates[c] = d, 0
	for _, p := range c.Peers() {
		g.Remove(p, DigitsOf(d))
	}
}

// Remove rules digits out for a cell.
func (g *Grid) Remove(c Cell, digits Digits) {
	g.Candidates[c] = g.Candidates[c].Without(digits)
}

// Where is the unit's cells that may hold d.
func (g *Grid) Where(u Unit, d Digit) []Cell {
	var cells []Cell
	for _, c := range u {
		if g.Candidates[c].Has(d) {
			cells = append(cells, c)
		}
	}
	return cells
}
