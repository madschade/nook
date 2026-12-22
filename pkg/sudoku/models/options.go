package models

// AutoNotes is how pencil marks follow the digits entered.
type AutoNotes int

const (
	// NotesManual leaves pencil marks to the player.
	NotesManual AutoNotes = iota
	// NotesRemove rubs out marks a new digit rules out.
	NotesRemove
	// NotesFull also pencils in every candidate, and those an erased digit frees.
	NotesFull
)

// Options is how a player likes to play.
type Options struct {
	AutoNotes AutoNotes
	// CheckMistakes flags digits that differ from the solution.
	CheckMistakes bool
	// HighlightNotes picks out pencil marks of the selected digit.
	HighlightNotes bool
	// DigitFirst chooses a digit and then its cells, not a cell and then its digit.
	DigitFirst bool
}

// DefaultOptions is the options of a new player.
func DefaultOptions() Options { return Options{AutoNotes: NotesRemove, HighlightNotes: true} }
