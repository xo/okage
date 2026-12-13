package texmath

import (
	"testing"

	"github.com/xo/okage/typesetting/font"
)

// \big \Big \bigg \Bigg set a delimiter at a fixed size, \big@ of
// amsmath.sty: \vcenter to <f>\big@size with f = 1.2, 1.8, 2.4, 3.0 and
// \big@size the font size. So the delimiter is f em tall (ht+dp), the variant
// of cmex for the size f, and no more.
//
// The variants of a face are not exactly f em. The third variant of the left
// parenthesis of Latin Modern Math is 2.3992 em, a little under 2.4. The
// first variant whose advance reached f em skipped it for the one of 3.0 em,
// and \bigg( was 3.0 em where tectonic gives 2.4 em (go-tex/engine#968).
//
// The source tests Latin Modern Math, which okage does not hold. With STIX
// Two Math, the second variant of the left brace is 1188 units, 1% under 1.2
// em, so \big\{ takes it. The second variant of the left parenthesis is
// 1187 units, more than 1% under, so \big( takes the third one. Each command
// takes the first variant that reaches 99% of its size.
func TestBigDelimitersAreTheirNominalSize(t *testing.T) {
	face := testFace(t)
	// variant returns the glyph of the delimiter r of the size em at size,
	// and its advance in units.
	variant := func(r rune, em, size float64) (font.GID, int) {
		var v font.MathGlyphVariant
		for _, v = range face.MathGlyphVariants(glyphOf(t, face, r), true) {
			if float64(v.Advance)*size/float64(face.Upem()) >= 0.99*em*size {
				break
			}
		}
		return v.Glyph, int(v.Advance)
	}
	for _, size := range []float64{10, 12} {
		for _, c := range []struct {
			cmd string
			em  float64
		}{{`\big`, 1.2}, {`\Big`, 1.8}, {`\bigg`, 2.4}, {`\Bigg`, 3.0}} {
			for _, d := range []struct {
				tex string
				r   rune
			}{{"(", '('}, {")", ')'}, {"[", '['}, {`\{`, '{'}} {
				src := c.cmd + d.tex
				want, _ := variant(d.r, c.em, size)
				b := mustLayout(t, src, size, Text)
				if len(b.Items) != 1 {
					t.Errorf("%s at %vpt: %d items, want 1", src, size, len(b.Items))
				} else if got := b.Items[0].Glyph; got != want {
					t.Errorf("%s at %vpt: the glyph %d, want %d", src, size, got, want)
				}
			}
		}
	}
	if _, adv := variant('{', 1.2, 10); adv != 1188 {
		t.Errorf(`\big\{ takes the variant of %d units, want 1188, 1%% under 1.2 em`, adv)
	}
	if _, adv := variant('(', 1.2, 10); adv != 1427 {
		t.Errorf(`\big( takes the variant of %d units, want 1427`, adv)
	}
}
