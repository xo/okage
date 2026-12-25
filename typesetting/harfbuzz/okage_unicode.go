package harfbuzz

import (
	"github.com/xo/okage/typesetting/language"

	ucd "github.com/xo/okage/typesetting/internal/unicodedata"
)

// okage: D123. This file is okage's own. internal/parley selects a font for
// each grapheme cluster, and it needs some properties of the characters. The
// package that holds their tables is internal to typesetting.

// Compose returns the canonical composition of a and b, and false when they
// do not compose.
func Compose(a, b rune) (rune, bool) {
	return ucd.Compose(a, b)
}

// Decompose returns the canonical decomposition of ab into two characters,
// and false when ab does not decompose, or when it decomposes into one
// character.
func Decompose(ab rune) (a, b rune, ok bool) {
	a, b, ok = ucd.Decompose(ab)
	return a, b, ok && b != 0
}

// IsCombining reports if r has the grapheme cluster break Extend or
// SpacingMark.
func IsCombining(r rune) bool {
	return ucd.LookupGraphemeBreak(r)&(ucd.GB_Extend|ucd.GB_SpacingMark) != 0
}

// NeedsGlyph reports if a font must have a glyph for r. A control character,
// a line separator, a paragraph separator and a format character of a script
// need none.
func NeedsGlyph(r rune) bool {
	switch ucd.LookupGeneralCategory(r) {
	case ucd.Cc, ucd.Zl, ucd.Zp:
		return false
	case ucd.Cf:
		return language.LookupScript(r) == language.Inherited
	}
	return true
}
