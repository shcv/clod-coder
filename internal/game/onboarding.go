package game

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/shcv/clod-coder/internal/config"
	"github.com/shcv/clod-coder/internal/keys"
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

	obSelectedStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("46")).
			Bold(true)

	obDescStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("240"))

	obDimStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("245"))
)

// HookInstalledMsg signals that hook installation completed.
type HookInstalledMsg struct {
	Err error
}

// --- Update dispatcher ---

func (m Model) updateOnboarding(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch m.onboardingStep {
	case 0:
		return m.obWelcome(msg)
	case 1:
		return m.obMode(msg)
	case 2:
		return m.obKeys(msg)
	case 3:
		return m.obExtras(msg)
	case 4:
		return m.obHook(msg)
	case 5:
		return m.obDone(msg)
	}
	return m, nil
}

// --- Step 0: Welcome ---

func (m Model) obWelcome(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "enter":
		m.onboardingStep = 1
		m.onboardingCursor = 0
		return m, nil
	case "s":
		return m.finishOnboarding()
	case "q":
		return m, tea.Quit
	}
	return m, nil
}

// --- Step 1: Mode selection ---

var obModes = []struct {
	name string
	desc string
}{
	{"leet", "Any key advances the cursor.\nPure hackertyper aesthetic."},
	{"predictive", "Type exactly what you see.\nTests your actual typing."},
	{"blanks", "Fill in the missing parts.\nSome text is hidden."},
}

func (m Model) obMode(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "up", "k":
		if m.onboardingCursor > 0 {
			m.onboardingCursor--
		}
	case "down", "j":
		if m.onboardingCursor < len(obModes)-1 {
			m.onboardingCursor++
		}
	case "enter":
		chosen := obModes[m.onboardingCursor].name
		m.cfg.Mode = chosen
		m.switchMode(chosen)
		m.onboardingStep = 2
		m.onboardingCursor = indexOf(keys.Schemes, m.cfg.Keys)
		return m, nil
	case "esc":
		m.onboardingStep = 0
		return m, nil
	}
	return m, nil
}

// --- Step 2: Keybinding scheme ---

var obKeyDescs = []string{
	"Standard keys (arrows, ctrl+c, /)",
	"hjkl, :, esc",
	"ctrl+p/n/b/f, alt+x, ctrl+g",
}

func (m Model) obKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "up", "k":
		if m.onboardingCursor > 0 {
			m.onboardingCursor--
		}
	case "down", "j":
		if m.onboardingCursor < len(keys.Schemes)-1 {
			m.onboardingCursor++
		}
	case "enter":
		chosen := keys.Schemes[m.onboardingCursor]
		m.cfg.Keys = chosen
		m.keyMap = keys.ForScheme(chosen).WithOverrides()
		m.onboardingStep = 3
		m.onboardingCursor = 0
		return m, nil
	case "esc":
		m.onboardingStep = 1
		m.onboardingCursor = indexOf(obModeNames(), m.cfg.Mode)
		return m, nil
	}
	return m, nil
}

// --- Step 3: Effects & Music ---

func (m Model) obExtras(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "up", "k":
		if m.onboardingCursor > 0 {
			m.onboardingCursor--
		}
	case "down", "j":
		if m.onboardingCursor < 2 {
			m.onboardingCursor++
		}
	case " ":
		switch m.onboardingCursor {
		case 0:
			m.obMatrixRain = !m.obMatrixRain
		case 1:
			m.obMusic = !m.obMusic
		case 2:
			m.obSound = !m.obSound
		}
	case "enter":
		m.cfg.NoEffects = !m.obMatrixRain
		m.cfg.Music = m.obMusic
		m.cfg.NoSound = !m.obSound
		m.onboardingStep = 4
		m.onboardingCursor = 0
		return m, nil
	case "esc":
		m.onboardingStep = 2
		m.onboardingCursor = indexOf(keys.Schemes, m.cfg.Keys)
		return m, nil
	}
	return m, nil
}

