package game

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

// Message types for the game event loop.

// TaskReceivedMsg signals that a new task was enqueued.
type TaskReceivedMsg struct{}

// TaskCompletedMsg signals that the player finished the current task.
type TaskCompletedMsg struct{}

// SwitchProfileMsg requests a CRT profile switch (re-launches the game).
type SwitchProfileMsg struct {
	Profile string
}

// AnimTickMsg drives visual effect animations.
type AnimTickMsg time.Time

// TimerTickMsg drives the countdown timer.
type TimerTickMsg time.Time

// animTick returns a command that ticks for animations.
func animTick() tea.Cmd {
	return tea.Tick(60*time.Millisecond, func(t time.Time) tea.Msg {
		return AnimTickMsg(t)
	})
}

// timerTick returns a command that ticks every second for the timer.
func timerTick() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg {
		return TimerTickMsg(t)
	})
}
