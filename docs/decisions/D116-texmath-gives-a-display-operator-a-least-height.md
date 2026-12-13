# D116. texmath gives a display operator a least height

Status: Decided, amends D114.

D114 put the kern ξ13 of TeX around the limits of a large operator. After
it, a display with the limits of `\sum` with Latin Modern Math was still
about 1 point shorter above and below than in pdfLaTeX, at 10 points.
pdfLaTeX takes the box of a display operator from the TFM file of cmex10,
and that box is taller than the ink of the glyph. Question 43 asked the
maintainers how to treat this. On 2026-12-14 they chose answer 2, an option
of `texmath`.

## The option

`WithDisplayOperatorHeight(v)` sets the least height plus depth of the box
of a large operator in display style, in the units of the font. A shorter
box grows by the same length above and below, so the operator stays on the
axis. The limits and the scripts of the operator move out with the box. A
box that is as tall already does not change. The default is 0, which keeps
the box of the glyph.

Question 43 described the option as a length above and below the box. That
form matches pdfLaTeX for `\sum`, `\prod` and `\coprod` only. cmex10 gives
every large operator except the integrals a box of 1.6 em, but Latin Modern
Math draws `\bigcup`, `\bigoplus` and the others with less ink than `\sum`.
A least height of 1.6 em matches them all. The integrals are 2.222 em tall
in both fonts, so a least height of 1.6 em does not change them, and the
option needs no list of characters.

These are the boxes of the display operators at 10 points, in points:

| Operators | Latin Modern Math | With 1600 | pdfLaTeX |
| --- | --- | --- | --- |
| `\sum`, `\prod`, `\coprod` | 9.5, 4.5 | 10.5, 5.5 | 10.5, 5.5 |
| `\bigcup`, `\bigcap`, `\biguplus` | 9.28, 4.28 | 10.5, 5.5 | 10.5, 5.5 |
| `\bigoplus`, `\bigotimes`, `\bigodot` | 9.02, 4.02 | 10.5, 5.5 | 10.5, 5.5 |
| `\int`, `\oint`, `\iint` | 13.61, 8.61 | 13.61, 8.61 | 13.61, 8.61 |

## The gaps of the limits

The MATH table of Latin Modern Math gives UpperLimitGapMin 200 and
UpperLimitBaselineRiseMin 111. TeX takes ξ9, 1.111 points, as the least
gap, and ξ11, 2 points, as the least rise of the baseline. So the two
values are in the other order. With the option alone, `\prod^p_{i=1}` is 1
point taller than in pdfLaTeX. A caller that needs the numbers of pdfLaTeX
also sets the four gaps of cmex10 with `WithMathConstant`:
UpperLimitGapMin 111.112, UpperLimitBaselineRiseMin 200, LowerLimitGapMin
166.667 and LowerLimitBaselineDropMin 600. Then the formulas with limits of
`testmath.tex` of ivy are within 0.25 points of pdfLaTeX. The rest comes
from the glyphs of the limits.

`texmath` does not change these constants itself, because they are values
of the font. `TestDisplayOperatorHeight` in `texmath/okage_d116_test.go`
tests the option.
