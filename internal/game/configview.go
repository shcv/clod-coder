package game

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/shcv/claude-coder/internal/effects"
	"github.com/shcv/claude-coder/internal/keys"
	"github.com/shcv/claude-coder/internal/modes"
)

var (
	configBoxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("39")).
			Padding(1, 2)

	configTitleStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("39")).
				Bold(true)

	configLabelStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("252")).
				Width(14)

	configValueStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("214")).
				Bold(true)

	configSelectedStyle = lipgloss.NewStyle().
				Background(lipgloss.Color("236")).
				Foreground(lipgloss.Color("46")).
				Bold(true)

	configHintStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("242")).
			Italic(true)

	configDescStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("240"))
)

type configOption struct {
	label   string
	value   func(m *Model) string
	desc    string
	left    func(m *Model)
	right   func(m *Model)
}

func configOptions() []configOption {
	modeNames := []string{"leet", "predictive", "blanks"}
	return []configOption{
		{
			label: "Keys",
			value: func(m *Model) string { return keys.SchemeFor(m.keyMap) },
			desc:  "cua / vim / emacs",
			left: func(m *Model) {
				cur := keys.SchemeFor(m.keyMap)
				idx := indexOf(keys.Schemes, cur)
				idx = (idx - 1 + len(keys.Schemes)) % len(keys.Schemes)
				m.keyMap = keys.ForScheme(keys.Schemes[idx]).WithOverrides()
				m.cfg.Keys = keys.Schemes[idx]
			},
			right: func(m *Model) {
				cur := keys.SchemeFor(m.keyMap)
				idx := indexOf(keys.Schemes, cur)
				idx = (idx + 1) % len(keys.Schemes)
				m.keyMap = keys.ForScheme(keys.Schemes[idx]).WithOverrides()
				m.cfg.Keys = keys.Schemes[idx]
			},
		},
		{
			label: "Mode",
			value: func(m *Model) string { return m.mode.Name() },
			desc:  "leet / predictive / blanks",
			left: func(m *Model) {
				cur := m.mode.Name()
				idx := indexOf(modeNames, cur)
				idx = (idx - 1 + len(modeNames)) % len(modeNames)
				m.switchMode(modeNames[idx])
			},
			right: func(m *Model) {
				cur := m.mode.Name()
				idx := indexOf(modeNames, cur)
				idx = (idx + 1) % len(modeNames)
				m.switchMode(modeNames[idx])
			},
		},
		{
			label: "Speed",
			value: func(m *Model) string { return m.mode.Spec() },
			desc:  "chars/words/lines per key",
			left: func(m *Model) {
				m.adjustSpeed(-1)
			},
			right: func(m *Model) {
				m.adjustSpeed(1)
			},
		},
		{
			label: "Blanks %",
			value: func(m *Model) string { return fmt.Sprintf("%d%%", m.cfg.Blanks) },
			desc:  "percentage for blanks mode",
			left: func(m *Model) {
				if m.cfg.Blanks > 5 {
					m.cfg.Blanks -= 5
				}
			},
			right: func(m *Model) {
				if m.cfg.Blanks < 95 {
					m.cfg.Blanks += 5
				}
			},
		},
		{
			label: "Timer",
			value: func(m *Model) string {
				if m.timer == nil {
					return "off"
				}
				return fmt.Sprintf("%ds", m.cfg.Timer)
			},
			desc: "seconds per task, 0=off",
			left: func(m *Model) {
				if m.cfg.Timer > 0 {
					m.cfg.Timer -= 10
					if m.cfg.Timer <= 0 {
						m.cfg.Timer = 0
						m.timer = nil
					} else {
						m.timer = effects.NewTimer(m.cfg.Timer)
					}
				}
			},
			right: func(m *Model) {
				m.cfg.Timer += 10
				m.timer = effects.NewTimer(m.cfg.Timer)
			},
		},
		{
			label: "Effects",
			value: func(m *Model) string {
				if m.cfg.NoEffects {
					return "off"
				}
				return "on"
			},
			desc: "matrix rain",
			left: func(m *Model) {
				m.cfg.NoEffects = !m.cfg.NoEffects
			},
			right: func(m *Model) {
				m.cfg.NoEffects = !m.cfg.NoEffects
			},
		},
		{
			label: "Music",
			value: func(m *Model) string {
				if m.audio.IsPlaying() {
					return "on"
				}
				return "off"
			},
			desc: "background music",
			left: func(m *Model) {
				m.audio.Toggle()
			},
			right: func(m *Model) {
				m.audio.Toggle()
			},
		},
		{
			label: "Sound",
			value: func(m *Model) string {
				if m.cfg.NoSound {
					return "off"
				}
				return "on"
			},
			desc: "sound effects",
			left: func(m *Model) {
				m.cfg.NoSound = !m.cfg.NoSound
			},
			right: func(m *Model) {
				m.cfg.NoSound = !m.cfg.NoSound
			},
		},
	}
}

