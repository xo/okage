package texmath

import (
	"fmt"
	"log/slog"
	"math"
	"unicode/utf8"

	"github.com/xo/okage"
	"github.com/xo/okage/typesetting/font"
	"github.com/xo/okage/typesetting/font/opentype/tables"
	"github.com/xo/okage/typesetting/shaping"
)

// This file ports no file of go-tex/math. It holds Layout and the walk of
// the tree of D78 section 3. The source lays out each command as it parses
// it. Here the walk calls, for each node, the layout half of the command
// that made it, which is in the file of that command: math.go for most of
// them, and rule.go, raisebox.go, scalebox.go, ooalign.go and mathchoice.go
// for the others.

// maxItems is the largest number of items that a layout makes (D78 section
// 5).
const maxItems = 1000000

// WithColor sets the color of each item outside a Color node. The default is
// opaque black. The source has no such setting: its SVG text fills with
// currentColor.
func WithColor(c okage.Color) Option {
	return func(cfg *config) {
		cfg.color, cfg.hasColor = c, true
	}
}

// WithItalicCorrection turns the italic correction of the MATH table on or
// off. It is on by default, as phase 26 of D78 adds it. The layout then sets a
// superscript of a character that the MATH table gives an italic correction,
// such as f or the integral sign, to the right by that correction, sets the
// upper limit of an operator half of it to the right and the lower limit half
// of it to the left, puts the correction after such a character in a list,
// and gives the correction of the last glyph in Box.Italic, as
// TeX Appendix G, rules 13a, 17 and 18, and the OpenType specification say.
// The width of a list includes the italic correction of a character at its
// end, as in TeX and KaTeX, and Box.Italic gives it, so that a caller that
// sets a script or a slanted letter after the box can take it off. Off, the
// layout uses no italic correction, as the source.
func WithItalicCorrection(on bool) Option {
	return func(cfg *config) {
		cfg.noItalic = !on
	}
}

// WithAccentAttachment turns the top accent attachment of the MATH table on
// or off. It is on by default, as phase 26 of D78 adds it. The layout then
// sets an accent with the combining mark of the face, such as U+0302 for
// \hat, and puts the attachment point of the mark over the attachment point
// of a nucleus of one glyph, such as an italic letter. A glyph without an
// attachment point has it in the middle of its advance, and a mark with no
// advance in the middle of its ink. Off, the layout centers the spacing
// accent, such as U+02C6, on the advance of the nucleus, as the source. A
// stretched accent, such as \widehat, always takes the horizontal variants
// of the combining mark.
func WithAccentAttachment(on bool) Option {
	return func(cfg *config) {
		cfg.noAttach = !on
	}
}

// WithMathKern turns the math kerning of the MATH table on or off. It is on
// by default, as phase 26 of D78 adds it. The layout then moves a script of
// a nucleus of one glyph by the kerns of the corners of the two glyphs that
// face each other, at two heights, as the OpenType specification says. The
// smaller sum of the two heights moves the script. Off, the layout uses no
// math kerning, as the source.
func WithMathKern(on bool) Option {
	return func(cfg *config) {
		cfg.noKern = !on
	}
}

// WithMathConstant sets the constant c of the MATH table to v, in the units
// of the font, in place of the value of the face. The face does not change.
// A caller can give a math font the shifts of TeX with it, such as sub1 of
// Computer Modern for SubscriptShiftDown (D103).
func WithMathConstant(c font.MathConstant, v float32) Option {
	return func(cfg *config) {
		if cfg.constants == nil {
			cfg.constants = map[font.MathConstant]float32{}
		}
		cfg.constants[c] = v
	}
}

// WithSubSupShiftDown sets the least shift down of a subscript that has a
// superscript, in the units of the font. It is sub2 of TeX, where
// SubscriptShiftDown is sub1. The MATH table has one shift for both, and
// without this option a subscript takes SubscriptShiftDown in both cases
// (D103).
func WithSubSupShiftDown(v float32) Option {
	return func(cfg *config) {
		cfg.subSupShift, cfg.hasSubSup = v, true
	}
}

// WithTeXScriptMetrics turns the script metrics of TeX on or off. It is off
// by default, and the layout then takes SubscriptShiftDown and
// SpaceAfterScript of the MATH table. On, the layout follows go-tex/math
// and TeX in two places:
//
//   - A subscript without a superscript drops by sub1 of TeX, 0.15 em at the
//     size of its nucleus, in place of SubscriptShiftDown (tex.web §757). It
//     is the value of cmsy10. A subscript with a superscript still takes
//     SubscriptShiftDown, or the shift of WithSubSupShiftDown.
//   - The layout adds \scriptspace of TeX, 0.5 of the unit of the size of
//     Layout, after each subscript and superscript, in place of
//     SpaceAfterScript (tex.web §756-§759). It is 0.5pt when the size is in
//     points, in each style and at each size. Primes without scripts take
//     it too, as ' is a superscript in TeX. Limits do not take it.
//
// A constant that WithMathConstant sets wins over this option: with
// SubscriptShiftDown, a subscript without a superscript takes that value,
// and with SpaceAfterScript, the space after a script is that value (D117).
// The length of WithScriptSpace wins over both spaces (D124).
func WithTeXScriptMetrics(on bool) Option {
	return func(cfg *config) {
		cfg.texScripts = on
	}
}

