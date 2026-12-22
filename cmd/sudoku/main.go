// sudoku plays a puzzle in the terminal.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"math/rand/v2"
	"os"
	"strings"

	"github.com/madschade/nook/pkg/sudoku/game"
	"github.com/madschade/nook/pkg/sudoku/models"
)

func show(b models.Board) {
	fmt.Println("\n    1 2 3   4 5 6   7 8 9")
	for row := range 9 {
		if row%3 == 0 {
			fmt.Println("  +-------+-------+-------+")
		}
		fmt.Printf("%d ", row+1)
		for column := range 9 {
			if column%3 == 0 {
				fmt.Print("| ")
			}
			switch cell := models.Cell(row*9 + column); {
			case b[cell] == models.Empty:
				fmt.Print("  ")
			case b.Conflict(cell):
				fmt.Printf("\033[31m%d\033[0m ", b[cell])
			default:
				fmt.Printf("%d ", b[cell])
			}
		}
		fmt.Println("|")
	}
	fmt.Println("  +-------+-------+-------+")
}

func main() {
	name := flag.String("level", "easy", "easy, medium or hard")
	flag.Parse()
	level, err := models.ParseLevel(*name)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	g := game.New(rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64())), level)
	in := bufio.NewScanner(os.Stdin)
	for show(g.Board); !g.Board.Solved(); show(g.Board) {
		fmt.Print("row column digit (0 erases), undo or quit: ")
		if !in.Scan() {
			return
		}
		switch line := strings.TrimSpace(in.Text()); line {
		case "quit":
			return
		case "undo":
			g.Undo()
		default:
			var row, column int
			var digit models.Digit
			_, err := fmt.Sscan(line, &row, &column, &digit)
			if err != nil || min(row, column) < 1 || max(row, column) > 9 || digit > 9 {
				fmt.Println("for example: 1 5 9")
				continue
			}
			if cell := models.Cell((row-1)*9 + column - 1); digit == models.Empty {
				g.Erase(cell, models.NotesRemove)
			} else {
				g.Enter(cell, digit, models.NotesRemove)
			}
		}
	}
	fmt.Println("solved")
}
