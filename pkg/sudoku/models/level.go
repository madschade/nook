package models

import "fmt"

// Level is a puzzle's difficulty.
type Level int

// The levels, easiest first.
const (
	Easy Level = iota
	Medium
	Hard
)

// Levels is every level, easiest first.
func Levels() []Level { return []Level{Easy, Medium, Hard} }

func (l Level) String() string {
	switch l {
	case Easy:
		return "easy"
	case Medium:
		return "medium"
	case Hard:
		return "hard"
	}
	return fmt.Sprintf("Level(%d)", int(l))
}

// ParseLevel is the level with the given name.
func ParseLevel(name string) (Level, error) {
	for _, l := range Levels() {
		if l.String() == name {
			return l, nil
		}
	}
	return 0, fmt.Errorf("no level %q", name)
}
