// Copyright 2024 the Resvg Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package svg

import (
	"strconv"
)

// This file ports usvg src/text/mod.rs.
//
// Port: go-text takes the place of skrifa (D9). The re-export of
// FontdbResolver has no port, because the FontDatabase of
// usvg_text_fontdb.go is that resolver itself (D118).

// GlyphID is GlyphId in usvg src/text/mod.rs. It is the ID of a glyph within
// a font.
//
// Port: the impl From<GlyphId> for skrifa::GlyphId has no port. go-text
// takes a glyph as a font.GID, a uint32, which is the conversion.
type GlyphID uint32

// FontKey is FontKey in usvg src/text/mod.rs. It identifies a font face
// within a [FontResolver].
//
// Keys are chosen by the resolver. A key must refer to the same face for as
// long as the resolver is used.
type FontKey uint64

// FontData is FontData in usvg src/text/mod.rs. It is the data of a font
// face.
//
// Port: upstream holds the font file in an Arc<dyn AsRef<[u8]>>. Go holds
// it in a byte slice, which a copy of FontData shares. The method as_bytes
// is the field Data. FontData of a FontDatabase also holds the font file
// that the database keeps, so that the layout of text reads the font that
// the database parsed once (D57, D118).
type FontData struct {
	// Data is the font file. The caller must not change it.
	Data []byte

	// Index is the index of the face within a font collection, or 0.
	Index uint32

	// source is the font file of a FontDatabase that Data comes from, or
	// nil for the data of another resolver. Upstream has no such field.
	source *fontSource
}

// NewFontData is FontData::new in usvg src/text/mod.rs. It creates font data
// from a font file and the index of a face in it.
func NewFontData(data []byte, index uint32) FontData {
	return FontData{Data: data, Index: index}
}

// String is the impl Debug for FontData in usvg src/text/mod.rs.
func (d FontData) String() string {
	return "FontData { len: " + strconv.Itoa(len(d.Data)) + ", index: " + strconv.FormatUint(uint64(d.Index), 10) + " }"
}

// FontResolver is FontResolver in usvg src/text/mod.rs. It selects and loads
// the fonts used by `<text>` elements.
//
// Fonts are only requested once text needs them, so a resolver can defer
// expensive work like loading system fonts until then.
//
// A *FontDatabase is a FontResolver. WithFontResolver sets the resolver of
// the parser. Without that option, the parser has no fonts.
//
// Port: a method returns false where upstream returns None. The impl Debug
// for dyn FontResolver has no port.
type FontResolver interface {
	// SelectFont selects the face to use for a font specification.
	//
	// If this returns false, text using `font` is not rendered.
	SelectFont(font *Font) (FontKey, bool)

	// SelectFallback selects a face to fall back to for c, which none of the
	// faces in used supports.
	//
	// used contains the face that SelectFont returned for font. The returned
	// face should support c and match the style of that face as closely as
	// possible. Returning false or a face from used leaves c without a
	// fallback.
	//
	// This is called at most once per font and c for each parsed tree.
	//
	// Port: an emoji sequence that no face so far draws as one emoji asks
	// again, with the faces already tried in used (D40).
	SelectFallback(c rune, font *Font, used []FontKey) (FontKey, bool)

	// Load returns the data of a face returned by one of the selection
	// methods.
	//
	// This is called at most once per face for each parsed tree. If this
	// returns false, the face is not used.
	Load(key FontKey) (FontData, bool)
}

// convertText is convert in usvg src/text/mod.rs. It converts a text into its
// paths. This is done in two steps:
//  1. We convert the text into glyphs and position them according to the rules specified
//     in the SVG specification. While doing so, we also calculate the text bbox (which
//     is not based on the outlines of a glyph, but instead the glyph metrics as well
//     as decoration spans).
//  2. We convert all of the positioned glyphs into outlines.
func convertText(text *Text, resolver FontResolver, cache *converterCache) bool {
	textFragments, bbox, ok := layoutText(text, resolver, cache.fonts, &cache.shaping, cache.opt)
	if !ok {
		return false
	}
	for i := range textFragments {
		for j := range textFragments[i].PositionedGlyphs {
			cache.fonts.markUsed(textFragments[i].PositionedGlyphs[j].Font)
		}
	}
	text.layouted = textFragments
	text.boundingBox = bbox.ToRect()
	absBBox, ok := bbox.Transform(text.absTransform)
	if !ok {
		return false
	}
	text.absBoundingBox = absBBox.ToRect()

	group, strokeBBox, ok := flatten(text, cache.fonts)
	if !ok {
		return false
	}
	text.flattened = group
	text.strokeBoundingBox = strokeBBox.ToRect()
	absStrokeBBox, ok := strokeBBox.Transform(text.absTransform)
	if !ok {
		return false
	}
	text.absStrokeBoundingBox = absStrokeBBox.ToRect()

	return true
}
