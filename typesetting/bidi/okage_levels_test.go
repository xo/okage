package bidi

import (
	"slices"
	"strings"
	"testing"
	"time"
)

// TestLevels checks the levels of each paragraph of a text (D123).
func TestLevels(t *testing.T) {
	for _, c := range []struct {
		text string
		want []Level
	}{
		{"", nil},
		{"ab", []Level{0, 0}},
		{"a א", []Level{0, 0, 1}},
		// Clause 4 of rule L1 does not apply to the space at the end.
		{"\u202bא \u202c", []Level{0, 1, 1, 1}},
		// Each paragraph starts at the level 0.
		{"א1\nא", []Level{1, 2, 0, 1}},
		// A tab goes back to the level of the paragraph.
		{"א \tא", []Level{1, 0, 0, 1}},
	} {
		var p Paragraph
		if got := p.Levels([]rune(c.text)); !slices.Equal(got, c.want) {
			t.Errorf("%+q: got %v, want %v", c.text, got, c.want)
		}
	}
}

// TestLevelsManyParagraphs checks that the time does not grow with the square
// of the number of paragraphs.
func TestLevelsManyParagraphs(t *testing.T) {
	text := []rune(strings.Repeat("א\n", 200_000))
	start := time.Now()
	if got := len(new(Paragraph).Levels(text)); got != len(text) {
		t.Errorf("got %d levels, want %d", got, len(text))
	}
	if d := time.Since(start); d > 20*time.Second {
		t.Errorf("the levels took %v", d)
	}
}
