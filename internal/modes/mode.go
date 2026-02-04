package modes

import tea "github.com/charmbracelet/bubbletea"

// Result is returned by HandleKey to describe what happened.
type Result struct {
	NewCursor int  // updated cursor position
	Blocked   bool // true if the key was rejected (wrong character)
}

// Mode defines a typing game mode.
type Mode interface {
	// Name returns the display name of this mode.
	Name() string

	// Spec returns the current configuration spec string (e.g., "3c").
	Spec() string

	// HandleKey processes a keypress and returns the new cursor position.
	// buffer is the full text to type, cursor is the current position.
	HandleKey(msg tea.KeyMsg, buffer string, cursor int) Result

	// Configure parses a mode-specific configuration string.
	Configure(args string) error

	// Init is called when a new task starts, allowing modes to set up state.
	// Returns the buffer (possibly modified) and initial cursor position.
	Init(buffer string) (string, int)
}
