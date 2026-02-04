package effects

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Timer provides a countdown timer with a progress bar.
type Timer struct {
	total     int // total seconds
	remaining int // seconds left
}

func NewTimer(seconds int) *Timer {
	return &Timer{
		total:     seconds,
		remaining: seconds,
	}
}

func (t *Timer) Tick() {
	if t.remaining > 0 {
		t.remaining--
	}
}

func (t *Timer) Reset() {
	t.remaining = t.total
}

func (t *Timer) Expired() bool {
	return t.remaining <= 0
}

func (t *Timer) Remaining() int {
	return t.remaining
}

func (t *Timer) View(width int) string {
	if width < 10 {
		return ""
	}

	pct := float64(t.remaining) / float64(t.total)

	// Color transitions: green -> yellow -> red
	var color lipgloss.Color
	switch {
	case pct > 0.5:
		color = lipgloss.Color("46") // green
	case pct > 0.25:
		color = lipgloss.Color("226") // yellow
	default:
		color = lipgloss.Color("196") // red
	}

	label := fmt.Sprintf(" %ds ", t.remaining)
	barWidth := width - len(label) - 4
	if barWidth < 1 {
		barWidth = 1
	}
	filled := int(float64(barWidth) * pct)
	if filled > barWidth {
		filled = barWidth
	}

	barStyle := lipgloss.NewStyle().Foreground(color)
	emptyStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("236"))
	labelStyle := lipgloss.NewStyle().Foreground(color).Bold(true)

	bar := barStyle.Render(strings.Repeat("█", filled)) +
		emptyStyle.Render(strings.Repeat("░", barWidth-filled))

	return fmt.Sprintf(" %s %s", bar, labelStyle.Render(label))
}
