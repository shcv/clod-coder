package effects

import (
	"bufio"
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/charmbracelet/lipgloss"
)

// AudioPlayer manages background music playback.
type AudioPlayer struct {
	mu       sync.Mutex
	cmd      *exec.Cmd
	musicDir string
	playing  bool
	current  string
	files    []string
	index    int
	volume   int
	device   string
	err      string
	devices  []string

	// mpv IPC for audio levels
	ipcPath   string
	ipcConn   net.Conn
	rmsLevel  float64
	peakLevel float64
	levelMu   sync.Mutex
	ipcDone   chan struct{}
	useMpv    bool
}

func NewAudioPlayer(musicDir string) *AudioPlayer {
	ap := &AudioPlayer{musicDir: musicDir, volume: 80}
	ap.scanFiles()
	return ap
}

func (ap *AudioPlayer) scanFiles() {
	entries, err := os.ReadDir(ap.musicDir)
	if err != nil {
		return
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		ext := strings.ToLower(filepath.Ext(e.Name()))
		switch ext {
		case ".mp3", ".ogg", ".wav", ".flac", ".m4a", ".opus":
			ap.files = append(ap.files, filepath.Join(ap.musicDir, e.Name()))
		}
	}
}

// Play starts playing music. Uses mpv or ffplay as available.
func (ap *AudioPlayer) Play() {
	ap.mu.Lock()
	defer ap.mu.Unlock()

	if ap.playing || len(ap.files) == 0 {
		return
	}

	ap.err = ""
	ap.current = ap.files[ap.index]
	ap.index = (ap.index + 1) % len(ap.files)

	devnull, err := os.Open(os.DevNull)
	if err != nil {
		ap.err = "cannot open /dev/null"
		return
	}

	// Try mpv first (supports most formats, can loop)
	if path, err := exec.LookPath("mpv"); err == nil {
		ap.ipcPath = mpvSocketPath()
		args := []string{"--no-video", "--no-terminal", "--loop-playlist", "--quiet",
			fmt.Sprintf("--volume=%d", ap.volume),
			"--input-ipc-server=" + ap.ipcPath,
			"--af=lavfi=[astats=metadata=1:reset=1]"}
		if ap.device != "" {
			args = append(args, "--audio-device="+ap.device)
		}
		args = append(args, ap.musicDir)
		ap.cmd = exec.Command(path, args...)
		ap.cmd.Stdout = devnull
		ap.cmd.Stderr = devnull
		if err := ap.cmd.Start(); err == nil {
			ap.playing = true
			ap.useMpv = true
			ap.ipcDone = make(chan struct{})
			go ap.ipcReader()
			return
		} else {
			ap.err = "mpv: " + err.Error()
		}
	}

	// Fallback: play single file with ffplay
	if path, err := exec.LookPath("ffplay"); err == nil {
		ap.cmd = exec.Command(path, "-nodisp", "-autoexit", "-loop", "0",
			"-volume", fmt.Sprintf("%d", ap.volume), ap.current)
		ap.cmd.Stdout = devnull
		ap.cmd.Stderr = devnull
		if err := ap.cmd.Start(); err == nil {
			ap.playing = true
			return
		} else {
			ap.err = "ffplay: " + err.Error()
		}
	}

	devnull.Close()

	if ap.err == "" {
		ap.err = "no audio player found (install mpv or ffplay)"
	}
}

// Stop stops music playback.
func (ap *AudioPlayer) Stop() {
	ap.mu.Lock()
	defer ap.mu.Unlock()

	ap.cleanupIPC()
	if ap.cmd != nil && ap.cmd.Process != nil {
		ap.cmd.Process.Kill()
		ap.cmd.Wait()
	}
	ap.playing = false
	ap.useMpv = false
	ap.cmd = nil
}

// Toggle starts or stops music.
func (ap *AudioPlayer) Toggle() {
	ap.mu.Lock()
	isPlaying := ap.playing
	ap.mu.Unlock()

	if isPlaying {
		ap.Stop()
	} else {
		ap.Play()
	}
}

// IsPlaying returns whether music is currently playing.
func (ap *AudioPlayer) IsPlaying() bool {
	ap.mu.Lock()
	defer ap.mu.Unlock()
	return ap.playing
}

// HasFiles returns whether any music files were found.
func (ap *AudioPlayer) HasFiles() bool {
	return len(ap.files) > 0
}

// Volume returns the current volume level (0-100).
func (ap *AudioPlayer) Volume() int {
	ap.mu.Lock()
	defer ap.mu.Unlock()
	return ap.volume
}

// SetVolume sets the volume and restarts playback if playing.
func (ap *AudioPlayer) SetVolume(v int) {
	if v < 0 {
		v = 0
	}
	if v > 100 {
		v = 100
	}
	ap.mu.Lock()
	ap.volume = v
	wasPlaying := ap.playing
	ap.mu.Unlock()

	if wasPlaying {
		ap.Stop()
		ap.Play()
	}
}