// WithScriptSpace sets the space after each subscript and superscript to v, in
// the unit of the size of Layout. It is \scriptspace of TeX, a length in
// points when the size is in points, and plain TeX and LaTeX give it 0.5.
// The space is the same in each style and at each size, also in the group of
// a size command such as \large. Primes without scripts take it too, as ' is
// a superscript in TeX. Limits do not take it. A negative v moves the next
// atom toward the script, as in TeX.
//
// Without this option, the space is SpaceAfterScript of the MATH table, which
// scales with the font. The option wins over SpaceAfterScript of
// WithMathConstant and over the space of WithTeXScriptMetrics. A v that is
// not finite sets no space, and the layout uses the space that it has without
// this option (D124).
//
// It is WithScriptSpace of the source.
func WithScriptSpace(v float64) Option {
	return func(cfg *config) {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			cfg.scriptSpace, cfg.hasScriptSpace = 0, false
			return
		}
		cfg.scriptSpace, cfg.hasScriptSpace = v, true
	}
}

// WithDisplayOperatorHeight sets the least height plus depth of the box of a
// large operator in display style to v, in the units of the font. A shorter
// box grows by the same length above and below, so it stays on the axis, and
// its limits move out with it. The default is 0, the box of the glyph.
//
// pdfLaTeX takes the boxes of the display operators from cmex10. The boxes of
// \sum, \prod, \bigcup and the other large operators except the integrals
// are 1.6 em tall there, taller than their ink. The integrals are taller than
// 1.6 em. A caller that sets Latin Modern Math and needs the heights and the
// depths of pdfLaTeX gives 1600, which is 1.6 em of that font (D116).
func WithDisplayOperatorHeight(v float32) Option {
	return func(cfg *config) {
		cfg.opHeight = v
	}
}

// WithScriptSizes sets the sizes of script style and of scriptscript style,
// in the unit of the size of Layout. TeX sets a formula in three fonts,
// \textfont, \scriptfont and \scriptscriptfont (tex.web §699-§703), and
// LaTeX gives their sizes for each size of a class with \DeclareMathSizes
// (fontmath.ltx): 10, 7 and 5 at 10pt, 10.95, 8 and 6 at 11pt, and 12, 8
// and 6 at 12pt. A size that is not a positive finite number takes the size
// of the MATH table: the size of Layout scaled by ScriptPercentScaleDown or
// ScriptScriptPercentScaleDown. The sizes apply at the size of Layout, and
// not in the group of a size command such as \large.
//
// It is Sizes of the source.
func WithScriptSizes(script, scriptScript float64) Option {
	return func(cfg *config) {
		cfg.scriptSize, cfg.scriptScriptSize = positiveSize(script), positiveSize(scriptScript)
	}
}

// positiveSize returns v when it is a positive finite number, and 0
// otherwise.
func positiveSize(v float64) float64 {
	if !(v > 0) || math.IsInf(v, 1) {
		return 0
	}
	return v
}

// WithLogger sets the logger of the layout. It logs, once for each layout, a
// character that has no glyph in the face, at the level Warn (D20). The
// source has no logger, and sets such a character as an empty box.
func WithLogger(lg *slog.Logger) Option {
	return func(cfg *config) {
		cfg.logger = lg
	}
}

// Layout lays out n with face, which must have a MATH table, at size, in
// style. The size is in any unit, such as pixels or points, and every length
// of the result is in that unit. A length of n in pt counts one point as one
// unit of the size, as the source does. Layout reads face, which is not safe
// for concurrent use, so a caller gives each goroutine its own face.
//
// A face without a MATH table gives okage.ErrMathNoMathTable. A size that is
// not a positive finite number, and a tree past a limit, give an error that
// wraps okage.ErrMathLimit. The limits are those of Parse: WithMaxDepth for
// the depth of the tree, and at most 1,000,000 items in the box. A style past
// ScriptScript is ScriptScript.
func Layout(n Node, face *font.Face, size float64, style Style, opts ...Option) (*Box, error) {
	if face == nil || !face.HasMath() {
		return nil, okage.ErrMathNoMathTable
	}
	if !(size > 0) || math.IsInf(size, 1) {
		return nil, fmt.Errorf("%w: the size %g is not a positive finite number", okage.ErrMathLimit, size)
	}
	style = min(style, ScriptScript)
	l := &layout{
		face:  face,
		size:  size,
		base:  size,
		upem:  float64(face.Upem()),
		cfg:   newConfig(opts),
		color: okage.ColorBlack,
	}
	if l.cfg.hasColor {
		l.color = l.cfg.color
	}
	b := l.node(n, style)
	if l.err != nil {
		return nil, l.err
	}
	return &Box{Width: b.w, Height: b.h, Depth: b.d, Italic: b.ic, Items: b.items}, nil
}

// LayoutTeX parses tex and lays out its tree, for a caller that has TeX
// only. It is RenderSVGMetrics and RenderDisplaySVGMetrics of the source,
// with items in place of SVG text. An error of Parse is a *SyntaxError.
func LayoutTeX(tex string, face *font.Face, size float64, style Style, opts ...Option) (*Box, error) {
	if face == nil || !face.HasMath() {
		return nil, okage.ErrMathNoMathTable
	}
	tree, err := Parse(tex, opts...)
	if err != nil {
		return nil, err
	}
	return Layout(tree, face, size, style, opts...)
}

