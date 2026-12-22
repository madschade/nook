package mobile

import (
	"github.com/madschade/nook/pkg/cards"
	"github.com/madschade/nook/pkg/save"
	"github.com/madschade/nook/pkg/solitaire/models"
	"github.com/madschade/nook/pkg/solitaire/session"
)

// Solitaire is a session. Piles are 0 for the stock, 1 the waste, 2 to 5 the
// foundations and 6 to 12 the columns. Cards are 0 to 51: clubs, diamonds,
// hearts, then spades, each ace to king.
type Solitaire struct {
	session *session.Session
}

// NewSolitaire keeps its session in dir.
func NewSolitaire(dir string) *Solitaire {
	return &Solitaire{session: session.New(save.Dir(dir))}
}

// Load opens the saved session, if there is one.
func (s *Solitaire) Load() error { return s.session.Load() }

// Start deals a new game.
func (s *Solitaire) Start() error { return s.session.Start() }

// Started reports whether there is a game. The rest need one.
func (s *Solitaire) Started() bool { return s.session.Started() }

// Won reports whether the game is won.
func (s *Solitaire) Won() bool { return s.session.Game().Table().Won() }

// DrawCount is how many cards the game draws, 1 or 3.
func (s *Solitaire) DrawCount() int { return int(s.session.Game().Draw) }

func (s *Solitaire) pile(p int) (down, up []cards.Card) {
	t := s.session.Game().Table()
	switch pile := models.Pile(p); {
	case pile == models.Stock:
		return t.Stock, nil
	case pile == models.Waste:
		return nil, t.Waste
	case pile.IsFoundation():
		suit := cards.Suit(pile - models.FirstFoundation)
		for r := cards.Ace; r <= t.Foundations[suit]; r++ {
			up = append(up, cards.Of(r, suit))
		}
		return nil, up
	default:
		stack := t.Columns[pile-models.FirstColumn]
		return stack.Down, stack.Up
	}
}

// Down is how many of a pile's cards are face down, under the rest.
func (s *Solitaire) Down(pile int) int {
	down, _ := s.pile(pile)
	return len(down)
}

// Count is how many cards a pile has.
func (s *Solitaire) Count(pile int) int {
	down, up := s.pile(pile)
	return len(down) + len(up)
}

// Card is a card in a pile, counted from the bottom.
func (s *Solitaire) Card(pile, index int) int {
	down, up := s.pile(pile)
	if index < len(down) {
		return int(down[index])
	}
	return int(up[index-len(down)])
}

// CanMove reports whether the top count cards of a pile may go to another.
func (s *Solitaire) CanMove(from, to, count int) bool {
	return s.session.Game().Table().Legal(move(from, to, count))
}

func move(from, to, count int) models.Move {
	return models.Move{From: models.Pile(from), To: models.Pile(to), Count: count}
}

// Target is the pile the top count cards of a pile best go to, or -1.
func (s *Solitaire) Target(from, count int) int {
	to, ok := s.session.Game().Target(models.Pile(from), count)
	if !ok {
		return -1
	}
	return int(to)
}

// Move moves the top count cards of a pile.
func (s *Solitaire) Move(from, to, count int) error { return s.session.Move(move(from, to, count)) }

// CanDraw reports whether the stock or waste has cards.
func (s *Solitaire) CanDraw() bool { return s.session.Game().Table().Legal(models.Draw) }

// Draw turns up cards from the stock, or turns the waste over.
func (s *Solitaire) Draw() error { return s.session.Move(models.Draw) }

// CanUndo reports whether there is a move to take back.
func (s *Solitaire) CanUndo() bool { return len(s.session.Game().Moves) > 0 }

// Undo takes back the last move.
func (s *Solitaire) Undo() error { return s.session.Undo() }

// Restart deals the same game again.
func (s *Solitaire) Restart() error { return s.session.Restart() }

// CanFinish reports whether only moves to the foundations are left.
func (s *Solitaire) CanFinish() bool { return s.session.Game().CanFinish() }

// Finish makes those moves.
func (s *Solitaire) Finish() error { return s.session.Finish() }

// Resume starts the clock.
func (s *Solitaire) Resume() { s.session.Resume() }

// Pause stops the clock.
func (s *Solitaire) Pause() error { return s.session.Pause() }

// Seconds is how long the game has been played.
func (s *Solitaire) Seconds() int { return int(s.session.Time().Seconds()) }

// Place is where the game just won ranks among the best times, from 1, or 0
// if it doesn't.
func (s *Solitaire) Place() int { return s.session.Place() }

// Scores is how many best times there are for drawing 1 or 3.
func (s *Solitaire) Scores(draw int) int { return len(s.session.Scores(models.DrawCount(draw))) }

// ScoreSeconds is a best time at an index, fastest first.
func (s *Solitaire) ScoreSeconds(draw, index int) int {
	return int(s.session.Scores(models.DrawCount(draw))[index].Time.Seconds())
}

// ScoreDate is when that time was set, in Unix seconds.
func (s *Solitaire) ScoreDate(draw, index int) int64 {
	return s.session.Scores(models.DrawCount(draw))[index].At.Unix()
}

// DrawThree reports whether the next deal draws three cards, not one.
func (s *Solitaire) DrawThree() bool { return s.session.Options().Draw == models.DrawThree }

// WinnableOnly reports whether deals are known to have a way to win.
func (s *Solitaire) WinnableOnly() bool { return s.session.Options().WinnableOnly }

// SetOptions changes every option, from the next deal.
func (s *Solitaire) SetOptions(drawThree, winnableOnly bool) error {
	options := models.Options{Draw: models.DrawOne, WinnableOnly: winnableOnly}
	if drawThree {
		options.Draw = models.DrawThree
	}
	return s.session.SetOptions(options)
}
