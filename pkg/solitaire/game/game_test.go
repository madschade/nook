package game_test

import (
	"math/rand/v2"
	"reflect"
	"slices"
	"testing"

	"github.com/madschade/nook/pkg/cards"
	"github.com/madschade/nook/pkg/solitaire/game"
	"github.com/madschade/nook/pkg/solitaire/models"
)

func onTable(t *models.Table) []cards.Card {
	all := slices.Concat(t.Stock, t.Waste)
	for _, s := range t.Columns {
		all = slices.Concat(all, s.Down, s.Up)
	}
	for suit, top := range t.Foundations {
		for r := cards.Ace; r <= top; r++ {
			all = append(all, cards.Of(r, cards.Suit(suit)))
		}
	}
	slices.Sort(all)
	return all
}

func legal(t *models.Table) []models.Move {
	var moves []models.Move
	for from := range models.Piles {
		for to := range models.Piles {
			for count := range 14 {
				if m := (models.Move{From: from, To: to, Count: count}); t.Legal(m) {
					moves = append(moves, m)
				}
			}
		}
	}
	return moves
}

func TestRandomPlayKeepsEveryCardAndUndoes(t *testing.T) {
	for seed := range uint64(30) {
		r := rand.New(rand.NewPCG(seed, 0))
		draw := []models.DrawCount{models.DrawOne, models.DrawThree}[seed%2]
		g := game.New(cards.Shuffled(r), draw)
		tables := []*models.Table{g.Table().Clone()}
		for range 200 {
			moves := legal(g.Table())
			if len(moves) == 0 {
				break
			}
			if err := g.Move(moves[r.IntN(len(moves))]); err != nil {
				t.Fatal(err)
			}
			all := onTable(g.Table())
			if len(all) != 52 || len(slices.Compact(all)) != 52 {
				t.Fatalf("seed %d: cards are lost or doubled: %v", seed, all)
			}
			for _, s := range g.Table().Columns {
				if len(s.Up) == 0 && len(s.Down) > 0 {
					t.Fatalf("seed %d: a column has no card face up", seed)
				}
			}
			tables = append(tables, g.Table().Clone())
		}
		for i := len(tables) - 2; i >= 0; i-- {
			if err := g.Undo(); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(onTable(g.Table()), onTable(tables[i])) || !slices.Equal(g.Table().Waste, tables[i].Waste) {
				t.Fatalf("seed %d: undo %d differs", seed, i)
			}
		}
	}
}

func TestDrawingTurnsTheWasteOver(t *testing.T) {
	g := game.New(cards.Shuffled(rand.New(rand.NewPCG(1, 0))), models.DrawThree)
	stock := slices.Clone(g.Table().Stock)
	for i := range 8 {
		if err := g.Move(models.Draw); err != nil {
			t.Fatal(err)
		}
		if n := len(g.Table().Waste); n != 3*(i+1) {
			t.Fatalf("%d in the waste after %d draws", n, i+1)
		}
	}
	if err := g.Move(models.Draw); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(g.Table().Stock, stock) || len(g.Table().Waste) != 0 {
		t.Error("the stock is not as it was dealt")
	}
}

func TestRules(t *testing.T) {
	up := func(c ...cards.Card) models.Stack { return models.Stack{Up: c} }
	table := &models.Table{Draw: models.DrawOne}
	table.Columns[0] = up(cards.Of(9, cards.Hearts), cards.Of(8, cards.Spades))
	table.Columns[1] = up(cards.Of(10, cards.Clubs))
	table.Columns[2] = up(cards.Of(10, cards.Diamonds))
	table.Columns[3] = up(cards.Of(cards.King, cards.Clubs))
	table.Columns[4] = up(cards.Of(1, cards.Hearts))
	for _, test := range []struct {
		name  string
		move  models.Move
		legal bool
	}{
		{"run onto the other colour", models.Move{From: models.Column(0), To: models.Column(1), Count: 2}, true},
		{"run onto the same colour", models.Move{From: models.Column(0), To: models.Column(2), Count: 2}, false},
		{"onto the wrong rank", models.Move{From: models.Column(0), To: models.Column(1), Count: 1}, false},
		{"king into a space", models.Move{From: models.Column(3), To: models.Column(5), Count: 1}, true},
		{"ten into a space", models.Move{From: models.Column(1), To: models.Column(5), Count: 1}, false},
		{"ace up", models.Move{From: models.Column(4), To: models.Foundation(cards.Hearts), Count: 1}, true},
		{"ace to another suit", models.Move{From: models.Column(4), To: models.Foundation(cards.Clubs), Count: 1}, false},
		{"ten up", models.Move{From: models.Column(1), To: models.Foundation(cards.Clubs), Count: 1}, false},
		{"from nothing", models.Move{From: models.Waste, To: models.Column(5), Count: 1}, false},
		{"draw from nothing", models.Draw, false},
	} {
		if got := table.Legal(test.move); got != test.legal {
			t.Errorf("%s: legal is %t", test.name, got)
		}
	}
}
