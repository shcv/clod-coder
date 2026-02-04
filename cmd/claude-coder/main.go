package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/shcv/claude-coder/internal/config"
	"github.com/shcv/claude-coder/internal/game"
	"github.com/shcv/claude-coder/internal/queue"
	"github.com/shcv/claude-coder/internal/server"
)

func main() {
	cfg := config.Parse()

	if !cfg.NoCRT && os.Getenv("CLAUDE_CODER_IN_CRT") != "1" {
		if crt := findCRT(cfg); crt != "" {
			launchInCRT(crt)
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
	musicDir := filepath.Join(mustCwd(), "music")
	if _, err := os.Stat(musicDir); os.IsNotExist(err) {
		// Try alongside the binary
		if exe, err := os.Executable(); err == nil {
			musicDir = filepath.Join(filepath.Dir(exe), "music")
		}
	}
	cfg.MusicDir = musicDir

	// Check setup prerequisites
	status := config.DetectSetup(cfg.Socket)

	m := game.New(cfg, q, srv, status)

	prog = tea.NewProgram(m,
		tea.WithAltScreen(),
		tea.WithMouseCellMotion(),
	)
	m.SetProgram(prog)

	fmt.Fprintf(os.Stderr, "claude-coder listening on %s and %s\n", cfg.Socket, srv.Addr)

	if _, err := prog.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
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
func launchInCRT(crt string) {
	self, err := os.Executable()
	if err != nil {
		return
	}
	self, err = filepath.EvalSymlinks(self)
	if err != nil {
		return
	}

	// Build args: cool-retro-term -e /path/to/claude-coder -no-crt [original flags...]
	args := []string{crt, "-e", self, "-no-crt"}
	args = append(args, os.Args[1:]...)

	os.Setenv("CLAUDE_CODER_IN_CRT", "1")
	syscall.Exec(crt, args, os.Environ())
}
