package texmath

import (
	"math"
	"testing"

	"github.com/xo/okage/typesetting/font"
)

// This file ports no test of go-tex/math. It tests the place of the parts of
// a glyph assembly (D113).

// TestAssemblyInBox checks that the ink of each assembled delimiter is
// inside the box of its formula, that its middle is on the math axis, and
// that its parts touch or overlap. A pmatrix of four rows needs an assembly
// of the parenthesis, and a vmatrix of four rows one of the bar, whose parts
// in STIX Two Math have ink below their baseline.
func TestAssemblyInBox(t *testing.T) {
	face := testFace(t)
	const size = 10
	unit := float64(size) / float64(face.Upem())
	axis := float64(face.MathConstant(font.AxisHeight)) * unit
	for _, tex := range []string{
		`\begin{pmatrix}a\\b\\c\\d\end{pmatrix}`,
		`\begin{vmatrix}a\\b\\c\\d\end{vmatrix}`,
		`\left(\begin{matrix}a\\b\\c\\d\\e\\f\end{matrix}\right)`,
	} {
		box, err := LayoutTeX(tex, face, size, Display)
		if err != nil {
			t.Fatalf("%s: %v", tex, err)
		}
		// The parts of an assembly after the first have no text.
		var top, bottom []float64
		for i, it := range box.Items {
			if it.Kind != ItemGlyph || it.Text != "" {
				continue
			}
			first := box.Items[i-1]
			if first.Text == "" {
				continue
			}
			// Collect the whole assembly that starts at the item before.
			top, bottom = top[:0], bottom[:0]
			for j := i - 1; j < len(box.Items) && box.Items[j].X == first.X && (j == i-1 || box.Items[j].Text == ""); j++ {
				hi, lo := inkY(t, face, box.Items[j])
				top, bottom = append(top, hi), append(bottom, lo)
			}
			hi, lo := slicesMin(top), slicesMax(bottom)
			if hi < -box.Height-1e-9 || lo > box.Depth+1e-9 {
				t.Errorf("%s: the assembly at x %.3f goes from %.3f to %.3f, out of the box from %.3f to %.3f", tex, first.X, hi, lo, -box.Height, box.Depth)
			}
			// The box follows the advances of the parts, and the ink of a part
			// of STIX Two Math can be one font unit shorter.
			if mid := (hi + lo) / 2; math.Abs(mid+axis) > unit {
				t.Errorf("%s: the middle of the assembly at x %.3f is at %.4f, want the axis at %.4f", tex, first.X, mid, -axis)
			}
			// Each part starts at or below the top of the part under it.
			for k := 1; k < len(top); k++ {
				if bottom[k] < top[k-1]-1e-9 {
					t.Errorf("%s: part %d of the assembly at x %.3f ends at %.3f, over the top %.3f of part %d", tex, k, first.X, bottom[k], top[k-1], k-1)
				}
			}
		}
	}
}

// inkY returns the top and the bottom of the ink of the glyph item it, with y
// down, as the items are.
func inkY(t *testing.T, face *font.Face, it Item) (top, bottom float64) {
	t.Helper()
	e, ok := face.GlyphExtents(it.Glyph)
	if !ok {
		t.Fatalf("no extents for the glyph %d", it.Glyph)
	}
	s := it.Size / float64(face.Upem())
	return it.Y - float64(e.YBearing)*s, it.Y - float64(e.YBearing+e.Height)*s
}

func slicesMin(v []float64) float64 {
	m := v[0]
	for _, x := range v[1:] {
		m = min(m, x)
	}
	return m
}

func slicesMax(v []float64) float64 {
	m := v[0]
	for _, x := range v[1:] {
		m = max(m, x)
	}
	return m
}

// TestLimitKern checks that a large operator with limits in display style
// holds the kern ξ13 of TeX, 0.1 em, over its upper limit and under its
// lower limit, as TeX Appendix G, rule 13a, says (D114).
func TestLimitKern(t *testing.T) {
	face := testFace(t)
	const size = 10
	box, err := LayoutTeX(`\sum_{i}^{n}`, face, size, Display)
	if err != nil {
		t.Fatal(err)
	}
	var upper, lower *Item
	for i := range box.Items {
		switch box.Items[i].Text {
		case "𝑛":
			upper = &box.Items[i]
		case "𝑖":
			lower = &box.Items[i]
		}
	}
	if upper == nil || lower == nil {
		t.Fatalf("the limits are not in the box: %+v", box.Items)
	}
	top, _ := inkY(t, face, *upper)
	_, bottom := inkY(t, face, *lower)
	// A box holds its own baseline, so a limit without depth ends there.
	bottom = max(bottom, lower.Y)
	if got := -top + bigOpSpacing5*size; math.Abs(box.Height-got) > 1e-9 {
		t.Errorf("the height is %.4f, want %.4f, the top of the upper limit and ξ13", box.Height, got)
	}
	if got := bottom + bigOpSpacing5*size; math.Abs(box.Depth-got) > 1e-9 {
		t.Errorf("the depth is %.4f, want %.4f, the bottom of the lower limit and ξ13", box.Depth, got)
	}
}
