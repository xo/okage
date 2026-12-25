// Copyright 2026 the Parley Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package parley

import (
	"fmt"

	"github.com/xo/okage/typesetting/bidi"
	"github.com/xo/okage/typesetting/harfbuzz"
	"github.com/xo/okage/typesetting/language"
)

// This file ports parley_engine src/shape/shaper.rs.

// ShapeOptions is ShapeOptions in parley_engine src/shape/shaper.rs. It holds
// the options to shape an item with.
//
// Port: the FontSelector applies the font variations, because it gives the
// instance of the font.
type ShapeOptions struct {
	// FontSize is the font size, which scales the glyphs.
	FontSize float32
	// PointSize is the font size in points. The table trak of a font reads
	// it.
	PointSize float32
	// Language is the language of the text, or the empty string for none.
	Language language.Language
	// Features are the font features.
	Features []harfbuzz.Feature
}

// FontInstance is FontInstance in parley_engine src/shape/shaper.rs. It is
// the font to shape a run with.
//
// Port: upstream holds the bytes of the font, and makes the font of harfrust
// from them. The caller of the port keeps its fonts.
type FontInstance struct {
	// ID names the font for the caller. It must be comparable.
	ID any
	// Font is the font, with its variations.
	Font *harfbuzz.Font
	// Buffer is the buffer that shapes with Font. It holds the shape plans.
	Buffer *harfbuzz.Buffer
}

// FontSelector is FontSelector in parley_engine src/shape/shaper.rs. It
// selects the fonts for the shaper.
type FontSelector interface {
	// SelectFont returns the font for a character cluster. ShapeText stops
	// when it returns false.
	SelectFont(cluster *CharCluster) (FontInstance, bool)
}

// Shaper is Shaper in parley_engine src/shape/shaper.rs. It holds the memory
// that ShapeText uses again.
type Shaper struct {
	cluster CharCluster
}

// ShapeText is Shaper::shape_text in parley_engine src/shape/shaper.rs. It
// shapes the text of analysis into shaped.
//
// styles holds a style index for each character. items covers the whole text,
// and ShapeText splits each item further where the script or the bidi level
// changes. Each part is split again where sel returns another font.
//
// ShapeText panics if items does not cover the whole text.
func (s *Shaper) ShapeText(analysis *Analysis, styles []uint16, items []Item, sel FontSelector, shaped *ShapedText) {
	shaped.reset(analysis, styles)

	n := analysis.Len()
	end := 0
	z := analysis.itemize()
	for i := range items {
		item := &items[i]
		if item.CharEnd <= end || item.CharEnd > n {
			panic(fmt.Sprintf("the item ends at %d, after an item that ends at %d, in a text of %d characters", item.CharEnd, end, n))
		}
		// TODO: we force a grapheme break at the start of an item, as
		// itemization could have split a grapheme into two.
		shaped.graphemeStart[end] = true
		for {
			seg, ok := z.next(item.CharEnd)
			if !ok {
				break
			}
			if !s.shapeSegment(analysis, styles, seg, &item.Options, sel, shaped) {
				// Abort on error, so that shaped covers the text without a
				// gap.
				return
			}
		}
		end = item.CharEnd
	}
	if end != n {
		panic(fmt.Sprintf("the items end at %d, in a text of %d characters", end, n))
	}
}

// shapeSegment is shape_segment in parley_engine src/shape/shaper.rs. It
// returns false when sel gives no font.
func (s *Shaper) shapeSegment(analysis *Analysis, styles []uint16, seg segment, opts *ShapeOptions, sel FontSelector, shaped *ShapedText) bool {
	// This is the run being accumulated, i.e., consecutive graphemes for which
	// SelectFont returns the same font.
	var font FontInstance
	runStart := seg.start

	for start := seg.start; start < seg.end; {
		end := start + 1
		for end < seg.end && !analysis.info[end].graphemeStart {
			end++
		}
		s.cluster.fill(analysis, styles, start, end)
		f, ok := sel.SelectFont(&s.cluster)
		if !ok {
			return false
		}
		if start != seg.start && f != font {
			// The font changed: shape the previous run.
			shapeRun(analysis, seg, runStart, start, font, opts, shaped)
			runStart = start
		}
		font = f
		start = end
	}
	shapeRun(analysis, seg, runStart, seg.end, font, opts, shaped)
	return true
}

// shapeRun is the closure shape_run of shape_segment in parley_engine
// src/shape/shaper.rs. It shapes the characters from start to end of seg with
// font, and appends the run to shaped.
func shapeRun(analysis *Analysis, seg segment, start, end int, font FontInstance, opts *ShapeOptions, shaped *ShapedText) {
	buffer := font.Buffer
	buffer.Clear()
	buffer.ClusterLevel = harfbuzz.MonotoneCharacters
	// The cluster of each glyph is the index of its character in the text.
	// The characters around the run are the context of the shaper.
	buffer.AddRunes(analysis.runes, start, end-start)
	buffer.Props.Direction = harfbuzz.LeftToRight
	if isRTL(seg.level) {
		buffer.Props.Direction = harfbuzz.RightToLeft
	}
	buffer.Props.Script = seg.script
	buffer.Props.Language = opts.Language

	font.Font.Ptem = opts.PointSize
	buffer.Shape(font.Font, opts.Features)

	shaped.pushRun(font, seg.level, start, end, opts.FontSize, buffer)
}

// isRTL is BidiLevel::is_rtl in parlance src/bidi.rs.
func isRTL(level bidi.Level) bool {
	return level%2 != 0
}
