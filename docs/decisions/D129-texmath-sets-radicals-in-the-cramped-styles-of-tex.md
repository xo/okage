# D129. texmath sets radicals in the cramped styles of TeX

Status: Decided, amends D78.

On 2026-12-27 ivy asked for a fourth change of `texmath`, after the three
changes of D128. A radical in display style must have the box of rules 11
and 15 of Appendix G of the TeXbook, with the gap, the thickness of the rule
and the extra ascender of the MATH table. The maintainers asked for it on the
same day. The numbers of this decision are heights and depths in points at
10 points. pdfTeX 1.40.29 with Computer Modern gives the numbers of
pdfLaTeX, and `texmath` takes Latin Modern Math.

## 1. The height of a radical

The source makes the box of a radical as high as the body, the gap, the
rule, the rule again and `RadicalExtraAscender`. Rule 11 and the OpenType
specification count the rule once. `texmath` now counts it once. So each
radical is one thickness of the rule lower, 0.4 points at 10 points.

## 2. The cramped styles

TeX has a cramped form of each style. A superscript in a cramped style is
lower: it takes `SuperscriptShiftUpCramped` of the MATH table, σ15 of TeX,
and not `SuperscriptShiftUp` (Appendix G, rule 18c). The source and
`texmath` had no cramped style. So the `b^2` under a radical was 0.74
points higher than in pdfLaTeX, and it took a larger radical sign.

`texmath` now follows the cramped styles of TeX. These parts are cramped:

- the body of a radical (rule 11)
- the denominator of a fraction (rule 15)
- a subscript and a lower limit (rule 18)
- the body of `\overline` and of an accent (rules 9 and 12)
- the lower part of `\underset`, which amsmath sets as a lower limit
- each part of a cramped part, such as a superscript in a subscript

A style command such as `\textstyle` starts a style that is not cramped, as
in TeX. Each cell of an array, a matrix or an alignment starts one too,
because its template starts a new formula with `$`. The public type `Style`
does not change. The layout keeps the cramped state in itself.

## 3. The numbers

| Formula | Style | Before | Now | pdfLaTeX |
| --- | --- | --- | --- | --- |
| `\sqrt{x}` | display | 8.90, 1.90 | 8.50, 1.90 | 8.49, 1.91 |
| `\sqrt{x}` | text | 8.41, 2.39 | 8.01, 2.39 | 8.00, 2.40 |
| `\sqrt{2}` | display | 10.07, 0.73 | 9.67, 0.73 | 9.56, 0.84 |
| `\sqrt{\frac{1}{2}}` | display | 17.02, 7.77 | 16.62, 7.77 | 16.51, 7.89 |
| `\sqrt{b^2-4ac}` | display | 11.82, 0.98 | 10.05, 0.35 | 10.62, 1.78 |
| `\sqrt{b^2-4ac}` | text | 10.33, 0.47 | 9.56, 0.84 | 9.13, 1.27 |
| `\frac{1}{2}` | display | 13.43, 6.86 | 13.43, 6.86 | 13.21, 6.86 |
| `\frac{x+y}{z}` | display | 12.60, 6.97 | 12.60, 6.97 | 12.60, 6.86 |
| `\frac{1}{x^2}` | display | 13.43, 7.29 | 13.43, 6.97 | 13.21, 6.86 |

Two differences stay, and both come from the font and not from the layout:

- The minus of cmsy10 is 0.83 points deep in its TFM file. The minus of the
  MATH font has no depth. So the body of `\sqrt{b^2-4ac}` is 0.72 points
  shorter than in pdfLaTeX, and it takes the radical sign of 1 em, where
  pdfLaTeX takes the sign of 1.2 em.
- The numerator of `\frac{1}{2}` is 6.77 points up in both. The 1 is 6.44
  points high in the TFM file of cmr10, and its ink is 6.66 points high in
  the MATH font. The heights of the glyphs of `texmath` are those of their
  ink. A box of `texmath` can differ by up to 0.25 points from pdfLaTeX for
  this reason.

## Tests

`texmath/okage_d129_test.go` compares the boxes of radicals, fractions,
subscripts and `\overline` with pdfLaTeX. It also checks the shift of a
superscript in each cramped part and in each part that is not cramped. 15 of
2150 snapshots were written again, each one with a radical or with a
superscript in a cramped part.
The image of the math example of `README.md` was drawn again too.
