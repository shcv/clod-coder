package main

import (
	"fmt"
	"os"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/shcv/claude-coder/internal/config"
	"github.com/shcv/claude-coder/internal/game"
	"github.com/shcv/claude-coder/internal/queue"
	"github.com/shcv/claude-coder/internal/server"
)

func main() {
	cfg := config.Parse()

	q := queue.New()

	// We need a reference to the tea.Program to inject messages,
	// so we use a channel to bridge the gap.
	var prog *tea.Program

	onTask := func() {
		if prog != nil {
			prog.Send(game.TaskReceivedMsg{})
		}
	}

	srv := server.New(cfg.Socket, q, onTask)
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

	fmt.Fprintf(os.Stderr, "claude-coder listening on %s\n", cfg.Socket)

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