// layout holds the state of one call of Layout. It is the engine of the
// source.
type layout struct {
	face  *font.Face
	size  float64 // the size of display and text style
	base  float64 // the size that Layout gets, of which a SizeChange is a factor
	upem  float64
	cfg   config
	color okage.Color // the color of the items that are made

	depth   int
	items   int
	err     error
	missed  map[rune]bool // the characters without a glyph that were logged
	xHeight map[float64]float64

	shaper shaping.HarfbuzzShaper // the shaper of the text faces, in text.go

	// middle is the height of a delimiter of \middle in the body of the
	// Delimited that the walk is in, and 0 outside one. measuring reports
	// the pass that measures such a body: its delimiters of \middle take
	// their natural size.
	middle    float64
	measuring bool

	// cramped reports that the walk is in a cramped style of TeX: in a
	// subscript, a denominator, the body of a radical, of \overline or
	// of an accent, or in a part of one. A superscript in a cramped style
	// takes SuperscriptShiftUpCramped (Appendix G, rule 18c). A style
	// command and the cells of an array start a style that is not cramped
	// (D129).
	cramped bool

	// ssty holds the subtables of the lookups of the feature ssty of the
	// face, which sstyRead reports as read, in ssty.go.
	ssty     []tables.GSUBLookup
	sstyRead bool
}

// fail records the first error of the layout. The walk then stops.
func (l *layout) fail(err error) {
	if l.err == nil {
		l.err = err
	}
}

// count counts one item, and reports false past the limit of the items.
func (l *layout) count() bool {
	l.items++
	if l.items > maxItems {
		l.fail(fmt.Errorf("%w: the box has more than %d items", okage.ErrMathLimit, maxItems))
		return false
	}
	return true
}

// missing logs the character r, which has no glyph in the face.
func (l *layout) missing(r rune) {
	if l.cfg.logger == nil || l.missed[r] {
		return
	}
	if l.missed == nil {
		l.missed = map[rune]bool{}
	}
	l.missed[r] = true
	l.cfg.logger.Warn("texmath: the face has no glyph for a character", "char", string(r), "code", fmt.Sprintf("U+%04X", r))
}

// enter goes one level deeper into the tree, and reports false past the
// limit of the depth. leave goes back.
//
// The parser counts a level for each step of its recursion. A tree that it
// makes is at most twice as deep as its levels: \over makes a fraction and
// its denominator at the level of the list, and a style command makes a
// StyleChange around the rest of the list. So the walk allows twice the
// depth of WithMaxDepth. A StyleChange takes no level, because the walk
// unwraps it in a loop. A level of the walk takes three small frames of
// the stack: node, nested and the function of the node.
func (l *layout) enter() bool {
	if l.err != nil {
		return false
	}
	l.depth++
	if l.depth > 2*l.cfg.maxDepth {
		l.fail(fmt.Errorf("%w: the depth of nesting is more than %d", okage.ErrMathLimit, l.cfg.maxDepth))
		return false
	}
	return true
}

func (l *layout) leave() { l.depth-- }

// node lays out n in the style st. A nil node is an empty Ord box.
//
// The switches of the walk do not bind the node to a variable of its type,
// and each function asserts its own type and is not inlined. The functions
// that make the boxes, in math.go and the other files, are not inlined
// either. TinyGo does not share the slots of the stack of the variables of
// inlined functions, or of the cases of a switch that binds, so a level of
// the walk took more than 500 bytes of the stack of 64 KiB of a goroutine
// on WebAssembly. Now it takes about 200, and the deepest trees that the
// walk allows lay out with TinyGo 0.44 for wasip1.
//
//go:noinline
func (l *layout) node(n Node, st Style) *box {
	if _, ok := n.(StyleChange); ok && l.cramped {
		return l.uncramped(n, st)
	}
	n, st = unwrapStyle(n, st)
	switch n.(type) {
	case nil:
		return newBox(Ord)
	case Space:
		return l.space(n, st)
	case Rule:
		return l.layoutRule(n, st)
	case Delimiter:
		return l.delimiter(n, st)
	case TextRun:
		return l.textRun(n, st)
	}
	if !l.enter() {
		return newBox(Ord)
	}
	b := l.nested(n, st)
	l.leave()
	return b
}

// uncramped lays out n in a style that is not cramped, as a style command
// of TeX, such as \displaystyle, sets one (D129).
//
//go:noinline
func (l *layout) uncramped(n Node, st Style) *box {
	l.cramped = false
	b := l.node(n, st)
	l.cramped = true
	return b
}

