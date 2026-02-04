package game

import (
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/shcv/claude-coder/internal/config"
	"github.com/shcv/claude-coder/internal/effects"
	"github.com/shcv/claude-coder/internal/keys"
	"github.com/shcv/claude-coder/internal/modes"
	"github.com/shcv/claude-coder/internal/queue"
	"github.com/shcv/claude-coder/internal/server"
)

// Model is the top-level Bubbletea model for the game.
type Model struct {
	// Terminal
	width  int
	height int

	// Game
	mode    modes.Mode
	cfg     config.Config
	queue   *queue.Queue
	current *queue.Task

	// Typing state
	buffer string // full text to type
	cursor int    // current rune position

	// UI
	paused       bool
	commandInput textinput.Model
	commandMode  bool
	showStats    bool
	statusMsg    string // temporary status message
	statusExpiry time.Time

	// Effects
	matrixRain  *effects.MatrixRain
	timer       *effects.Timer
	audio       *effects.AudioPlayer
	visualizer  *effects.AudioVisualizer

	// Stats
	startTime  time.Time
	charsTyped int
	errors     int
	tasksTotal int

	// Onboarding
	onboarding    bool
	setupStatus   config.SetupStatus
	onboardingMsg string

	// Config view
	configView   bool
	configCursor int

	// Keybindings
	keyMap keys.KeyMap

	// Server
	server  *server.Server
	program *tea.Program
}

// New creates a new game model.
func New(cfg config.Config, q *queue.Queue, srv *server.Server, status config.SetupStatus) Model {
	ti := textinput.New()
	ti.Prompt = "> "
	ti.Placeholder = "type a command..."
	ti.CharLimit = 256

	var mode modes.Mode
	switch cfg.Mode {
	case "predictive":
		mode = modes.NewPredictive(cfg.Speed)
	case "blanks":
		mode = modes.NewBlanks(cfg.Blanks, "c")
	default:
		mode = modes.NewLeet(cfg.Speed)
	}

	km := keys.ForScheme(cfg.Keys).WithOverrides()

	m := Model{
		cfg:          cfg,
		mode:         mode,
		queue:        q,
		commandInput: ti,
		matrixRain:   effects.NewMatrixRain(),
		audio:        effects.NewAudioPlayer(cfg.MusicDir),
		visualizer:   effects.NewAudioVisualizer(32),
		server:       srv,
		onboarding:   !status.AllGood(),
		setupStatus:  status,
		keyMap:       km,
	}

	if cfg.Timer > 0 {
		m.timer = effects.NewTimer(cfg.Timer)
	}

	// Auto-start music if requested
	if cfg.Music {
		m.audio.Play()
	}

	return m
}

// SetProgram stores a reference to the tea.Program for external message injection.
func (m *Model) SetProgram(p *tea.Program) {
	m.program = p
}

// Init starts the game.
func (m Model) Init() tea.Cmd {
	return tea.Batch(
		animTick(),
		tea.WindowSize(),
	)
}
