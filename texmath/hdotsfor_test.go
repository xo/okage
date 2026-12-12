package texmath

import (
	"math"
	"strings"
	"testing"
)

// This file ports no test of go-tex/math. It tests \hdotsfor of D115.

// TestHDotsForParse checks the arguments of \hdotsfor.
func TestHDotsForParse(t *testing.T) {
	for _, test := range []struct {
		tex  string
		want HDotsFor
	}{
		{`\hdotsfor{4}`, HDotsFor{Columns: 4, Spacing: 1}},
		{`\hdotsfor[2]{3}`, HDotsFor{Columns: 3, Spacing: 2}},
		{`\hdotsfor[1.5]{ 2 }`, HDotsFor{Columns: 2, Spacing: 1.5}},
		{`\hdotsfor{1000}`, HDotsFor{Columns: maxHDotsColumns, Spacing: 1}},
	} {
		list, err := Parse(test.tex)
		if err != nil {
			t.Errorf("%s: %v", test.tex, err)
			continue
		}
		if len(list) != 1 || list[0] != Node(test.want) {
			t.Errorf("%s: got %#v, want %#v", test.tex, list, test.want)
		}
	}
	for _, tex := range []string{`\hdotsfor`, `\hdotsfor{0}`, `\hdotsfor{x}`, `\hdotsfor[x]{2}`, `\hdotsfor[2{2}`} {
		if _, err := Parse(tex); err == nil || !strings.Contains(err.Error(), `\hdotsfor`) {
			t.Errorf("%s: got %v, want an error of \\hdotsfor", tex, err)
		}
	}
}

// TestHDotsForLayout checks that the periods of \hdotsfor fill the columns
// that it spans, as the \xleaders of amsmath do, that the cells after it
// take the columns after its span, and that a \hdotsfor that does not start
// a cell is empty.
func TestHDotsForLayout(t *testing.T) {
	face := testFace(t)
	const size = 10
	plain, err := LayoutTeX(`\begin{matrix}12&34&56\\7&8&9\end{matrix}`, face, size, Display)
	if err != nil {
		t.Fatal(err)
	}
	box, err := LayoutTeX(`\begin{matrix}12&34&56\\\hdotsfor[2]{2}&9\end{matrix}`, face, size, Display)
	if err != nil {
		t.Fatal(err)
	}
	// The dots add no width to the columns.
	if math.Abs(box.Width-plain.Width) > 1e-9 {
		t.Errorf("the width is %.4f, want %.4f, the width of the matrix without the dots", box.Width, plain.Width)
	}
	var dots []float64
	var a, d, i Item
	for _, it := range box.Items {
		switch it.Text {
		case ".":
			dots = append(dots, it.X)
		case "1":
			a = it
		case "4":
			d = it
		case "9":
			i = it
		}
	}
	if len(dots) < 2 {
		t.Fatalf("the matrix has %d periods, want more", len(dots))
	}
	// The span goes from the left of column 1 to the right of column 2.
	unit := float64(size) / float64(face.Upem())
	dotW := float64(face.HorizontalAdvance(glyphOf(t, face, '.'))) * unit
	space := 2 * 1.5 * size / 18.0
	left, right := a.X, d.X+float64(face.HorizontalAdvance(d.Glyph))*unit
	length := right - left + 2*space
	boxW := 2*space + dotW
	count := int(math.Floor(length / boxW))
	if len(dots) != count {
		t.Errorf("the matrix has %d periods, want %d", len(dots), count)
	}
	gap := (length - float64(count)*boxW) / float64(count+1)
	for k, x := range dots {
		want := left - space + gap + float64(k)*(boxW+gap) + space
		if math.Abs(x-want) > 1e-9 {
			t.Errorf("period %d is at %.4f, want %.4f", k, x, want)
		}
	}
	// The cell after the span is in column 3.
	var iPlain Item
	for _, it := range plain.Items {
		if it.Text == "9" {
			iPlain = it
		}
	}
	if math.Abs(i.X-iPlain.X) > 1e-9 {
		t.Errorf("the cell after the span is at %.4f, want %.4f, in column 3", i.X, iPlain.X)
	}
	// A \hdotsfor that does not start a cell is empty.
	empty, err := LayoutTeX(`\begin{matrix}a\hdotsfor{2}\end{matrix}`, face, size, Display)
	if err != nil {
		t.Fatal(err)
	}
	for _, it := range empty.Items {
		if it.Text == "." {
			t.Errorf("a \\hdotsfor after a has a period")
		}
	}
}
