# D124. texmath sets an accent and the script space as TeX

Status: Decided, amends D78, D103 and D117.

On 2026-12-25 the maintainers asked for items 4 and 7 of "Work for okage"
in the backlog of ivy.

## The height of an accent

TeX Appendix G, rule 12, moves an accent up by the height of its nucleus
less the smaller of that height and the x-height of the font. The glyph of
the accent is drawn for a letter as high as x. So the accent does not move
over `a`, and moves up over `D`.

go-tex/math puts the bottom of the ink of each accent 0.04 em over the
nucleus, and `texmath` did the same. The accent was then too low over each
letter, because Computer Modern leaves more space.

`texmath` now follows rule 12. The x-height is `AccentBaseHeight` of the
MATH table, which the OpenType specification gives for this purpose. If the
table holds no positive value, it is the height of x. A caller can set
another height with `WithMathConstant`. The rule holds for each accent and
each wide accent, also with `WithAccentAttachment(false)`.

These are the heights of the box at 10pt, in points. pdfLaTeX is pdfTeX
1.40.29 with Computer Modern. The other columns are Latin Modern Math with
the old rule and with the new rule.

| Formula | pdfLaTeX | Before | After |
| --- | --- | --- | --- |
| `\hat{a}` | 6.94 | 6.29 | 7.34 |
| `\hat{D}` | 9.47 | 8.70 | 9.67 |
| `\hat{AB}` | 9.47 | 9.03 | 10.00 |
| `\hat{f}` | 9.58 | 8.92 | 9.89 |
| `\tilde{a}` | 6.68 | 6.74 | 7.46 |
| `\tilde{D}` | 9.21 | 9.15 | 9.79 |
| `\tilde{AB}` | 9.21 | 9.48 | 10.12 |
| `\tilde{f}` | 9.32 | 9.37 | 10.01 |
| `\widehat{a}` | 7.22 | 6.29 | 7.34 |
| `\widehat{D}` | 9.75 | 8.97 | 9.79 |
| `\widehat{AB}` | 10.03 | 9.34 | 10.14 |
| `\widehat{f}` | 9.86 | 8.92 | 9.89 |
| `\widetilde{a}` | 7.22 | 6.74 | 7.46 |
| `\widetilde{D}` | 9.75 | 9.28 | 9.86 |
| `\widetilde{AB}` | 10.03 | 9.88 | 10.32 |
| `\widetilde{f}` | 9.86 | 9.37 | 10.01 |

The accent moves up by 2.33pt over `D`, and by 2.53pt in pdfLaTeX, because
`AccentBaseHeight` of Latin Modern Math is 4.5pt and the x-height of
Computer Modern is 4.31pt. The rest of each difference is the ink of the
glyphs. The narrow tilde of Latin Modern Math is higher than that of
Computer Modern, so the four boxes of `\tilde` are now 0.6pt to 0.9pt too
high. Before, they were at most 0.3pt off.

## The delimiter around an accent

`\left| \hat{D} \right|` was 12.21pt tall and is now 14.44pt tall. pdfLaTeX
gives 18pt. `\left| \widetilde{D} \right|` was 14.44pt tall and stays so,
and pdfLaTeX gives 18pt. In both programs the rule of `\left` asks for
a bar of 12.6pt to 13.3pt. The bar of cmex10 has the sizes 12pt and 18pt there, and
the bar of Latin Modern Math also has the size 14.45pt. So the rest of the
difference comes from the font, and the height of the accent cannot remove
it. This decision does not change the choice of a delimiter.

## The option for \scriptspace

```go
// WithScriptSpace sets the space after each subscript and superscript to v,
// in the unit of the size of Layout.
func WithScriptSpace(v float64) Option
```

It is `\scriptspace` of TeX as a length, which is in points when the size of
`Layout` is in points. The space is the same at each size and in each style.
The name is that of go-tex/math.

1. The default does not change. It is `SpaceAfterScript` of the MATH table.
2. The option wins over `SpaceAfterScript` of `WithMathConstant`, and over
   the 0.5 of `WithTeXScriptMetrics`. It changes nothing else of
   `WithTeXScriptMetrics`.
3. Primes without scripts, such as `y'`, take the space, because `'` is a
   superscript in TeX. In pdfLaTeX, `y'` is 0.5pt wider with the default
   `\scriptspace` than with 0pt. The limits of an operator do not take it.
4. A negative value is valid, as in TeX. A value that is not finite sets no
   space.

## Tests

`texmath/okage_d124_test.go` compares each of the 16 formulas of the table
with pdfLaTeX, in New Computer Modern Math from the test fonts of `pdf`. It
also tests the rule, the delimiters, and the option at two sizes. 34 of 2150
snapshots were written again. The gates of KaTeX in `test/texmath` pass, and
KaTeX follows rule 12 too.
