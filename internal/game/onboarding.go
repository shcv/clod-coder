package game

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/shcv/claude-coder/internal/config"
	"github.com/shcv/claude-coder/internal/keys"
)

var (
	onboardingBoxStyle = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(lipgloss.Color("39")).
				Padding(1, 2)

	onboardingTitleStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("39")).
				Bold(true)

	checkOkStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("46"))

	checkFailStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("196"))

	onboardingHintStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("242")).
				Italic(true)

	onboardingMsgStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("220")).
				Italic(true)
)

// HookInstalledMsg signals that hook installation completed.
type HookInstalledMsg struct {
	Err error
}

func (m Model) updateOnboarding(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()

	// Quit via keymap
	if m.keyMap.Match(key, keys.Quit) {
		return m, tea.Quit
	}

	switch key {
	case "i":
		hookPath := config.FindHookScript()
		if hookPath == "" {
			m.onboardingMsg = "Hook script not found"
			return m, nil
		}
		return m, func() tea.Msg {
			err := config.InstallHook(hookPath)
			return HookInstalledMsg{Err: err}
		}
	case "s":
		m.onboarding = false
		return m, nil
	case "q":
		return m, tea.Quit
	}
	return m, nil
}

func (m Model) viewOnboarding() string {
	var b strings.Builder

	b.WriteString(onboardingTitleStyle.Render("claude-coder setup"))
	b.WriteString("\n\n")

	checks := []struct {
		ok   bool
		name string
	}{
		{m.setupStatus.SocketDirExists, "Socket directory exists"},
		{m.setupStatus.SocatAvailable, "socat installed"},
		{m.setupStatus.JqAvailable, "jq installed"},
		{m.setupStatus.HookInstalled, "Claude Code hook installed"},
	}

	for _, c := range checks {
		if c.ok {
			b.WriteString(checkOkStyle.Render("  [x] "))
		} else {
			b.WriteString(checkFailStyle.Render("  [ ] "))
		}
		b.WriteString(c.name)
		b.WriteString("\n")
	}

	b.WriteString("\n")

	if m.onboardingMsg != "" {
		b.WriteString(onboardingMsgStyle.Render("  " + m.onboardingMsg))
		b.WriteString("\n\n")
	}

	hints := []string{}
	if !m.setupStatus.HookInstalled {
		hints = append(hints, "[i] install hook")
	}
	hints = append(hints, "[s] skip", "[q] quit")
	b.WriteString(onboardingHintStyle.Render("  " + strings.Join(hints, "   ")))

	content := b.String()

	// Center the box
	box := onboardingBoxStyle.Render(content)
	boxWidth := lipgloss.Width(box)
	boxHeight := lipgloss.Height(box)

	padLeft := (m.width - boxWidth) / 2
	if padLeft < 0 {
		padLeft = 0
	}
	padTop := (m.height - boxHeight) / 2
	if padTop < 0 {
		padTop = 0
	}

	var out strings.Builder
	for i := 0; i < padTop; i++ {
		out.WriteString("\n")
	}
	for _, line := range strings.Split(box, "\n") {
		out.WriteString(fmt.Sprintf("%s%s\n", strings.Repeat(" ", padLeft), line))
	}

	return out.String()
}
