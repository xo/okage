package texmath

import (
	"math"
	"testing"

	"github.com/xo/okage/typesetting/font"
)

// This file ports no test of go-tex/math. It tests the height of an accent
// and WithScriptSpace of D124 against pdfLaTeX.

// accentShift returns how far the layout moves the accent of tex up from the
// baseline, in New Computer Modern Math at 10. The accent is the last item.
func accentShift(t *testing.T, face *font.Face, tex string, opts ...Option) (shift, height float64) {
	t.Helper()
	b, err := LayoutTeX(tex, face, 10, Text, opts...)
	if err != nil {
		t.Fatalf("%s: %v", tex, err)
	}
	return -b.Items[len(b.Items)-1].Y, b.Height
}

// TestAccentHeightOfPDFLaTeX compares each accent with pdfTeX 1.40.29 and
// Computer Modern at 10pt. want is \ht0 of \setbox0\hbox{$...$}. shift is
// want less the height of the character of the accent, which is the height of
// the nucleus over the x-height, 4.30554pt.
//
// New Computer Modern Math has an AccentBaseHeight of 4.5pt, so its accents
// are up to 0.2pt lower. Its AB is 0.33pt higher than that of cmmi10, and its
// narrowest wide tilde is 0.71pt lower than that of cmex10.
func TestAccentHeightOfPDFLaTeX(t *testing.T) {
	face := newCMMathFace(t)
	for _, c := range []struct {
		tex               string
		shift, want, near float64
	}{
		{`\hat{a}`, 0, 6.94444, 0.05},
		{`\hat{D}`, 2.52777, 9.47221, 0.25},
		{`\hat{AB}`, 2.52777, 9.47221, 0.15},
		{`\hat{f}`, 2.6389, 9.58334, 0.15},
		{`\tilde{a}`, 0, 6.67859, 0.2},
		{`\tilde{D}`, 2.52777, 9.20636, 0.4},
		{`\tilde{AB}`, 2.52777, 9.20636, 0.05},
		{`\tilde{f}`, 2.6389, 9.31749, 0.3},
		{`\widehat{a}`, 0, 7.22223, 0.35},
		{`\widehat{D}`, 2.52777, 9.75, 0.05},
		{`\widehat{AB}`, 2.52777, 10.02777, 0.15},
		{`\widehat{f}`, 2.6389, 9.86113, 0.4},
		{`\widetilde{a}`, 0, 7.22223, 0.75},
		{`\widetilde{D}`, 2.52777, 9.75, 0.15},
		{`\widetilde{AB}`, 2.52777, 10.02777, 0.3},
		{`\widetilde{f}`, 2.6389, 9.86113, 0.85},
	} {
		shift, height := accentShift(t, face, c.tex)
		if math.Abs(shift-c.shift) > 0.2 {
			t.Errorf("%s: the accent is %.3fpt up, and %.3fpt in pdfLaTeX", c.tex, shift, c.shift)
		}
		if math.Abs(height-c.want) > c.near {
			t.Errorf("%s: the height is %.3fpt, and %.3fpt in pdfLaTeX", c.tex, height, c.want)
		}
	}
}

// TestAccentRule checks the rule itself: the accent moves up by the height
// of the nucleus less AccentBaseHeight, it does not move over a lower
// nucleus, and WithMathConstant changes the constant.
func TestAccentRule(t *testing.T) {
	face := newCMMathFace(t)
	base := mathConst(face, font.AccentBaseHeight, 10)
	for _, cmd := range []string{`\hat`, `\tilde`, `\widehat`, `\widetilde`} {
		for _, nuc := range []string{`a`, `D`, `AB`, `f`, `.`} {
			b, err := LayoutTeX(nuc, face, 10, Text)
			if err != nil {
				t.Fatal(err)
			}
			tex := cmd + "{" + nuc + "}"
			shift, _ := accentShift(t, face, tex)
			if want := max(b.Height-base, 0); !near(shift, want) {
				t.Errorf("%s: the accent is %v up, want %v", tex, shift, want)
			}
			shift, _ = accentShift(t, face, tex, WithMathConstant(font.AccentBaseHeight, 431))
			if want := max(b.Height-4.31, 0); math.Abs(shift-want) > 1e-6 {
				t.Errorf("%s with an AccentBaseHeight of 431: the accent is %v up, want %v", tex, shift, want)
			}
		}
	}
}