// nested lays out a node that holds other nodes. It is not inlined, so that
// its frame is not on the stack of a leaf.
//
//go:noinline
func (l *layout) nested(n Node, st Style) *box {
	switch n.(type) {
	case List:
		return l.list(n, st)
	case Atom:
		return l.atom(n, st)
	case Scripts:
		return l.scripts(n, st)
	case Fraction:
		return l.layoutFraction(n, st)
	case Radical:
		return l.layoutRadical(n, st)
	case Delimited:
		return l.layoutDelimited(n, st)
	case Accent:
		return l.layoutAccent(n, st)
	case OverUnder:
		return l.layoutOverUnder(n, st)
	case Bar:
		return l.layoutBar(n, st)
	case Array:
		return l.layoutArray(n, st)
	case Color:
		return l.layoutColor(n, st)
	case Phantom:
		return l.layoutPhantom(n, st)
	case Raise:
		return l.layoutRaise(n, st)
	case Scale:
		return l.layoutScale(n, st)
	case Boxed:
		return l.layoutBoxed(n, st)
	case Negate:
		return l.layoutNegate(n, st)
	case Brace:
		return l.layoutBrace(n, st)
	case OverArrow:
		return l.layoutOverArrow(n, st)
	case XArrow:
		return l.layoutXArrow(n, st)
	case Lap:
		return l.layoutLap(n, st)
	case Overlay:
		return l.layoutOverlay(n, st)
	case Choice:
		return l.layoutChoice(n, st)
	case Cancel:
		return l.layoutCancel(n, st)
	case Phase:
		return l.layoutPhase(n, st)
	case SizeChange:
		return l.layoutSize(n, st)
	case Tag:
		return l.layoutTag(n, st)
	}
	return l.nestedMore(n, st)
}

// nestedMore lays out the nodes of D95. It is not inlined, and nested does
// not hold its cases, so that the frame of nested does not grow on the
// stack of a nested formula.
//
//go:noinline
func (l *layout) nestedMore(n Node, st Style) *box {
	switch n.(type) {
	case Stretch:
		return l.layoutStretch(n, st)
	case VCenter:
		return l.layoutVCenter(n, st)
	case Angl:
		return l.layoutAngl(n, st)
	case Sideset:
		return l.layoutSideset(n, st)
	case HDotsFor:
		return l.layoutHDotsFor(n, st)
	}
	return newBox(Ord)
}

// listFrame is a list whose items the walk reads, with its style and its
// color.
type listFrame struct {
	items   List
	i       int
	st      Style
	color   okage.Color
	cramped bool
}

// list lays out the items of a List on one baseline, with the space between
// the atoms. A StyleChange in the list sets its items in its style, and they
// join the list for the space between atoms, as a style command does in TeX.
// The items of a Color join the list in the same way. A Space is not an atom.
// A Choice whose branch is empty makes no atom, so it does not change the
// space between its neighbors.
//
// The class of the list, as a part of a formula, is the class of its only
// item when it has one, and Ord in the other cases.
//
//go:noinline
func (l *layout) list(node Node, st Style) *box {
	n, _ := node.(List)
	var entries []entry
	saved, cramped := l.color, l.cramped
	stack := []listFrame{{items: n, st: st, color: l.color, cramped: l.cramped}}
	for len(stack) > 0 && l.err == nil {
		f := &stack[len(stack)-1]
		if f.i >= len(f.items) {
			stack = stack[:len(stack)-1]
			continue
		}
		item, ist := unwrapStyle(f.items[f.i], f.st)
		_, styled := f.items[f.i].(StyleChange)
		f.i++
		if items, ok := item.(List); ok && styled {
			// The items of a StyleChange join this list, in a style that
			// is not cramped (D129).
			stack = append(stack, listFrame{items: items, st: ist, color: f.color})
			continue
		}
		if c, ok := item.(Color); ok {
			// okage: the items of a Color join this list, in its color.
			items, ok := c.Body.(List)
			if !ok {
				items = List{c.Body}
			}
			stack = append(stack, listFrame{items: items, st: ist, color: c.Color, cramped: f.cramped})
			continue
		}
		l.color, l.cramped = f.color, f.cramped
		if styled {
			// A StyleChange around one item, which is not a List.
			l.cramped = false
		}
		switch item.(type) {
		case nil:
		case Space:
			entries = append(entries, entry{b: l.space(item, ist), st: ist})
		case Choice:
			if emptyChoice(item, ist) {
				continue
			}
			entries = append(entries, entry{b: l.node(item, ist), st: ist, atom: true})
		default:
			entries = append(entries, entry{b: l.node(item, ist), st: ist, atom: true})
		}
	}
	l.color, l.cramped = saved, cramped
	return l.hlist(entries)
}

// unwrapStyle returns the node in the StyleChange nodes around n, and its
// style. A StyleChange takes no level of the walk.
func unwrapStyle(n Node, st Style) (Node, Style) {
	for {
		sc, ok := n.(StyleChange)
		if !ok {
			return n, st
		}
		n, st = sc.Body, min(sc.Style, ScriptScript)
	}
}

// emptyChoice reports whether the branch of the Choice n in the style st is
// empty.
func emptyChoice(n Node, st Style) bool {
	c, _ := n.(Choice)
	return len(c.branch(st)) == 0
}

// layoutBoxed lays out \boxed, \fbox, \colorbox and \fcolorbox.
//
//go:noinline
func (l *layout) layoutBoxed(n Node, st Style) *box {
	b, _ := n.(Boxed)
	return l.boxed(l.node(b.Body, st), st, &b)
}

// layoutNegate lays out \not.
//
//go:noinline
func (l *layout) layoutNegate(n Node, st Style) *box {
	g, _ := n.(Negate)
	return l.negate(l.node(g.Body, st), st)
}

