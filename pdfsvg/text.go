// Copyright 2024 The krilla Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package pdfsvg

import (
	"bytes"
	"encoding/binary"
	"math"
	"slices"

	"github.com/xo/okage/path"
	"github.com/xo/okage/pdf"
	"github.com/xo/okage/svg"
	ot "github.com/xo/okage/typesetting/font/opentype"
)

// This file ports krilla-svg src/text.rs.

// runGlyph is an element of the type Run of krilla-svg src/text.rs: a glyph
// with its span.
type runGlyph struct {
	span  *svg.Span
	glyph *svg.PositionedGlyph
}

// renderText is render in krilla-svg src/text.rs. It takes the suffix of
// its module, because other modules have a function of the same name (D10).
//
// Render a text into a surface.
func renderText(text *svg.Text, surface *pdf.Surface, pc *processContext) {
	var run []runGlyph

	spans := text.Layouted()
	for i := range spans {
		span := &spans[i]
		if !span.Visible {
			continue
		}

		if span.Overline != nil || span.Underline != nil {
			run = drawRun(run, surface, pc)
		}

		for _, decoration := range []*svg.Path{span.Overline, span.Underline} {
			if decoration != nil {
				renderPath(decoration, surface, pc)
			}
		}

		for j := range span.PositionedGlyphs {
			glyph := &span.PositionedGlyphs[j]
			if len(run) != 0 {
				prev := run[len(run)-1]
				if !continuesRun(prev.span, prev.glyph, span, glyph) {
					run = drawRun(run, surface, pc)
				}
			}

			run = append(run, runGlyph{span: span, glyph: glyph})
		}

		if span.LineThrough != nil {
			run = drawRun(run, surface, pc)
			renderPath(span.LineThrough, surface, pc)
		}
	}

	drawRun(run, surface, pc)
}

// continuesRun is continues_run in krilla-svg src/text.rs. Upstream compares
// the FontKey of usvg 0.51, and the port compares the FontID of svg, which
// identifies a face in the same way.
func continuesRun(prevSpan *svg.Span, prev *svg.PositionedGlyph, span *svg.Span, glyph *svg.PositionedGlyph) bool {
	a, b := prev.Transform(), glyph.Transform()

	return prev.Font == glyph.Font &&
		a.SX == b.SX && a.KX == b.KX && a.KY == b.KY && a.SY == b.SY &&
		(prevSpan == span || sameStyle(prevSpan, span))
}

// sameStyle is same_style in krilla-svg src/text.rs.
func sameStyle(a, b *svg.Span) bool {
	sameFill := false
	switch {
	case a.Fill != nil && b.Fill != nil:
		sameFill = a.Fill.Paint() == b.Fill.Paint() &&
			a.Fill.Opacity() == b.Fill.Opacity() &&
			a.Fill.Rule() == b.Fill.Rule()
	case a.Fill == nil && b.Fill == nil:
		sameFill = true
	}

	return sameFill &&
		a.Stroke == nil &&
		b.Stroke == nil &&
		a.FontSize == b.FontSize &&
		slices.Equal(a.Variations, b.Variations) &&
		a.FontOpticalSizing == b.FontOpticalSizing
}

// drawRun is draw_run in krilla-svg src/text.rs. It returns the run without
// its glyphs, which upstream clears in place.
func drawRun(run []runGlyph, surface *pdf.Surface, pc *processContext) []runGlyph {
	drawGlyphs(run, surface, pc)
	return run[:0]
}

// drawGlyphs is draw_glyphs in krilla-svg src/text.rs. It returns nothing,
// where upstream returns None or Some(()).
func drawGlyphs(run []runGlyph, surface *pdf.Surface, pc *processContext) {
	if len(run) == 0 {
		return
	}
	span, first := run[0].span, run[0].glyph
	font := pc.fonts.retrieve(span, first.Font)
	if font == nil {
		return
	}
	size := span.FontSize.Get()

	// The glyph transforms contain the scale `font_size / upem`, which
	// krilla already applies by itself.
	scale := path.TransformFromScale(font.UnitsPerEm()/size, font.UnitsPerEm()/size)
	transform := first.Transform().PreConcat(scale)
	inverted, ok := transform.Invert()
	if !ok {
		return
	}

	// All glyphs of a run only differ by a translation from the first one.
	position := func(glyph *svg.PositionedGlyph) (float32, float32) {
		offset := inverted.PreConcat(glyph.Transform().PreConcat(scale))
		return offset.TX / size, offset.TY / size
	}

	// The paint must not be affected by the glyph transform. See docs of
	// `convertPaint`.
	var fill *pdf.Fill
	if span.Fill != nil {
		fill = convertFill(span.Fill, surface, pc, inverted)
	}

	var stroke *pdf.Stroke
	if span.Stroke != nil {
		stroke = convertStroke(span.Stroke, surface, pc, inverted)
	}

	embedText := pc.svgSettings.embedText

	glyphs := pc.scratchGlyphs[:0]
	text := pc.scratchText[:0]

	for i, rg := range run {
		x, y := position(rg.glyph)
		nextX := x
		if i+1 < len(run) {
			nextX, _ = position(run[i+1].glyph)
		}
		start := len(text)
		text = append(text, rg.glyph.Text...)

		glyphs = append(glyphs, pdf.Glyph{
			GlyphID:   pdf.GlyphID(rg.glyph.ID),
			XAdvance:  nextX - x,
			XOffset:   0.0,
			YOffset:   -y,
			YAdvance:  0.0,
			TextRange: pdf.TextRange{Start: start, End: len(text)},
		})
	}
	pc.scratchGlyphs, pc.scratchText = glyphs, text
	runText := string(text)

	draw := func(surface *pdf.Surface, fill *pdf.Fill, stroke *pdf.Stroke, embedText bool) {
		surface.SetFill(fill)
		surface.SetStroke(stroke)
		surface.DrawGlyphs(
			path.PointFromXY(0.0, 0.0),
			glyphs,
			font,
			runText,
			size,
			!embedText,
		)
	}

	surface.PushTransform(transform)

	switch {
	// Emulate invisible glyph by drawing it with an opacity of zero.
	case fill == nil && stroke == nil:
		fill := &pdf.Fill{
			Paint:   pdf.NewColorRGB(0, 0, 0),
			Opacity: pdf.NormalizedF32Zero,
			Rule:    pdf.FillRuleNonZero,
		}
		draw(surface, fill, nil, embedText)
	case fill != nil && stroke != nil && span.PaintOrder == svg.PaintOrderStrokeAndFill:
		// Always outline the stroke, so that the text isn't embedded twice.
		draw(surface, nil, stroke, false)
		draw(surface, fill, nil, embedText)
	default:
		draw(surface, fill, stroke, embedText)
	}

	surface.Pop()
}

