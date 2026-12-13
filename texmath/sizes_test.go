package texmath

import (
	"math"
	"testing"

	"github.com/xo/okage/typesetting/font"
)

// TeX sets a formula in three fonts, \textfont, \scriptfont and
// \scriptscriptfont (tex.web §699-§703, TeXbook ch. 17), and LaTeX gives them
// for each size of a class with \DeclareMathSizes (fontmath.ltx): 10/7/5 at
// 10pt, 10.95/8/6 at 11pt, 12/8/6 at 12pt. WithScriptSizes gives that triple
// with the size of Layout.
//
// tectonic 0.17.0 gives \wd0 \ht0 \dp0 of \hbox{$x^{n}_{k}$} and
// \hbox{$\frac{a}{b}$} in \documentclass[Npt]{article}: at 10pt
// 11.1586/6.6428/2.83209 and 6.73764/6.9512/3.44841, at 11pt
// 11.9157/7.4181/3.18181 and 6.91487/7.7558/3.776, at 12pt
// 12.3345/7.79915/2.9666 and 6.91487/8.16922/4.13809. The fractions at 11pt
// and 12pt are as wide: both set a and b in cmmi8 at 8pt. Scripts at 11pt
// are 8pt, not 7pt, and not 7.7pt.
var sizeTriples = []struct {
	name                       string
	text, script, scriptScript float64
}{
	{"10pt", 10, 7, 5},
	{"10.95pt", 10.95, 8, 6},
	{"12pt", 12, 8, 6},
}

func sizedLayout(t *testing.T, tex string, text, script, scriptScript float64, st Style) *Box {
	t.Helper()
	b, err := LayoutTeX(tex, testFace(t), text, st, WithScriptSizes(script, scriptScript))
	if err != nil {
		t.Fatalf("%s: %v", tex, err)
	}
	return b
}

// A superscript is set in the script font: x^{n} is wider than x by the
// advance of n at the script size, and by SpaceAfterScript at the text size.
// So the width that it adds, less the space, in em of the script size, is
// the same for each triple. The same holds for the scripts of a script, at
// the scriptscript size. The reference sizes 20 and 40 belong to no triple,
// so a wrong size cannot agree with them.
func TestSizesSetScriptsAtTheDeclaredSizes(t *testing.T) {
	face := testFace(t)
	space := func(text float64) float64 {
		return float64(face.MathConstant(font.SpaceAfterScript)) * text / float64(face.Upem())
	}
	add := func(sup, base string, text, script, scriptScript float64) float64 {
		return sizedLayout(t, sup, text, script, scriptScript, Text).Width -
			sizedLayout(t, base, text, script, scriptScript, Text).Width
	}
	kS := (add(`x^{n}`, `x`, 10, 20, 40) - space(10)) / 20
	kSS := (add(`x^{y^{n}}`, `x^{y}`, 10, 20, 40) - space(20)) / 40
	for _, c := range sizeTriples {
		if got := (add(`x^{n}`, `x`, c.text, c.script, c.scriptScript) - space(c.text)) / c.script; math.Abs(got-kS) > 1e-6 {
			t.Errorf("%s: x^{n} adds %.6f em of the script size %v, want %.6f", c.name, got, c.script, kS)
		}
		if got := (add(`x^{y^{n}}`, `x^{y}`, c.text, c.script, c.scriptScript) - space(c.script)) / c.scriptScript; math.Abs(got-kSS) > 1e-6 {
			t.Errorf("%s: x^{y^{n}} adds %.6f em of the scriptscript size %v, want %.6f", c.name, got, c.scriptScript, kSS)
		}
	}
}

// \frac{a}{b} in text style sets its parts in script style (rule 15b), so its
// width is the wider part at the script size and the two null delimiters,
// 0.12 em of the text size each.
func TestSizesSetFractionPartsAtScriptSize(t *testing.T) {
	parts := func(text, script, scriptScript float64) float64 {
		return sizedLayout(t, `\frac{a}{b}`, text, script, scriptScript, Text).Width - 2*0.12*text
	}
	k := parts(10, 20, 40) / 20
	for _, c := range sizeTriples {
		if got := parts(c.text, c.script, c.scriptScript) / c.script; math.Abs(got-k) > 1e-6 {
			t.Errorf("%s: the parts of \\frac{a}{b} are %.6f em of the script size %v, want %.6f", c.name, got, c.script, k)
		}
	}
}

// Without the sizes, or with sizes that are not positive finite numbers,
// the sizes of the scripts come from the MATH table, as before.
func TestSizesDefaultIsUnchanged(t *testing.T) {
	for _, n := range []float64{8, 10, 10.95, 12} {
		for _, tex := range []string{`x^{n}_{k}`, `\frac{a}{b}`, `x^{y^{n}}`, `\sqrt[3]{x}`} {
			old := mustLayout(t, tex, n, Text)
			for _, s := range [][2]float64{{0, 0}, {-1, math.NaN()}, {math.Inf(1), 0}} {
				now := sizedLayout(t, tex, n, s[0], s[1], Text)
				if old.Width != now.Width || old.Height != now.Height || old.Depth != now.Depth {
					t.Errorf("%s at %v with %v: %v, want %v", tex, n, s, now, old)
				}
			}
		}
	}
}

// A size command such as \large changes the size in force, and its scripts
// take the sizes of the MATH table, as the source derives them for a size
// that is not the text size.
func TestSizesApplyAtTheSizeOfLayout(t *testing.T) {
	plain := mustLayout(t, `{\large x^{n}}`, 10, Text)
	sized := sizedLayout(t, `{\large x^{n}}`, 10, 8, 6, Text)
	if plain.Width != sized.Width {
		t.Errorf(`{\large x^{n}} is %v wide with the sizes, want %v`, sized.Width, plain.Width)
	}
}

// The display style takes the sizes too.
func TestSizesInDisplayStyle(t *testing.T) {
	face := testFace(t)
	space := func(text float64) float64 {
		return float64(face.MathConstant(font.SpaceAfterScript)) * text / float64(face.Upem())
	}
	add := func(text, script, scriptScript float64) float64 {
		return sizedLayout(t, `x^{n}`, text, script, scriptScript, Display).Width -
			sizedLayout(t, `x`, text, script, scriptScript, Display).Width - space(text)
	}
	k := add(10, 20, 40) / 20
	for _, c := range sizeTriples {
		if got := add(c.text, c.script, c.scriptScript) / c.script; math.Abs(got-k) > 1e-6 {
			t.Errorf("%s: x^{n} in display style adds %.6f em of the script size %v, want %.6f", c.name, got, c.script, k)
		}
	}
}
