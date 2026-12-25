# D123. `svg` shapes text as parley_engine does, and keeps the emoji rule

Status: Decided, amends D5, D7, D9, D39 and D40.

## Context

On 2026-12-24 resvg `41e156d1` replaced its shaping of text (#1294). usvg now
calls parley_engine 0.14.0, the low-level crate of the text library Parley.
Each grapheme cluster (what a reader sees as one character) gets a font of
its own. A run of text ends where the script, the direction or the font
changes.

D40 says that okage then removes its own fallback of D39 and D40. The new
code covers D39. It does not cover D40, because usvg leaves U+FE0F out when it
looks for a font. On 2026-12-25 the maintainers answered question 46 with
answer 1.

## The decision

1. okage ports the commit. `svg/usvg_text_layout.go` follows `layout.rs`
   again, and the code of D39 and the ranks of D40 are gone.
2. The part of parley_engine that usvg calls goes into the new package
   `internal/parley`, with the policy `subset` (D7). The base commit is the
   tag `v0.14.0`, which is `030e8f77`. The package leaves out the shaping of
   a changed line, the line breaks, the word breaks and the inline objects.
3. `typesetting` does the work of the crates under parley_engine (D9, D52).
   Its shaper takes the place of harfrust, its `segmenter` the place of
   icu_segmenter, and its `bidi` the place of the file `bidi.rs`.
   `okage_levels.go` in `typesetting/bidi` and `okage_unicode.go` in
   `typesetting/harfbuzz` give `internal/parley` what go-text does not export.
4. One rule of D40 stays, in the function `choose` of the font selection. An
   emoji sequence takes the first font that draws it as one emoji. okage asks
   `FontResolver.SelectFallback` for the first character of the sequence, and
   adds each font that it tried to the list `used`. If no font draws the
   sequence as one emoji, it keeps the font that upstream chooses. Items 2
   and 3 of D40 still say what an emoji sequence is and when a font draws it
   as one emoji.
5. A commit of parley that changes the used code is `pending` until resvg
   raises its version of parley_engine (D12).

## Two faults of go-text

1. HarfBuzz and harfrust merge the clusters of a grapheme cluster before they
   reverse a run, at the cluster level MONOTONE_CHARACTERS. go-text tests for
   the wrong level, so a right-to-left run with a mark gave clusters out of
   order. parley_engine uses that level.
2. When the Indic shaper added a dotted circle before two left matras,
   go-text reversed positions that did not exist yet, and it panicked. The
   three characters U+094D U+0D46 U+093F in a text stopped the program. This
   fault is older than the port.

The copy `typesetting` now fixes both, with comments that name this decision.

## The measurements

On 2026-12-25 these comparisons ran with temporary programs:

1. 40,000 random runs in 8 pairs of a font and a script gave the same glyphs,
   clusters and positions as HarfBuzz 15.2.0, at the cluster level
   MONOTONE_CHARACTERS.
2. 10,000 random `<text>` elements were laid out with usvg at `41e156d1`. For
   9,640 the glyphs and their transforms have the same bits, and for 159 a
   transform differs by less than 0.002. In 200, a dotted circle, a conjunct
   or a mark on a missing glyph differs, because okage follows HarfBuzz 15.2.0
   (D97) and Unicode 18. usvg panicked for 1, and okage did not.

## What changes for a caller

1. Text of two scripts in one run gets the right shapes. For example,
   Devanagari after Latin letters now joins the letters of a conjunct.
2. A fallback font draws only the clusters that need it.
3. The fallback font of a character does not depend on the text before it.
4. A newline in the text of `ShapeText` has no glyph.
5. Text of one script in one font keeps its glyphs. A position can differ by
   a rounding step.

## When upstream changes

When a resvg commit changes `FontSelection` of `layout.rs`, port it. Then run
the tests of `svg/text_color_test.go` that name D40. If they pass without
the rule of item 4, remove `emojiFont`, `drawsEmoji`, `isEmojiSequence`,
`fontCache.emojis` and `fontCache.hasColorGlyph`, and update
`docs/DIFFERENCES.md`.

When resvg raises its version of parley_engine, port the `pending` commits of
`docs/upstream/parley.tsv` up to that version. `6f25de64` lets okage remove the
test for ignorable characters in `fontSelection.covers`, as the TODO of usvg
says.

## Why

The commit fixes faults that a reader sees. okage at resvg `d08bae06` failed 7
of the 16 images that the commit adds or changes. After the port, no pixel of
the 16 images differs. The emoji rule keeps the color form of "©️", which zuzu
needs, and it is one condition in one function.
