package game

import "time"

// Resume starts the clock, unless the game is solved.
func (g *Game) Resume(now time.Time) {
	if g.running.IsZero() && !g.Board.Solved() {
		g.running = now
	}
}

// Tick brings Time up to now if the clock is running.
func (g *Game) Tick(now time.Time) {
	if !g.running.IsZero() {
		g.Time += now.Sub(g.running)
		g.running = now
	}
}

// Pause stops the clock.
func (g *Game) Pause(now time.Time) {
	g.Tick(now)
	g.running = time.Time{}
}
