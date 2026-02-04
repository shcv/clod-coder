package game

import (
	"fmt"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/shcv/clod-coder/internal/config"
	"github.com/shcv/clod-coder/internal/effects"
	"github.com/shcv/clod-coder/internal/keys"
	"github.com/shcv/clod-coder/internal/modes"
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
	opts := []configOption{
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
			label: "Audio",
			value: func(m *Model) string {
				if m.audio.IsPlaying() {
					return fmt.Sprintf("on %d%%", m.audio.Volume())
				}
				return "off"
			},
			desc: "music, volume, device \u25b8",
			left:  func(m *Model) {},
			right: func(m *Model) {},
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

	if os.Getenv("CLOD_CODER_IN_CRT") == "1" {
		opts = append(opts, configOption{
			label: "CRT Profile",
			value: func(m *Model) string { return m.cfg.Profile },
			desc:  "enter to apply (re-launches CRT)",
			left: func(m *Model) {
				profiles := config.CRTProfiles
				idx := indexOf(profiles, m.cfg.Profile)
				idx = (idx - 1 + len(profiles)) % len(profiles)
				m.cfg.Profile = profiles[idx]
			},
			right: func(m *Model) {
				profiles := config.CRTProfiles
				idx := indexOf(profiles, m.cfg.Profile)
				idx = (idx + 1) % len(profiles)
				m.cfg.Profile = profiles[idx]
			},
		})
	}

	return opts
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
	} else if km.Match(key, keys.Confirm) {
		if m.configCursor < len(opts) {
			opt := opts[m.configCursor]
			if opt.label == "Audio" {
				m.audioView = true
				m.audioCursor = 0
				if m.audioDevices == nil {
					m.audioDevices = m.audio.ListDevices()
					// Find current device index
					cur := m.audio.Device()
					m.audioDeviceIdx = 0
					for i, d := range m.audioDevices {
						if d == cur {
							m.audioDeviceIdx = i
							break
						}
					}
				}
				return m, nil
			} else if opt.label == "CRT Profile" {
				// CRT Profile: enter applies the change (re-launch), don't cycle
				if m.cfg.Profile != m.originalProfile {
					profile := m.cfg.Profile
					return m, func() tea.Msg { return SwitchProfileMsg{Profile: profile} }
				}
			} else {
				opt.right(&m)
			}
		}
	} else if km.Match(key, keys.Right) {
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
	return m.centerRenderedBox(box)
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

func (m Model) updateAudioView(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	km := m.keyMap

	if km.MatchAny(key, keys.Cancel) {
		m.audioView = false
		return m, nil
	}

	// 3 options: Music (0), Volume (1), Device (2)
	optCount := 2 // music + volume
	if len(m.audioDevices) > 0 {
		optCount = 3
	}

	if km.Match(key, keys.Up) {
		if m.audioCursor > 0 {
			m.audioCursor--
		}
	} else if km.Match(key, keys.Down) {
		if m.audioCursor < optCount-1 {
			m.audioCursor++
		}
	} else if km.Match(key, keys.Left) || km.Match(key, keys.Right) || km.Match(key, keys.Confirm) {
		switch m.audioCursor {
		case 0: // Music toggle
			m.audio.Toggle()
		case 1: // Volume
			vol := m.audio.Volume()
			if km.Match(key, keys.Left) {
				vol -= 5
			} else {
				vol += 5
			}
			if vol < 0 {
				vol = 0
			}
			if vol > 100 {
				vol = 100
			}
			m.audio.SetVolume(vol)
			m.cfg.Volume = vol
		case 2: // Device
			if len(m.audioDevices) > 0 {
				if km.Match(key, keys.Left) {
					m.audioDeviceIdx = (m.audioDeviceIdx - 1 + len(m.audioDevices)) % len(m.audioDevices)
				} else {
					m.audioDeviceIdx = (m.audioDeviceIdx + 1) % len(m.audioDevices)
				}
				dev := m.audioDevices[m.audioDeviceIdx]
				m.audio.SetDevice(dev)
				m.cfg.AudioDevice = dev
			}
		}
	}

	return m, nil
}

func (m Model) viewAudioView() string {
	var b strings.Builder

	b.WriteString(configTitleStyle.Render("Audio Settings"))
	b.WriteString("\n\n")

	if !m.audio.HasFiles() {
		b.WriteString(configDescStyle.Render("  No music files found in " + m.cfg.MusicDir))
		b.WriteString("\n")
		b.WriteString(configDescStyle.Render("  Add .mp3/.ogg/.flac/.wav files to enable music"))
		b.WriteString("\n\n")
		km := m.keyMap
		b.WriteString(configHintStyle.Render(fmt.Sprintf("  %s back", km.HintFor(keys.Cancel))))
		content := b.String()
		box := configBoxStyle.Render(content)
		return m.centerRenderedBox(box)
	}

	type audioOpt struct {
		label string
		value string
		desc  string
	}

	musicStatus := "off"
	if m.audio.IsPlaying() {
		musicStatus = "on"
	}

	opts := []audioOpt{
		{"Music", musicStatus, "toggle playback"},
		{"Volume", fmt.Sprintf("%d%%", m.audio.Volume()), "adjust by 5"},
	}

	if len(m.audioDevices) > 0 {
		dev := "default"
		if m.audioDeviceIdx < len(m.audioDevices) {
			dev = m.audioDevices[m.audioDeviceIdx]
		}
		opts = append(opts, audioOpt{"Device", dev, "audio output"})
	}

	for i, opt := range opts {
		label := configLabelStyle.Render(opt.label)
		var valStr string
		if i == m.audioCursor {
			valStr = configSelectedStyle.Render(fmt.Sprintf(" < %s > ", opt.value))
		} else {
			valStr = configValueStyle.Render(fmt.Sprintf("   %s   ", opt.value))
		}
		desc := configDescStyle.Render(opt.desc)
		b.WriteString(fmt.Sprintf("  %s %s  %s\n", label, valStr, desc))
	}

	if errMsg := m.audio.Error(); errMsg != "" {
		b.WriteString("\n")
		errStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("196"))
		b.WriteString(errStyle.Render(fmt.Sprintf("  Error: %s", errMsg)))
		b.WriteString("\n")
	}

	b.WriteString("\n")
	km := m.keyMap
	hint := fmt.Sprintf("  %s/%s navigate   %s/%s change   %s back",
		km.HintFor(keys.Up), km.HintFor(keys.Down),
		km.HintFor(keys.Left), km.HintFor(keys.Right),
		km.HintFor(keys.Cancel))
	b.WriteString(configHintStyle.Render(hint))

	content := b.String()
	box := configBoxStyle.Render(content)
	return m.centerRenderedBox(box)
}

func (m Model) centerRenderedBox(box string) string {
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

func indexOf(slice []string, s string) int {
	for i, v := range slice {
		if v == s {
			return i
		}
	}
	return 0
}
