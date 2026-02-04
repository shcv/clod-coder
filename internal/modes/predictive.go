package modes

import (
	"fmt"
	"strings"
	"unicode/utf8"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/shcv/claude-coder/internal/config"
)

// Predictive requires typing the correct character, with a preview window ahead.
type Predictive struct {
	previewAmount int
	previewUnit   string // "c", "w", "l"
}

func NewPredictive(speed string) *Predictive {
	p := &Predictive{previewAmount: 1, previewUnit: "l"}
	if speed != "" {
		p.Configure(speed)
	}
	return p
}

func (p *Predictive) Name() string {
	return "predictive"
}

func (p *Predictive) Spec() string {
	return fmt.Sprintf("%d%s", p.previewAmount, p.previewUnit)
}

func (p *Predictive) HandleKey(msg tea.KeyMsg, buffer string, cursor int) Result {
	bufRunes := []rune(buffer)
	bufLen := len(bufRunes)
	if cursor >= bufLen {
		return Result{NewCursor: cursor}
	}

	expected := bufRunes[cursor]
	var typed rune
	switch msg.Type {
	case tea.KeyRunes:
		if len(msg.Runes) > 0 {
			typed = msg.Runes[0]
		}
	case tea.KeySpace:
		typed = ' '
	case tea.KeyEnter:
		typed = '\n'
	case tea.KeyTab:
		typed = '\t'
	default:
		return Result{NewCursor: cursor}
	}

	if typed == expected {
		return Result{NewCursor: cursor + 1}
	}
	return Result{NewCursor: cursor, Blocked: true}
}

func (p *Predictive) Configure(args string) error {
	n, unit, err := config.ParseSpeed(args)
	if err != nil {
		return err
	}
	if n < 1 {
		n = 1
	}
	p.previewAmount = n
	p.previewUnit = unit
	return nil
}

func (p *Predictive) Init(buffer string) (string, int) {
	return buffer, 0
}

// PreviewEnd returns the rune index where the preview window ends.
func (p *Predictive) PreviewEnd(buffer string, cursor int) int {
	bufLen := utf8.RuneCountInString(buffer)
	if cursor >= bufLen {
		return bufLen
	}

	remaining := buffer[runeOffset(buffer, cursor):]

	switch p.previewUnit {
	case "c":
		end := cursor + p.previewAmount
		if end > bufLen {
			end = bufLen
		}
		return end

	case "w":
		count := 0
		inWord := false
		for i, r := range remaining {
			isSpace := r == ' ' || r == '\n' || r == '\t'
			if !isSpace && !inWord {
				count++
				if count > p.previewAmount {
					return cursor + utf8.RuneCountInString(remaining[:i])
				}
				inWord = true
			} else if isSpace {
				inWord = false
			}
		}
		return bufLen

	case "l":
		count := 0
		for i, r := range remaining {
			if r == '\n' {
				count++
				if count >= p.previewAmount {
					return cursor + utf8.RuneCountInString(remaining[:i+1])
				}
			}
		}
		return bufLen
	}
	return bufLen
}

// runeOffset returns the byte offset of the nth rune in s.
func runeOffset(s string, n int) int {
	count := 0
	for i := range s {
		if count == n {
			return i
		}
		count++
	}
	return len(s)
}

// CountWords counts words in a string (for stats).
func CountWords(s string) int {
	return len(strings.Fields(s))
}
