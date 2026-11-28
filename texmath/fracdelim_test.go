package texmath

import "testing"

// TestFractionDelimitersTakeDelim1AndDelim2 checks that the delimiters of
// \binom, \choose and \genfrac reach delim1 of TeX in display style, and
// delim2 in the other styles, whatever the fraction holds (Appendix G, rule
// 15e, go-tex/math a529d952).
func TestFractionDelimitersTakeDelim1AndDelim2(t *testing.T) {
	const size = 10
	face := testFace(t)
	paren := func(tex string, st Style) (h, d float64) {
		t.Helper()
		b := mustLayout(t, tex, size, st)
		for _, it := range itemsOf(b, ItemGlyph) {
			if it.Text == "(" {
				_, h, d := gidMetrics(face, it.Glyph, it.Size)
				return h, d
			}
		}
		t.Fatalf("%s: no glyph of (", tex)
		return 0, 0
	}
	for _, c := range []struct {
		st   Style
		want float64
	}{{Display, fracDelim1 * size}, {Text, fracDelim2 * size}} {
		var first float64
		for i, tex := range []string{`\binom{n}{k}`, `{n \choose k}`, `\binom{\frac{a}{b}}{\frac{c}{d}}`} {
			h, d := paren(tex, c.st)
			if i == 0 {
				first = h + d
			}
			if h+d < c.want {
				t.Errorf("%s in the style %d: the parenthesis is %v tall, want at least %v", tex, c.st, h+d, c.want)
			}
			if !near(h+d, first) {
				t.Errorf("%s in the style %d: the parenthesis is %v tall, want %v, as for \\binom{n}{k}", tex, c.st, h+d, first)
			}
		}
	}
	// \genfrac with delimiters takes them too.
	if h, d := paren(`\genfrac(){1pt}{1}{a}{b}`, Text); h+d < fracDelim2*size {
		t.Errorf(`\genfrac in text style: the parenthesis is %v tall`, h+d)
	}
}
