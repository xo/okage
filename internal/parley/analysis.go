// Copyright 2026 the Parley Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package parley

import (
	"unicode/utf8"

	"github.com/xo/okage/typesetting/bidi"
	"github.com/xo/okage/typesetting/harfbuzz"
	"github.com/xo/okage/typesetting/language"
	"github.com/xo/okage/typesetting/segmenter"
)

// This file ports parley_engine src/analysis.rs and src/analyzer.rs.

// charInfo is CharInfo in parley_engine src/analysis.rs. It holds the
// properties of one character of the text.
type charInfo struct {
	script language.Script
	// byteStart is the offset of the character in the bytes of the text.
	//
	// Port: upstream computes it in the shaper.
	byteStart int
	// contributesToShaping reports if a font must cover the character.
	contributesToShaping bool
	// forceNormalize reports if the character is normalized before the
	// mapping to glyphs.
	forceNormalize bool
	// graphemeStart reports if the character starts a grapheme cluster.
	graphemeStart bool
	// bidiResetAtLineEnd reports if rule L1 of UAX #9 resets the level of
	// the character at the end of a line.
	bidiResetAtLineEnd bool
}

// Analysis is Analysis in parley_engine src/analysis.rs. It is the result of
// Analyzer.Analyze.
type Analysis struct {
	runes []rune
	info  []charInfo
	// levels holds the bidi level of each character. It is empty when the
	// whole text is left-to-right.
	levels []bidi.Level
	// byteLen is the length of the text in bytes.
	byteLen int
}

// Len returns the number of characters of the text.
func (a *Analysis) Len() int {
	return len(a.info)
}

// byteAt returns the offset in bytes of the character boundary at i.
func (a *Analysis) byteAt(i int) int {
	if i == len(a.info) {
		return a.byteLen
	}
	return a.info[i].byteStart
}

// Analyzer is Analyzer in parley_engine src/analyzer.rs. It holds the memory
// that Analyze uses again.
type Analyzer struct {
	bidi      bidi.Paragraph
	segmenter segmenter.Segmenter
}

// Analyze is Analyzer::analyze in parley_engine src/analyzer.rs and
// analyze_text in src/analysis.rs. It writes the analysis of text into
// analysis.
//
// Port: the base direction is always left-to-right, as usvg sets it. There
// are no options for line breaks and inline objects.
func (z *Analyzer) Analyze(text string, analysis *Analysis) {
	analysis.runes = analysis.runes[:0]
	analysis.info = analysis.info[:0]
	analysis.levels = analysis.levels[:0]
	analysis.byteLen = len(text)

	needsBidi := false
	for i, r := range text {
		analysis.runes = append(analysis.runes, r)
		analysis.info = append(analysis.info, charInfo{
			script:               language.LookupScript(r),
			byteStart:            i,
			contributesToShaping: harfbuzz.NeedsGlyph(r),
			// "Extend" break chars should be normalized first, with two
			// exceptions. All spacing mark break chars should be normalized
			// first.
			forceNormalize: harfbuzz.IsCombining(r) && r != 0x200C && !isVariationSelector(r),
			// Port: this is the bidi class test of upstream.
			bidiResetAtLineEnd: bidi.IsResetAtLineEnd(r),
		})
		needsBidi = needsBidi || r >= utf8.RuneSelf && bidi.NeedsLevels(r)
	}

	z.segmenter.Init(analysis.runes)
	for it := z.segmenter.GraphemeIterator(); it.Next(); {
		analysis.info[it.Grapheme().Offset].graphemeStart = true
	}

	if needsBidi {
		analysis.levels = append(analysis.levels, z.bidi.Levels(analysis.runes)...)
	}
}

// isVariationSelector is Properties::is_variation_selector in parley_data
// src/lib.rs.
func isVariationSelector(r rune) bool {
	return r >= 0xFE00 && r <= 0xFE0F || r >= 0xE0100 && r <= 0xE01EF ||
		r >= 0x180B && r <= 0x180D || r == 0x180F
}

// IsDefaultIgnorable reports if r has the Unicode property
// Default_Ignorable_Code_Point.
//
// Port: this is CharInfo::is_default_ignorable in parley_engine
// src/analysis.rs. HarfBuzz leaves out the fillers of Hangul and the format
// controls of shorthand, and Unicode has them.
func IsDefaultIgnorable(r rune) bool {
	switch {
	case r == 0x115F, r == 0x1160, r == 0x3164, r == 0xFFA0, r >= 0x1BCA0 && r <= 0x1BCA3:
		return true
	}
	return harfbuzz.IsDefaultIgnorable(r)
}
