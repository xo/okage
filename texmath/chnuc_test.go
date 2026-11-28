package texmath

import "testing"

// TestCharacterNucleus checks the superscript of a character nucleus: a
// character takes SuperscriptShiftUp whatever its height, an operator keeps
// the drop of a box, and a group of one character is that character
// (tex.web §749, §756 and §1186, go-tex/math 13afc88b, 49014b85 and
// 55c5deec).
func TestCharacterNucleus(t *testing.T) {
	const size = 10
	face := testFace(t)
	supY := func(tex string, r rune) float64 {
		t.Helper()
		g := scriptGlyphOf(t, face, r, 1)
		return glyphItem(t, mustLayout(t, tex, size, Text), g).Y
	}
	S := mathItalic('S')
	// \nabla is taller than x, and its S is at the same height.
	if a, b := supY(`\nabla^S`, S), supY(`x^S`, S); !near(a, b) {
		t.Errorf(`\nabla^S: the S is at %v, want %v, as in x^S`, a, b)
	}
	// Two characters are a box, which lifts the S by the drop.
	if a, b := supY(`{\nabla\nabla}^S`, S), supY(`\nabla^S`, S); a >= b {
		t.Errorf(`{\nabla\nabla}^S: the S is at %v, want above %v`, a, b)
	}
	// A group of one character is that character.
	for _, c := range [][2]string{
		{`{I}^c`, `I^c`},
		{`{{I}}^c`, `I^c`},
		{`{\alpha}^2`, `\alpha^2`},
		{`{x}_i`, `x_i`},
	} {
		a, b := mustLayout(t, c[0], size, Text), mustLayout(t, c[1], size, Text)
		if !near(a.Width, b.Width) || !near(a.Height, b.Height) || !near(a.Depth, b.Depth) {
			t.Errorf("%s: the box is %v %v %v, want %v %v %v, as %s", c[0], a.Width, a.Height, a.Depth, b.Width, b.Height, b.Depth, c[1])
		}
	}
	// An operator keeps the drop: the superscript of \int rides on its
	// height.
	if a, b := supY(`\int^1`, '1'), supY(`x^1`, '1'); a >= b {
		t.Errorf(`\int^1: the 1 is at %v, want above %v`, a, b)
	}
}
