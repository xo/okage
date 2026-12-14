package texmath

import (
	"bytes"
	"math"
	"os"
	"testing"

	"github.com/xo/okage/typesetting/font"
)

// newCMMathFace returns the face of New Computer Modern Math, from the test
// fonts of pdf. Its metrics are those of Latin Modern Math: SubscriptShiftDown
// 247 and SpaceAfterScript 56, of 1000 units.
func newCMMathFace(tb testing.TB) *font.Face {
	tb.Helper()
	data, err := os.ReadFile("../pdf/testdata/fonts/NewCMMath-Regular.otf")
	if err != nil {
		tb.Fatal(err)
	}
	face, err := font.ParseTTF(bytes.NewReader(data))
	if err != nil {
		tb.Fatal(err)
	}
	return face
}

// A subscript with no superscript drops by sub1, not sub2: tex.web §757 against
// §759. Latin Modern Math's SubscriptShiftDown (0.247em) is cmsy10's sub2, the drop
// used when a superscript is present as well; sub1 is 0.15em. With sub2 for every
// subscript, t_{p} sank ~1pt too far, which made \left(t_{p}\right) pick the next
// delimiter variant (depth 3.83 against 2.86) and widened \left(t_{comp},t_{comm}\right)
// by 1.4pt: go-tex/engine#968, 2209.13768 grew a page.
//
// gotex:reference tectonic 0.17.0 -- at 10pt, \ht0 \dp0 of $t_{c}$ 6.15079pt 1.49998pt, of $t_{p}$ 6.15079pt 2.86108pt, of $\left(t_{p}\right)$ 7.5pt 2.86108pt, and \wd0 of $\left(t_{comp},t_{comm}\right)$ 60.89706pt, read from the log with \typeout
//
// okage: texmath drops by sub1 only with WithTeXScriptMetrics (D117). The
// source tests Latin Modern Math, which okage does not hold. This test takes
// New Computer Modern Math, which has the metrics of Latin Modern Math. Its
// depths and heights are within the bounds of the source. Its glyphs are
// not those of Latin Modern Math, and \left(t_{comp},t_{comm}\right) is
// 61.08pt wide, so this test does not compare the width.
func TestLoneSubscriptDropsBySubOne(t *testing.T) {
	face := newCMMathFace(t)
	for _, c := range []struct {
		src  string
		d, h float64
	}{
		{`t_{c}`, 1.49998, 0},
		{`t_{p}`, 2.86108, 0},
		{`\left(t_{p}\right)`, 2.86108, 7.5},
		{`\left(t_{comp},t_{comm}\right)`, 2.86108, 7.5},
	} {
		m, err := LayoutTeX(c.src, face, 10, Text, WithTeXScriptMetrics(true))
		if err != nil {
			t.Errorf("%s: %v", c.src, err)
			continue
		}
		if math.Abs(m.Depth-c.d) > 0.1 { // a glyph's overshoot differs between cmmi and Latin Modern
			t.Errorf("%s: depth %.3f, tectonic %.3f", c.src, m.Depth, c.d)
		}
		if c.h != 0 && math.Abs(m.Height-c.h) > 0.05 {
			t.Errorf("%s: height %.3f, tectonic %.3f", c.src, m.Height, c.h)
		}
	}
}

// okage: with STIX Two Math, a lone subscript that neither the drop nor
// SubscriptTopMax holds down rises from SubscriptShiftDown, 0.21 em, to sub1,
// 0.15 em. In script style, sub1 is 0.15 em of the script size.
func TestLoneSubscriptSubOneIsEmOfTheStyle(t *testing.T) {
	face := testFace(t)
	const size = 10
	for _, st := range []Style{Display, Text, Script} {
		px := (&layout{face: face, size: size, base: size, upem: float64(face.Upem())}).px(st)
		for _, src := range []string{`t_{c}`, `t_{p}`} {
			plain, err := LayoutTeX(src, face, size, st)
			if err != nil {
				t.Fatal(err)
			}
			tex, err := LayoutTeX(src, face, size, st, WithTeXScriptMetrics(true))
			if err != nil {
				t.Fatal(err)
			}
			want := mathConst(face, font.SubscriptShiftDown, px) - subOneEm*px
			if got := plain.Depth - tex.Depth; math.Abs(got-want) > 1e-9 {
				t.Errorf("%s in style %v: the subscript rose by %.4f, want %.4f", src, st, got, want)
			}
		}
	}
}
