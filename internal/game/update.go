package game

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/shcv/claude-coder/internal/effects"
	"github.com/shcv/claude-coder/internal/keys"
	"github.com/shcv/claude-coder/internal/modes"
)

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.matrixRain.Resize(msg.Width, msg.Height)

	case HookInstalledMsg:
		if msg.Err != nil {
			m.onboardingMsg = "Install failed: " + msg.Err.Error()
		} else {
			m.setupStatus.HookInstalled = true
			m.onboardingMsg = "Hook installed!"
			if m.setupStatus.AllGood() {
				m.onboardingMsg = "All good! Press [s] to continue"
			}
		}
		return m, nil

	case tea.KeyMsg:
		if m.onboarding {
			return m.updateOnboarding(msg)
		}
		if m.configView {
			return m.updateConfigView(msg)
		}
		return m.handleKey(msg)

	case TaskReceivedMsg:
		if m.current == nil {
			return m.dequeueNext()
		}

	case TaskCompletedMsg:
		if m.current != nil {
			m.current.Complete()
			m.current = nil
			m.tasksTotal++
		}
		// Try to get next task
		return m.dequeueNext()

	case AnimTickMsg:
		if !m.paused {
			m.matrixRain.Tick()
			m.visualizer.Tick(m.audio.IsPlaying())
		}
		cmds = append(cmds, animTick())

	case TimerTickMsg:
		if m.timer != nil && m.current != nil && !m.paused {
			m.timer.Tick()
			if m.timer.Expired() {
				// Auto-complete on timer expiry
				m.setStatus("TIME'S UP! Auto-completing...")
				return m, func() tea.Msg { return TaskCompletedMsg{} }
			}
			cmds = append(cmds, timerTick())
		}
	}

	return m, tea.Batch(cmds...)
}

func (m Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	km := m.keyMap

	// Global: quit
	if km.Match(key, keys.Quit) {
		if m.current != nil {
			m.current.Complete()
		}
		m.audio.Stop()
		return m, tea.Quit
	}

	// Config view toggle (idle only)
	if km.Match(key, keys.OpenConfig) && m.current == nil {
		m.configView = true
		m.configCursor = 0
		return m, nil
	}

	// Pause toggle
	if km.Match(key, keys.Pause) || (m.paused && km.Match(key, keys.Cancel)) {
		m.paused = !m.paused
		if m.paused {
			pauseKey := km.HintFor(keys.Pause)
			cancelKey := km.HintFor(keys.Cancel)
			m.setStatus(fmt.Sprintf("PAUSED - press %s or %s to resume", pauseKey, cancelKey))
		} else {
			m.setStatus("Resumed")
		}
		return m, nil
	}

	if m.paused {
		return m, nil
	}

	// Command mode toggle (idle only)
	if km.Match(key, keys.OpenCommand) && !m.commandMode && m.current == nil {
		m.commandMode = true
		m.commandInput.SetValue("")
		m.commandInput.Focus()
		return m, nil
	}

	// Command mode input
	if m.commandMode {
		return m.handleCommandInput(msg)
	}

	// Game typing - only when there's an active task
	if m.current != nil {
		return m.handleTyping(msg)
	}

	return m, nil
}

func (m Model) handleCommandInput(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	km := m.keyMap

	if km.Match(key, keys.Confirm) {
		cmd := m.commandInput.Value()
		m.commandMode = false
		m.commandInput.Blur()
		return m.executeCommand(cmd)
	}
	if km.Match(key, keys.Cancel) {
		m.commandMode = false
		m.commandInput.Blur()
		return m, nil
	}

	var cmd tea.Cmd
	m.commandInput, cmd = m.commandInput.Update(msg)
	return m, cmd
}

func (m Model) handleTyping(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	bufLen := utf8.RuneCountInString(m.buffer)
	if m.cursor >= bufLen {
		return m, func() tea.Msg { return TaskCompletedMsg{} }
	}

	result := m.mode.HandleKey(msg, m.buffer, m.cursor)

	if result.Blocked {
		m.errors++
		return m, nil
	}

	if result.NewCursor > m.cursor {
		m.charsTyped += result.NewCursor - m.cursor
		m.cursor = result.NewCursor
	}

	// Check if task is complete
	if m.cursor >= bufLen {
		return m, func() tea.Msg { return TaskCompletedMsg{} }
	}

	return m, nil
}

func (m Model) dequeueNext() (tea.Model, tea.Cmd) {
	task := m.queue.Pop()
	if task == nil {
		return m, nil
	}

	m.current = task
	m.buffer, m.cursor = m.mode.Init(task.Content)
	m.errors = 0
	m.startTime = time.Now()

	var cmds []tea.Cmd

	if m.timer != nil {
		m.timer.Reset()
		cmds = append(cmds, timerTick())
	}

	toolInfo := task.Tool
	if fp, ok := task.Metadata["file_path"]; ok && fp != "" {
		toolInfo += " -> " + fp
	}
	m.setStatus(fmt.Sprintf("New task: %s", toolInfo))

	return m, tea.Batch(cmds...)
}

