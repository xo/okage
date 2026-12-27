package texmath

import (
	"math"
	"testing"

	"github.com/xo/okage/typesetting/font"
)

// This file ports no test of go-tex/math. It tests the columns of matrices
// and of alignments, and the box of a display with limits, against pdfLaTeX
// (D128). The numbers are \wd0, \ht0 and \dp0 of \setbox0\hbox{$...$} at
// 10pt, in points, from pdfTeX 1.40.29 with Computer Modern and amsmath. The
// tests take New Computer Modern Math, whose letters are up to 0.3pt wider.

// d128Layout lays out tex with New Computer Modern Math at 10 in text style.
func d128Layout(t *testing.T, tex string, opts ...Option) *Box {
	t.Helper()
	b, err := LayoutTeX(tex, newCMMathFace(t), 10, Text, opts...)
	if err != nil {
		t.Fatalf("%s: %v", tex, err)
	}
	return b
}

// TestMatrixColumnsOfPDFLaTeX compares the widths of the matrices with
// pdfLaTeX. smallmatrix has 5mu between its columns, and not 2\arraycolsep.
func TestMatrixColumnsOfPDFLaTeX(t *testing.T) {
	for _, c := range []struct {
		tex         string
		width, near float64
	}{
		{`\begin{matrix}a&b\\c&d\end{matrix}`, 20.49075, 0.3},
		{`\begin{pmatrix}a&b\\c&d\end{pmatrix}`, 35.21304, 0.3},
		{`\begin{pmatrix}a&b&c\\d&e&f\\g&h&i\end{pmatrix}`, 54.51976, 0.3},
		{`\begin{bmatrix}a&b\\c&d\end{bmatrix}`, 31.04636, 0.3},
		{`\begin{Bmatrix}a&b\\c&d\end{Bmatrix}`, 35.49078, 0.3},
		{`\begin{cases}a&b\\c&d\end{cases}`, 29.74635, 0.3},
		{`\begin{smallmatrix}a&b\\c&d\end{smallmatrix}`, 14.61072, 0.3},
		{`\begin{matrix}a&b&c\\\hdotsfor{3}\\d&e&f\end{matrix}`, 35.91441, 0.3},
		{`\begin{pmatrix}a&b&c&d\\\hdotsfor[2]{4}\\e&f&g&h\end{pmatrix}`, 69.64822, 0.4},
	} {
		if w := d128Layout(t, c.tex).Width; math.Abs(w-c.width) > c.near {
			t.Errorf("%s is %.3fpt wide, and %.3fpt in pdfLaTeX", c.tex, w, c.width)
		}
	}
}

// TestMatrixColumnSep checks that two columns of each matrix are 10pt apart
// at 10pt, that there is no space outside the columns, and that array keeps
// its gap of 0.5 em.
func TestMatrixColumnSep(t *testing.T) {
	a, b := d128Layout(t, `a`).Width, d128Layout(t, `b`).Width
	for _, env := range []string{"matrix", "pmatrix", "bmatrix", "Bmatrix", "vmatrix", "Vmatrix"} {
		one := d128Layout(t, `\begin{`+env+`}a\end{`+env+`}`).Width
		two := d128Layout(t, `\begin{`+env+`}a&b\end{`+env+`}`).Width
		if d := two - one - b; math.Abs(d-10) > 1e-9 {
			t.Errorf("%s: the columns are %.4fpt apart, want 10", env, d)
		}
	}
	if w := d128Layout(t, `\begin{matrix}a&b\end{matrix}`).Width; math.Abs(w-a-b-10) > 1e-9 {
		t.Errorf("matrix is %.4fpt wide, want %.4f", w, a+b+10)
	}
	if w := d128Layout(t, `\begin{array}{cc}a&b\end{array}`).Width; math.Abs(w-a-b-5) > 1e-9 {
		t.Errorf("array is %.4fpt wide, want %.4f", w, a+b+5)
	}
}

// TestHDotsWidthInMatrix checks that the periods of \hdotsfor reach over the
// wider gaps, and add no width.
func TestHDotsWidthInMatrix(t *testing.T) {
	face := newCMMathFace(t)
	plain := d128Layout(t, `\begin{matrix}a&b&c\\d&e&f\end{matrix}`)
	dots := d128Layout(t, `\begin{matrix}a&b&c\\\hdotsfor{3}\\d&e&f\end{matrix}`)
	if !near(plain.Width, dots.Width) {
		t.Errorf("the matrix is %v wide with the dots, want %v", dots.Width, plain.Width)
	}
	period := glyphOf(t, face, '.')
	first, last, n := math.Inf(1), 0.0, 0
	for _, it := range dots.Items {
		if it.Glyph == period {
			first, last, n = min(first, it.X), max(last, it.X), n+1
		}
	}
	// A period and its two spaces of 1.5mu are 4.44pt wide.
	if n < 7 || first > 4.5 || last < dots.Width-2*4.5 {
		t.Errorf("%d periods from %.2f to %.2f in a matrix %.2f wide", n, first, last, dots.Width)
	}
}

