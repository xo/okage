# D112. typesetting gives the ligature of a sequence of glyphs

Status: Decided, amends D95.

`Font.LigaturePair` of D95 finds only a ligature of two glyphs. The TeX
engine of ivy (ivy D62) asks for each ligature of a word, and Latin Modern
sets "ffl" as one ligature of three glyphs. ivy shaped the sequence to find
such a ligature. On 2026-12-12 the maintainers asked for an API that finds
it.

`Font.LigatureSequence(glyphs []GID) (GID, int, bool)` returns the ligature
that starts at the first glyph of `glyphs`, and the count of the glyphs
that it takes. It reads the lookups of the feature `liga` of GSUB in the
same language system as `LigaturePair`. It applies them as HarfBuzz does at
one position:

1. The lookups apply in the order of the lookup list, each once, at the
   first glyph. A lookup can make a ligature of the ligature of an earlier
   lookup. Latin Modern makes "ffi" in two steps: lookup 8 makes `f_f`, and
   lookup 9 makes `f_f_i` from `f_f` and `i`.
2. A lookup tries its subtables in order, until one makes a ligature.
3. A subtable applies the first ligature of its set that matches.

It applies no contextual lookup and reads no lookup flag, as
`LigaturePair` does. `LigaturePair` stays as it is.
`TestLigatureSequence` in `typesetting/font/okage_pair_test.go` compares it
with `shaping.HarfbuzzShaper` on Latin Modern Roman, for "ffi", "ffl" and
other sequences.