// fonts is Fonts in krilla-svg src/text.rs. Upstream holds a mutable
// borrow of the font database, because fontdb shares the data of a face
// through it. The database of svg does not need it.
//
// Manages the krilla fonts used by an SVG.
type fonts struct {
	db            *svg.FontDatabase
	fonts         map[string]*pdf.Font
	supportedAxes map[svg.FontID][][4]byte
}

// newFonts is Fonts::new in krilla-svg src/text.rs.
func newFonts(db *svg.FontDatabase) *fonts {
	return &fonts{
		db:            db,
		fonts:         map[string]*pdf.Font{},
		supportedAxes: map[svg.FontID][][4]byte{},
	}
}

// fontInstanceKey is the key of the type FontInstance of upstream in the
// map of the fonts: the ID of a face and its variations. It writes the bits
// of each value, as the derived Hash of FontVariation does.
//
// Identifies a font at specific variation coordinates.
func fontInstanceKey(id svg.FontID, variations []svg.FontVariation) string {
	b := binary.LittleEndian.AppendUint32(nil, uint32(id))
	for _, v := range variations {
		b = append(b, v.Tag[:]...)
		b = binary.LittleEndian.AppendUint32(b, math.Float32bits(v.Value))
	}
	return string(b)
}

// retrieve is Fonts::retrieve in krilla-svg src/text.rs. It returns nil
// where upstream returns None.
//
// Retrieves the font identified by `id` from the cache or loads it.
func (f *fonts) retrieve(span *svg.Span, id svg.FontID) *pdf.Font {
	variations := f.resolveVariations(span, id)
	key := fontInstanceKey(id, variations)
	if font, ok := f.fonts[key]; ok {
		return font
	}
	var font *pdf.Font
	if fontData, index, ok := f.db.FaceData(id); ok {
		coords := make([]pdf.VariationCoord, len(variations))
		for i, v := range variations {
			coords[i] = pdf.VariationCoord{Tag: pdf.Tag(v.Tag), Value: v.Value}
		}
		if ft, err := pdf.NewFont(fontData, int(index), pdf.WithVariations(coords...)); err == nil {
			font = ft
		}
	}

	f.fonts[key] = font
	return font
}

// resolveVariations is Fonts::resolve_variations in krilla-svg
// src/text.rs.
//
// Resolves which variations are applicable for the given font (filtering
// out undefined axis values and taking into account optical sizing).
func (f *fonts) resolveVariations(span *svg.Span, id svg.FontID) []svg.FontVariation {
	supportedAxes, ok := f.supportedAxes[id]
	if !ok {
		if data, index, ok := f.db.FaceData(id); ok {
			supportedAxes = fontAxisTags(data, index)
		}
		f.supportedAxes[id] = supportedAxes
	}
	isSupported := func(tag [4]byte) bool {
		return slices.Contains(supportedAxes, tag)
	}

	var variations []svg.FontVariation
	for _, v := range span.Variations {
		if isSupported(v.Tag) {
			variations = append(variations, v)
		}
	}

	// Set the font size for optical sizing if desired, supported, and not
	// manually set.
	opsz := [4]byte{'o', 'p', 's', 'z'}
	if span.FontOpticalSizing == svg.FontOpticalSizingAuto &&
		isSupported(opsz) &&
		!slices.ContainsFunc(variations, func(v svg.FontVariation) bool { return v.Tag == opsz }) {
		variations = append(variations, svg.FontVariation{
			Tag:   opsz,
			Value: span.FontSize.Get(),
		})
	}

	return variations
}

// fontAxisTags is FontRef::from_index(data, index) with font.axes() of
// skrifa, which resolveVariations calls. It returns the tag of each axis of
// the table fvar, or none for a font that does not parse or has no valid
// table fvar.
func fontAxisTags(data []byte, index uint32) [][4]byte {
	lds, err := ot.NewLoaders(bytes.NewReader(data))
	if err != nil || uint64(index) >= uint64(len(lds)) {
		return nil
	}
	fvar, err := lds[index].RawTable(ot.MustNewTag("fvar"))
	if err != nil || len(fvar) < 16 {
		return nil
	}
	axesOffset := int(binary.BigEndian.Uint16(fvar[4:]))
	axisCount := int(binary.BigEndian.Uint16(fvar[8:]))
	axisSize := int(binary.BigEndian.Uint16(fvar[10:]))
	if axisSize < 20 || axesOffset+axisCount*axisSize > len(fvar) {
		return nil
	}
	tags := make([][4]byte, axisCount)
	for i := range tags {
		tags[i] = [4]byte(fvar[axesOffset+i*axisSize:])
	}
	return tags
}