// layoutLap lays out \lefteqn, \rlap, \llap and \clap: the body with a width
// of zero, which overhangs to the right, to the left or to both sides.
//
//go:noinline
func (l *layout) layoutLap(n Node, st Style) *box {
	p, _ := n.(Lap)
	b := l.node(p.Body, st)
	switch p.Side {
	case LapLeft:
		translateItems(b.items, -b.w, 0)
	case LapCenter:
		translateItems(b.items, -b.w/2, 0)
	}
	b.w, b.cls, b.ic = 0, Ord, 0
	return b
}

// atom lays out an Atom: its characters through its Variant, or its body,
// with the class of the atom.
//
//go:noinline
func (l *layout) atom(n Node, st Style) *box {
	a, _ := n.(Atom)
	px := l.px(st)
	var b *box
	switch {
	case a.Text != "":
		r, size := utf8.DecodeRuneInString(a.Text)
		if a.bold != boldNone && size == len(a.Text) {
			// The layout half of the bold symbols of parseControl of the
			// source: the face must have the glyph of the bold form.
			r = symbolRuneFor(r, a.bold, func(r rune) bool {
				_, ok := l.face.NominalGlyph(r)
				return ok
			})
			a.Text = string(r)
		}
		switch {
		case a.Large && size == len(a.Text):
			// okage: a large operator is centered on the math axis, in each
			// style (Appendix G, rule 13). The source sets it on the
			// baseline, so the variant of display style hung from the
			// baseline (parse.go:1007).
			r = mapVariant(r, a.Variant)
			b = l.mustGlyphLevel(r, px, scriptLevel(st), a.Class)
			if st == Display {
				b = l.displayOperator(r, px, a.Class, b)
				b = l.growOperator(b, px)
			}
			b = l.axisCentre(b, px)
		default:
			b = l.opName(a.Text, a.Variant, px, scriptLevel(st))
		}
	case a.Body != nil:
		b = l.node(a.Body, st)
	default:
		b = newBox(a.Class)
	}
	b.cls = a.Class
	return b
}

// scripts lays out the scripts and the primes of a nucleus. A large
// operator takes its scripts as limits in display style, or always after
// \limits. This is the end of the loop of parseList of the source.
//
//go:noinline
func (l *layout) scripts(n Node, st Style) *box {
	s, _ := n.(Scripts)
	// okage: an accent over one character takes its scripts as TeX
	// Appendix G, rule 12, says: the scripts attach to the character, and
	// the accent stays where it is over the character alone (D103).
	if a, ok := s.Base.(Accent); ok {
		if base := l.node(single(a.Base), st); base.char {
			return l.accentScripts(base, a, s, st)
		}
	}
	// A group of one Ord atom of one character is that atom, as
	// math_group of TeX says (tex.web §1186), so {x}^2 takes the scripts
	// of x^2 (go-tex/math 55c5deec). The source collapses only a group of
	// one character token. okage collapses each group of one such atom,
	// such as {\alpha}, as TeX does.
	base := s.Base
	if a, ok := groupChar(base); ok {
		base = a
	}
	nuc := l.node(base, st)
	sst := scriptOf(st)
	var sup, sub *box
	if s.Sup != nil {
		sup = l.node(s.Sup, sst)
	}
	if s.Sub != nil {
		// A subscript is cramped (D129). The callers of node set and
		// restore the cramped state in their own frames, so that a level
		// of the walk takes no more stack on TinyGo.
		cramped := l.cramped
		l.cramped = true
		sub = l.node(s.Sub, sst)
		l.cramped = cramped
	}
	// okage: the primes are at the size of the nucleus, after it, and the
	// scripts attach to them, as \prime in place of ' sets them. The
	// prime of the math face is already small and high (D103).
	if s.Primes > 0 && !takesLimits(s.Base, st) {
		if _, ok := unwrapBrace(s.Base); !ok {
			return l.primed(nuc, sup, sub, s.Primes, st)
		}
	}
	if s.Primes > 0 {
		pb := l.primeBox(s.Primes, sst)
		if sup == nil {
			sup = pb
		} else {
			sup = l.hlist([]entry{{b: pb, st: sst, atom: true}, {b: sup, st: sst, atom: true}})
		}
	}
	if sup == nil && sub == nil {
		return nuc
	}
	if _, ok := unwrapBrace(s.Base); ok {
		return l.attachBraceLabels(nuc, sup, sub, st)
	}
	if takesLimits(s.Base, st) {
		return l.attachLimits(nuc, sup, sub, st)
	}
	return l.attachScripts(nuc, sup, sub, st)
}

// single returns the one node of a List of one node, such as the argument
// {y} of \hat{y}, and n in the other cases. TeX makes such a group one
// character (D103).
func single(n Node) Node {
	for {
		l, ok := n.(List)
		if !ok || len(l) != 1 {
			return n
		}
		n = l[0]
	}
}

// groupChar returns the Atom of one character of class Ord that the group
// n holds, through each group and list of one node, and false when n is no
// such group (tex.web §1186).
func groupChar(n Node) (Atom, bool) {
	grouped := false
	for {
		switch v := n.(type) {
		case List:
			if len(v) != 1 {
				return Atom{}, false
			}
			n = v[0]
			continue
		case Atom:
			if v.Class != Ord || v.Large {
				return Atom{}, false
			}
			if v.Text == "" && v.Body != nil {
				n, grouped = v.Body, true
				continue
			}
			if grouped && v.Body == nil && utf8.RuneCountInString(v.Text) == 1 {
				return v, true
			}
		}
		return Atom{}, false
	}
}

