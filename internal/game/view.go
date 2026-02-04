package game

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/charmbracelet/lipgloss"

	"github.com/shcv/clod-coder/internal/modes"
)

var (
	statusBarStyle = lipgloss.NewStyle().
			Background(lipgloss.Color("235")).
			Foreground(lipgloss.Color("252")).
			Padding(0, 1).
			Bold(true)

	statusActiveStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("46")).
				Bold(true)

	statusValueStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("214"))

	typedStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("46"))

	cursorStyle = lipgloss.NewStyle().
			Background(lipgloss.Color("46")).
			Foreground(lipgloss.Color("0")).
			Bold(true)

	previewStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("240"))

	hiddenStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("236"))

	blankStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("214")).
			Underline(true)

	taskHeaderStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("39")).
			Bold(true).
			Padding(0, 1)

	statusMsgStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("220")).
			Italic(true)

	pausedStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("196")).
			Bold(true).
			Blink(true)

	commandStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("252")).
			Background(lipgloss.Color("235")).
			Padding(0, 1)

	idleTextStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("242")).
			Italic(true)
)

func (m Model) View() string {
	if m.width == 0 {
		return "Initializing..."
	}

	if m.onboarding {
		return m.viewOnboarding()
	}

	if m.configView {
		if m.audioView {
			return m.viewAudioView()
		}
		return m.viewConfigView()
	}

	var sections []string

	// Status bar
	sections = append(sections, m.viewStatusBar())

	// Timer bar
	if m.timer != nil && m.current != nil {
		sections = append(sections, m.timer.View(m.width))
	}

	// Reserve lines for chrome below main content
	chromeLinesBelow := 0
	if m.statusMsg != "" && time.Now().Before(m.statusExpiry) {
		chromeLinesBelow++
	}
	if m.commandMode {
		chromeLinesBelow++
	}
	// Single-line viz bar only during active tasks (idle uses multi-line in viewIdle)
	vizBar := m.audio.IsPlaying() && !m.cfg.NoEffects && m.current != nil
	if vizBar {
		chromeLinesBelow++
	}

	mainHeight := m.height - len(sections) - chromeLinesBelow
	if mainHeight < 1 {
		mainHeight = 1
	}

	if m.current != nil {
		sections = append(sections, m.viewTask(mainHeight))
	} else {
		sections = append(sections, m.viewIdle(mainHeight))
	}

	// Status message (temporary)
	if m.statusMsg != "" && time.Now().Before(m.statusExpiry) {
		sections = append(sections, statusMsgStyle.Render(m.statusMsg))
	}

	// Command input
	if m.commandMode {
		sections = append(sections, commandStyle.Width(m.width).Render("/"+m.commandInput.View()))
	}

	// Single-line visualizer bar at the very bottom (active task only)
	if vizBar {
		sections = append(sections, m.visualizer.ViewLine(m.width))
	}

	return strings.Join(sections, "\n")
}

func (m Model) viewStatusBar() string {
	var parts []string

	// Mode
	parts = append(parts, statusActiveStyle.Render("MODE:")+
		statusValueStyle.Render(fmt.Sprintf(" %s %s", m.mode.Name(), m.mode.Spec())))

	// Queue
	qLen := m.queue.Len()
	parts = append(parts, statusActiveStyle.Render("QUEUE:")+
		statusValueStyle.Render(fmt.Sprintf(" %d", qLen)))

	// WPM (if typing)
	if m.current != nil && m.charsTyped > 0 {
		elapsed := time.Since(m.startTime).Minutes()
		if elapsed > 0 {
			wpm := int(float64(m.charsTyped) / 5.0 / elapsed)
			parts = append(parts, statusActiveStyle.Render("WPM:")+
				statusValueStyle.Render(fmt.Sprintf(" %d", wpm)))
		}
	}

	// Tasks completed
	if m.tasksTotal > 0 {
		parts = append(parts, statusActiveStyle.Render("DONE:")+
			statusValueStyle.Render(fmt.Sprintf(" %d", m.tasksTotal)))
	}

	// Music indicator
	if m.audio.IsPlaying() {
		parts = append(parts, statusActiveStyle.Render("MUSIC:")+
			statusValueStyle.Render(" ON"))
	}

	// Pause indicator
	if m.paused {
		parts = append(parts, pausedStyle.Render("[PAUSED]"))
	}

	bar := strings.Join(parts, "  ")
	return statusBarStyle.Width(m.width).Render(bar)
}

