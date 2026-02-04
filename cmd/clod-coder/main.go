package main

import (
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/shcv/clod-coder/internal/config"
	"github.com/shcv/clod-coder/internal/game"
	"github.com/shcv/clod-coder/internal/hook"
	"github.com/shcv/clod-coder/internal/queue"
	"github.com/shcv/clod-coder/internal/server"
	"github.com/shcv/clod-coder/music"
)

func main() {
	// Multicall: "clod-coder hook" dispatches to the hook logic
	if len(os.Args) > 1 && os.Args[1] == "hook" {
		hook.Run()
		return
	}

	cfg := config.Parse()

	if !cfg.NoCRT && os.Getenv("CLOD_CODER_IN_CRT") != "1" {
		if crt := findCRT(cfg); crt != "" {
			launchInCRT(crt, cfg)
		}
	}

	q := queue.New()

	// We need a reference to the tea.Program to inject messages,
	// so we use a channel to bridge the gap.
	var prog *tea.Program

	onTask := func() {
		if prog != nil {
			prog.Send(game.TaskReceivedMsg{})
		}
	}

	srv := server.New(cfg.Socket, cfg.Addr, q, onTask)
	if err := srv.Start(); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to start server: %v\n", err)
		os.Exit(1)
	}
	defer srv.Stop()

	// Determine music directory
	if music.Tracks != nil {
		// Embedded music: extract to cache dir
		cfg.MusicDir = extractEmbeddedMusic()
	} else if cfg.MusicDir == "music" {
		// Default value — resolve relative to cwd or exe dir
		musicDir := filepath.Join(mustCwd(), "music")
		if _, err := os.Stat(musicDir); os.IsNotExist(err) {
			if exe, err := os.Executable(); err == nil {
				musicDir = filepath.Join(filepath.Dir(exe), "music")
			}
		}
		cfg.MusicDir = musicDir
	} else if !filepath.IsAbs(cfg.MusicDir) {
		cfg.MusicDir = filepath.Join(mustCwd(), cfg.MusicDir)
	}

	// Check setup prerequisites
	status := config.DetectSetup(cfg.Socket)

	m := game.New(cfg, q, srv, status)
	m.RelaunchFn = func(profile string, c config.Config) {
		config.Save(c)
		RelaunchWithProfile(profile, srv)
	}

	prog = tea.NewProgram(m,
		tea.WithAltScreen(),
		tea.WithMouseCellMotion(),
	)
	m.SetProgram(prog)

	fmt.Fprintf(os.Stderr, "clod-coder listening on %s and %s\n", cfg.Socket, srv.Addr)

	finalModel, err := prog.Run()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	if m, ok := finalModel.(game.Model); ok {
		config.Save(m.Cfg())
	}
}

func extractEmbeddedMusic() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	cacheDir := filepath.Join(home, ".cache", "clod-coder", "music")
	if err := os.MkdirAll(cacheDir, 0755); err != nil {
		return ""
	}

	entries, err := fs.ReadDir(music.Tracks, ".")
	if err != nil {
		return cacheDir
	}

	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		dst := filepath.Join(cacheDir, e.Name())

		// Skip if already exists with matching size
		srcInfo, err := e.Info()
		if err != nil {
			continue
		}
		if dstInfo, err := os.Stat(dst); err == nil && dstInfo.Size() == srcInfo.Size() {
			continue
		}

		data, err := fs.ReadFile(music.Tracks, e.Name())
		if err != nil {
			continue
		}
		os.WriteFile(dst, data, 0644)
	}

	return cacheDir
}

func mustCwd() string {
	dir, err := os.Getwd()
	if err != nil {
		return "."
	}
	return dir
}

// findCRT searches for the cool-retro-term binary in priority order:
// 1. -crt-path flag, 2. build-time default, 3. next to own binary, 4. PATH
func findCRT(cfg config.Config) string {
	candidates := []string{cfg.CRTPath, config.DefaultCRTPath}

	if exe, err := os.Executable(); err == nil {
		candidates = append(candidates, filepath.Join(filepath.Dir(exe), "cool-retro-term"))
	}

	for _, p := range candidates {
		if p == "" {
			continue
		}
		if _, err := os.Stat(p); err == nil {
			abs, err := filepath.Abs(p)
			if err == nil {
				return abs
			}
			return p
		}
	}

	if p, err := exec.LookPath("cool-retro-term"); err == nil {
		return p
	}
	return ""
}

// launchInCRT re-execs the current process inside cool-retro-term.
func launchInCRT(crt string, cfg config.Config) {
	self, err := os.Executable()
	if err != nil {
		return
	}
	self, err = filepath.EvalSymlinks(self)
	if err != nil {
		return
	}

	// Build args: cool-retro-term --profile <name> -e /path/to/clod-coder -no-crt [original flags...]
	args := []string{crt, "--profile", cfg.Profile, "-e", self, "-no-crt"}
	args = append(args, os.Args[1:]...)

	os.Setenv("CLOD_CODER_IN_CRT", "1")
	syscall.Exec(crt, args, os.Environ())
}

// RelaunchWithProfile spawns a new game process with the given profile,
// then the caller should exit so the old CRT window closes.
func RelaunchWithProfile(profile string, srv *server.Server) {
	srv.Stop()
	self, err := os.Executable()
	if err != nil {
		return
	}
	self, err = filepath.EvalSymlinks(self)
	if err != nil {
		return
	}

	args := rebuildArgs(os.Args[1:], profile)
	args = stripFlag(args, "-no-crt")
	env := filterEnv(os.Environ(), "CLOD_CODER_IN_CRT")

	cmd := exec.Command(self, args...)
	cmd.Env = env
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	devnull, _ := os.Open(os.DevNull)
	cmd.Stdout = devnull
	cmd.Stderr = devnull
	cmd.Start()
}

// stripFlag removes all occurrences of a flag from an argument list.
func stripFlag(args []string, name string) []string {
	var out []string
	for _, a := range args {
		if a != name {
			out = append(out, a)
		}
	}
	return out
}

// rebuildArgs replaces or appends -profile in the argument list.
func rebuildArgs(args []string, profile string) []string {
	var out []string
	found := false
	for i := 0; i < len(args); i++ {
		if args[i] == "-profile" && i+1 < len(args) {
			out = append(out, "-profile", profile)
			i++ // skip old value
			found = true
		} else {
			out = append(out, args[i])
		}
	}
	if !found {
		out = append(out, "-profile", profile)
	}
	return out
}

// filterEnv returns env without the named variable.
func filterEnv(env []string, name string) []string {
	prefix := name + "="
	var out []string
	for _, e := range env {
		if len(e) >= len(prefix) && e[:len(prefix)] == prefix {
			continue
		}
		out = append(out, e)
	}
	return out
}