// primed sets n primes at the size of the style st after the nucleus, with
// its italic correction between them, and attaches sup and sub to the
// primes, as to one character (D103). With WithTeXScriptMetrics or
// WithScriptSpace, primes without scripts take the space after a script, as
// x' is x^{\prime} in TeX and in go-tex/math (D117, D124).
func (l *layout) primed(nuc, sup, sub *box, n int, st Style) *box {
	pb := l.primeBox(n, st)
	pb.char = true
	if sup != nil || sub != nil {
		pb = l.attachScripts(pb, sup, sub, st)
	} else if l.cfg.texScripts || l.cfg.hasScriptSpace {
		pb.w += l.scriptSpace(l.px(st))
	}
	x := nuc.w
	if nuc.glyph {
		x += nuc.ic
	}
	out := newBox(nuc.cls)
	out.w, out.h, out.d = x+pb.w, max(nuc.h, pb.h), max(nuc.d, pb.d)
	place(out, nuc, 0, 0)
	place(out, pb, x, 0)
	return out
}

// accentScripts sets the accent a over the box of one character, base, with
// the primes and the scripts of s, by TeX Appendix G, rule 12: the scripts
// attach to the character as to a nucleus of one character, and the
// accent is where it is over the character alone (D103).
func (l *layout) accentScripts(base *box, a Accent, s Scripts, st Style) *box {
	hollow := *base
	hollow.items = nil
	sst := scriptOf(st)
	var sup, sub *box
	if s.Sup != nil {
		sup = l.node(s.Sup, sst)
	}
	if s.Sub != nil {
		cramped := l.cramped
		l.cramped = true
		sub = l.node(s.Sub, sst)
		l.cramped = cramped
	}
	var scripted *box
	if s.Primes > 0 {
		scripted = l.primed(base, sup, sub, s.Primes, st)
	} else {
		scripted = l.attachScripts(base, sup, sub, st)
	}
	acc := l.accent(&hollow, a.Accent, a.Stretch, st)
	out := newBox(Ord)
	out.w, out.h, out.d = max(scripted.w, acc.w), max(scripted.h, acc.h), max(scripted.d, acc.d)
	place(out, scripted, 0, 0)
	place(out, acc, 0, 0)
	return out
}

// takesLimits reports whether the scripts of the nucleus n go above and
// below it in the style st: n is an Atom of class Op, with \limits, or in
// display style without \nolimits.
func takesLimits(n Node, st Style) bool {
	for {
		sc, ok := n.(StyleChange)
		if !ok {
			break
		}
		n, st = sc.Body, sc.Style
	}
	a, ok := n.(Atom)
	if !ok || a.Class != Op {
		return false
	}
	return a.Limits == LimitsAbove || (a.Limits == LimitsAuto && st == Display)
}

// unwrapBrace returns the Brace in the StyleChange nodes around n, and false
// when n is not a Brace.
func unwrapBrace(n Node) (Brace, bool) {
	n, _ = unwrapStyle(n, Text)
	b, ok := n.(Brace)
	return b, ok
}

// length returns the length v in the unit of the size, in the style st.
// The source reads ex as the height of the glyph "x" of the face, and 0 when
// the face has none (e.dimen).
func (l *layout) length(v Length, st Style) float64 {
	px := l.px(st)
	switch v.Unit {
	case Em:
		return float64(v.Value * px)
	case Ex:
		return float64(v.Value * l.exHeight(px))
	case Mu:
		return float64(v.Value*px) / 18
	}
	return v.Value
}

// exHeight returns the height of the glyph "x" at the size px.
func (l *layout) exHeight(px float64) float64 {
	if h, ok := l.xHeight[px]; ok {
		return h
	}
	h := 0.0
	if gid, ok := l.face.NominalGlyph('x'); ok {
		h, _ = l.gidVExtent(gid, px)
	}
	if l.xHeight == nil {
		l.xHeight = map[float64]float64{}
	}
	l.xHeight[px] = h
	return h
}

// space lays out a Space as an empty box of its width.
//
//go:noinline
func (l *layout) space(node Node, st Style) *box {
	n, _ := node.(Space)
	return l.kern(l.length(n.Width, st))
}

// delimiter lays out a Delimiter: its glyph on the baseline at the natural
// size, or grown to its size and centered on the math axis, as the \big
// family and \middle. It is the layout of the \big family and of \middle in
// parseControl of the source, and of braWrap.
//
// okage: the null delimiter "." is an empty box. The source draws the glyph
// .notdef for \big. (parse.go:983).
//
//go:noinline
func (l *layout) delimiter(n Node, st Style) *box {
	d, _ := n.(Delimiter)
	px := l.px(st)
	if d.Rune == 0 {
		return newBox(d.Class)
	}
	if d.Middle && l.measuring {
		return l.mustGlyph(d.Rune, px, d.Class)
	}
	if d.Middle && l.middle > 0 {
		// okage: \middle grows as its \left and \right do.
		return l.axisCentre(l.stretchVertical(d.Rune, l.middle, px, d.Class), px)
	}
	if !(d.Size > 0) {
		return l.mustGlyph(d.Rune, px, d.Class)
	}
	// The size of the \big family is the nominal one, not a least size. The
	// variant of a face for the size f can be a little under f em: the third
	// variant of the left parenthesis of Latin Modern Math is 2.3992 em. A
	// target of exactly f em skipped it for the next, larger one. A slack of
	// 1% takes the nominal variant, and never the variant of the size before.
	return l.axisCentre(l.stretchVertical(d.Rune, float64(0.99*min(d.Size, maxLength)*px), px, d.Class), px)
}

