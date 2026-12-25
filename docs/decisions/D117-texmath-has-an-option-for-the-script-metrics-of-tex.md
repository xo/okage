# D117. texmath has an option for the script metrics of TeX

Status: Decided, amends D78 and D103, amended by D124.

Two commits of go-tex/math set the scripts with fixed values of TeX, where
`texmath` takes the values of the MATH table of the font:

1. `e6424c5e` (#86) drops a subscript without a superscript by sub1 of TeX.
   sub1 is fontdimen16 of cmsy10, 0.15 em. `texmath` drops it by
   `SubscriptShiftDown` of the font (D103). Latin Modern Math gives
   `SubscriptShiftDown` the value of sub2, 0.247 em.
2. `abe3f6de` (#81) adds `\scriptspace` of plain TeX and LaTeX, 0.5pt,
   after each script box (tex.web §756-§759). `texmath` adds
   `SpaceAfterScript` of the font (D78). That is 0.40pt in STIX Two Math and
   0.56pt in Latin Modern Math, at 10pt.

The ledger marked both commits `not-applicable`, because the maintainers had
not chosen how to treat them. On 2026-12-14 they chose: the values of the
font stay the default, and an option gives the values of TeX.

## The option

```go
// WithTeXScriptMetrics turns the script metrics of TeX on or off.
func WithTeXScriptMetrics(on bool) Option
```

The option is off by default. Then the layout does not change, D78 and D103
hold as before, and no snapshot changes. The name and the form follow
`WithItalicCorrection`, `WithAccentAttachment` and `WithMathKern`, which
also turn a behavior on or off.

When the option is on, the layout makes the two changes of go-tex/math
together:

1. A subscript without a superscript takes sub1, 0.15 em, as its least
   shift down, in place of `SubscriptShiftDown`. The em is the size of the
   style of the nucleus, as `sty.px` of the source, so sub1 is smaller in
   script style. The subscript still goes down far enough to keep its top
   under `SubscriptTopMax`, as in the source. Where the source takes the
   depth of the nucleus, `texmath` keeps the drop of D78 and D103,
   `SubscriptBaselineDropMin` at the size of the script under a box.
2. The space after a script box is 0.5 of the unit of the size of `Layout`,
   in place of `SpaceAfterScript`. It is 0.5pt when the size is in points.
   As in the source, it is a fixed length: it is the same in script style
   and in scriptscript style, and the same at each size. It follows each
   subscript and superscript, and the scripts of `\sideset`. Limits over
   and under an operator do not take it, as in the source (tex.web §750).
   Primes without scripts, such as `y'`, take it too. In the source and in
   TeX, `'` is a superscript. In `texmath`, primes are not a script (D103),
   so the option adds the space after them in their place.

## The rules with the other options

A constant that the caller sets with `WithMathConstant` wins over the
option. The source has no such constants, so nothing in its code says
otherwise.

1. If the caller sets `SubscriptShiftDown`, a subscript without a
   superscript takes that value, with the option and without it.
2. If the caller sets `SpaceAfterScript`, the space after a script box is
   that value at the size of the style, with the option and without it.
   With the option, primes without scripts take that value too.
3. The option does not change a subscript with a superscript. It takes the
   shift of `WithSubSupShiftDown`, sub2 of TeX, when the caller gives one,
   and `SubscriptShiftDown` in the other case, as D103 says.

## The numbers

These are the numbers of the source test of `e6424c5e`, at 10pt, in points.
okage does not hold Latin Modern Math, so the second column is New Computer
Modern Math, which has the same MATH constants for the scripts.

| Formula | Without the option | With the option | tectonic 0.17.0 |
| --- | --- | --- | --- |
| `t_{c}`, depth | 2.54 | 1.57 | 1.50 |
| `t_{p}`, depth | 3.83 | 2.86 | 2.86 |
| `\left(t_{p}\right)`, height | 8.47 | 7.48 | 7.50 |
| `\left(t_{comp},t_{comm}\right)`, width | 62.58 | 61.08 | 60.90 |

The rest of the width comes from the glyphs of New Computer Modern Math,
which are not those of cmmi.

## Tests

`texmath/subshift_test.go` and `texmath/scriptspace_test.go` port the tests
of the two commits for the option. The test of the depths and the heights
of tectonic takes New Computer Modern Math from the test fonts of `pdf`, and
does not compare the width. Where the source sets `\scriptspace` to 0 with
`WithScriptSpace(0)`, the port sets `SpaceAfterScript` to 0 with
`WithMathConstant`. `texmath/okage_d117_test.go` makes sure that the
default does not change, and tests the rules with `WithMathConstant` and
`WithSubSupShiftDown`.