// TestOperatorAfterAmpersand compares the space around an operator at the
// start of a cell with pdfLaTeX. want is the width less that of the same
// formula without the operator and without \quad. The operator is binary
// after an odd &, because amsmath starts that cell with {}. It is not binary
// at the start of the first cell of a pair, in gathered and in matrix, which
// have no {}.
func TestOperatorAfterAmpersand(t *testing.T) {
	const (
		plus = 7.77786 // the advance of + and of the minus sign
		dot  = 2.77779
		med  = 2.22217 // \medmuskip, 4mu
		quad = 10.00002
	)
	for _, c := range []struct {
		tex, without string
		want         float64
	}{
		{`\begin{aligned}a&+b\end{aligned}`, `\begin{aligned}a&b\end{aligned}`, plus + 2*med},
		{`\begin{aligned}a&-b\end{aligned}`, `\begin{aligned}a&b\end{aligned}`, plus + 2*med},
		{`\begin{aligned}a&\cdot b\end{aligned}`, `\begin{aligned}a&b\end{aligned}`, dot + 2*med},
		{`\begin{aligned}a&\quad+b\end{aligned}`, `\begin{aligned}a&b\end{aligned}`, quad + plus + 2*med},
		{`\begin{aligned}a&\quad-b\end{aligned}`, `\begin{aligned}a&b\end{aligned}`, quad + plus + 2*med},
		{`\begin{aligned}a&\quad\cdot b\end{aligned}`, `\begin{aligned}a&b\end{aligned}`, quad + dot + 2*med},
		{`\begin{split}a&+b\end{split}`, `\begin{split}a&b\end{split}`, plus + 2*med},
		{`\begin{split}a&\quad\cdot b\end{split}`, `\begin{split}a&b\end{split}`, quad + dot + 2*med},
		{`\begin{align}a&\quad-b\end{align}`, `\begin{align}a&b\end{align}`, quad + plus + 2*med},
		{`\begin{alignedat}{2}a&b&c&+d\end{alignedat}`, `\begin{alignedat}{2}a&b&c&d\end{alignedat}`, plus + 2*med},
		{`\begin{aligned}a&=b\end{aligned}`, `\begin{aligned}a&b\end{aligned}`, plus + 2*2.77771},
		{`\begin{aligned}a&\textstyle+b\end{aligned}`, `\begin{aligned}a&b\end{aligned}`, plus + 2*med},
		{`\begin{aligned}+a&b\end{aligned}`, `\begin{aligned}a&b\end{aligned}`, plus},
		{`\begin{aligned}a+&b\end{aligned}`, `\begin{aligned}a&b\end{aligned}`, plus},
		{`\begin{alignedat}{2}a&b&+c&d\end{alignedat}`, `\begin{alignedat}{2}a&b&c&d\end{alignedat}`, plus},
		{`\begin{gathered}+b\end{gathered}`, `\begin{gathered}b\end{gathered}`, plus},
		{`\begin{gathered}\quad+b\end{gathered}`, `\begin{gathered}b\end{gathered}`, quad + plus},
		{`\begin{matrix}a&+b\end{matrix}`, `\begin{matrix}a&b\end{matrix}`, plus},
	} {
		if d := d128Layout(t, c.tex).Width - d128Layout(t, c.without).Width; math.Abs(d-c.want) > 0.01 {
			t.Errorf("%s: the operator adds %.4fpt, and %.4fpt in pdfLaTeX", c.tex, d, c.want)
		}
	}
	// The two cells of a pair touch, as in alignedat of pdfLaTeX.
	want := d128Layout(t, `a`).Width + d128Layout(t, `b`).Width
	if w := d128Layout(t, `\begin{aligned}a&b\end{aligned}`).Width; math.Abs(w-want) > 1e-9 {
		t.Errorf("the pair of cells is %.4fpt wide, want %.4f", w, want)
	}
}

// TestDisplayLimitsOfPDFLaTeX compares the height and the depth of a display
// with limits with pdfLaTeX. The box holds \bigopspacing5 outside each limit
// (D114). The boxes of \sum and \prod in cmex10 are 1.6 em tall, which
// WithDisplayOperatorHeight gives (D116). \int does not need it.
//
// New Computer Modern Math holds \bigopspacing1 and \bigopspacing3 in the
// constants of each other for the upper limit, as Latin Modern Math does.
// Without the two constants of the test, a limit with a descender, such as p,
// is about 1pt too high.
func TestDisplayLimitsOfPDFLaTeX(t *testing.T) {
	opts := []Option{
		WithDisplayOperatorHeight(1600),
		WithMathConstant(font.UpperLimitGapMin, 111),
		WithMathConstant(font.UpperLimitBaselineRiseMin, 200),
	}
	for _, c := range []struct {
		tex           string
		height, depth float64
	}{
		{`\sum_{i\in\mathbf n}`, 10.50006, 13.32837},
		{`\sum_{n}`, 10.50006, 12.50006},
		{`\sum_{n}^{n}`, 16.51393, 12.50006},
		{`\sum_{j\in\mathbf{n}}^{p}`, 16.98616, 14.15974},
		{`\sum^n_{l=0}`, 16.51393, 13.02782},
		{`\prod_{i\in\mathbf n}`, 10.50006, 13.32837},
		{`\prod_{n}^{n}`, 16.51393, 12.50006},
		{`\prod^p_{i=1}`, 16.98616, 12.79865},
		{`\int\limits_{i\in\mathbf n}`, 13.61122, 16.43954},
		{`\int\limits_{n}^{n}`, 19.62509, 15.61124},
		{`\int\limits_{a}^{b}`, 21.4723, 15.61124},
	} {
		b := d128Layout(t, `\displaystyle`+c.tex, opts...)
		if math.Abs(b.Height-c.height) > 0.3 || math.Abs(b.Depth-c.depth) > 0.3 {
			t.Errorf("%s: %.3f+%.3f, and %.3f+%.3f in pdfLaTeX", c.tex, b.Height, b.Depth, c.height, c.depth)
		}
	}
}
