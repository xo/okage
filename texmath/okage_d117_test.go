package texmath

import (
	"math"
	"testing"

	"github.com/xo/okage/typesetting/font"
)

// This file ports no test of go-tex/math. It tests the default of
// WithTeXScriptMetrics of D117, and how the option works with
// WithMathConstant and WithSubSupShiftDown.

// d117Formulas hold scripts, primes and limits.
var d117Formulas = []string{
	`t_{c}`, `t_{p}`, `y_k`, `y^k`, `y_k^k`, `y'`, `y'_k`, `\hat y_i`,
	`{yy}_k`, `x^{y^{n}}`, `\sum_{i=0}^n`, `\displaystyle\sum_k`, `\sideset{_a^b}{_c^d}\sum`,
}

// d117Layout lays out tex with STIX Two Math at 10 in text style, with opts.
func d117Layout(t *testing.T, tex string, opts ...Option) *Box {
	t.Helper()
	b, err := LayoutTeX(tex, testFace(t), 10, Text, opts...)
	if err != nil {
		t.Fatalf("%s: %v", tex, err)
	}
	return b
}

// TestTeXScriptMetricsDefault checks that the option is off by default, and
// that the layout then takes SubscriptShiftDown and SpaceAfterScript of the
// face, as D78 and D103 say.
func TestTeXScriptMetricsDefault(t *testing.T) {
	face := testFace(t)
	for _, tex := range d117Formulas {
		plain, off := d117Layout(t, tex), d117Layout(t, tex, WithTeXScriptMetrics(false))
		if plain.Width != off.Width || plain.Height != off.Height || plain.Depth != off.Depth || len(plain.Items) != len(off.Items) {
			t.Errorf("%s: %v with the option off, want %v", tex, off, plain)
			continue
		}
		for i := range plain.Items {
			if plain.Items[i].X != off.Items[i].X || plain.Items[i].Y != off.Items[i].Y || plain.Items[i].Glyph != off.Items[i].Glyph {
				t.Errorf("%s: item %d moved with the option off", tex, i)
			}
		}
	}
	// The space after y_k is SpaceAfterScript of the face.
	space := mathConst(face, font.SpaceAfterScript, 10)
	if d := d117Layout(t, `y_k`).Width - d117Layout(t, `y_k`, WithMathConstant(font.SpaceAfterScript, 0)).Width; math.Abs(d-space) > 1e-9 {
		t.Errorf("y_k: the space after the script is %.4f, want %.4f", d, space)
	}
	// The subscript of t_{c} drops by SubscriptShiftDown of the face, which
	// is more than sub1.
	want := mathConst(face, font.SubscriptShiftDown, 10) - subOneEm*10
	if d := d117Layout(t, `t_{c}`).Depth - d117Layout(t, `t_{c}`, WithTeXScriptMetrics(true)).Depth; math.Abs(d-want) > 1e-9 {
		t.Errorf("t_{c}: the default is %.4f deeper than sub1, want %.4f", d, want)
	}
	// A primes box without scripts takes no space by default.
	if d := d117Layout(t, `y'`).Width - d117Layout(t, `y'`, WithMathConstant(font.SpaceAfterScript, 0)).Width; d != 0 {
		t.Errorf("y': the primes take %.4f of space by default, want 0", d)
	}
}

// TestTeXScriptMetricsConstantsWin checks that a constant of WithMathConstant
// wins over the option, and that the option does not change the shift of a
// subscript with a superscript.
func TestTeXScriptMetricsConstantsWin(t *testing.T) {
	on := WithTeXScriptMetrics(true)
	// SubscriptShiftDown: a lone subscript takes the constant.
	for _, v := range []float32{150, 210, 300} {
		c := WithMathConstant(font.SubscriptShiftDown, v)
		for _, tex := range []string{`t_{c}`, `t_{p}`} {
			if a, b := d117Layout(t, tex, c).Depth, d117Layout(t, tex, c, on).Depth; a != b {
				t.Errorf("%s with SubscriptShiftDown %v: depth %.4f with the option, want %.4f", tex, v, b, a)
			}
		}
	}
	// SpaceAfterScript: the space after a script is the constant.
	for _, v := range []float32{0, 40, 200} {
		c := WithMathConstant(font.SpaceAfterScript, v)
		for _, tex := range []string{`y_k`, `y^k`, `y_k^k`, `x^{y^{n}}`} {
			if a, b := d117Layout(t, tex, c).Width, d117Layout(t, tex, c, on).Width; a != b {
				t.Errorf("%s with SpaceAfterScript %v: width %.4f with the option, want %.4f", tex, v, b, a)
			}
		}
	}
	// A subscript with a superscript keeps SubscriptShiftDown, or the shift
	// of WithSubSupShiftDown.
	for _, opts := range [][]Option{nil, {WithSubSupShiftDown(150)}, {WithSubSupShiftDown(400)}} {
		for _, tex := range []string{`t_{c}^{2}`, `y_k^k`} {
			a := d117Layout(t, tex, opts...)
			b := d117Layout(t, tex, append([]Option{on}, opts...)...)
			if a.Height != b.Height || a.Depth != b.Depth {
				t.Errorf("%s: %.4f and %.4f with the option, want %.4f and %.4f", tex, b.Height, b.Depth, a.Height, a.Depth)
			}
		}
	}
}
