package effects

import (
	"fmt"
	"math/rand"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Katakana + latin characters for the rain effect
const matrixChars = "ﾊﾐﾋｰｳｼﾅﾓﾆｻﾜﾂｵﾘｱﾎﾃﾏｹﾒｴｶｷﾑﾕﾗｾﾈｽﾀﾇﾍ0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ"

var matrixRunes = []rune(matrixChars)

type column struct {
	pos    int  // current head position (row)
	speed  int  // rows per tick
	length int  // trail length
	active bool // whether this column is dropping
	delay  int  // ticks until activation
	chars  []rune
}

// MatrixRain renders the classic matrix digital rain effect.
type MatrixRain struct {
	cols    []column
	grid    [][]rune
	width   int
	height  int
	ticks   int
}

func NewMatrixRain() *MatrixRain {
	return &MatrixRain{}
}

func (m *MatrixRain) Resize(width, height int) {
	if width == m.width && height == m.height {
		return
	}
	m.width = width
	m.height = height

	m.grid = make([][]rune, height)
	for i := range m.grid {
		m.grid[i] = make([]rune, width)
	}

	m.cols = make([]column, width)
	for i := range m.cols {
		m.cols[i] = column{
			pos:    -rand.Intn(height),
			speed:  1 + rand.Intn(2),
			length: 4 + rand.Intn(height/2),
			active: rand.Float64() < 0.6,
			delay:  rand.Intn(20),
			chars:  make([]rune, height),
		}
		for j := range m.cols[i].chars {
			m.cols[i].chars[j] = matrixRunes[rand.Intn(len(matrixRunes))]
		}
	}
}

func (m *MatrixRain) Tick() {
	m.ticks++
	for i := range m.cols {
		c := &m.cols[i]
		if c.delay > 0 {
			c.delay--
			continue
		}
		if !c.active {
			if rand.Float64() < 0.02 {
				c.active = true
				c.pos = -rand.Intn(5)
				c.length = 4 + rand.Intn(m.height/2)
				c.speed = 1 + rand.Intn(2)
			}
			continue
		}

		c.pos += c.speed

		// Randomize some chars in the trail
		if rand.Float64() < 0.1 && c.pos >= 0 && c.pos < m.height {
			row := c.pos % m.height
			if row >= 0 {
				c.chars[row] = matrixRunes[rand.Intn(len(matrixRunes))]
			}
		}

		// Deactivate if fully off screen
		if c.pos-c.length > m.height {
			c.active = false
		}
	}
}

func (m *MatrixRain) View(width, height int) string {
	if width != m.width || height != m.height {
		m.Resize(width, height)
	}

	headStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("15")).Bold(true)

	var b strings.Builder
	b.Grow(width * height * 4)

	for row := 0; row < height; row++ {
		for col := 0; col < width && col < len(m.cols); col++ {
			c := &m.cols[col]
			if !c.active || c.delay > 0 {
				b.WriteRune(' ')
				continue
			}

			dist := c.pos - row
			if dist < 0 || dist > c.length {
				b.WriteRune(' ')
				continue
			}

			ch := c.chars[row%len(c.chars)]

			if dist == 0 {
				// Head: bright white
				b.WriteString(headStyle.Render(string(ch)))
			} else {
				// Trail: fade from bright green to dark
				intensity := 255 - (dist * 200 / c.length)
				if intensity < 30 {
					intensity = 30
				}
				color := lipgloss.Color(fmt.Sprintf("#00%02x00", intensity))
				style := lipgloss.NewStyle().Foreground(color)
				b.WriteString(style.Render(string(ch)))
			}
		}
		if row < height-1 {
			b.WriteRune('\n')
		}
	}

	return b.String()
}