func (m *Model) executeCommand(input string) (Model, tea.Cmd) {
	parts := strings.Fields(input)
	if len(parts) == 0 {
		return *m, nil
	}

	cmd := strings.ToLower(parts[0])
	args := ""
	if len(parts) > 1 {
		args = strings.Join(parts[1:], " ")
	}

	switch cmd {
	case "mode":
		return m.cmdMode(parts[1:])
	case "timer":
		return m.cmdTimer(args)
	case "effects":
		return m.cmdEffects(args)
	case "stats":
		m.showStats = !m.showStats
		return *m, nil
	case "skip":
		if m.current != nil {
			m.setStatus("Skipped task")
			return *m, func() tea.Msg { return TaskCompletedMsg{} }
		}
	case "pause":
		m.paused = !m.paused
		return *m, nil
	case "music":
		return m.cmdMusic(args)
	case "config":
		m.configView = true
		m.configCursor = 0
		return *m, nil
	case "help", "?":
		m.statusMsg = "/mode [leet|predictive|blanks [pct]]  /timer [secs|off]  /effects [on|off]  " +
			"/stats  /skip  /pause  /music [on|off]  /config  /help  /quit"
		m.statusExpiry = time.Now().Add(10 * time.Second)
		return *m, nil
	case "quit", "q":
		if m.current != nil {
			m.current.Complete()
		}
		m.audio.Stop()
		return *m, tea.Quit
	default:
		m.setStatus(fmt.Sprintf("Unknown command: %s (try /help)", cmd))
	}
	return *m, nil
}

func (m *Model) cmdMode(args []string) (Model, tea.Cmd) {
	if len(args) == 0 {
		m.setStatus(fmt.Sprintf("Current mode: %s %s", m.mode.Name(), m.mode.Spec()))
		return *m, nil
	}

	modeName := strings.ToLower(args[0])
	speed := ""
	if len(args) > 1 {
		speed = args[1]
	}

	switch modeName {
	case "leet":
		m.mode = modes.NewLeet(speed)
	case "predictive":
		m.mode = modes.NewPredictive(speed)
	case "blanks":
		if speed == "" {
			speed = fmt.Sprintf("%d%%", m.cfg.Blanks)
		}
		pct := m.cfg.Blanks
		unit := "c"
		m.mode = modes.NewBlanks(pct, unit)
		if speed != "" {
			m.mode.Configure(speed)
		}
	default:
		m.setStatus(fmt.Sprintf("Unknown mode: %s", modeName))
		return *m, nil
	}

	m.setStatus(fmt.Sprintf("Mode: %s %s", m.mode.Name(), m.mode.Spec()))

	// Re-init current task with new mode if active
	if m.current != nil {
		m.buffer, m.cursor = m.mode.Init(m.current.Content)
	}

	return *m, nil
}

func (m *Model) cmdTimer(args string) (Model, tea.Cmd) {
	args = strings.TrimSpace(args)
	if args == "off" || args == "0" {
		m.timer = nil
		m.setStatus("Timer disabled")
		return *m, nil
	}
	var secs int
	fmt.Sscanf(args, "%d", &secs)
	if secs > 0 {
		m.timer = effects.NewTimer(secs)
		m.setStatus(fmt.Sprintf("Timer: %ds per task", secs))
		return *m, nil
	}
	m.setStatus("Usage: /timer <seconds> | /timer off")
	return *m, nil
}

func (m *Model) cmdEffects(args string) (Model, tea.Cmd) {
	args = strings.TrimSpace(strings.ToLower(args))
	switch args {
	case "on":
		m.cfg.NoEffects = false
		m.setStatus("Effects enabled")
	case "off":
		m.cfg.NoEffects = true
		m.setStatus("Effects disabled")
	default:
		m.cfg.NoEffects = !m.cfg.NoEffects
		if m.cfg.NoEffects {
			m.setStatus("Effects disabled")
		} else {
			m.setStatus("Effects enabled")
		}
	}
	return *m, nil
}

func (m *Model) cmdMusic(args string) (Model, tea.Cmd) {
	args = strings.TrimSpace(strings.ToLower(args))
	if !m.audio.HasFiles() {
		m.setStatus("No music files found in " + m.cfg.MusicDir)
		return *m, nil
	}
	switch args {
	case "on":
		m.audio.Play()
		m.setStatus("Music started")
	case "off":
		m.audio.Stop()
		m.setStatus("Music stopped")
	default:
		m.audio.Toggle()
		if m.audio.IsPlaying() {
			m.setStatus("Music started")
		} else {
			m.setStatus("Music stopped")
		}
	}
	return *m, nil
}

func (m *Model) setStatus(msg string) {
	m.statusMsg = msg
	m.statusExpiry = time.Now().Add(3 * time.Second)
}