func (m Model) viewTask(height int) string {
	var b strings.Builder

	// Task header
	toolInfo := m.current.Tool
	if fp, ok := m.current.Metadata["file_path"]; ok && fp != "" {
		toolInfo += " -> " + fp
	}
	header := taskHeaderStyle.Render(fmt.Sprintf("// %s", toolInfo))
	b.WriteString(header)
	b.WriteString("\n\n")

	// Render the buffer based on mode
	bufRunes := []rune(m.buffer)
	bufLen := len(bufRunes)

	switch mode := m.mode.(type) {
	case *modes.Predictive:
		previewEnd := mode.PreviewEnd(m.buffer, m.cursor)
		m.renderPredictive(&b, bufRunes, bufLen, previewEnd)

	case *modes.Blanks:
		m.renderBlanks(&b, bufRunes, bufLen, mode)

	default:
		// Leet: show typed + cursor + dim rest
		m.renderLeet(&b, bufRunes, bufLen)
	}

	content := b.String()

	// Truncate/scroll to fit height
	lines := strings.Split(content, "\n")
	if len(lines) > height {
		// Find the cursor line and center on it
		cursorLine := m.findCursorLine()
		start := cursorLine - height/2
		if start < 0 {
			start = 0
		}
		if start+height > len(lines) {
			start = len(lines) - height
		}
		if start < 0 {
			start = 0
		}
		lines = lines[start : start+height]
	}

	return strings.Join(lines, "\n")
}

func (m Model) renderLeet(b *strings.Builder, bufRunes []rune, bufLen int) {
	col := 0
	for i, r := range bufRunes {
		if i > m.cursor {
			break
		}
		if r == '\n' {
			b.WriteRune('\n')
			col = 0
			continue
		}
		if m.width > 0 && col >= m.width {
			b.WriteRune('\n')
			col = 0
		}
		if i < m.cursor {
			b.WriteString(typedStyle.Render(string(r)))
		} else {
			b.WriteString(cursorStyle.Render(string(r)))
		}
		col++
	}
}

func (m Model) renderPredictive(b *strings.Builder, bufRunes []rune, bufLen int, previewEnd int) {
	col := 0
	for i, r := range bufRunes {
		if r == '\n' {
			b.WriteRune('\n')
			col = 0
			continue
		}
		if m.width > 0 && col >= m.width {
			b.WriteRune('\n')
			col = 0
		}
		if i < m.cursor {
			b.WriteString(typedStyle.Render(string(r)))
		} else if i == m.cursor {
			b.WriteString(cursorStyle.Render(string(r)))
		} else if i < previewEnd {
			b.WriteString(previewStyle.Render(string(r)))
		} else {
			b.WriteString(hiddenStyle.Render(string(r)))
		}
		col++
	}
}

func (m Model) renderBlanks(b *strings.Builder, bufRunes []rune, bufLen int, mode *modes.Blanks) {
	col := 0
	for i, r := range bufRunes {
		if r == '\n' {
			b.WriteRune('\n')
			col = 0
			continue
		}
		if m.width > 0 && col >= m.width {
			b.WriteRune('\n')
			col = 0
		}
		if i < m.cursor {
			b.WriteString(typedStyle.Render(string(r)))
		} else if mode.IsBlank(i) {
			if i == m.cursor {
				b.WriteString(cursorStyle.Render("_"))
			} else {
				b.WriteString(blankStyle.Render("_"))
			}
		} else {
			b.WriteString(previewStyle.Render(string(r)))
		}
		col++
	}
}

func (m Model) viewIdle(height int) string {
	if !m.cfg.NoEffects {
		if m.audio.IsPlaying() && height > 6 {
			// Split: matrix rain on top, multi-line visualizer on bottom
			vizHeight := 5
			rainHeight := height - vizHeight
			rain := m.matrixRain.View(m.width, rainHeight)
			viz := m.visualizer.View(m.width, vizHeight)
			return rain + "\n" + viz
		}
		return m.matrixRain.View(m.width, height)
	}

	// Simple idle screen
	var b strings.Builder
	padding := height / 3
	for i := 0; i < padding; i++ {
		b.WriteString("\n")
	}
	msg := idleTextStyle.Render("Waiting for Claude Code...")
	lineWidth := utf8.RuneCountInString("Waiting for Claude Code...")
	pad := (m.width - lineWidth) / 2
	if pad > 0 {
		b.WriteString(strings.Repeat(" ", pad))
	}
	b.WriteString(msg)
	b.WriteString("\n\n")
	hint := idleTextStyle.Render("Press / to enter a command")
	hintWidth := utf8.RuneCountInString("Press / to enter a command")
	pad2 := (m.width - hintWidth) / 2
	if pad2 > 0 {
		b.WriteString(strings.Repeat(" ", pad2))
	}
	b.WriteString(hint)

	return b.String()
}

func (m Model) findCursorLine() int {
	runes := []rune(m.buffer)
	line := 0
	col := 0
	for i := 0; i < m.cursor && i < len(runes); i++ {
		if runes[i] == '\n' {
			line++
			col = 0
		} else {
			if m.width > 0 && col >= m.width {
				line++
				col = 0
			}
			col++
		}
	}
	return line
}
