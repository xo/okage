package texmath

import (
	gomath "math"
	"testing"

	"github.com/xo/okage/typesetting/font"
)

// scriptSpaceWidth returns the width of tex with STIX Two Math at size in
// text style, with opts.
func scriptSpaceWidth(t *testing.T, tex string, size float64, opts ...Option) float64 {
	t.Helper()
	b, err := LayoutTeX(tex, testFace(t), size, Text, opts...)
	if err != nil {
		t.Fatalf("%s: %v", tex, err)
	}
	return b.Width
}

// tex.web §756-§759 (make_scripts): every script box x gets
// width(x) := width(x) + script_space, in the sub-only (§757), sup-only (§758) and
// both (§759) cases. \scriptspace is a dimen parameter (§247), 0.5pt in plain TeX
// and LaTeX. y_k measured 9.149pt here against tectonic's 9.823pt; this half-point
// is part of that gap (the rest is the font's ssty alternate, left alone).
//
// okage: texmath adds 0.5pt only with WithTeXScriptMetrics (D117). Where the
// source sets \scriptspace to 0 with WithScriptSpace(0), this test sets
// SpaceAfterScript to 0 with WithMathConstant, which wins over the option.
func TestScriptSpaceFollowsEveryScript(t *testing.T) {
	on := WithTeXScriptMetrics(true)
	zero := WithMathConstant(font.SpaceAfterScript, 0)
	for _, tex := range []string{`y_k`, `y^k`, `y_k^k`, `y^{k}_{k}`, `y'`, `{yy}_k`} {
		old, now := scriptSpaceWidth(t, tex, 10, on, zero), scriptSpaceWidth(t, tex, 10, on)
		if d := now - old; gomath.Abs(d-0.5) > 1e-6 {
			t.Errorf("%s: %.4fpt with \\scriptspace=0pt, %.4fpt by default: grew %.4fpt, want exactly 0.5pt", tex, old, now, d)
		}
	}
	// A formula with no script is untouched, and so is a limit-style operator
	// (§750 stacks the limits and never reaches make_scripts).
	for _, tex := range []string{`y`, `\sum`} {
		if a, b := scriptSpaceWidth(t, tex, 10, on, zero), scriptSpaceWidth(t, tex, 10, on); a != b {
			t.Errorf("%s: %.4fpt vs %.4fpt: \\scriptspace moved a formula with no scripts", tex, a, b)
		}
	}
	if a, b := scriptSpaceWidth(t, `\displaystyle\sum_k`, 10, on, zero), scriptSpaceWidth(t, `\displaystyle\sum_k`, 10, on); a != b {
		t.Errorf("limits: %.4fpt vs %.4fpt: \\scriptspace must not touch stacked limits", a, b)
	}
}

// \scriptspace is a parameter: a larger one grows the width by exactly that much.
//
// okage: SpaceAfterScript of WithMathConstant takes the place of
// WithScriptSpace, and an Option changes no Renderer, so the check of the
// receiver of the source is the check of the option alone. 200 units of
// STIX Two Math are 2pt at 10pt.
func TestScriptSpaceIsAParameter(t *testing.T) {
	on := WithTeXScriptMetrics(true)
	w := func(opts ...Option) float64 {
		t.Helper()
		return scriptSpaceWidth(t, `y_k`, 10, opts...)
	}
	base := w(on, WithMathConstant(font.SpaceAfterScript, 0))
	if d := w(on, WithMathConstant(font.SpaceAfterScript, 200)) - base; gomath.Abs(d-2) > 1e-6 {
		t.Errorf("\\scriptspace=2pt grew y_k by %.4fpt, want 2", d)
	}
	if d := w(on) - base; gomath.Abs(d-texScriptSpace) > 1e-6 {
		t.Errorf("the option grew y_k by %.4fpt, want %.1f", d, texScriptSpace)
	}
}

// okage: \scriptspace is a length of 0.5 in the unit of the size of Layout,
// as in the source. It does not change in script style, so x^{y^{n}} grows by
// two times 0.5, and it does not change with the size, so y_k at 20 grows by
// 0.5 too (D117).
func TestScriptSpaceIsALength(t *testing.T) {
	on := WithTeXScriptMetrics(true)
	zero := WithMathConstant(font.SpaceAfterScript, 0)
	for _, c := range []struct {
		tex  string
		size float64
		want float64
	}{
		{`x^{y^{n}}`, 10, 1},
		{`y_k`, 20, 0.5},
		{`x^{y^{n}}`, 20, 1},
	} {
		if d := scriptSpaceWidth(t, c.tex, c.size, on) - scriptSpaceWidth(t, c.tex, c.size, on, zero); gomath.Abs(d-c.want) > 1e-6 {
			t.Errorf("%s at %v: grew %.4f, want %.4f", c.tex, c.size, d, c.want)
		}
	}
}
