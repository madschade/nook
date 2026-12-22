// Package session is a player's current solitaire and best times, kept on disk.
package session

import (
	"errors"
	"math/rand/v2"
	"time"

	"github.com/madschade/nook/pkg/cards"
	"github.com/madschade/nook/pkg/save"
	"github.com/madschade/nook/pkg/scores"
	"github.com/madschade/nook/pkg/solitaire/game"
	"github.com/madschade/nook/pkg/solitaire/models"
	"github.com/madschade/nook/pkg/solitaire/solver"
)

const (
	gameFile    = "solitaire"
	scoresFile  = "solitaire-scores"
	optionsFile = "solitaire-options"

	// effort solves about half of all deals, in a few milliseconds each.
	effort = 2000
)

// Session writes each change to disk.
type Session struct {
	dir     save.Dir
	options models.Options
	game    *game.Game
	scores  scores.Scores[models.DrawCount]
	place   int
}

// New has no game and no times until Load or Start.
func New(dir save.Dir) *Session {
	return &Session{
		dir:     dir,
		options: models.DefaultOptions(),
		scores:  scores.Scores[models.DrawCount]{},
	}
}

// Load opens the saved game, best times and options, if there are any. Each
// loads when another is damaged.
func (s *Session) Load() error {
	saved, best, options := &game.Game{}, scores.Scores[models.DrawCount]{}, models.DefaultOptions()
	found, gameErr := s.dir.Read(gameFile, saved)
	if gameErr == nil && found {
		if gameErr = saved.Replay(); gameErr == nil {
			s.game = saved
		}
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

// Start deals a new game, its clock running.
func (s *Session) Start() error {
	r := rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))
	deck := cards.Shuffled(r)
	for s.options.WinnableOnly {
		if _, ok := solver.Solve(models.Deal(deck, s.options.Draw), effort); ok {
			break
		}
		deck = cards.Shuffled(r)
	}
	s.game, s.place = game.New(deck, s.options.Draw), 0
	s.game.Resume(time.Now())
	return s.save()
}

// Started reports whether there is a game.
func (s *Session) Started() bool { return s.game != nil }

// Game is the current game, for reading, or nil.
func (s *Session) Game() *game.Game { return s.game }

// Options is how the player likes to play.
func (s *Session) Options() models.Options { return s.options }

// SetOptions changes the options, from the next deal.
func (s *Session) SetOptions(options models.Options) error {
	s.options = options
	return s.dir.Write(optionsFile, options)
}

// Time is how long the game has been played.
func (s *Session) Time() time.Duration {
	s.game.Tick(time.Now())
	return s.game.Time
}

// Scores is the best times for a way to play, fastest first.
func (s *Session) Scores(draw models.DrawCount) []scores.Score { return s.scores[draw] }

// Place is where the game just won ranks among the best times, from 1, or 0
// if it doesn't.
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

// Move makes a move.
func (s *Session) Move(m models.Move) error {
	return s.change(func() error { return s.game.Move(m) })
}

// Undo takes back the last move.
func (s *Session) Undo() error {
	return s.change(func() error { return s.game.Undo() })
}

// Restart deals the same game again.
func (s *Session) Restart() error {
	return s.change(func() error { return s.game.Restart() })
}

// Finish moves the last cards up, when nothing else is left to do.
func (s *Session) Finish() error {
	return s.change(func() error { return s.game.Finish() })
}

// change plays an unfinished game, and records the time if it wins.
func (s *Session) change(play func() error) error {
	if !s.Started() || s.game.Table().Won() {
		return nil
	}
	if err := play(); err != nil {
		return err
	}
	if !s.game.Table().Won() {
		return s.save()
	}
	now := time.Now()
	s.game.Pause(now)
	s.place = s.scores.Add(s.game.Draw, scores.Score{Time: s.game.Time, At: now})
	return errors.Join(s.dir.Write(scoresFile, s.scores), s.save())
}

func (s *Session) save() error {
	s.game.Tick(time.Now())
	return s.dir.Write(gameFile, s.game)
}
