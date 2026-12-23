package texmath

import (
	"math"
	"testing"
)

// This file ports no test of go-tex/math. It tests the space between the
// rows of a display of D120.

// rowOfRule is a row that is taller than its strut: 11pt high and 9pt deep.
// A rule has the same size in each font, so the numbers of pdfLaTeX hold for
// STIX Two Math too.
const rowOfRule = `\rule[-9pt]{1pt}{20pt}`

// testDisplayHeights lays out body in the environment env at 10 points, and
// compares the height plus the depth with want.
func testDisplayHeights(t *testing.T, env string, tests []displayHeight) {
	t.Helper()
	for _, tt := range tests {
		b := mustLayout(t, `\begin{`+env+`}`+tt.body+`\end{`+env+`}`, 10, Display)
		if got := b.Height + b.Depth; math.Abs(got-tt.want) > 0.01 {
			t.Errorf("%s of %s: the height and the depth are %.3f, pdfLaTeX gives %.3f", env, tt.name, got, tt.want)
		}
	}
}

// displayHeight is the body of a display with its height plus its depth in
// pdfLaTeX, in points.
type displayHeight struct {
	name, body string
	want       float64
}

// TestSplitHeight checks the height of split against pdfTeX 1.40.26 with
// article at 10pt.
func TestSplitHeight(t *testing.T) {
	testDisplayHeights(t, "split", []displayHeight{
		{"one row", `x`, 12},
		{"three rows", `x\\x\\x`, 42},
		{"five rows", `a&=b\\&=c\\&=d\\&=e\\&=f`, 72},
		{"one tall row", rowOfRule, 20},
		{"two tall rows", rowOfRule + `\\` + rowOfRule, 44},
		{"three tall rows", rowOfRule + `\\` + rowOfRule + `\\` + rowOfRule, 68},
		{"a tall row between others", `x\\` + rowOfRule + `\\x\\x`, 67},
		{"rows a little taller than the strut", `\rule[-3.6pt]{1pt}{12.5pt}\\\rule[-3.6pt]{1pt}{12.5pt}`, 29},
		{"tall rows with a length", rowOfRule + `\\[5pt]` + rowOfRule, 49},
	})
}

// TestMultlineRowHeight checks the height of the rows of multline.
// texmath has no multline, because its first row and its last row go to the
// margins of the page. A program sets its rows with gathered, which has the
// same space between them. The numbers are the sums of the boxes and of the
// glue of multline* in the log of \showoutput of pdfTeX 1.40.26.
func TestMultlineRowHeight(t *testing.T) {
	testDisplayHeights(t, "gathered", []displayHeight{
		{"three rows", `x\\x\\x`, 42},
		{"three tall rows", rowOfRule + `\\` + rowOfRule + `\\` + rowOfRule, 68},
	})
}

// TestJotLeading checks that the error of rounding of two struts does not
// open the rows, at each size.
func TestJotLeading(t *testing.T) {
	for i := 1; i <= 4000; i++ {
		p := float64(i) / 16
		l := jotLeading{baselineskip: bl(p), lineskip: lineskip(p), jot: jot(p)}
		h, d := l.strut()
		if got := l.gap(d, h); got != jot(p) {
			t.Fatalf("size %v: the gap of two struts is %v, want %v", p, got, jot(p))
		}
		if got, want := l.gap(d, h+float64(0.01*p)), lineskip(p)+jot(p); got != want {
			t.Fatalf("size %v: the gap of a tall row is %v, want %v", p, got, want)
		}
	}
}
