package texmath

import (
	"math"
	"testing"
)

// \\[length] after a row of an array. \@xargarraycr of array.sty puts a
// \vrule of the depth \dp\@arstrutbox + length into the row, so it sets the
// depth of the row, and does not add to it: at 10pt a two-row array is 24pt
// tall, \\[5pt] makes it 29pt, \\[1pt] 25pt and \\[-3pt] 21pt. Before, the
// "[5pt]" was set as text at the start of the next row (go-tex/engine#968).
//
// aligned of amsmath adds the length to the pitch instead (\math@cr), 20pt
// for \\[20pt].
//
// The source tests Latin Modern Math. The struts of the rows are taller and
// deeper than a and b in STIX Two Math too, so the values of tectonic hold.
func TestRowSkipFollowsArraySemantics(t *testing.T) {
	total := func(src string, size float64) float64 {
		t.Helper()
		b := mustLayout(t, src, size, Text)
		return b.Height + b.Depth
	}
	for _, c := range []struct {
		src  string
		want float64
	}{
		{`\begin{array}{c}a\\b\end{array}`, 24},
		{`\begin{array}{c}a\\[5pt]b\end{array}`, 29},
		{`\begin{array}{c}a\\[20pt]b\end{array}`, 44},
		{`\begin{array}{c}a\\[1pt]b\end{array}`, 25},
		{`\begin{array}{c}a\\[0pt]b\end{array}`, 24},
		{`\begin{array}{c}a\\[-3pt]b\end{array}`, 21},
		{`\begin{array}{c}a\\[5pt]b\\[7pt]c\end{array}`, 48},
		{`\begin{matrix}a\\[5pt]b\end{matrix}`, 29},
	} {
		if got := total(c.src, 10); math.Abs(got-c.want) > 0.05 {
			t.Errorf("%s: ht+dp = %.3f, tectonic %.2f", c.src, got, c.want)
		}
	}
	// aligned adds the length.
	base := total(`\begin{aligned}a\\b\end{aligned}`, 12)
	if got := total(`\begin{aligned}a\\[20pt]b\end{aligned}`, 12) - base; math.Abs(got-20) > 0.05 {
		t.Errorf(`aligned \\[20pt] adds %.3f, tectonic adds 20.00`, got)
	}
	// The length is not set as text.
	if a, b := mustLayout(t, `\begin{array}{c}a\\b\end{array}`, 10, Text), mustLayout(t, `\begin{array}{c}a\\[5pt]b\end{array}`, 10, Text); a.Width != b.Width {
		t.Errorf(`\\[5pt] changed the width from %v to %v`, a.Width, b.Width)
	}
}

// TestRowSkipLimit checks that a length of \\[length] past the limit of a
// length is an error, as for \rule.
func TestRowSkipLimit(t *testing.T) {
	if _, err := Parse(`\begin{array}{c}a\\[20000pt]b\end{array}`); err == nil {
		t.Error(`\\[20000pt] parsed, want an error`)
	}
}
