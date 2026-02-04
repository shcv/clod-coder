package modes

import (
	"fmt"
	"unicode/utf8"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/shcv/claude-coder/internal/config"
)

// Leet advances a configurable number of characters per keypress.
type Leet struct {
	charsPerKey int
}

func NewLeet(speed string) *Leet {
	h := &Leet{charsPerKey: 3}
	if speed != "" {
		h.Configure(speed)
	}
	return h
}

func (h *Leet) Name() string {
	return "leet"
}

func (h *Leet) Spec() string {
	return fmt.Sprintf("%dc", h.charsPerKey)
}

func (h *Leet) HandleKey(msg tea.KeyMsg, buffer string, cursor int) Result {
	// Any printable key or space advances
	if msg.Type == tea.KeyRunes || msg.Type == tea.KeySpace ||
		msg.Type == tea.KeyEnter || msg.Type == tea.KeyTab {
		newCursor := cursor + h.charsPerKey
		bufLen := utf8.RuneCountInString(buffer)
		if newCursor > bufLen {
			newCursor = bufLen
		}
		return Result{NewCursor: newCursor}
	}
	return Result{NewCursor: cursor}
}

func (h *Leet) Configure(args string) error {
	n, unit, err := config.ParseSpeed(args)
	if err != nil {
		return err
	}
	if unit != "c" {
		return fmt.Errorf("leet only supports char speed (Nc), got %s", args)
	}
	if n < 1 {
		n = 1
	}
	h.charsPerKey = n
	return nil
}

func (h *Leet) Init(buffer string) (string, int) {
	return buffer, 0
}