// Device returns the current audio device name.
func (ap *AudioPlayer) Device() string {
	ap.mu.Lock()
	defer ap.mu.Unlock()
	return ap.device
}

// SetDevice sets the audio device and restarts playback if playing.
func (ap *AudioPlayer) SetDevice(d string) {
	ap.mu.Lock()
	ap.device = d
	wasPlaying := ap.playing
	ap.mu.Unlock()

	if wasPlaying {
		ap.Stop()
		ap.Play()
	}
}

// Error returns the last error message, if any.
func (ap *AudioPlayer) Error() string {
	ap.mu.Lock()
	defer ap.mu.Unlock()
	return ap.err
}

// ListDevices returns available audio devices from mpv.
// Results are cached after the first call.
func (ap *AudioPlayer) ListDevices() []string {
	ap.mu.Lock()
	if ap.devices != nil {
		devs := ap.devices
		ap.mu.Unlock()
		return devs
	}
	ap.mu.Unlock()

	path, err := exec.LookPath("mpv")
	if err != nil {
		return nil
	}

	cmd := exec.Command(path, "--no-terminal", "--audio-device=help")
	devnull, _ := os.Open(os.DevNull)
	cmd.Stderr = devnull
	out, err := cmd.Output()
	devnull.Close()
	if err != nil {
		return nil
	}

	var devices []string
	scanner := bufio.NewScanner(strings.NewReader(string(out)))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		// mpv outputs lines like:  'alsa/default' (Default)
		if strings.HasPrefix(line, "'") {
			if idx := strings.Index(line[1:], "'"); idx > 0 {
				devices = append(devices, line[1:idx+1])
			}
		}
	}

	ap.mu.Lock()
	ap.devices = devices
	ap.mu.Unlock()
	return devices
}

// Levels returns the current RMS and peak audio levels (0.0-1.0).
func (ap *AudioPlayer) Levels() (rms, peak float64) {
	ap.levelMu.Lock()
	defer ap.levelMu.Unlock()
	return ap.rmsLevel, ap.peakLevel
}

func mpvSocketPath() string {
	dir := os.Getenv("XDG_RUNTIME_DIR")
	if dir == "" {
		dir = "/tmp"
	}
	return filepath.Join(dir, "clod-coder-mpv.sock")
}

// ipcReader connects to the mpv IPC socket and reads audio level metadata.
func (ap *AudioPlayer) ipcReader() {
	defer func() {
		if ap.ipcDone != nil {
			close(ap.ipcDone)
		}
	}()

	// mpv needs a moment to create the socket
	var conn net.Conn
	for i := 0; i < 20; i++ {
		time.Sleep(100 * time.Millisecond)
		var err error
		conn, err = net.Dial("unix", ap.ipcPath)
		if err == nil {
			break
		}
	}
	if conn == nil {
		return
	}

	ap.mu.Lock()
	ap.ipcConn = conn
	ap.mu.Unlock()

	// Request af-metadata observation
	cmd := `{"command": ["observe_property", 1, "af-metadata"]}` + "\n"
	if _, err := conn.Write([]byte(cmd)); err != nil {
		return
	}

	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		line := scanner.Bytes()
		ap.parseIPCLine(line)
	}
}

// mpvIPCEvent represents an mpv IPC JSON response.
type mpvIPCEvent struct {
	Event string                 `json:"event"`
	Name  string                 `json:"name"`
	Data  map[string]string      `json:"data"`
}

func (ap *AudioPlayer) parseIPCLine(line []byte) {
	var ev mpvIPCEvent
	if err := json.Unmarshal(line, &ev); err != nil {
		return
	}
	if ev.Name != "af-metadata" || ev.Data == nil {
		return
	}

	rmsDB := parseFloat(ev.Data["lavfi.astats.Overall.RMS_level"])
	peakDB := parseFloat(ev.Data["lavfi.astats.Overall.Peak_level"])

	// Convert dB to linear (0.0-1.0): level = 10^(db/20)
	rms := dbToLinear(rmsDB)
	peak := dbToLinear(peakDB)

	ap.levelMu.Lock()
	ap.rmsLevel = rms
	ap.peakLevel = peak
	ap.levelMu.Unlock()
}

func parseFloat(s string) float64 {
	var v float64
	fmt.Sscanf(s, "%f", &v)
	return v
}

func dbToLinear(db float64) float64 {
	if db <= -70 {
		return 0
	}
	if db >= 0 {
		return 1
	}
	return math.Pow(10, db/20)
}

func (ap *AudioPlayer) cleanupIPC() {
	if ap.ipcConn != nil {
		ap.ipcConn.Close()
		ap.ipcConn = nil
	}
	if ap.ipcDone != nil {
		<-ap.ipcDone
		ap.ipcDone = nil
	}
	if ap.ipcPath != "" {
		os.Remove(ap.ipcPath)
		ap.ipcPath = ""
	}
	ap.levelMu.Lock()
	ap.rmsLevel = 0
	ap.peakLevel = 0
	ap.levelMu.Unlock()
}

