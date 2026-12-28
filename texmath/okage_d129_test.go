package texmath

import (
	"math"
	"testing"

	"github.com/xo/okage/typesetting/font"
)

// This file ports no test of go-tex/math. It tests the boxes of radicals and
// fractions, and the cramped styles of TeX, against pdfLaTeX (D129). The
// numbers are \wd0, \ht0 and \dp0 of \setbox0\hbox{$...$} at 10pt, in points,
// from pdfTeX 1.40.29 with Computer Modern and amsmath. The tests take New
// Computer Modern Math. Its glyphs have the heights and the depths of their
// ink, and not those of the TFM files of pdfTeX, so a box can differ by up
// to 0.25pt.

// d129Case is a formula with its box in pdfLaTeX and the difference that
// the test allows.
type d129Case struct {
	tex                  string
	style                Style
	height, depth, slack float64
	opts                 []Option
}

// checkD129 lays out each case and compares its height and its depth with
// pdfLaTeX.
func checkD129(t *testing.T, cases []d129Case) {
	t.Helper()
	face := newCMMathFace(t)
	for _, c := range cases {
		b, err := LayoutTeX(c.tex, face, 10, c.style, c.opts...)
		if err != nil {
			t.Fatalf("%s: %v", c.tex, err)
		}
		if math.Abs(b.Height-c.height) > c.slack || math.Abs(b.Depth-c.depth) > c.slack {
			t.Errorf("%s in style %d is %.3fpt high and %.3fpt deep, and %.3fpt and %.3fpt in pdfLaTeX",
				c.tex, c.style, b.Height, b.Depth, c.height, c.depth)
		}
	}
}

// TestRadicalOfPDFLaTeX compares the boxes of radicals with pdfLaTeX. The
// box is the body, the gap, the rule and RadicalExtraAscender over it, as
// Appendix G, rule 11, says, and the body is cramped.
//
// \sqrt{b^2-4ac} in display style is 10.62pt high and 1.78pt deep in
// pdfLaTeX, and 10.05pt and 0.35pt here. The minus of cmsy10 is 0.83pt
// deep in its TFM file, and it has no depth in the MATH font. So the body
// of pdfLaTeX is taller, and it takes the next, larger radical sign.
func TestRadicalOfPDFLaTeX(t *testing.T) {
	checkD129(t, []d129Case{
		{`\sqrt{x}`, Display, 8.49092, 1.90904, 0.05, nil},
		{`\sqrt{a}`, Display, 8.49092, 1.90904, 0.05, nil},
		{`\sqrt[3]{x}`, Display, 8.49092, 1.90904, 0.05, nil},
		{`\sqrt{x}`, Text, 8.00272, 2.39725, 0.05, nil},
		{`\sqrt{2}`, Display, 9.56036, 0.8396, 0.15, nil},
		{`\sqrt{\frac{1}{2}}`, Display, 16.51328, 7.88693, 0.15, nil},
		{`\sqrt{b^2}`, Display, 10.03815, 0.36182, 0.15, nil},
		{`\sqrt{x^2}`, Display, 10.03815, 0.36182, 0.15, nil},
		{`\sqrt{y^2}`, Display, 10.06598, 2.3341, 0.15, nil},
		{`\sqrt{y^2}`, Text, 9.57779, 2.8223, 0.15, nil},
	})
}

// TestFractionOfPDFLaTeX compares the boxes of fractions in display style
// with pdfLaTeX. \frac{1}{2} is 13.21pt high in pdfLaTeX and 13.43pt here:
// the numerator is 6.77pt up in both, and the 1 is 6.44pt high in the TFM
// file of cmr10 and 6.66pt high in the ink of the MATH font.
func TestFractionOfPDFLaTeX(t *testing.T) {
	checkD129(t, []d129Case{
		{`\frac{1}{2}`, Display, 13.20952, 6.85951, 0.25, nil},
		{`\frac{x+y}{z}`, Display, 12.5984, 6.85951, 0.15, nil},
		{`\frac{1}{x^2}`, Display, 13.20952, 6.85951, 0.25, nil},
		{`\frac{x^2}{1}`, Display, 14.9051, 6.85951, 0.15, nil},
		{`\frac{1}{x^2}`, Text, 8.44843, 3.44841, 0.25, nil},
	})
}