func (m Model) updateConfigView(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	opts := configOptions()
	key := msg.String()
	km := m.keyMap

	if km.MatchAny(key, keys.Cancel, keys.OpenConfig) {
		m.configView = false
		return m, nil
	}
	if km.Match(key, keys.Up) {
		if m.configCursor > 0 {
			m.configCursor--
		}
	} else if km.Match(key, keys.Down) {
		if m.configCursor < len(opts)-1 {
			m.configCursor++
		}
	} else if km.Match(key, keys.Left) {
		if m.configCursor < len(opts) {
			opts[m.configCursor].left(&m)
		}
	} else if km.MatchAny(key, keys.Right, keys.Confirm) {
		if m.configCursor < len(opts) {
			opts[m.configCursor].right(&m)
		}
	}

	return m, nil
}

func (m Model) viewConfigView() string {
	opts := configOptions()

	var b strings.Builder

	b.WriteString(configTitleStyle.Render("Configuration"))
	b.WriteString("\n\n")

	for i, opt := range opts {
		val := opt.value(&m)
		label := configLabelStyle.Render(opt.label)

		var valStr string
		if i == m.configCursor {
			valStr = configSelectedStyle.Render(fmt.Sprintf(" < %s > ", val))
		} else {
			valStr = configValueStyle.Render(fmt.Sprintf("   %s   ", val))
		}

		desc := configDescStyle.Render(opt.desc)
		b.WriteString(fmt.Sprintf("  %s %s  %s\n", label, valStr, desc))
	}

	b.WriteString("\n")
	km := m.keyMap
	upKey := km.HintFor(keys.Up)
	downKey := km.HintFor(keys.Down)
	leftKey := km.HintFor(keys.Left)
	rightKey := km.HintFor(keys.Right)
	cancelKey := km.HintFor(keys.Cancel)
	hint := fmt.Sprintf("  %s/%s navigate   %s/%s change   %s close",
		upKey, downKey, leftKey, rightKey, cancelKey)
	b.WriteString(configHintStyle.Render(hint))

	content := b.String()
	box := configBoxStyle.Render(content)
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

func (m *Model) switchMode(name string) {
	switch name {
	case "leet":
		m.mode = modes.NewLeet(m.cfg.Speed)
	case "predictive":
		m.mode = modes.NewPredictive(m.cfg.Speed)
	case "blanks":
		m.mode = modes.NewBlanks(m.cfg.Blanks, "c")
	}
	if m.current != nil {
		m.buffer, m.cursor = m.mode.Init(m.current.Content)
	}
}

func (m *Model) adjustSpeed(delta int) {
	spec := m.mode.Spec()
	if len(spec) < 2 {
		return
	}
	unit := spec[len(spec)-1:]
	n := 0
	fmt.Sscanf(spec[:len(spec)-1], "%d", &n)
	n += delta
	if n < 1 {
		n = 1
	}
	newSpec := fmt.Sprintf("%d%s", n, unit)
	m.cfg.Speed = newSpec
	m.mode.Configure(newSpec)
}

func indexOf(slice []string, s string) int {
	for i, v := range slice {
		if v == s {
			return i
		}
	}
	return 0
}