// AudioVisualizer renders a simple bar-based audio visualizer.
type AudioVisualizer struct {
	bars    []float64
	target  []float64
	numBars int
}

func NewAudioVisualizer(numBars int) *AudioVisualizer {
	return &AudioVisualizer{
		bars:    make([]float64, numBars),
		target:  make([]float64, numBars),
		numBars: numBars,
	}
}

// Tick updates the visualizer bars. When rms > 0 or peak > 0, uses real audio
// levels with bell-curve spectral distribution. Otherwise falls back to random.
func (v *AudioVisualizer) Tick(active bool, rms, peak float64) {
	if !active {
		for i := range v.bars {
			v.bars[i] *= 0.85
			v.target[i] = 0
		}
		return
	}

	hasReal := rms > 0.001 || peak > 0.001

	for i := range v.bars {
		if hasReal {
			// Bell curve: bars near center get more energy
			center := float64(v.numBars) / 2
			dist := math.Abs(float64(i)-center) / center
			bellWeight := math.Exp(-2.5 * dist * dist)

			v.target[i] = rms*bellWeight + rand.Float64()*peak*0.15
			if v.target[i] > 1 {
				v.target[i] = 1
			}
		} else {
			// Fallback: random simulation
			if rand.Float64() < 0.3 {
				v.target[i] = rand.Float64()
			}
		}
		v.bars[i] += (v.target[i] - v.bars[i]) * 0.3
	}
}

func (v *AudioVisualizer) View(width, maxHeight int) string {
	if width < v.numBars {
		return ""
	}

	barWidth := width / v.numBars
	if barWidth < 1 {
		barWidth = 1
	}

	barChars := []string{"▁", "▂", "▃", "▄", "▅", "▆", "▇", "█"}

	var lines []string
	for row := maxHeight - 1; row >= 0; row-- {
		var b strings.Builder
		threshold := float64(row) / float64(maxHeight)
		for i := 0; i < v.numBars && i*barWidth < width; i++ {
			level := v.bars[i]
			for w := 0; w < barWidth && i*barWidth+w < width; w++ {
				if level > threshold {
					// Pick bar character based on how far above threshold
					charIdx := int((level - threshold) * float64(len(barChars)) * float64(maxHeight))
					if charIdx >= len(barChars) {
						charIdx = len(barChars) - 1
					}
					if charIdx < 0 {
						charIdx = 0
					}
					// Color based on height: green -> cyan -> magenta
					hue := float64(i) / float64(v.numBars) * 300
					r, g, bb := hslToRGB(hue/360, 0.8, 0.5)
					color := lipgloss.Color(fmt.Sprintf("#%02x%02x%02x", r, g, bb))
					style := lipgloss.NewStyle().Foreground(color)
					b.WriteString(style.Render(barChars[charIdx]))
				} else {
					b.WriteRune(' ')
				}
			}
		}
		lines = append(lines, b.String())
	}

	return strings.Join(lines, "\n")
}

// ViewLine renders a compact single-line visualizer using the full width.
// Each column gets one block character (▁▂▃▄▅▆▇█) based on level.
func (v *AudioVisualizer) ViewLine(width int) string {
	if width <= 0 {
		return ""
	}

	barChars := []rune{'▁', '▂', '▃', '▄', '▅', '▆', '▇', '█'}

	var b strings.Builder
	for col := 0; col < width; col++ {
		// Map column to bar index
		barIdx := col * v.numBars / width
		if barIdx >= v.numBars {
			barIdx = v.numBars - 1
		}
		level := v.bars[barIdx]

		charIdx := int(level * float64(len(barChars)-1))
		if charIdx < 0 {
			charIdx = 0
		}
		if charIdx >= len(barChars) {
			charIdx = len(barChars) - 1
		}

		hue := float64(col) / float64(width) * 300
		r, g, bb := hslToRGB(hue/360, 0.8, 0.5)
		color := lipgloss.Color(fmt.Sprintf("#%02x%02x%02x", r, g, bb))
		style := lipgloss.NewStyle().Foreground(color)
		b.WriteString(style.Render(string(barChars[charIdx])))
	}

	return b.String()
}

func hslToRGB(h, s, l float64) (uint8, uint8, uint8) {
	if s == 0 {
		v := uint8(l * 255)
		return v, v, v
	}

	var q float64
	if l < 0.5 {
		q = l * (1 + s)
	} else {
		q = l + s - l*s
	}
	p := 2*l - q

	r := hueToRGB(p, q, h+1.0/3.0)
	g := hueToRGB(p, q, h)
	b := hueToRGB(p, q, h-1.0/3.0)

	return uint8(r * 255), uint8(g * 255), uint8(b * 255)
}

func hueToRGB(p, q, t float64) float64 {
	if t < 0 {
		t += 1
	}
	if t > 1 {
		t -= 1
	}
	if t < 1.0/6.0 {
		return p + (q-p)*6*t
	}
	if t < 1.0/2.0 {
		return q
	}
	if t < 2.0/3.0 {
		return p + (q-p)*(2.0/3.0-t)*6
	}
	return p
}
