package effects

import (
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"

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
}

func NewAudioPlayer(musicDir string) *AudioPlayer {
	ap := &AudioPlayer{musicDir: musicDir}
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

// Play starts playing music. Uses mpv, paplay, or aplay as available.
func (ap *AudioPlayer) Play() {
	ap.mu.Lock()
	defer ap.mu.Unlock()

	if ap.playing || len(ap.files) == 0 {
		return
	}

	ap.current = ap.files[ap.index]
	ap.index = (ap.index + 1) % len(ap.files)

	// Try mpv first (supports most formats, can loop)
	if path, err := exec.LookPath("mpv"); err == nil {
		ap.cmd = exec.Command(path, "--no-video", "--loop-playlist", "--quiet", ap.musicDir)
		ap.cmd.Stdout = nil
		ap.cmd.Stderr = nil
		if err := ap.cmd.Start(); err == nil {
			ap.playing = true
			return
		}
	}

	// Fallback: play single file with ffplay
	if path, err := exec.LookPath("ffplay"); err == nil {
		ap.cmd = exec.Command(path, "-nodisp", "-autoexit", "-loop", "0", ap.current)
		ap.cmd.Stdout = nil
		ap.cmd.Stderr = nil
		if err := ap.cmd.Start(); err == nil {
			ap.playing = true
			return
		}
	}
}

// Stop stops music playback.
func (ap *AudioPlayer) Stop() {
	ap.mu.Lock()
	defer ap.mu.Unlock()

	if ap.cmd != nil && ap.cmd.Process != nil {
		ap.cmd.Process.Kill()
		ap.cmd.Wait()
	}
	ap.playing = false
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

// Tick updates the visualizer with simulated audio levels.
// Since we can't easily read audio levels from mpv, we simulate reactive bars.
func (v *AudioVisualizer) Tick(active bool) {
	for i := range v.bars {
		if active {
			// Generate new random targets periodically
			if rand.Float64() < 0.3 {
				v.target[i] = rand.Float64()
			}
			// Smooth interpolation toward target
			v.bars[i] += (v.target[i] - v.bars[i]) * 0.3
		} else {
			// Decay when not active
			v.bars[i] *= 0.85
			v.target[i] = 0
		}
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

