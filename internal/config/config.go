package config

import (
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
	Mode      string
	Speed     string
	Blanks    int
	Timer     int
	NoEffects bool
	NoSound   bool
	Socket    string
	Addr      string
	MusicDir  string
	Music     bool
	Keys      string
	NoCRT     bool
	CRTPath   string
}

func DefaultSocket() string {
	if dir := os.Getenv("XDG_RUNTIME_DIR"); dir != "" {
		return filepath.Join(dir, "claude-coder.sock")
	}
	return fmt.Sprintf("/tmp/claude-coder-%s.sock", os.Getenv("USER"))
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
	flag.StringVar(&c.Keys, "keys", "cua", "Keybinding scheme: cua, vim, emacs")
	flag.BoolVar(&c.NoCRT, "no-crt", false, "Skip cool-retro-term auto-launch")
	flag.StringVar(&c.CRTPath, "crt-path", "", "Path to cool-retro-term binary")
	flag.Parse()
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
