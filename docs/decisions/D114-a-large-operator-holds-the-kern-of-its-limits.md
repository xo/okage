# D114. A large operator holds the kern of its limits

Status: Decided, amends D78, amended by D116.

ivy found that a display with the limits of `\sum`, and the rows of a
`split` with such a display, were 2 to 4 points shorter than in pdfLaTeX,
in `latex2e/tex/testmath.tex` of its corpus. For example, a row was 10.4
points high and 12.2 points deep, where pdfLaTeX gives 10.5 and 14.2.

Two causes make the difference:

1. TeX Appendix G, rule 13a, puts the kern ξ13 above an upper limit and
   below a lower limit, in the box of the operator. ξ13 is
   `\bigopspacing5` of plain.tex, 1 point at 10 points in cmex10.
   `texmath` had no such kern, because the MATH table has no constant for
   it.
2. pdfLaTeX takes the box of a display operator from the TFM file of
   cmex10. The boxes of `\sum`, `\prod` and `\bigcup` there are 1.6 em
   tall, 0.1 em more above and below than their ink. The display glyphs of
   Latin Modern Math have boxes of their ink, 1.4 em tall.

On 2026-12-12 the maintainers asked for the height and the depth of
pdfLaTeX. This decision fixes the first cause. `attachLimits` adds ξ13,
0.1 em, above an upper limit and below a lower limit. It adds the kern only
for a limit that is there, as TeX does. KaTeX adds the same kern, so the
gates of `test/texmath` still pass. The constant is `bigOpSpacing5`, with
the value of cmex10, as `fracDelim1` and `fracDelim2` take the values of
cmsy10.

The second cause is a property of the metrics of Computer Modern, not a
rule of TeX. Question 43 in [`PLAN.md`](../PLAN.md) asks the maintainers how
to treat it. Until they answer, a display with the limits of `\sum` with
Latin Modern Math is still about 1 point shorter above and below than in
pdfLaTeX, at 10 points.

These are the numbers with Latin Modern Math at 10 points, in points:

| Formula | Before | After | pdfLaTeX |
| --- | --- | --- | --- |
| `\sum_{j\in\mathbf{n}}`, depth | 12.24 | 13.24 | 14.16 |
| `\sum^n_{l=0}`, height | 14.66 | 15.66 | 16.51 |
| `\prod^p_{i=1}`, height | 15.95 | 16.95 | 16.99 |
| the `split` of five rows of `testmath.tex`, height and depth | 58.52, 53.52 | 60.52, 55.52 | 66.54, 61.54 |

`TestLimitKern` in `texmath/assembly_test.go` makes sure that the box holds
the kern. Fifteen snapshots of `texmath/testdata/snapshots` changed, each
one a formula with limits.