// --- Step 4: Hook installation ---

func (m Model) obHook(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "i":
		hookPath := config.FindHookBinary()
		if hookPath == "" {
			m.onboardingMsg = "Could not determine own binary path"
			return m, nil
		}
		return m, func() tea.Msg {
			err := config.InstallHook(hookPath)
			return HookInstalledMsg{Err: err}
		}
	case "enter":
		m.onboardingStep = 5
		m.onboardingCursor = 0
		return m, nil
	case "esc":
		m.onboardingStep = 3
		m.onboardingCursor = 0
		return m, nil
	case "q":
		return m, tea.Quit
	}
	return m, nil
}

// --- Step 5: Ready ---

func (m Model) obDone(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "enter":
		return m.finishOnboarding()
	case "esc":
		m.onboardingStep = 4
		m.onboardingCursor = 0
		return m, nil
	case "q":
		return m, tea.Quit
	}
	return m, nil
}

// finishOnboarding applies choices, marks setup done, and starts the game.
func (m Model) finishOnboarding() (tea.Model, tea.Cmd) {
	config.MarkSetupDone()
	m.onboarding = false

	if m.cfg.Music {
		m.audio.Play()
	}

	return m, nil
}

// --- View dispatcher ---

func (m Model) viewOnboarding() string {
	var content string
	switch m.onboardingStep {
	case 0:
		content = m.viewObWelcome()
	case 1:
		content = m.viewObMode()
	case 2:
		content = m.viewObKeys()
	case 3:
		content = m.viewObExtras()
	case 4:
		content = m.viewObHook()
	case 5:
		content = m.viewObDone()
	}
	return m.centerBox(content)
}

// --- View: Welcome ---

func (m Model) viewObWelcome() string {
	var b strings.Builder
	b.WriteString(onboardingTitleStyle.Render("clod-coder"))
	b.WriteString("\n\n")
	b.WriteString(obDimStyle.Render("A hacking minigame for Claude Code."))
	b.WriteString("\n")
	b.WriteString(obDimStyle.Render("Type out tool calls as they arrive —"))
	b.WriteString("\n")
	b.WriteString(obDimStyle.Render("hackertyper style."))
	b.WriteString("\n\n")
	b.WriteString(onboardingHintStyle.Render("  [enter] start setup    [s] skip    [q] quit"))
	return b.String()
}

// --- View: Mode selection ---

func (m Model) viewObMode() string {
	var b strings.Builder
	b.WriteString(onboardingTitleStyle.Render("Choose your mode:"))
	b.WriteString("\n\n")

	for i, mode := range obModes {
		prefix := "  "
		if i == m.onboardingCursor {
			prefix = "> "
		}

		nameStr := fmt.Sprintf("%-14s", mode.name)
		if i == m.onboardingCursor {
			nameStr = obSelectedStyle.Render(nameStr)
		}

		b.WriteString(prefix)
		b.WriteString(nameStr)
		// First line of desc on same line
		descLines := strings.Split(mode.desc, "\n")
		b.WriteString(obDescStyle.Render(descLines[0]))
		b.WriteString("\n")
		for _, dl := range descLines[1:] {
			b.WriteString(fmt.Sprintf("  %-14s", ""))
			b.WriteString(obDescStyle.Render(dl))
			b.WriteString("\n")
		}
		if i < len(obModes)-1 {
			b.WriteString("\n")
		}
	}

	b.WriteString("\n")
	b.WriteString(onboardingHintStyle.Render("  [up/down] select   [enter] next   [esc] back"))
	return b.String()
}

// --- View: Keybinding scheme ---

