// Package mobile is what the iPhone app calls, in the types gomobile can bind.
package mobile

import (
	"errors"
	"math/rand/v2"
	"time"

	"github.com/madschade/nook/pkg/save"
	"github.com/madschade/nook/pkg/sudoku/game"
	"github.com/madschade/nook/pkg/sudoku/models"
	"github.com/madschade/nook/pkg/sudoku/scores"
)

// Sudoku is the saved sudoku game and best times; each change is written to disk.
type Sudoku struct {
	dir    save.Dir
	game   *game.Game
	scores scores.Scores
	place  int
}

// NewSudoku keeps its game in dir.
func NewSudoku(dir string) *Sudoku {
	return &Sudoku{dir: save.Dir(dir), game: &game.Game{}, scores: scores.Scores{}}
}

// Load opens the saved game and best times, if there are any. Either loads
// when the other is damaged.
func (s *Sudoku) Load() error {
	saved, best := &game.Game{}, scores.Scores{}
	_, gameErr := s.dir.Read("sudoku", saved)
	if gameErr == nil {
		s.game = saved
	}
	_, scoresErr := s.dir.Read("sudoku-scores", &best)
	if scoresErr == nil {
		s.scores = best
	}
	return errors.Join(gameErr, scoresErr)
}

func (s *Sudoku) save() error {
	s.game.Tick(time.Now())
	return s.dir.Write("sudoku", s.game)
}

// change makes a move in an unsolved game, and records the time if it solves it.
func (s *Sudoku) change(move func()) error {
	if s.Solved() {
		return nil
	}
	move()
	if !s.Solved() {
		return s.save()
	}
	now := time.Now()
	s.game.Pause(now)
	s.place = s.scores.Add(s.game.Level, scores.Score{Time: s.game.Time, At: now})
	return errors.Join(s.dir.Write("sudoku-scores", s.scores), s.save())
}

// Start replaces the game with a new one: level 0 is easy, 1 medium, 2 hard.
func (s *Sudoku) Start(level int) error {
	r := rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))
	s.game = game.New(r, min(max(models.Level(level), models.Easy), models.Hard))
	s.place = 0
	s.game.Resume(time.Now())
	return s.save()
}

// Started reports whether there is a game.
func (s *Sudoku) Started() bool { return s.game.Puzzle.Filled() > 0 }

// Solved reports whether the game is won.
func (s *Sudoku) Solved() bool { return s.game.Board.Solved() }

// Digit is a cell's digit, 0 if empty.
func (s *Sudoku) Digit(cell int) int { return int(s.game.Board[cell]) }

// Given reports whether a cell is part of the puzzle.
func (s *Sudoku) Given(cell int) bool { return s.game.Given(models.Cell(cell)) }

// Conflict reports whether a cell's digit repeats in its row, column or box.
func (s *Sudoku) Conflict(cell int) bool { return s.game.Board.Conflict(models.Cell(cell)) }

// Noted reports whether a cell has a pencil mark for a digit.
func (s *Sudoku) Noted(cell, digit int) bool { return s.game.Notes[cell].Has(models.Digit(digit)) }

// Left is how many of a digit are still to be placed.
func (s *Sudoku) Left(digit int) int { return s.game.Left(models.Digit(digit)) }

// CanUndo reports whether there is a move to take back.
func (s *Sudoku) CanUndo() bool { return len(s.game.History) > 0 }

// Enter puts a digit in a cell, or clears it if already there.
func (s *Sudoku) Enter(cell, digit int) error {
	return s.change(func() { s.game.Enter(models.Cell(cell), models.Digit(digit)) })
}

// Note toggles a pencil mark.
func (s *Sudoku) Note(cell, digit int) error {
	return s.change(func() { s.game.Note(models.Cell(cell), models.Digit(digit)) })
}

// Erase clears a cell.
func (s *Sudoku) Erase(cell int) error {
	return s.change(func() { s.game.Erase(models.Cell(cell)) })
}

// Undo takes back the last move.
func (s *Sudoku) Undo() error {
	return s.change(s.game.Undo)
}

// Resume starts the clock, if there is a game to play.
func (s *Sudoku) Resume() {
	if s.Started() {
		s.game.Resume(time.Now())
	}
}

// Pause stops the clock.
func (s *Sudoku) Pause() error {
	if !s.Started() {
		return nil
	}
	s.game.Pause(time.Now())
	return s.save()
}

// Seconds is how long the game has been played.
func (s *Sudoku) Seconds() int {
	s.game.Tick(time.Now())
	return int(s.game.Time.Seconds())
}

// Level is the game's level.
func (s *Sudoku) Level() int { return int(s.game.Level) }

// Place is where the game just solved ranks among its level's best times,
// from 1, or 0 if it doesn't.
func (s *Sudoku) Place() int { return s.place }

// Scores is how many best times a level has.
func (s *Sudoku) Scores(level int) int { return len(s.scores[models.Level(level)]) }

// ScoreSeconds is a level's best time at an index, fastest first.
func (s *Sudoku) ScoreSeconds(level, index int) int {
	return int(s.scores[models.Level(level)][index].Time.Seconds())
}

// ScoreDate is when that time was set, in Unix seconds.
func (s *Sudoku) ScoreDate(level, index int) int64 {
	return s.scores[models.Level(level)][index].At.Unix()
}
