# D128. texmath sets the columns of matrices and alignments as amsmath

Status: Decided, amends D78 and D103.

On 2026-12-27 ivy asked for three changes of `texmath`, so that the pages of
`testmath.tex` break where pdfLaTeX breaks them. The maintainers asked for
them on the same day. The numbers of this decision are widths, heights and
depths in points at 10 points. pdfTeX 1.40.29 with Computer Modern gives the
numbers of pdfLaTeX, and `texmath` takes Latin Modern Math.

## 1. The columns of a matrix

amsmath puts `2\arraycolsep`, 10 points, between two columns of a matrix. It
takes the `\arraycolsep` outside the first and the last column away. The
source puts 0.6 em between the columns. `texmath` now puts 1 em there.

`cases` and `rcases` share this gap in `texmath`. amsmath puts a `\quad`
between the columns of `cases`, which is 1 em too.

| Formula | Before | Now | pdfLaTeX |
| --- | --- | --- | --- |
| `pmatrix`, 2 by 2 | 31.45 | 35.45 | 35.21 |
| `pmatrix`, 3 by 3 | 46.50 | 54.50 | 54.52 |
| `matrix`, 3 columns with `\hdotsfor{3}` | 27.90 | 35.90 | 35.91 |
| `pmatrix`, 4 columns with `\hdotsfor[2]{4}` | 57.37 | 69.37 | 69.65 |
| The `pmatrix` of `testmath.tex` | 140.26 | 152.26 | 153.56 |
| `cases`, 2 by 2 | 25.75 | 29.75 | 29.75 |
| `smallmatrix`, 2 by 2 | 14.67 | 14.67 | 14.61 |

The gap is in em, as the other lengths of `texmath` are and as KaTeX sets
it. `\arraycolsep` of LaTeX is 5 points at each size of the document. So in a
document of 12 points, the gap of `texmath` is 12 points and that of pdfLaTeX
is 10.

Two environments keep their gap:

- `smallmatrix` has a `\thickspace` between its columns in amsmath, and not
  `2\arraycolsep`. `texmath` already has that space.
- `array` keeps 0.5 em, as ivy asked. pdfLaTeX puts 10 points between its
  columns, and 5 points outside the first and the last column.

## 2. An operator at the start of a cell

The template of `align`, `aligned` and `split` starts the second cell of each
pair of columns with an empty group, `{}`. So a binary operator or a relation
after that `&`, also after `&\quad`, has space on both sides. The source has
no such group. It puts 0.17 em between the two cells of a pair instead.
`texmath` now has the empty group, and the two cells touch.

| Formula in `aligned` | Before | Now | pdfLaTeX |
| --- | --- | --- | --- |
| `a&+b`, `a&-b` | 19.20 | 21.94 | 21.80 |
| `a&\cdot b` | 14.20 | 16.94 | 16.80 |
| `a&\quad+b`, `a&\quad-b` | 29.20 | 31.94 | 31.80 |
| `a&\quad\cdot b` | 24.20 | 26.94 | 26.80 |
| `a&=b` | 21.98 | 23.06 | 22.91 |
| `a&b` | 11.42 | 9.72 | 9.58 |

The numbers of pdfLaTeX are without the 10 points of `\alignsep@` that
amsmath puts after the last column of `aligned`.

The first cell of a pair, the rows of `gather` and `gathered`, and the cells
of a matrix have no `{}` in amsmath. A `+` at their start has no space in
pdfLaTeX, and it has none in `texmath`.

## 3. The space outside the limits

This part changes no code. The box of an operator with limits holds
`\bigopspacing5` over its upper limit and under its lower limit since D114.
The MATH table has no constant for it. A second kern makes the box too
tall.

The rest of the difference is the box of the operator itself, which is
smaller in the font than in cmex10. `WithDisplayOperatorHeight(1600)` of D116
corrects it. ivy does not set that option yet. It must also set the two
constants of the upper limit that D116 names: `UpperLimitGapMin` 111 and
`UpperLimitBaselineRiseMin` 200.

This table gives the height and the depth in display style:

| Formula | Default | With the options | pdfLaTeX |
| --- | --- | --- | --- |
| `\sum_{i\in\mathbf n}` | 9.50, 12.11 | 10.50, 13.11 | 10.50, 13.33 |
| `\sum_{j\in\mathbf{n}}^{p}` | 16.95, 13.24 | 17.05, 14.24 | 16.99, 14.16 |
| `\sum^n_{l=0}` | 15.66, 12.17 | 16.59, 13.17 | 16.51, 13.03 |
| `\prod^p_{i=1}` | 16.95, 11.89 | 17.05, 12.89 | 16.99, 12.80 |
| `\int\limits_{i\in\mathbf n}` | 13.61, 16.22 | 13.61, 16.22 | 13.61, 16.44 |

## Tests

`texmath/okage_d128_test.go` compares the widths, the space around the
operators, and the boxes with limits with pdfLaTeX. It takes New Computer
Modern Math from the test fonts of `pdf`. 20 of 2150 snapshots were written
again, each one with a matrix, `cases`, `aligned` or `split`.
