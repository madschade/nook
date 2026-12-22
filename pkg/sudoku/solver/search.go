package solver

import (
	"math/rand/v2"

	"github.com/madschade/nook/pkg/sudoku/models"
)

// CountSolutions counts the ways to complete a board, up to limit.
func CountSolutions(b models.Board, limit int) int {
	for c := range models.Cell(models.Cells) {
		if b.Conflict(c) {
			return 0
		}
	}
	n := 0
	search(&b, inOrder, func(models.Board) bool {
		n++
		return n < limit
	})
	return n
}

// Solution is the first way found to complete a board, or false if there is none.
func Solution(b models.Board) (models.Board, bool) {
	var solution models.Board
	none := search(&b, inOrder, func(found models.Board) bool {
		solution = found
		return false
	})
	return solution, !none
}

func inOrder() []int { return []int{0, 1, 2, 3, 4, 5, 6, 7, 8} }

// RandomSolution is a full board.
func RandomSolution(r *rand.Rand) models.Board {
	var empty, full models.Board
	search(&empty, func() []int { return r.Perm(9) }, func(b models.Board) bool {
		full = b
		return false
	})
	return full
}

// search visits solutions until visit returns false. order is the order to
// try digits in, less one.
func search(b *models.Board, order func() []int, visit func(models.Board) bool) bool {
	best, options := models.Cell(-1), models.Digits(0)
	for c := range models.Cell(models.Cells) {
		if b[c] != models.Empty {
			continue
		}
		if left := b.Candidates(c); best < 0 || left.Count() < options.Count() {
			best, options = c, left
		}
	}
	if best < 0 {
		return visit(*b)
	}
	defer func() { b[best] = models.Empty }()
	for _, i := range order() {
		d := models.Digit(i + 1)
		if !options.Has(d) {
			continue
		}
		b[best] = d
		if !search(b, order, visit) {
			return false
		}
	}
	return true
}
