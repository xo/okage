# D120. texmath puts `\lineskip` between the tall rows of a display

Status: Decided, amends D78 and D103.

ivy found that the displays `split` and `multline` of
`latex2e/tex/testmath.tex` of its corpus are shorter than in pdfLaTeX, so
its pages drift from page 5. On 2026-12-23 ivy asked for the heights of
pdfLaTeX.

## The cause

`\openup\jot` of amsmath adds `\jot` to three values of TeX:
`\baselineskip`, `\lineskip` and `\lineskiplimit`. At 10 points they are
15, 4 and 3 points. So TeX puts one of two spaces between two rows
(tex.web §679):

1. If no row is taller than its strut, the space is `\jot`, 3 points.
2. In any other case, the space is `\lineskip` plus `\jot`, 4 points.

go-tex/math always puts `\jot` between the rows, and `texmath` ported that.
A display was 1 point too short for each pair of rows with a tall row in it.

## The decision

The new model `jotLeading` in `texmath/leading.go` gives the two spaces.
`aligned`, `split`, `gathered` and the environments that take their layout
use it. `strutLeading` is now the model of `array`, the matrices and `cases`
only, and it adds no space.

`texmath` has no environment `multline`, and this decision does not add one.
Its first row and its last row go to the margins of the page, so a program
sets it. The maintainers confirmed this on 2026-12-23. If the program sets the rows with `gathered`, the rows have the
space of `multline`.

## The numbers

These are the height plus the depth at 10 points, in points. A tall row is
`\rule[-9pt]{1pt}{20pt}`. pdfLaTeX is pdfTeX 1.40.26 with `article`.

| Display | Before | After | pdfLaTeX |
| --- | --- | --- | --- |
| `split`, three rows of `x` | 42 | 42 | 42 |
| `split`, three tall rows | 66 | 68 | 68 |
| `split`, one tall row in four rows | 65 | 67 | 67 |
| `split`, two tall rows with `\\[5pt]` | 48 | 49 | 49 |
| `multline`, three tall rows, as `gathered` | 66 | 68 | 68 |

These are three rows of a `split` and the two rows of a `multline` with the
integrals of `testmath.tex`, with Latin Modern Math and
`WithDisplayOperatorHeight(1600)`:

| Display | Before | After | pdfLaTeX |
| --- | --- | --- | --- |
| `split` | 96.52 | 98.52 | 97.56 |
| `multline`, as `gathered` | 55.10 | 56.10 | 55.00 |

The spaces between the rows are now those of pdfLaTeX. The rest comes from
the rows themselves. The first row of the `split` is 1.02 points taller than
in pdfLaTeX, and each row of the `multline` is 0.54 points taller. These
rows hold `\left\lvert` and `\biggl\{`, and the delimiters of Latin Modern
Math have other sizes than those of cmex10. The two other rows of the
`split` are within 0.02 points. Before this decision, the short space hid
the taller rows of the `multline`.

## Tests

`texmath/okage_d120_test.go` compares `split`, and the rows of `multline` in
`gathered`, with the numbers of pdfLaTeX. It uses rules for the tall rows,
because a rule has the same size in each font. One of the 2150 snapshots of
`texmath/testdata/snapshots` changed, a formula with a tall row.
