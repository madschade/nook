// Package clock times a game across pauses.
package clock

import "time"

// Clock is stopped until Resume. Time is its saved form.
type Clock struct {
	// Time is how long the clock has run, as of the last Tick or Pause.
	Time time.Duration

	running time.Time
}

// Resume starts the clock.
func (c *Clock) Resume(now time.Time) {
	if c.running.IsZero() {
		c.running = now
	}
}

// Tick brings Time up to now if the clock is running.
func (c *Clock) Tick(now time.Time) {
	if !c.running.IsZero() {
		c.Time += now.Sub(c.running)
		c.running = now
	}
}

// Pause stops the clock.
func (c *Clock) Pause(now time.Time) {
	c.Tick(now)
	c.running = time.Time{}
}
