package config

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// DefaultCRTPath is set via -ldflags -X at build time when CRT is available.
var DefaultCRTPath string

type Config struct {
	Mode        string
	Speed       string
	Blanks      int
	Timer       int
	NoEffects   bool
	NoSound     bool
	Socket      string
	Addr        string
	MusicDir    string
	Music       bool
	Volume      int
	AudioDevice string
	Keys        string
	NoCRT       bool
	CRTPath     string
	Profile     string
}

// CRTProfiles lists available cool-retro-term profiles.
var CRTProfiles = []string{
	"Default Amber", "Monochrome Green", "Deep Blue",
	"Commodore 64", "Commodore PET", "Apple ][", "Atari 400",
	"IBM VGA 8x16", "IBM 3278 Reborn", "Neon Cyan",
	"Ghost Terminal", "Plasma", "Boring", "E-Ink",
}

func DefaultSocket() string {
	if dir := os.Getenv("XDG_RUNTIME_DIR"); dir != "" {
		return filepath.Join(dir, "clod-coder.sock")
	}
	return fmt.Sprintf("/tmp/clod-coder-%s.sock", os.Getenv("USER"))
}

type savedConfig struct {
	Mode        string `json:"mode,omitempty"`
	Speed       string `json:"speed,omitempty"`
	Blanks      int    `json:"blanks,omitempty"`
	Timer       int    `json:"timer,omitempty"`
	NoEffects   bool   `json:"no_effects,omitempty"`
	NoSound     bool   `json:"no_sound,omitempty"`
	Music       bool   `json:"music,omitempty"`
	Volume      int    `json:"volume,omitempty"`
	AudioDevice string `json:"audio_device,omitempty"`
	Keys        string `json:"keys,omitempty"`
	Profile     string `json:"profile,omitempty"`
}

func configFile() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".config", "clod-coder", "config.json")
}

// Save writes the persistent subset of Config to disk.
func Save(c Config) error {
	path := configFile()
	if path == "" {
		return fmt.Errorf("cannot determine config path")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	sc := savedConfig{
		Mode:        c.Mode,
		Speed:       c.Speed,
		Blanks:      c.Blanks,
		Timer:       c.Timer,
		NoEffects:   c.NoEffects,
		NoSound:     c.NoSound,
		Music:       c.Music,
		Volume:      c.Volume,
		AudioDevice: c.AudioDevice,
		Keys:        c.Keys,
		Profile:     c.Profile,
	}
	data, err := json.MarshalIndent(sc, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

func loadSaved() *savedConfig {
	path := configFile()
	if path == "" {
		return nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	var sc savedConfig
	if err := json.Unmarshal(data, &sc); err != nil {
		return nil
	}
	return &sc
}

func Parse() Config {
	c := Config{}
	flag.StringVar(&c.Mode, "mode", "leet", "Game mode: leet, predictive, blanks")
	flag.StringVar(&c.Speed, "speed", "3c", "Mode speed: Nc (chars), Nw (words), Nl (lines)")
	flag.IntVar(&c.Blanks, "blanks", 30, "Blank percentage for blanks mode (0-100)")
	flag.IntVar(&c.Timer, "timer", 0, "Timer seconds per task (0=off)")
	flag.BoolVar(&c.NoEffects, "no-effects", false, "Disable visual effects")
	flag.BoolVar(&c.NoSound, "no-sound", false, "Disable bell/sound")
	flag.StringVar(&c.Socket, "socket", DefaultSocket(), "Unix socket path")
	flag.StringVar(&c.Addr, "addr", "127.0.0.1:31337", "TCP listen address")
	flag.StringVar(&c.MusicDir, "music-dir", "music", "Directory containing music files")
	flag.BoolVar(&c.Music, "music", false, "Enable background music on startup")
	flag.IntVar(&c.Volume, "volume", 80, "Music volume (0-100)")
	flag.StringVar(&c.AudioDevice, "audio-device", "", "Audio output device")
	flag.StringVar(&c.Keys, "keys", "cua", "Keybinding scheme: cua, vim, emacs")
	flag.BoolVar(&c.NoCRT, "no-crt", false, "Skip cool-retro-term auto-launch")
	flag.StringVar(&c.CRTPath, "crt-path", "", "Path to cool-retro-term binary")
	flag.StringVar(&c.Profile, "profile", "Monochrome Green", "cool-retro-term profile")
	flag.Parse()

	// Apply saved config for flags not explicitly set on the command line.
	if saved := loadSaved(); saved != nil {
		explicit := map[string]bool{}
		flag.Visit(func(f *flag.Flag) { explicit[f.Name] = true })
		if !explicit["mode"] && saved.Mode != "" {
			c.Mode = saved.Mode
		}
		if !explicit["speed"] && saved.Speed != "" {
			c.Speed = saved.Speed
		}
		if !explicit["blanks"] && saved.Blanks != 0 {
			c.Blanks = saved.Blanks
		}
		if !explicit["timer"] && saved.Timer != 0 {
			c.Timer = saved.Timer
		}
		if !explicit["no-effects"] && saved.NoEffects {
			c.NoEffects = true
		}
		if !explicit["no-sound"] && saved.NoSound {
			c.NoSound = true
		}
		if !explicit["music"] && saved.Music {
			c.Music = true
		}
		if !explicit["volume"] && saved.Volume != 0 {
			c.Volume = saved.Volume
		}
		if !explicit["audio-device"] && saved.AudioDevice != "" {
			c.AudioDevice = saved.AudioDevice
		}
		if !explicit["keys"] && saved.Keys != "" {
			c.Keys = saved.Keys
		}
		if !explicit["profile"] && saved.Profile != "" {
			c.Profile = saved.Profile
		}
	}

	return c
}

// ParseSpeed parses a speed spec like "3c", "2w", "1l" into (amount, unit).
func ParseSpeed(spec string) (int, string, error) {
	if len(spec) < 2 {
		return 0, "", fmt.Errorf("invalid speed spec: %s", spec)
	}
	unit := spec[len(spec)-1:]
	if unit != "c" && unit != "w" && unit != "l" {
		return 0, "", fmt.Errorf("invalid speed unit %q, must be c/w/l", unit)
	}
	n, err := strconv.Atoi(spec[:len(spec)-1])
	if err != nil {
		return 0, "", fmt.Errorf("invalid speed number: %s", spec)
	}
	return n, unit, nil
}

// ParseBlanksSpec parses "30%" or "30%w" into (percentage, unit).
func ParseBlanksSpec(spec string) (int, string, error) {
	spec = strings.TrimSpace(spec)
	unit := "c" // default: character-level blanks
	if strings.HasSuffix(spec, "%w") {
		unit = "w"
		spec = strings.TrimSuffix(spec, "%w")
	} else if strings.HasSuffix(spec, "%") {
		spec = strings.TrimSuffix(spec, "%")
	}
	n, err := strconv.Atoi(spec)
	if err != nil || n < 0 || n > 100 {
		return 0, "", fmt.Errorf("invalid blanks spec: must be 0-100")
	}
	return n, unit, nil
}