// TestCrampedOfPDFLaTeX compares the boxes of the other cramped styles with
// pdfLaTeX: a subscript and the body of \overline are cramped, and the body
// of \underline is not.
func TestCrampedOfPDFLaTeX(t *testing.T) {
	checkD129(t, []d129Case{
		{`x^2`, Text, 8.14003, 0, 0.15, nil},
		// sub1 of cmsy10, 0.15 em, as ivy sets it for Latin Modern Math.
		{`x_{a^2}`, Text, 4.30554, 1.77777, 0.25, []Option{WithMathConstant(font.SubscriptShiftDown, 150)}},
		{`\overline{x^2}`, Text, 9.39989, 0, 0.15, nil},
		{`\underline{x^2}`, Text, 8.14003, 1.9999, 0.15, nil},
	})
}

// TestCrampedShift checks the shift of a superscript in each cramped and
// each uncramped place. It is SuperscriptShiftUpCramped in a radical, a
// denominator, a subscript, \overline and an accent, and
// SuperscriptShiftUp at the top, in a numerator, after a style command and in
// the cell of a matrix in a cramped place.
func TestCrampedShift(t *testing.T) {
	face := newCMMathFace(t)
	scale := 10 / float64(face.Upem())
	up := float64(face.MathConstant(font.SuperscriptShiftUp)) * scale
	cramped := float64(face.MathConstant(font.SuperscriptShiftUpCramped)) * scale
	if near(up, cramped) {
		t.Fatalf("the face has the same shifts, %v", up)
	}
	for _, c := range []struct {
		tex     string
		cramped bool
	}{
		{`x^2`, false},
		{`\sqrt{x^2}`, true},
		{`\sqrt{1+x^2}`, true},
		{`\sqrt{\textstyle x^2}`, false},
		{`\sqrt{1+\textstyle x^2}`, false},
		{`\sqrt{\begin{matrix}x^2\end{matrix}}`, false},
		{`\sqrt{\begin{matrix}\sqrt{x^2}\end{matrix}}`, true},
		{`\sqrt{\color{red}x^2}`, true},
		{`\frac{x^2}{1}`, false},
		{`\frac{1}{x^2}`, true},
		{`\overline{x^2}`, true},
		{`\underline{x^2}`, false},
		{`\hat{x^2}`, true},
		{`\sqrt{\left(x^2\right)}`, true},
	} {
		b, err := LayoutTeX(c.tex, face, 10, Display)
		if err != nil {
			t.Fatalf("%s: %v", c.tex, err)
		}
		x, two, ok := glyphYs(b, "\U0001D465", "2")
		if !ok {
			t.Fatalf("%s has no x and no 2", c.tex)
		}
		want := up
		if c.cramped {
			want = cramped
		}
		// The 2 is in script style, at 7pt, and its shift is at the size
		// of the x.
		if shift := x - two; !near(shift, want) {
			t.Errorf("%s: the 2 is %.4fpt up, want %.4f", c.tex, shift, want)
		}
	}
}

// glyphYs returns the Y of the last glyph of the characters x and of the
// last glyph of the characters sup in b.
func glyphYs(b *Box, x, sup string) (xy, supY float64, ok bool) {
	var hasX, hasSup bool
	for _, it := range b.Items {
		if it.Kind != ItemGlyph {
			continue
		}
		switch it.Text {
		case x:
			xy, hasX = it.Y, true
		case sup:
			supY, hasSup = it.Y, true
		}
	}
	return xy, supY, hasX && hasSup
}
