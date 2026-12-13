package texmath

import (
	"slices"
	"testing"

	"github.com/xo/okage/typesetting/font"
)

// glyphs returns the glyphs of the items of the layout of tex, in order. Two
// spellings of one formula that draw the same glyphs give the same list. It
// takes the place of ink of the source, which compares the SVG text.
func glyphs(t *testing.T, tex string) []font.GID {
	t.Helper()
	var out []font.GID
	for _, it := range mustLayout(t, tex, 10, Text).Items {
		if it.Kind == ItemGlyph {
			out = append(out, it.Glyph)
		}
	}
	return out
}

// In the bold math version, bm.dtx (and amsbsy.dtx, as \boldsymbol is
// \mathversion{bold}) makes a \mathchar symbol take the slot of the bold
// family: the lowercase Greek letters and \partial come out bold italic, the
// capitals and \nabla bold upright. The table of symbols did not follow the
// alphabet, so \boldsymbol{\alpha} stayed light while \boldsymbol{x} was
// bold.
//
// The test checks the code points, not a width: two faces can share one.
func TestBoldSymbolRuneIsTheUnicodeBoldForm(t *testing.T) {
	for _, c := range []struct {
		in, want rune
		what     string
	}{
		{'α', 0x1D736, `\alpha, the first bold italic lowercase letter`},
		{'ω', 0x1D74E, `\omega, the last of the run`},
		{'ς', 0x1D747, `\varsigma, inside the run`},
		{'∂', 0x1D74F, `\partial`},
		{'ϵ', 0x1D750, `\epsilon, the lunate form`},
		{'ϑ', 0x1D751, `\vartheta`},
		{'ϰ', 0x1D752, `\varkappa`},
		{'ϕ', 0x1D753, `\phi`},
		{'ϱ', 0x1D754, `\varrho`},
		{'ϖ', 0x1D755, `\varpi`},
		{'Α', 0x1D6A8, `Alpha, the first bold upright capital`},
		{'Ω', 0x1D6C0, `\Omega, the last capital`},
		{'Γ', 0x1D6AA, `\Gamma`},
		{'∇', 0x1D6C1, `\nabla, bold upright`},
		{'=', '=', `a relation has no bold form`},
		{'∞', '∞', `\infty has none either`},
		{'a', 'a', `a Latin letter is for the alphabet, not for the table of symbols`},
	} {
		if got := boldSymbolRune(c.in, false); got != c.want {
			t.Errorf("%s: U+%04X gives U+%04X, want U+%04X", c.what, c.in, got, c.want)
		}
	}
	// The characters just outside each run do not change.
	for _, r := range []rune{0x3B0, 0x3CA, 0x390, 0x3AA} {
		for _, italic := range []bool{false, true} {
			if got := boldSymbolRune(r, italic); got != r {
				t.Errorf("U+%04X outside the Greek runs moved to U+%04X", r, got)
			}
		}
	}
	// The bold italic alphabet keeps the capitals and \nabla italic.
	for _, c := range []struct{ in, want rune }{
		{'Α', 0x1D71C}, {'Γ', 0x1D71E}, {'Ω', 0x1D734}, {'∇', 0x1D735}, {'α', 0x1D736},
	} {
		if got := boldSymbolRune(c.in, true); got != c.want {
			t.Errorf("italic: U+%04X gives U+%04X, want U+%04X", c.in, got, c.want)
		}
	}
}

// \bm is \boldsymbol of bm.dtx: the same switch of the version.
func TestBmIsBoldsymbol(t *testing.T) {
	for _, tex := range []string{`\alpha`, `\Gamma\partial`, `x`, `\mathrm{g}`, `\alpha^{\alpha}`} {
		bm, bs := `\bm{`+tex+`}`, `\boldsymbol{`+tex+`}`
		if !slices.Equal(glyphs(t, bm), glyphs(t, bs)) {
			t.Errorf("%s does not draw as %s", bm, bs)
		}
	}
	if !slices.Equal(glyphs(t, `\bm\alpha`), glyphs(t, `\boldsymbol\alpha`)) {
		t.Errorf(`\bm\alpha does not draw as \boldsymbol\alpha`)
	}
}

// \mathbfit and \mathbold are alphabets of isomath, not the bold version:
// they make bold italic symbols and leave \mathrm light.
func TestIsomathAlphabetsDoNotSwitchTheBoldVersion(t *testing.T) {
	light := glyphs(t, `\mathrm{d}`)
	for _, tex := range []string{`\mathbfit{\mathrm{d}}`, `\mathbold{\mathrm{d}}`} {
		if !slices.Equal(glyphs(t, tex), light) {
			t.Errorf(`%s must set the light roman d`, tex)
		}
	}
}

