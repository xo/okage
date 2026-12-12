# D115. texmath adds \hdotsfor of amsmath

Status: Decided, amends D78.

ivy sets `latex2e/tex/testmath.tex` of its corpus, which uses
`\hdotsfor[2]{4}` in a `pmatrix` and `\hdotsfor{5}` in a `Vmatrix`.
`texmath` gave an error for the command, because neither go-tex/math nor
KaTeX has it. On 2026-12-12 the maintainers asked for `\hdotsfor` as
amsmath defines it.

amsmath.sty defines `\hdotsfor[f]{n}` as `\multicolumn{n}c` of a cell that
holds `\xleaders` of a period, with the space f times 1.5mu on each side of
the period, and a negative kern of that space at each end. So the command
has these properties:

1. It spans n columns. The cells after it take the columns after the span.
2. Its periods fill the width of the columns that it spans, and add no
   width to them. The box of a period and its two spaces repeats as many
   times as it fits in that width and the two spaces. What is left goes
   evenly before, between and after the boxes, as `\xleaders` does.
3. The row has the height and the depth of a period, so a row of dots has
   the strut of the matrix.

`texmath` adds the node `HDotsFor`, with `Columns` and `Spacing`. The
factor f is 1 when the command has no optional argument. The parser takes
at most 64 columns, and a factor of at most 1000. A count that is not a
positive integer, or a factor that is not a number, is an error.

The grid of `gridLayout` had no cell that spans columns. A cell that starts
with `\hdotsfor` is now a box that spans its columns, and the grid fills in
its periods once it knows the widths of the columns. TeX takes
`\multicolumn` only as the first thing of a cell. So a `\hdotsfor` in any
other place is an empty box, where LaTeX gives an error.

pdfLaTeX gives a `matrix` of the rows `a&b`, `\hdotsfor{2}` and `c&d` a
height of 20.5 points and a depth of 15.5 points at 10 points, and
`texmath` gives the same. The widths differ, because the gaps between the
columns of `texmath` differ from `\arraycolsep` of LaTeX. That difference
is older than this decision.

`TestHDotsForParse` and `TestHDotsForLayout` in
`texmath/hdotsfor_test.go` test the arguments, the span, the count and the
positions of the periods.
