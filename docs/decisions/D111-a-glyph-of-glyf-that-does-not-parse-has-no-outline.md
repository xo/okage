# D111. A glyph of glyf that does not parse has no outline

Status: Decided, amends D67.

`tables.ParseGlyf` of go-text returns an error for the whole table `glyf`
when one glyph does not parse. `font.NewFont` then drops the table, so the
font draws no glyph at all. ivy found such a font in a PDF file of pdf.js,
`bug1175962.pdf`. Glyph 0 of its subset has 10 bytes, only its header, and
ivy drew none of the glyphs of the page. FreeType and pdf.js draw the other
glyphs.

okage already keeps a glyph whose range in loca is out of the table as a
glyph without an outline (D65, D67). On 2026-12-12 the maintainers decided
that a glyph that does not parse is a glyph without an outline too, as in
FreeType and pdf.js. The other glyphs of the table keep their outlines.
`ParseGlyf` has a comment `okage:` that names this decision.

`typesetting/font/testdata/Roboto-BrokenGlyph.ttf` is a subset of Roboto
with the glyphs `.notdef`, `A` and `B`. Its glyph `.notdef` has only its
header. `TestBrokenGlyphKeepsOtherOutlines` in
`typesetting/font/okage_d111_test.go` makes sure that `A` and `B` keep
their outlines. `make-broken-glyph.py` in the same folder writes the font
with fontTools.

When okage applies a commit of go-text that changes `ParseGlyf`, keep this
change. If go-text keeps the other glyphs in the same way, follow go-text,
and remove the comment `okage:`.