// A face without the bold glyph keeps the light symbol, and does not lose
// it.
func TestBoldSymbolFallsBackToTheLightGlyph(t *testing.T) {
	none := func(rune) bool { return false }
	all := func(rune) bool { return true }
	for _, k := range []boldKind{boldVersion, boldItalicAlphabet} {
		if got := symbolRuneFor('α', k, none); got != 'α' {
			t.Errorf("kind %d, a face without bold glyphs: U+%04X, want the light alpha", k, got)
		}
		if got := symbolRuneFor('α', k, all); got != 0x1D736 {
			t.Errorf("kind %d, a face with bold glyphs: U+%04X, want U+1D736", k, got)
		}
	}
	if got := symbolRuneFor('α', boldNone, all); got != 'α' {
		t.Errorf("no bold version: U+%04X, want the light alpha", got)
	}
	// A face without the bold italic Gamma keeps the light one.
	noItalicGamma := func(r rune) bool { return r != 0x1D71E }
	if got := symbolRuneFor('Γ', boldItalicAlphabet, noItalicGamma); got != 'Γ' {
		t.Errorf("without U+1D71E: U+%04X, want the light Gamma", got)
	}
}

// \boldsymbol on a symbol of the table draws the bold code point, in each
// context that the style goes through, and nothing else moves.
func TestBoldsymbolBoldensSymbolTableEntries(t *testing.T) {
	for _, c := range []struct{ tex, want string }{
		{`\boldsymbol{\alpha}`, "\U0001D736"},
		{`\boldsymbol\alpha`, "\U0001D736"},
		{`\bm{\alpha}`, "\U0001D736"},
		{`\boldsymbol{\Gamma}`, "\U0001D6AA"},
		{`\mathbfit{\Gamma}`, "\U0001D71E"},
		{`\mathbold{\nabla\partial}`, "\U0001D735\U0001D74F"},
		{`\boldsymbol{\phi\epsilon}`, "\U0001D753\U0001D750"},
		// The style goes into scripts, roots, fractions and matrices.
		{`\boldsymbol{\alpha^{\alpha^{\alpha}}}`, "\U0001D736^{\U0001D736^{\U0001D736}}"},
		{`\boldsymbol{\alpha_{\alpha_{\alpha}}}`, "\U0001D736_{\U0001D736_{\U0001D736}}"},
		{`\boldsymbol{\sqrt{\alpha}}`, "\\sqrt{\U0001D736}"},
		{`\boldsymbol{\frac{\alpha}{\alpha}}`, "\\frac{\U0001D736}{\U0001D736}"},
		{`\boldsymbol{\frac{\frac{\alpha}{\alpha}}{\alpha}}`, "\\frac{\\frac{\U0001D736}{\U0001D736}}{\U0001D736}"},
		{`\boldsymbol{\begin{matrix}\alpha\end{matrix}}`, "\\begin{matrix}\U0001D736\\end{matrix}"},
		{`\boldsymbol{\binom{\alpha}{\alpha}}`, "\\binom{\U0001D736}{\U0001D736}"},
		// A font switch keeps the bold version, as in the source.
		{`\boldsymbol{\rm\alpha}`, "\U0001D736"},
	} {
		if got, want := glyphs(t, c.tex), glyphs(t, c.want); !slices.Equal(got, want) {
			t.Errorf("%s draws %v, want %v of %q", c.tex, got, want, c.want)
		}
	}
	// Outside the bold version nothing changes: \mathbf leaves the Greek
	// letters light, as in LaTeX.
	if !slices.Equal(glyphs(t, `\mathbf{\alpha}`), glyphs(t, `\alpha`)) {
		t.Errorf(`\mathbf{\alpha} must stay light`)
	}
	if slices.Equal(glyphs(t, `\alpha`), glyphs(t, `\boldsymbol{\alpha}`)) {
		t.Errorf(`\boldsymbol{\alpha} drew the light glyph`)
	}
	// The bold version ends with its group.
	if got, want := glyphs(t, `\boldsymbol{x}\alpha`), glyphs(t, "\U0001D499\\alpha"); !slices.Equal(got, want) {
		t.Errorf(`\alpha after the group must be light`)
	}
}

// In the bold math version, \mathrm is bold roman: bm.dtx sets
// \bm{\mathrm{g}} upright and bold, not light.
func TestMathrmInsideBoldsymbolIsBoldRoman(t *testing.T) {
	if got, want := glyphs(t, `\boldsymbol{\mathrm{g}}`), glyphs(t, `\mathbf{g}`); !slices.Equal(got, want) {
		t.Errorf(`\boldsymbol{\mathrm{g}} is not \mathbf{g}`)
	}
	if slices.Equal(glyphs(t, `\mathrm{g}`), glyphs(t, `\mathbf{g}`)) {
		t.Errorf(`\mathrm{g} outside the bold version must stay light`)
	}
}
