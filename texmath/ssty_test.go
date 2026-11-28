package texmath

import "testing"

// TestScriptGlyphIsTheSstyAlternate checks that a glyph of a script is the
// alternate of ssty of the face: the first one for a script, the second one
// for a script of a script, and for \scriptstyle and \scriptscriptstyle
// too (go-tex/math 63b461bd and f009a400).
func TestScriptGlyphIsTheSstyAlternate(t *testing.T) {
	face := testFace(t)
	k := mathItalic('k')
	text := glyphOf(t, face, k)
	alt1, alt2 := scriptGlyphOf(t, face, k, 1), scriptGlyphOf(t, face, k, 2)
	if alt1 == text || alt2 == text || alt1 == alt2 {
		t.Fatalf("k: the glyph %d has the alternates %d and %d, want two others", text, alt1, alt2)
	}
	for _, c := range []struct {
		tex  string
		want uint32
	}{
		{`k`, uint32(text)},
		{`x^k`, uint32(alt1)},
		{`x_k`, uint32(alt1)},
		{`x^{y^k}`, uint32(alt2)},
		{`{\scriptstyle k}`, uint32(alt1)},
		{`{\scriptscriptstyle k}`, uint32(alt2)},
	} {
		b := mustLayout(t, c.tex, 10, Text)
		found := false
		for _, it := range itemsOf(b, ItemGlyph) {
			if it.Text == "𝑘" {
				found = true
				if uint32(it.Glyph) != c.want {
					t.Errorf("%s: k is the glyph %d, want %d", c.tex, it.Glyph, c.want)
				}
			}
		}
		if !found {
			t.Errorf("%s: no glyph of k", c.tex)
		}
	}
	// The box of a script is as wide as the alternate.
	ss := scriptSize(face, 10)
	w, _, _ := scriptMetrics(t, face, k, ss, 1)
	b := mustLayout(t, `{\scriptstyle k}`, 10, Text)
	if want := w + gidItalic(face, alt1, ss); !near(b.Width, want) {
		t.Errorf(`{\scriptstyle k} is %v wide, want %v`, b.Width, want)
	}
	// A glyph that the feature does not cover keeps its glyph.
	at := glyphOf(t, face, '@')
	if got := scriptGlyphOf(t, face, '@', 1); got != at {
		t.Errorf("@ at the level 1 is the glyph %d, want %d", got, at)
	}
}
