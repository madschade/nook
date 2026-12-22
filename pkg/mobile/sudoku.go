// Package mobile is what the iPhone app calls, in the types gomobile can bind.
package mobile

import (
	"github.com/madschade/nook/pkg/save"
	"github.com/madschade/nook/pkg/sudoku/models"
	"github.com/madschade/nook/pkg/sudoku/session"
)

// Sudoku is a session. Levels are 0 for easy, 1 medium and 2 hard.
type Sudoku struct {
	session *session.Session
}

// NewSudoku keeps its session in dir.
func NewSudoku(dir string) *Sudoku { return &Sudoku{session: session.New(save.Dir(dir))} }

// Load opens the saved session, if there is one.
func (s *Sudoku) Load() error { return s.session.Load() }

// Start replaces the game with a new one.
func (s *Sudoku) Start(level int) error { return s.session.Start(models.Level(level)) }

// Started reports whether there is a game.
func (s *Sudoku) Started() bool { return s.session.Started() }

// Solved reports whether the game is won.
func (s *Sudoku) Solved() bool { return s.session.Game().Board.Solved() }

// Level is the game's level.
func (s *Sudoku) Level() int { return int(s.session.Game().Level) }

// Digit is a cell's digit, 0 if empty.
func (s *Sudoku) Digit(cell int) int { return int(s.session.Game().Board[cell]) }

// Given reports whether a cell is part of the puzzle.
func (s *Sudoku) Given(cell int) bool { return s.session.Game().Given(models.Cell(cell)) }

// Flagged reports whether a cell's digit shows as wrong.
func (s *Sudoku) Flagged(cell int) bool { return s.session.Flagged(models.Cell(cell)) }

// Noted reports whether a cell has a pencil mark for a digit.
func (s *Sudoku) Noted(cell, digit int) bool {
	return s.session.Game().Notes[cell].Has(models.Digit(digit))
}

// Left is how many of a digit are still to be placed.
func (s *Sudoku) Left(digit int) int { return s.session.Game().Left(models.Digit(digit)) }

// CanUndo reports whether there is a move to take back.
func (s *Sudoku) CanUndo() bool { return len(s.session.Game().History) > 0 }

// Enter puts a digit in a cell, or clears it if already there.
func (s *Sudoku) Enter(cell, digit int) error {
	return s.session.Enter(models.Cell(cell), models.Digit(digit))
}

// Note toggles a pencil mark.
func (s *Sudoku) Note(cell, digit int) error {
	return s.session.Note(models.Cell(cell), models.Digit(digit))
}

// Erase clears a cell.
func (s *Sudoku) Erase(cell int) error { return s.session.Erase(models.Cell(cell)) }

// Undo takes back the last move.
func (s *Sudoku) Undo() error { return s.session.Undo() }

// Resume starts the clock.
func (s *Sudoku) Resume() { s.session.Resume() }

// Pause stops the clock.
func (s *Sudoku) Pause() error { return s.session.Pause() }

// Seconds is how long the game has been played.
func (s *Sudoku) Seconds() int { return int(s.session.Time().Seconds()) }

// Place is where the game just solved ranks among its level's best times,
// from 1, or 0 if it doesn't.
func (s *Sudoku) Place() int { return s.session.Place() }

// Scores is how many best times a level has.
func (s *Sudoku) Scores(level int) int { return len(s.session.Scores(models.Level(level))) }

// ScoreSeconds is a level's best time at an index, fastest first.
func (s *Sudoku) ScoreSeconds(level, index int) int {
	return int(s.session.Scores(models.Level(level))[index].Time.Seconds())
}

// ScoreDate is when that time was set, in Unix seconds.
func (s *Sudoku) ScoreDate(level, index int) int64 {
	return s.session.Scores(models.Level(level))[index].At.Unix()
}

// AutoNotes is 0 for manual, 1 for removing notes and 2 for full.
func (s *Sudoku) AutoNotes() int { return int(s.session.Options().AutoNotes) }

// CheckMistakes reports whether digits are checked against the solution.
func (s *Sudoku) CheckMistakes() bool { return s.session.Options().CheckMistakes }

// HighlightNotes reports whether notes of the selected digit stand out.
func (s *Sudoku) HighlightNotes() bool { return s.session.Options().HighlightNotes }

// DigitFirst reports whether the player picks a digit before a cell.
func (s *Sudoku) DigitFirst() bool { return s.session.Options().DigitFirst }

// SetOptions changes every option.
func (s *Sudoku) SetOptions(autoNotes int, checkMistakes, highlightNotes, digitFirst bool) error {
	return s.session.SetOptions(models.Options{
		AutoNotes:      models.AutoNotes(autoNotes),
		CheckMistakes:  checkMistakes,
		HighlightNotes: highlightNotes,
		DigitFirst:     digitFirst,
	})
}
