package texmath

import (
	"math"
	"strconv"
	"strings"
)

// This file ports no file of go-tex/math. It holds \hdotsfor of amsmath, an
// addition of D115. amsmath.sty defines it so:
//
//	\newcommand{\hdotsfor}[1]{%
//	  \ifx[#1\@xp\shdots@for\else\hdots@for\@ne{#1}\fi}
//	\newmuskip\dotsspace@
//	\def\shdots@for#1]{\hdots@for{#1}}
//	\def\hdots@for#1#2{\multicolumn{#2}c%
//	  {\m@th\dotsspace@1.5mu\mkern-#1\dotsspace@
//	   \xleaders\hbox{$\m@th\mkern#1\dotsspace@.\mkern#1\dotsspace@$}%
//	           \hfill
//	   \mkern-#1\dotsspace@}%
//	   }
//
// So \hdotsfor[f]{n} is a cell that spans n columns, and fills them with
// periods. Each period is in a box with the space f times 1.5mu on each
// side. \xleaders repeats the box as many times as it fits in the width of
// the columns and the two spaces, and spreads what is left evenly between
// the boxes.

// maxHDotsColumns is the most columns that one \hdotsfor spans. amsmath sets
// at most \c@MaxMatrixCols columns, 10 by default.
const maxHDotsColumns = 64

// parseHDotsFor parses \hdotsfor[factor]{columns}. The factor is 1 when it
// is not given.
func (p *parser) parseHDotsFor(_ *token, toks []token, _ alphabet) (Node, []token, error) {
	n := HDotsFor{Spacing: 1}
	rest := toks
	if len(rest) > 0 && rest[0].kind == tChar && rest[0].r == '[' {
		s, r, ok := readToBracket(rest[1:])
		if !ok {
			return nil, nil, p.fail(rest, `\hdotsfor unterminated [factor]`)
		}
		f, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
		if err != nil || math.IsNaN(f) || math.IsInf(f, 0) || math.Abs(f) > maxHDotsFactor {
			return nil, nil, p.fail(rest, `\hdotsfor needs a number in [factor]`)
		}
		n.Spacing, rest = f, r
	}
	group, r, ok := readGroupToks(rest)
	if !ok {
		return nil, nil, p.fail(rest, `\hdotsfor needs {columns}`)
	}
	var sb strings.Builder
	for _, t := range group {
		sb.WriteString(t.text)
	}
	cols, err := strconv.Atoi(strings.TrimSpace(sb.String()))
	if err != nil || cols < 1 {
		return nil, nil, p.fail(rest, `\hdotsfor needs a count of columns in {columns}`)
	}
	n.Columns = min(cols, maxHDotsColumns)
	return p.add(n), r, nil
}

// maxHDotsFactor is the largest factor of the space of \hdotsfor that the
// parser takes.
const maxHDotsFactor = 1000

// hdotsCell returns the HDotsFor of a cell that starts with \hdotsfor. TeX
// takes \multicolumn only as the first thing of a cell.
func hdotsCell(n Node) (HDotsFor, bool) {
	switch c := n.(type) {
	case HDotsFor:
		return c, true
	case List:
		if len(c) > 0 {
			d, ok := c[0].(HDotsFor)
			return d, ok
		}
	}
	return HDotsFor{}, false
}

// hdotsBox returns the cell of d in the style st. It holds no items: the
// grid fills the periods in once it knows the width of the columns. Its
// height and its depth are those of a period.
func (l *layout) hdotsBox(d HDotsFor, st Style) *box {
	px := l.px(st)
	dot, ok := l.glyphBoxLevel('.', px, 0, Ord)
	if !ok {
		dot = newBox(Ord)
	}
	return &box{cls: Ord, h: dot.h, d: dot.d, span: d.Columns, dots: &hdots{space: float64(d.Spacing * 1.5 * px / 18), px: px}}
}

// hdots is the fill of a cell of \hdotsfor: the space on each side of a
// period, and the size of the periods.
type hdots struct {
	space float64
	px    float64
}

// fillHDots sets the periods of the cell b across the width w, with the
// left end of the cell at x and its baseline at y, into dst. It is the
// \xleaders of \hdots@for: the box of a period and its two spaces repeats
// as many times as it fits in w and the two negative kerns, and what is
// left goes evenly before, between and after the boxes.
func (l *layout) fillHDots(dst, b *box, x, y, w float64) {
	d := b.dots
	dot, ok := l.glyphBoxLevel('.', d.px, 0, Ord)
	if !ok {
		return
	}
	boxW := float64(2*d.space) + dot.w
	length := float64(w + 2*d.space)
	// TeX makes no leaders of a box without width.
	if !(boxW > 0) || !(length > 0) {
		return
	}
	count := int(math.Floor(length / boxW))
	if count == 0 {
		return
	}
	gap := float64(length-float64(float64(count)*boxW)) / float64(count+1)
	start := x - d.space + gap
	for i := range count {
		g, ok := l.glyphBoxLevel('.', d.px, 0, Ord)
		if !ok {
			return
		}
		bx := float64(start+float64(float64(i)*(boxW+gap))) + d.space
		place(dst, g, bx, y)
	}
}

// layoutHDotsFor lays out a \hdotsfor outside the first place of a cell of
// an array, where it spans no columns. It is an empty box. LaTeX gives an
// error there.
func (l *layout) layoutHDotsFor(_ Node, _ Style) *box {
	return newBox(Ord)
}
