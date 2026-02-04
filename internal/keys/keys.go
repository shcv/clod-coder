package keys

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

// Action represents a bindable user action.
type Action string

const (
	Quit        Action = "quit"
	Pause       Action = "pause"
	Skip        Action = "skip"
	OpenConfig  Action = "open_config"
	OpenCommand Action = "open_command"
	Up          Action = "up"
	Down        Action = "down"
	Left        Action = "left"
	Right       Action = "right"
	Confirm     Action = "confirm"
	Cancel      Action = "cancel"
)

// AllActions lists every bindable action for documentation/serialization.
var AllActions = []Action{
	Quit, Pause, Skip, OpenConfig, OpenCommand,
	Up, Down, Left, Right,
	Confirm, Cancel,
}

// KeyMap maps actions to lists of key strings (matching tea.KeyMsg.String()).
type KeyMap map[Action][]string

// Match returns true if the given key string triggers the action.
func (km KeyMap) Match(key string, action Action) bool {
	for _, k := range km[action] {
		if k == key {
			return true
		}
	}
	return false
}

// MatchAny returns true if the key matches any of the given actions.
func (km KeyMap) MatchAny(key string, actions ...Action) bool {
	for _, a := range actions {
		if km.Match(key, a) {
			return true
		}
	}
	return false
}

// HintFor returns a human-readable string of keys bound to an action.
func (km KeyMap) HintFor(action Action) string {
	bindings := km[action]
	if len(bindings) == 0 {
		return "?"
	}
	// Show the first "nice" binding (prefer named keys over ctrl sequences)
	return bindings[0]
}

// Schemes lists available preset names.
var Schemes = []string{"cua", "vim", "emacs"}

// CUA returns the Common User Access keybindings (standard/modern).
func CUA() KeyMap {
	return KeyMap{
		Quit:        {"ctrl+c", "ctrl+q"},
		Pause:       {"f1"},
		Skip:        {"ctrl+s"},
		OpenConfig:  {"f2"},
		OpenCommand: {"/"},
		Up:          {"up"},
		Down:        {"down"},
		Left:        {"left"},
		Right:       {"right"},
		Confirm:     {"enter"},
		Cancel:      {"esc"},
	}
}

// Vim returns vim-style keybindings.
func Vim() KeyMap {
	return KeyMap{
		Quit:        {"ctrl+c", "ctrl+q"},
		Pause:       {"f1"},
		Skip:        {"ctrl+s"},
		OpenConfig:  {"f2"},
		OpenCommand: {"/", ":"},
		Up:          {"k", "up"},
		Down:        {"j", "down"},
		Left:        {"h", "left"},
		Right:       {"l", "right"},
		Confirm:     {"enter"},
		Cancel:      {"esc", "ctrl+["},
	}
}

// Emacs returns emacs-style keybindings.
func Emacs() KeyMap {
	return KeyMap{
		Quit:        {"ctrl+c", "ctrl+q"},
		Pause:       {"f1"},
		Skip:        {"ctrl+s"},
		OpenConfig:  {"f2"},
		OpenCommand: {"alt+x", "/"},
		Up:          {"ctrl+p", "up"},
		Down:        {"ctrl+n", "down"},
		Left:        {"ctrl+b", "left"},
		Right:       {"ctrl+f", "right"},
		Confirm:     {"enter"},
		Cancel:      {"ctrl+g", "esc"},
	}
}

// ForScheme returns the KeyMap for the named scheme.
// Falls back to CUA for unknown names.
func ForScheme(name string) KeyMap {
	switch strings.ToLower(name) {
	case "vim":
		return Vim()
	case "emacs":
		return Emacs()
	default:
		return CUA()
	}
}

// SchemeFor returns the scheme name that matches the given keymap,
// or "custom" if it doesn't match any preset.
func SchemeFor(km KeyMap) string {
	for _, name := range Schemes {
		preset := ForScheme(name)
		if mapsEqual(km, preset) {
			return name
		}
	}
	return "custom"
}

// WithOverrides returns a copy of km with overrides from the JSON file at
// ~/.config/clod-coder/keys.json merged in. Missing file is not an error.
//
// The JSON format is:
//
//	{
//	  "quit": ["ctrl+c", "ctrl+q"],
//	  "up": ["k", "up", "ctrl+p"]
//	}
func (km KeyMap) WithOverrides() KeyMap {
	home, err := os.UserHomeDir()
	if err != nil {
		return km
	}

	path := filepath.Join(home, ".config", "clod-coder", "keys.json")
	data, err := os.ReadFile(path)
	if err != nil {
		return km
	}

	var overrides map[string][]string
	if err := json.Unmarshal(data, &overrides); err != nil {
		return km
	}

	merged := make(KeyMap, len(km))
	for k, v := range km {
		merged[k] = v
	}
	for actionStr, bindings := range overrides {
		action := Action(actionStr)
		merged[action] = bindings
	}

	return merged
}

// Clone returns a deep copy of the keymap.
func (km KeyMap) Clone() KeyMap {
	c := make(KeyMap, len(km))
	for k, v := range km {
		b := make([]string, len(v))
		copy(b, v)
		c[k] = b
	}
	return c
}

func mapsEqual(a, b KeyMap) bool {
	if len(a) != len(b) {
		return false
	}
	for k, va := range a {
		vb, ok := b[k]
		if !ok || len(va) != len(vb) {
			return false
		}
		for i := range va {
			if va[i] != vb[i] {
				return false
			}
		}
	}
	return true
}