func (m Model) viewObKeys() string {
	var b strings.Builder
	b.WriteString(onboardingTitleStyle.Render("Choose keybindings:"))
	b.WriteString("\n\n")

	for i, scheme := range keys.Schemes {
		prefix := "  "
		if i == m.onboardingCursor {
			prefix = "> "
		}

		nameStr := fmt.Sprintf("%-10s", scheme)
		if i == m.onboardingCursor {
			nameStr = obSelectedStyle.Render(nameStr)
		}

		desc := ""
		if i < len(obKeyDescs) {
			desc = obDescStyle.Render(obKeyDescs[i])
		}

		b.WriteString(fmt.Sprintf("%s%s%s\n", prefix, nameStr, desc))
	}

	b.WriteString("\n")
	b.WriteString(onboardingHintStyle.Render("  [up/down] select   [enter] next   [esc] back"))
	return b.String()
}

// --- View: Extras ---

func (m Model) viewObExtras() string {
	var b strings.Builder
	b.WriteString(onboardingTitleStyle.Render("Extras:"))
	b.WriteString("\n\n")

	toggles := []struct {
		on   bool
		name string
		desc string
	}{
		{m.obMatrixRain, "Matrix rain effect", "idle screen animation"},
		{m.obMusic, "Background music", "bundled tracks"},
		{m.obSound, "Sound effects", ""},
	}

	for i, t := range toggles {
		prefix := "  "
		if i == m.onboardingCursor {
			prefix = "> "
		}

		check := "[ ]"
		if t.on {
			check = "[x]"
		}
		if i == m.onboardingCursor {
			check = obSelectedStyle.Render(check)
		}

		desc := ""
		if t.desc != "" {
			desc = obDescStyle.Render("  (" + t.desc + ")")
		}

		b.WriteString(fmt.Sprintf("%s%s %s%s\n", prefix, check, t.name, desc))
	}

	b.WriteString("\n")
	b.WriteString(onboardingHintStyle.Render("  [up/down] select   [space] toggle   [enter] next   [esc] back"))
	return b.String()
}

// --- View: Hook installation ---

func (m Model) viewObHook() string {
	var b strings.Builder
	b.WriteString(onboardingTitleStyle.Render("Hook setup:"))
	b.WriteString("\n\n")

	checks := []struct {
		ok   bool
		name string
	}{
		{m.setupStatus.SocketDirExists, "Socket directory exists"},
		{m.setupStatus.HookBinaryFound, "Hook binary found"},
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
	b.WriteString(obDimStyle.Render("  The hook intercepts Claude Code tool calls"))
	b.WriteString("\n")
	b.WriteString(obDimStyle.Render("  and sends them to the game."))
	b.WriteString("\n")

	if m.onboardingMsg != "" {
		b.WriteString("\n")
		b.WriteString(onboardingMsgStyle.Render("  " + m.onboardingMsg))
		b.WriteString("\n")
	}

	b.WriteString("\n")
	hints := []string{}
	if !m.setupStatus.HookInstalled {
		hints = append(hints, "[i] install hook")
	}
	hints = append(hints, "[enter] next", "[esc] back")
	b.WriteString(onboardingHintStyle.Render("  " + strings.Join(hints, "   ")))
	return b.String()
}

// --- View: Ready ---

func (m Model) viewObDone() string {
	var b strings.Builder
	b.WriteString(onboardingTitleStyle.Render("You're all set!"))
	b.WriteString("\n\n")

	musicStr := "off"
	if m.cfg.Music {
		musicStr = "on"
	}
	effectsStr := "off"
	if !m.cfg.NoEffects {
		effectsStr = "on"
	}

	b.WriteString(fmt.Sprintf("  Mode: %-12s Keys: %s\n",
		m.mode.Name()+" "+m.mode.Spec(), m.cfg.Keys))
	b.WriteString(fmt.Sprintf("  Music: %-11s Effects: %s\n",
		musicStr, effectsStr))

	b.WriteString("\n")
	b.WriteString(onboardingHintStyle.Render("  [enter] start playing    [esc] back    [q] quit"))
	return b.String()
}

// --- Helpers ---

func (m Model) centerBox(content string) string {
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

func obModeNames() []string {
	names := make([]string, len(obModes))
	for i, m := range obModes {
		names[i] = m.name
	}
	return names
}
