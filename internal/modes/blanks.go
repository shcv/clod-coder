package modes

import (
	"fmt"
	"math/rand"
	"strings"
	"unicode"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/shcv/claude-coder/internal/config"
)

// Blanks hides a percentage of characters/words. Player must type blanked positions correctly.
// Non-blank positions auto-advance.
type Blanks struct {
	percentage int
	unit       string // "c" or "w"
	blankMap   []bool // true = this rune position is blanked
}

func NewBlanks(pct int, unit string) *Blanks {
	if unit == "" {
		unit = "c"
	}
	return &Blanks{percentage: pct, unit: unit}
}

func (b *Blanks) Name() string {
	return "blanks"
}

func (b *Blanks) Spec() string {
	u := ""
	if b.unit == "w" {
		u = "w"
	}
	return fmt.Sprintf("%d%%%s", b.percentage, u)
}

func (b *Blanks) HandleKey(msg tea.KeyMsg, buffer string, cursor int) Result {
	bufRunes := []rune(buffer)
	bufLen := len(bufRunes)
	if cursor >= bufLen {
		return Result{NewCursor: cursor}
	}

	// Skip non-blank positions (they auto-advance in the view)
	// Find the next blank position from cursor
	pos := cursor
	for pos < bufLen && !b.IsBlank(pos) {
		pos++
	}
	if pos >= bufLen {
		// No more blanks - task is done
		return Result{NewCursor: bufLen}
	}

	expected := bufRunes[pos]
	var typed rune
	switch msg.Type {
	case tea.KeyRunes:
		if len(msg.Runes) > 0 {
			typed = msg.Runes[0]
		}
	case tea.KeySpace:
		typed = ' '
	case tea.KeyEnter:
		typed = '\n'
	case tea.KeyTab:
		typed = '\t'
	default:
		return Result{NewCursor: cursor}
	}

	if typed == expected {
		// Advance past this blank and any following non-blanks
		newCursor := pos + 1
		for newCursor < bufLen && !b.IsBlank(newCursor) {
			newCursor++
		}
		return Result{NewCursor: newCursor}
	}
	return Result{NewCursor: cursor, Blocked: true}
}

func (b *Blanks) Configure(args string) error {
	pct, unit, err := config.ParseBlanksSpec(args)
	if err != nil {
		return err
	}
	b.percentage = pct
	b.unit = unit
	return nil
}

func (b *Blanks) Init(buffer string) (string, int) {
	bufRunes := []rune(buffer)
	bufLen := len(bufRunes)
	b.blankMap = make([]bool, bufLen)

	if b.unit == "w" {
		b.initWordBlanks(buffer, bufRunes)
	} else {
		b.initCharBlanks(bufRunes)
	}

	// Find first blank position (or 0)
	startCursor := 0
	for i := 0; i < bufLen; i++ {
		if b.IsBlank(i) {
			startCursor = i
			break
		}
	}
	return buffer, startCursor
}

func (b *Blanks) initCharBlanks(bufRunes []rune) {
	// Only blank non-whitespace characters
	var candidates []int
	for i, r := range bufRunes {
		if !unicode.IsSpace(r) {
			candidates = append(candidates, i)
		}
	}
	numBlanks := len(candidates) * b.percentage / 100
	rand.Shuffle(len(candidates), func(i, j int) {
		candidates[i], candidates[j] = candidates[j], candidates[i]
	})
	for i := 0; i < numBlanks && i < len(candidates); i++ {
		b.blankMap[candidates[i]] = true
	}
}

func (b *Blanks) initWordBlanks(buffer string, bufRunes []rune) {
	// Find word boundaries, blank entire words
	words := findWordSpans(buffer)
	numBlanks := len(words) * b.percentage / 100
	rand.Shuffle(len(words), func(i, j int) {
		words[i], words[j] = words[j], words[i]
	})
	for i := 0; i < numBlanks && i < len(words); i++ {
		for pos := words[i].start; pos < words[i].end; pos++ {
			b.blankMap[pos] = true
		}
	}
}

// IsBlank returns whether position i is blanked.
func (b *Blanks) IsBlank(i int) bool {
	if i < 0 || i >= len(b.blankMap) {
		return false
	}
	return b.blankMap[i]
}

type wordSpan struct {
	start, end int // rune indices
}

func findWordSpans(s string) []wordSpan {
	var spans []wordSpan
	runes := []rune(s)
	inWord := false
	start := 0
	for i, r := range runes {
		if unicode.IsSpace(r) || strings.ContainsRune("{}()[];,.", r) {
			if inWord {
				spans = append(spans, wordSpan{start, i})
				inWord = false
			}
		} else {
			if !inWord {
				start = i
				inWord = true
			}
		}
	}
	if inWord {
		spans = append(spans, wordSpan{start, len(runes)})
	}
	return spans
}
