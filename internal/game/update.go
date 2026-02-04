package game

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/shcv/clod-coder/internal/effects"
	"github.com/shcv/clod-coder/internal/keys"
	"github.com/shcv/clod-coder/internal/modes"
	"github.com/shcv/clod-coder/internal/queue"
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
		}
		return m, nil

	case tea.KeyMsg:
		if m.onboarding {
			return m.updateOnboarding(msg)
		}
		if m.configView {
			if m.audioView {
				return m.updateAudioView(msg)
			}
			return m.updateConfigView(msg)
		}
		return m.handleKey(msg)

	case TaskReceivedMsg:
		if m.current == nil {
			return m.dequeueNext()
		}

	case SwitchProfileMsg:
		// Clean up before re-launching with new profile
		if m.current != nil {
			m.current.Complete()
			m.current = nil
		}
		m.audio.Stop()
		if m.RelaunchFn != nil {
			m.RelaunchFn(msg.Profile, m.Cfg())
		}
		return m, tea.Quit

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
			rms, peak := m.audio.Levels()
			m.visualizer.Tick(m.audio.IsPlaying(), rms, peak)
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

	// Skip current task
	if km.Match(key, keys.Skip) && m.current != nil {
		m.setStatus("Skipped task")
		return m, func() tea.Msg { return TaskCompletedMsg{} }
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

func (m Model) shouldFilter(task *queue.Task) bool {
	// Check tool filter
	if intercept, ok := m.filterTools[task.Tool]; ok && !intercept {
		return true
	}

	// Check length
	contentLen := utf8.RuneCountInString(task.Content)
	if m.filterMinLen > 0 && contentLen < m.filterMinLen {
		return true
	}
	if m.filterMaxLen > 0 && contentLen > m.filterMaxLen {
		return true
	}

	// Check path filters
	if fp, ok := task.Metadata["file_path"]; ok && fp != "" {
		for _, pat := range m.filterSkipPath {
			if strings.Contains(fp, pat) {
				return true
			}
		}
	}

	return false
}

func (m Model) dequeueNext() (tea.Model, tea.Cmd) {
	for {
		task := m.queue.Pop()
		if task == nil {
			return m, nil
		}

		if m.shouldFilter(task) {
			task.Complete()
			m.tasksTotal++
			continue
		}

		m.current = task
		break
	}

	m.buffer, m.cursor = m.mode.Init(m.current.Content)
	m.errors = 0
	m.startTime = time.Now()

	var cmds []tea.Cmd

	if m.timer != nil {
		m.timer.Reset()
		cmds = append(cmds, timerTick())
	}

	toolInfo := m.current.Tool
	if fp, ok := m.current.Metadata["file_path"]; ok && fp != "" {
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
	case "filter":
		return m.cmdFilter(parts[1:])
	case "config":
		m.configView = true
		m.configCursor = 0
		return *m, nil
	case "help", "?":
		m.statusMsg = "/mode  /timer  /effects  /filter  /stats  /skip  /pause  /music  /config  /help  /quit"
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

func (m *Model) cmdFilter(args []string) (Model, tea.Cmd) {
	if len(args) == 0 {
		// Show current filters
		var parts []string
		for tool, on := range m.filterTools {
			if on {
				parts = append(parts, tool+":on")
			} else {
				parts = append(parts, tool+":off")
			}
		}
		status := fmt.Sprintf("tools=%s min=%d max=%d", strings.Join(parts, ","), m.filterMinLen, m.filterMaxLen)
		if len(m.filterSkipPath) > 0 {
			status += fmt.Sprintf(" skip-paths=%s", strings.Join(m.filterSkipPath, ","))
		}
		m.setStatus(status)
		return *m, nil
	}

	sub := strings.ToLower(args[0])
	switch sub {
	case "tool":
		if len(args) < 3 {
			m.setStatus("Usage: /filter tool <Bash|Write|Edit> <on|off>")
			return *m, nil
		}
		tool := args[1] // preserve case (Bash, Write, Edit)
		switch strings.ToLower(args[2]) {
		case "on":
			m.filterTools[tool] = true
			m.setStatus(fmt.Sprintf("Filter: %s on", tool))
		case "off":
			m.filterTools[tool] = false
			m.setStatus(fmt.Sprintf("Filter: %s off (auto-skip)", tool))
		default:
			m.setStatus("Usage: /filter tool <name> <on|off>")
		}

	case "min":
		if len(args) < 2 {
			m.setStatus(fmt.Sprintf("Min length: %d", m.filterMinLen))
			return *m, nil
		}
		var n int
		fmt.Sscanf(args[1], "%d", &n)
		if n < 0 {
			n = 0
		}
		m.filterMinLen = n
		m.setStatus(fmt.Sprintf("Filter: min length = %d chars", n))

	case "max":
		if len(args) < 2 {
			m.setStatus(fmt.Sprintf("Max length: %d (0=unlimited)", m.filterMaxLen))
			return *m, nil
		}
		var n int
		fmt.Sscanf(args[1], "%d", &n)
		if n < 0 {
			n = 0
		}
		m.filterMaxLen = n
		if n == 0 {
			m.setStatus("Filter: max length disabled")
		} else {
			m.setStatus(fmt.Sprintf("Filter: max length = %d chars", n))
		}

	case "path":
		if len(args) < 2 {
			if len(m.filterSkipPath) == 0 {
				m.setStatus("No path filters set")
			} else {
				m.setStatus("Skip paths: " + strings.Join(m.filterSkipPath, ", "))
			}
			return *m, nil
		}
		pat := args[1]
		m.filterSkipPath = append(m.filterSkipPath, pat)
		m.setStatus(fmt.Sprintf("Filter: skip paths containing %q", pat))

	case "clear":
		m.filterMinLen = 0
		m.filterMaxLen = 0
		m.filterTools = map[string]bool{"Bash": true, "Write": true, "Edit": true}
		m.filterSkipPath = nil
		m.setStatus("Filters cleared")

	default:
		m.setStatus("Usage: /filter [tool|min|path|clear] ...")
	}

	return *m, nil
}

func (m *Model) setStatus(msg string) {
	m.statusMsg = msg
	m.statusExpiry = time.Now().Add(3 * time.Second)
}
