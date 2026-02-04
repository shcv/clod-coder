package game

import (
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/shcv/clod-coder/internal/config"
	"github.com/shcv/clod-coder/internal/effects"
	"github.com/shcv/clod-coder/internal/keys"
	"github.com/shcv/clod-coder/internal/modes"
	"github.com/shcv/clod-coder/internal/queue"
	"github.com/shcv/clod-coder/internal/server"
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

	// Onboarding wizard
	onboarding       bool
	onboardingStep   int // 0-5
	onboardingCursor int // selection within current step
	setupStatus      config.SetupStatus
	onboardingMsg    string

	// Onboarding extras toggles (step 3)
	obMatrixRain bool
	obMusic      bool
	obSound      bool

	// Config view
	configView      bool
	configCursor    int
	originalProfile string

	// Audio settings sub-page
	audioView      bool
	audioCursor    int
	audioDevices   []string
	audioDeviceIdx int

	// Keybindings
	keyMap keys.KeyMap

	// Filters
	filterMinLen   int
	filterMaxLen   int              // 0 = no max
	filterTools    map[string]bool  // true = intercept, false = pass through
	filterSkipPath []string         // path substrings to auto-skip

	// Server
	server      *server.Server
	program     *tea.Program
	RelaunchFn  func(profile string, cfg config.Config)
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

	needsOnboarding := !config.SetupDone() || !status.AllGood()

	m := Model{
		cfg:          cfg,
		mode:         mode,
		queue:        q,
		commandInput: ti,
		matrixRain:   effects.NewMatrixRain(),
		audio:        effects.NewAudioPlayer(cfg.MusicDir),
		visualizer:   effects.NewAudioVisualizer(32),
		server:       srv,
		onboarding:   needsOnboarding,
		setupStatus:  status,
		keyMap:          km,
		originalProfile: cfg.Profile,
		filterTools:     map[string]bool{"Bash": true, "Write": true, "Edit": true},
		// Wizard defaults
		obMatrixRain: !cfg.NoEffects,
		obMusic:      cfg.Music,
		obSound:      !cfg.NoSound,
	}

	if cfg.Timer > 0 {
		m.timer = effects.NewTimer(cfg.Timer)
	}

	m.audio.SetVolume(cfg.Volume)
	if cfg.AudioDevice != "" {
		m.audio.SetDevice(cfg.AudioDevice)
	}

	// Auto-start music only when not entering wizard
	if cfg.Music && !needsOnboarding {
		m.audio.Play()
	}

	return m
}

// SetProgram stores a reference to the tea.Program for external message injection.
func (m *Model) SetProgram(p *tea.Program) {
	m.program = p
}

// Cfg returns the current config with live audio state synced.
func (m Model) Cfg() config.Config {
	c := m.cfg
	c.Music = m.audio.IsPlaying()
	c.Volume = m.audio.Volume()
	c.AudioDevice = m.audio.Device()
	c.Mode = m.mode.Name()
	c.Speed = m.mode.Spec()
	return c
}

// Init starts the game.
func (m Model) Init() tea.Cmd {
	return tea.Batch(
		animTick(),
		tea.WindowSize(),
	)
}
