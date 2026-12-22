// Package solver finds ways to win solitaire, seeing every card.
package solver

import (
	"bytes"
	"container/heap"
	"slices"

	"github.com/madschade/nook/pkg/cards"
	"github.com/madschade/nook/pkg/solitaire/models"
)

// Solve looks for moves that win from a table, trying up to limit positions.
// False means none were found, not that there are none.
func Solve(t *models.Table, limit int) ([]models.Move, bool) {
	open := &queue{{table: t}}
	seen := map[string]bool{key(t): true}
	for tried := 0; open.Len() > 0 && tried < limit; tried++ {
		n := heap.Pop(open).(*node)
		if n.table.Won() {
			return n.path(), true
		}
		for _, moves := range plays(n.table) {
			next := n.table.Clone()
			for _, m := range moves {
				if next.Apply(m) != nil {
					panic("solver: illegal move")
				}
			}
			k := key(next)
			if seen[k] {
				continue
			}
			seen[k] = true
			child := &node{table: next, parent: n, moves: moves, depth: n.depth + 1}
			child.worth = worth(next) - child.depth
			heap.Push(open, child)
		}
	}
	return nil, false
}

type node struct {
	table        *models.Table
	parent       *node
	moves        []models.Move
	depth, worth int
}

func (n *node) path() []models.Move {
	var parts [][]models.Move
	for ; n != nil; n = n.parent {
		parts = append(parts, n.moves)
	}
	slices.Reverse(parts)
	return slices.Concat(parts...)
}

func worth(t *models.Table) int {
	w := -12 * t.FaceDown()
	for _, top := range t.Foundations {
		w += 5 * int(top)
	}
	return w
}

// plays is the moves worth trying, each after the draws that reach it.
func plays(t *models.Table) [][]models.Move {
	var all [][]models.Move
	try := func(t *models.Table, before []models.Move, m models.Move) {
		if t.Legal(m) {
			all = append(all, append(slices.Clone(before), m))
		}
	}
	for i, s := range t.Columns {
		from := models.Column(i)
		for count := 1; count <= len(s.Up); count++ {
			card := s.Up[len(s.Up)-count]
			if count == 1 {
				try(t, nil, models.Move{From: from, To: models.Foundation(card.Suit()), Count: 1})
			}
			whole := count == len(s.Up)
			if !whole {
				under := s.Up[len(s.Up)-count-1]
				if under.Rank() != t.Foundations[under.Suit()]+1 {
					continue
				}
			}
			for j, other := range t.Columns {
				if whole && len(s.Down) == 0 && len(other.Up) == 0 {
					continue
				}
				try(t, nil, models.Move{From: from, To: models.Column(j), Count: count})
			}
		}
	}

	var draws []models.Move
	var seen [len(cards.Deck{})]bool
	for u, turns := t.Clone(), 2*(len(t.Stock)+len(t.Waste))/int(t.Draw)+4; turns > 0; turns-- {
		if top, ok := u.Top(models.Waste, 1); ok && !seen[top[0]] {
			seen[top[0]] = true
			try(u, draws, models.Move{From: models.Waste, To: models.Foundation(top[0].Suit()), Count: 1})
			for j := range t.Columns {
				try(u, draws, models.Move{From: models.Waste, To: models.Column(j), Count: 1})
			}
		}
		if u.Apply(models.Draw) != nil {
			break
		}
		draws = append(draws, models.Draw)
	}
	return all
}

// separator is no card.
const separator = 0xFF

// key is the same for tables that differ only in the order of their columns.
func key(t *models.Table) string {
	columns := make([][]byte, 0, models.Columns)
	for _, s := range t.Columns {
		c := make([]byte, 0, len(s.Down)+len(s.Up)+1)
		for _, card := range s.Down {
			c = append(c, byte(card))
		}
		c = append(c, separator)
		for _, card := range s.Up {
			c = append(c, byte(card))
		}
		columns = append(columns, c)
	}
	slices.SortFunc(columns, bytes.Compare)
	k := bytes.Join(columns, []byte{separator})
	k = append(k, separator)
	for _, card := range t.Waste {
		k = append(k, byte(card))
	}
	// Drawing one at a time reaches every card from anywhere in the stock.
	if t.Draw != models.DrawOne {
		k = append(k, separator)
	}
	for _, card := range slices.Backward(t.Stock) {
		k = append(k, byte(card))
	}
	return string(k)
}

type queue []*node

func (q queue) Len() int           { return len(q) }
func (q queue) Less(i, j int) bool { return q[i].worth > q[j].worth }
func (q queue) Swap(i, j int)      { q[i], q[j] = q[j], q[i] }
func (q *queue) Push(n any)        { *q = append(*q, n.(*node)) }
func (q *queue) Pop() any {
	last := len(*q) - 1
	n := (*q)[last]
	*q = (*q)[:last]
	return n
}