// TestAccentGrowsDelimiter checks that the height of an accent counts for the
// delimiters around it. \hat{D} is over 9.24pt tall, so \left| takes the size
// after 12pt, as in pdfLaTeX.
func TestAccentGrowsDelimiter(t *testing.T) {
	face := newCMMathFace(t)
	for _, tex := range []string{`\left|\hat{D}\right|`, `\left|\widetilde{D}\right|`} {
		b, err := LayoutTeX(tex, face, 10, Text)
		if err != nil {
			t.Fatal(err)
		}
		if h := b.Height + b.Depth; h < 14 {
			t.Errorf("%s is %.2fpt tall, want more than 14pt", tex, h)
		}
	}
}

// TestWithScriptSpace checks that the space after a script is the same
// length at two sizes of the font, in each style and in the group of a size
// command, that it takes the primes, as in pdfLaTeX, and not the limits, and
// that it wins over the other options.
func TestWithScriptSpace(t *testing.T) {
	zero := WithScriptSpace(0)
	for _, size := range []float64{10, 20} {
		for _, c := range []struct {
			tex    string
			spaces float64
		}{
			{`y_k`, 1},
			{`y^k`, 1},
			{`y_k^k`, 1},
			{`y'`, 1},
			{`y'_k`, 1},
			{`\hat y_i`, 1},
			{`x^{y^{n}}`, 2},
			{`{\large y_k}`, 1},
			{`y`, 0},
			{`\displaystyle\sum_k`, 0},
		} {
			for _, space := range []float64{0.5, 2, -0.25} {
				d := scriptSpaceWidth(t, c.tex, size, WithScriptSpace(space)) - scriptSpaceWidth(t, c.tex, size, zero)
				if math.Abs(d-c.spaces*space) > 1e-9 {
					t.Errorf("%s at %v: a space of %v adds %v, want %v", c.tex, size, space, d, c.spaces*space)
				}
			}
		}
	}
	want := scriptSpaceWidth(t, `y_k`, 10, WithScriptSpace(2))
	for _, opts := range [][]Option{
		{WithScriptSpace(2), WithMathConstant(font.SpaceAfterScript, 900)},
		{WithMathConstant(font.SpaceAfterScript, 900), WithScriptSpace(2)},
	} {
		if w := scriptSpaceWidth(t, `y_k`, 10, opts...); w != want {
			t.Errorf("with SpaceAfterScript the width is %v, want %v", w, want)
		}
	}
	metrics := WithTeXScriptMetrics(true)
	if d := scriptSpaceWidth(t, `y_k`, 10, metrics, WithScriptSpace(2)) - scriptSpaceWidth(t, `y_k`, 10, metrics); math.Abs(d-1.5) > 1e-9 {
		t.Errorf("with WithTeXScriptMetrics, a space of 2 adds %v to that of 0.5, want 1.5", d)
	}
	// The default is SpaceAfterScript of the font, which scales with it. A
	// value that is not finite keeps the default.
	plain := scriptSpaceWidth(t, `y_k`, 20)
	if d, want := plain-scriptSpaceWidth(t, `y_k`, 20, zero), mathConst(testFace(t), font.SpaceAfterScript, 20); math.Abs(d-want) > 1e-9 {
		t.Errorf("the default space at 20 is %v, want %v", d, want)
	}
	for _, v := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		if w := scriptSpaceWidth(t, `y_k`, 20, WithScriptSpace(v)); w != plain {
			t.Errorf("a space of %v gives the width %v, want the default %v", v, w, plain)
		}
	}
}