// layoutFraction lays out a Fraction. Its parts are one style down, by
// fracInner. \atop and \binom have no rule, and \binom and \genfrac can put
// delimiters around it. It is the layout of \frac, \over, \atop, \choose,
// \binom and \genfrac in parseControl and parseList of the source.
//
//go:noinline
func (l *layout) layoutFraction(n Node, st Style) *box {
	f, _ := n.(Fraction)
	inner := fracInner(st)
	num := l.node(f.Num, inner)
	cramped := l.cramped
	l.cramped = true
	den := l.node(f.Den, inner)
	l.cramped = cramped
	var b *box
	if f.NoRule {
		b = l.binom(num, den, st)
	} else {
		b = l.fraction(num, den, st, f.NumAlign)
	}
	if f.Open != 0 || f.Close != 0 {
		b = l.fracDelimited(b, f.Open, f.Close, st)
	}
	b.cls = Inner
	return b
}

// alignNumerator returns num in a box as wide as den, at its left for
// AlignLeft and at its right for AlignRight, for \cfrac[l] and \cfrac[r]
// (D95). A numerator that is not narrower than den stays as it is. fraction
// calls it, and not layoutFraction, because the frame of layoutFraction is
// on the stack of each nested fraction, and the deepest chain of \over must
// still lay out in the stack of 64 KiB of a goroutine of TinyGo.
//
//go:noinline
func alignNumerator(num, den *box, align Align) *box {
	if num.w >= den.w {
		return num
	}
	wide := newBox(num.cls)
	wide.w, wide.h, wide.d = den.w, num.h, num.d
	x := 0.0
	if align == AlignRight {
		x = den.w - num.w
	}
	place(wide, num, x, 0)
	return wide
}

// layoutRadical lays out a Radical. The degree is in scriptscript style:
// "\setbox\rootbox\hbox{$\m@th\scriptscriptstyle{#1}$}" (latex.ltx:11187).
//
//go:noinline
func (l *layout) layoutRadical(n Node, st Style) *box {
	r, _ := n.(Radical)
	cramped := l.cramped
	l.cramped = true
	body := l.node(r.Body, st)
	l.cramped = cramped
	var degree *box
	if r.Degree != nil {
		degree = l.node(r.Degree, ScriptScript)
	}
	return l.radical(body, degree, st)
}

// layoutDelimited lays out \left and \right.
//
// okage: a body with a delimiter of \middle among its items is laid out
// twice. The first pass measures it, with the delimiters of \middle at their
// natural size, and the second sets them at the size of the delimiters of
// \left and \right, as e-TeX does. A Delimited in the first pass takes one
// pass, so a nest of them takes time in the square of its depth, not in a
// power of two. The source sets \middle at 1.8 em.
//
//go:noinline
func (l *layout) layoutDelimited(n Node, st Style) *box {
	d, _ := n.(Delimited)
	if l.measuring || !hasMiddle(d.Body) {
		saved := l.middle
		l.middle = 0
		inner := l.node(d.Body, st)
		l.middle = saved
		return l.delimited(inner, d.Open, d.Close, st)
	}
	items, saved := l.items, l.middle
	l.measuring = true
	measured := l.node(d.Body, st)
	l.measuring = false
	l.items = items
	l.middle = l.delimTarget(measured, l.px(st))
	inner := l.node(d.Body, st)
	l.middle = saved
	return l.delimited(inner, d.Open, d.Close, st)
}

// hasMiddle reports whether a delimiter of \middle is an item of the List n,
// or of a StyleChange or a Color among its items, which join the list.
func hasMiddle(n Node) bool {
	stack := []Node{n}
	for len(stack) > 0 {
		n := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		switch n := n.(type) {
		case List:
			stack = append(stack, n...)
		case StyleChange:
			stack = append(stack, n.Body)
		case Color:
			stack = append(stack, n.Body)
		case Delimiter:
			if n.Middle {
				return true
			}
		}
	}
	return false
}

// layoutSize lays out a SizeChange: its body at its factor of the size of the
// layout.
//
//go:noinline
func (l *layout) layoutSize(n Node, st Style) *box {
	s, _ := n.(SizeChange)
	f := s.Factor
	if !(f >= 0.01) {
		f = 0.01 // also for NaN
	}
	saved := l.size
	l.size = float64(l.base * min(f, maxScale))
	b := l.node(s.Body, st)
	l.size = saved
	return b
}

// layoutAccent lays out an Accent.
//
//go:noinline
func (l *layout) layoutAccent(n Node, st Style) *box {
	a, _ := n.(Accent)
	cramped := l.cramped
	l.cramped = true
	base := l.node(a.Base, st)
	l.cramped = cramped
	return l.accent(base, a.Accent, a.Stretch, st)
}

