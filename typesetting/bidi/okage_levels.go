package bidi

import (
	"slices"

	ucd "github.com/xo/okage/typesetting/internal/unicodedata"
)

// okage: D123. This file is okage's own. internal/parley needs the level of
// each rune before the text is broken into lines, for each paragraph of the
// text. Segment resolves one paragraph, and it also applies clause 4 of rule
// L1, which treats the end of the text as the end of a line.

// Levels returns the embedding level of each rune of text, with a paragraph
// level of 0. It applies the clauses 1 to 3 of rule L1, and not clause 4,
// which needs the ends of the lines. A text with more than one paragraph
// gives the levels of each one.
func (p *Paragraph) Levels(text []rune) []Level {
	out := make([]Level, 0, len(text))
	for len(text) > 0 {
		end := len(text)
		if i := slices.IndexFunc(text, isParagraphSeparator); i >= 0 {
			end = i + 1
		}
		p.text = append(p.text[:0], text[:end]...)
		text = text[end:]

		p.prepareInput()
		p.embeddingLevel = 0
		p.run()

		// Rule L1, clauses 1 to 3, as computeLevels applies them.
		for i, t := range p.initialTypes {
			if t&(ucd.BD_B|ucd.BD_S) == 0 {
				continue
			}
			p.resultLevels[i] = p.embeddingLevel
			for j := i - 1; j >= 0 && isWhitespace(p.initialTypes[j]); j-- {
				p.resultLevels[j] = p.embeddingLevel
			}
		}
		out = append(out, p.resultLevels...)
	}
	return out
}

// isParagraphSeparator reports if r ends a paragraph.
func isParagraphSeparator(r rune) bool {
	class, _ := ucd.LookupBidiClass(r)
	return class == ucd.BD_B
}

// NeedsLevels reports if r can give a rune of a left-to-right paragraph a
// level other than 0.
func NeedsLevels(r rune) bool {
	class, _ := ucd.LookupBidiClass(r)
	return class&(ucd.BD_R|ucd.BD_AL|ucd.BD_AN|
		ucd.BD_LRE|ucd.BD_RLE|ucd.BD_LRO|ucd.BD_RLO|
		ucd.BD_LRI|ucd.BD_RLI|ucd.BD_FSI) != 0
}

// IsResetAtLineEnd reports if rule L1 resets r to the level of the paragraph
// when r is in the whitespace at the end of a line.
func IsResetAtLineEnd(r rune) bool {
	class, _ := ucd.LookupBidiClass(r)
	return isWhitespace(class) || class&(ucd.BD_B|ucd.BD_S) != 0
}
