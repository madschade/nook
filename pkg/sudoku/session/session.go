// Package session is a player's current sudoku and best times, kept on disk.
package session

import (
	"errors"
	"math/rand/v2"
	"time"

	"github.com/madschade/nook/pkg/save"
	"github.com/madschade/nook/pkg/scores"
	"github.com/madschade/nook/pkg/sudoku/game"
	"github.com/madschade/nook/pkg/sudoku/models"
	"github.com/madschade/nook/pkg/sudoku/solver"
)

const (
	gameFile    = "sudoku"
	scoresFile  = "sudoku-scores"
	optionsFile = "sudoku-options"
)

// Session writes each change to disk.
type Session struct {
	dir      save.Dir
	options  models.Options
	game     *game.Game
	solution models.Board
	scores   scores.Scores[models.Level]
	place    int
}

// New has no game and no times until Load or Start.
func New(dir save.Dir) *Session {
	return &Session{
		dir:     dir,
		options: models.DefaultOptions(),
		game:    &game.Game{},
		scores:  scores.Scores[models.Level]{},
	}
}

// Load opens the saved game, best times and options, if there are any. Each
// loads when another is damaged.
func (s *Session) Load() error {
	saved, best, options := &game.Game{}, scores.Scores[models.Level]{}, models.DefaultOptions()
	_, gameErr := s.dir.Read(gameFile, saved)
	if gameErr == nil {
		s.play(saved)
	}
	_, scoresErr := s.dir.Read(scoresFile, &best)
	if scoresErr == nil {
		s.scores = best
	}
	_, optionsErr := s.dir.Read(optionsFile, &options)
	if optionsErr == nil {
		s.options = options
	}
	return errors.Join(gameErr, scoresErr, optionsErr)
}

func (s *Session) play(g *game.Game) {
	s.game, s.place = g, 0
	if s.Started() {
		s.solution, _ = solver.Solution(g.Puzzle)
	}
}

// Start replaces the game with a new one, its clock running.
func (s *Session) Start(level models.Level) error {
	s.play(game.New(rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64())), level))
	if s.options.AutoNotes == models.NotesFull {
		s.game.FillNotes()
		s.game.History = nil
	}
	s.game.Resume(time.Now())
	return s.save()
}

// Game is the current game, for reading.
func (s *Session) Game() *game.Game { return s.game }

// Options is how the player likes to play.
func (s *Session) Options() models.Options { return s.options }

// SetOptions changes the options. Turning on full notes pencils them in.
func (s *Session) SetOptions(options models.Options) error {
	fill := options.AutoNotes == models.NotesFull && s.options.AutoNotes != models.NotesFull
	s.options = options
	err := s.dir.Write(optionsFile, options)
	if fill && s.Started() {
		err = errors.Join(err, s.change(s.game.FillNotes))
	}
	return err
}

// Flagged reports whether a cell's digit shows as wrong: it differs from the
// solution when checking mistakes, or else repeats in its row, column or box.
func (s *Session) Flagged(c models.Cell) bool {
	if s.options.CheckMistakes {
		return s.game.Board[c] != models.Empty && s.game.Board[c] != s.solution[c]
	}
	return s.game.Board.Conflict(c)
}

// Started reports whether there is a game.
func (s *Session) Started() bool { return s.game.Puzzle.Filled() > 0 }

// Time is how long the game has been played.
func (s *Session) Time() time.Duration {
	s.game.Tick(time.Now())
	return s.game.Time
}

// Scores is a level's best times, fastest first.
func (s *Session) Scores(level models.Level) []scores.Score { return s.scores[level] }

// Place is where the game just solved ranks among its level's best times,
// from 1, or 0 if it doesn't.
func (s *Session) Place() int { return s.place }

// Resume starts the clock, if there is a game to play.
func (s *Session) Resume() {
	if s.Started() {
		s.game.Resume(time.Now())
	}
}

// Pause stops the clock.
func (s *Session) Pause() error {
	if !s.Started() {
		return nil
	}
	s.game.Pause(time.Now())
	return s.save()
}

// Enter puts a digit in a cell, or clears it if already there.
func (s *Session) Enter(c models.Cell, d models.Digit) error {
	return s.change(func() { s.game.Enter(c, d, s.options.AutoNotes) })
}

// Note toggles a pencil mark.
func (s *Session) Note(c models.Cell, d models.Digit) error {
	return s.change(func() { s.game.Note(c, d) })
}

// Erase clears a cell.
func (s *Session) Erase(c models.Cell) error {
	return s.change(func() { s.game.Erase(c, s.options.AutoNotes) })
}

// Undo takes back the last move.
func (s *Session) Undo() error { return s.change(s.game.Undo) }

// change makes a move in an unsolved game, and records the time if it solves it.
func (s *Session) change(move func()) error {
	if s.game.Board.Solved() {
		return nil
	}
	move()
	if !s.game.Board.Solved() {
		return s.save()
	}
	now := time.Now()
	s.game.Pause(now)
	s.place = s.scores.Add(s.game.Level, scores.Score{Time: s.game.Time, At: now})
	return errors.Join(s.dir.Write(scoresFile, s.scores), s.save())
}

func (s *Session) save() error {
	s.game.Tick(time.Now())
	return s.dir.Write(gameFile, s.game)
}