// layoutOverUnder lays out an OverUnder. Over and Under are in script style.
// The source sets one of them only. With both, the base takes Over and then
// Under.
//
//go:noinline
func (l *layout) layoutOverUnder(n Node, st Style) *box {
	o, _ := n.(OverUnder)
	b := l.node(o.Base, st)
	b.cls = o.Class
	sst := scriptOf(st)
	if o.Over != nil {
		b = l.overUnder(b, l.node(o.Over, sst), true, st, o.Class)
	}
	if o.Under != nil {
		cramped := l.cramped
		l.cramped = true
		under := l.node(o.Under, sst)
		l.cramped = cramped
		b = l.overUnder(b, under, false, st, o.Class)
	}
	return b
}

// layoutBar lays out \overline and \underline.
//
//go:noinline
func (l *layout) layoutBar(n Node, st Style) *box {
	bar, _ := n.(Bar)
	if bar.Under {
		return l.underline(l.node(bar.Base, st), st)
	}
	cramped := l.cramped
	l.cramped = true
	b := l.node(bar.Base, st)
	l.cramped = cramped
	return l.overline(b, st)
}

// layoutArray lays out an Array: its cells, then the grid of its kind. The
// cells of smallmatrix and the rows of \substack are in script style, as
// \scriptstyle in their templates of amsmath sets. The cells of the others
// are in text style, or in the style in force when it is smaller.
//
// okage: \substack sets its rows in script style. The source sets them one
// style below the style in force, so a \substack in a subscript was at the
// scriptscript size (parse.go:935).
//
//go:noinline
func (l *layout) layoutArray(n Node, st Style) *box {
	a, _ := n.(Array)
	cst := cellStyle(st)
	switch a.Kind {
	case ArraySmallMatrix, ArraySubstack:
		cst = Script
	case ArrayAligned, ArrayGathered:
		// okage: the templates of aligned, alignedat, split and gathered
		// of amsmath start each cell with \displaystyle, and KaTeX sets
		// them in display style. The source sets them in text style (D103).
		cst = Display
	}
	// Each cell is a formula of its own, in a style that is not cramped,
	// as the $ of each template of LaTeX and amsmath starts one (D129).
	cramped := l.cramped
	l.cramped = false
	rows := make([][]*box, len(a.Rows))
	for i, r := range a.Rows {
		rows[i] = make([]*box, len(r))
		for j, c := range r {
			if d, ok := hdotsCell(c); ok {
				rows[i][j] = l.hdotsBox(d, cst)
				continue
			}
			if a.Kind == ArrayAligned && j%2 == 1 {
				c = afterEmptyGroup(c)
			}
			rows[i][j] = l.node(c, cst)
		}
	}
	l.cramped = cramped
	return l.finishEnv(&a, rows, cst, st)
}

// afterEmptyGroup returns the cell c after an empty group, {}.
//
// okage: the templates of align, aligned and split of amsmath put {} at the
// start of the second cell of each pair of columns, the cell after an odd &.
// So a binary operator or a relation at its start has space on both sides.
// The first cell of a pair and the rows of gather have no {} in amsmath. The
// source has no empty group, and puts a gap of 0.17 em between the two cells
// of a pair (D128).
func afterEmptyGroup(c Node) Node {
	cell := List{Atom{Class: Ord, Body: List{}}}
	if items, ok := c.(List); ok {
		return append(cell, items...)
	}
	return append(cell, c)
}

// layoutColor lays out Body in the color of a Color node. The box keeps the
// class of Body.
//
//go:noinline
func (l *layout) layoutColor(n Node, st Style) *box {
	c, _ := n.(Color)
	saved := l.color
	l.color = c.Color
	b := l.node(c.Body, st)
	l.color = saved
	return b
}

// layoutPhantom lays out \phantom, \hphantom, \vphantom and \mathstrut.
//
//go:noinline
func (l *layout) layoutPhantom(n Node, st Style) *box {
	p, _ := n.(Phantom)
	return l.phantom(l.node(p.Body, st), p.Horizontal, p.Vertical)
}

// layoutBrace lays out \overbrace and \underbrace.
//
//go:noinline
func (l *layout) layoutBrace(n Node, st Style) *box {
	b, _ := n.(Brace)
	return l.brace(l.node(b.Base, st), b.Rune, !b.Under, st)
}

// layoutOverArrow lays out \overrightarrow and its kin.
//
//go:noinline
func (l *layout) layoutOverArrow(n Node, st Style) *box {
	a, _ := n.(OverArrow)
	b := l.node(a.Base, st)
	if a.Under || a.Harpoon || a.Segment {
		return l.arrowOverUnder(b, &a, st)
	}
	return l.overArrow(b, a.Left, a.Right, st)
}

// layoutXArrow lays out \xrightarrow and its kin. An arrow that xArrowSpec
// does not know, from a tree that a program makes, is a right arrow.
//
//go:noinline
func (l *layout) layoutXArrow(n Node, st Style) *box {
	a, _ := n.(XArrow)
	sst := scriptOf(st)
	var sup, sub *box
	if a.Over != nil {
		sup = l.node(a.Over, sst)
	}
	if a.Under != nil {
		sub = l.node(a.Under, sst)
	}
	if b := l.xArrowMore(sup, sub, a.Arrow, st); b != nil {
		return b
	}
	left, right, hooked, mapsto, ok := xArrowSpec(a.Arrow)
	if !ok {
		right = true
	}
	return l.xArrow(sup, sub, left, right, hooked, mapsto, st)
}
