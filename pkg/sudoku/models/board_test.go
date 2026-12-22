package models_test

import (
	"strings"
	"testing"

	"github.com/madschade/nook/pkg/sudoku/models"
)

func TestParseBoard(t *testing.T) {
	want := models.Board{0: 5, 80: 9}
	for _, empty := range []string{"0", "."} {
		got, err := models.ParseBoard("5" + strings.Repeat(empty, 79) + "9")
		if err != nil || got != want {
			t.Errorf("with %q: %v, %v", empty, got, err)
		}
	}
	for _, bad := range []string{"123", strings.Repeat("x", 81)} {
		if _, err := models.ParseBoard(bad); err == nil {
			t.Errorf("%q parses", bad)
		}
	}
}

func TestPeersAndUnits(t *testing.T) {
	for c := range models.Cell(models.Cells) {
		if n := len(c.Peers()); n != 20 {
			t.Fatalf("cell %d has %d peers", c, n)
		}
		in := 0
		for _, u := range models.Units() {
			if u.Contains(c) {
				in++
			}
		}
		if in != 3 {
			t.Fatalf("cell %d is in %d units", c, in)
		}
	}
}

func TestConflict(t *testing.T) {
	b := models.Board{0: 5, 8: 5, 40: 5}
	if !b.Conflict(0) || !b.Conflict(8) || b.Conflict(40) || b.Conflict(1) {
		t.Error("conflicts are wrong")
	}
}
