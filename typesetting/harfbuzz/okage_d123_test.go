package harfbuzz

import (
	"bytes"
	"os"
	"slices"
	"testing"

	"github.com/xo/okage/typesetting/font"
	"github.com/xo/okage/typesetting/language"
)

// shapeD123 shapes text with a font of the tests of svg, and returns the
// clusters.
func shapeD123(t *testing.T, name, text string, dir Direction, script language.Script) []int {
	t.Helper()
	data, err := os.ReadFile("../../svg/testdata/fonts/" + name)
	if err != nil {
		t.Fatal(err)
	}
	face, err := font.ParseTTF(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	b := NewBuffer()
	b.ClusterLevel = MonotoneCharacters
	b.AddRunes([]rune(text), 0, -1)
	b.Props = SegmentProperties{Direction: dir, Script: script}
	b.Shape(NewFont(face), nil)
	var out []int
	for _, g := range b.Info {
		out = append(out, g.Cluster)
	}
	return out
}

// TestOkageReverseBeforePositions checks that the Indic shaper does not panic
// when it adds a dotted circle and turns the order of two left matras, before
// the buffer has positions (D123).
func TestOkageReverseBeforePositions(t *testing.T) {
	for _, text := range []string{"\u094d\u093f\u093f", "\u094d\u0d46\u093f", "\u0d46\u0d46\u0d46"} {
		for _, name := range []string{"NotoSansMalayalam-Regular.ttf", "NotoSansDevanagari-Regular.ttf"} {
			for _, script := range []language.Script{language.Devanagari, language.Malayalam} {
				shapeD123(t, name, text, LeftToRight, script)
			}
		}
	}
}

// TestOkageMonotoneCharactersReverse checks that the clusters of a
// right-to-left run stay in order at the level MonotoneCharacters (D123).
func TestOkageMonotoneCharactersReverse(t *testing.T) {
	got := shapeD123(t, "NotoSans-Regular.ttf", "\u2212\u0591", RightToLeft, language.Hebrew)
	if !slices.IsSortedFunc(got, func(a, b int) int { return b - a }) {
		t.Errorf("got the clusters %v, want a falling order", got)
	}
}
