// Copyright 2022 the Resvg Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package svg

import (
	"encoding/binary"
	"fmt"
	"math"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/xo/okage/typesetting/bidi"
	"github.com/xo/okage/typesetting/font"
	ot "github.com/xo/okage/typesetting/font/opentype"
	"github.com/xo/okage/typesetting/font/opentype/tables"
	"github.com/xo/okage/typesetting/harfbuzz"
	"github.com/xo/okage/typesetting/language"

	"github.com/xo/okage/internal/parley"
	"github.com/xo/okage/internal/wide"
	"github.com/xo/okage/kurbo"
	"github.com/xo/okage/path"
)

// This file ports usvg src/text/layout.rs.
//
// Port: internal/parley takes the place of the crate parley_engine (D123).
// go-text takes the place of the other crates of text (D9). The package
// language of go-text is unicode-script, and the table of
// usvg_text_orientation.go is unicode-vo. The metrics of skrifa are read from the tables of the font,
// which go-text loads, by the rules of skrifa.

// PositionedGlyph is PositionedGlyph in usvg src/text/layout.rs. It is a
// glyph that has already been positioned correctly.
//
// Note that the transform already takes the font size into consideration, so applying the
// transform to the outline of the glyphs is all that is necessary to display it correctly.
type PositionedGlyph struct {
	// Returns the transform of the glyph itself within the cluster. For example,
	// for zalgo text, it contains the transform to position the glyphs above/below
	// the main glyph.
	glyphTs Transform
	// Returns the transform of the whole cluster that the glyph is part of.
	clusterTs Transform
	// Returns the transform of the span that the glyph is a part of.
	spanTs Transform
	// The units per em of the font the glyph belongs to.
	unitsPerEm uint16
	// The font size the glyph should be scaled to.
	fontSize float32
	// ID is the ID of the glyph.
	ID GlyphID
	// Text is the text from the original string that corresponds to that
	// glyph.
	Text string
	// Font is the font the glyph should be taken from. Its data is
	// available via [Tree.Font].
	Font FontKey
}

// FontSize is PositionedGlyph::font_size in usvg src/text/layout.rs. It
// returns the font size for this glyph.
func (g *PositionedGlyph) FontSize() float32 {
	return g.fontSize
}

// Transform is PositionedGlyph::transform in usvg src/text/layout.rs. It
// returns the transform of glyph.
func (g *PositionedGlyph) Transform() Transform {
	sx := g.fontSize / float32(g.unitsPerEm)

	return g.spanTs.
		PreConcat(g.clusterTs).
		PreConcat(g.glyphTs).
		PreConcat(path.TransformFromScale(sx, sx))
}

// OutlineTransform is PositionedGlyph::outline_transform in usvg
// src/text/layout.rs. It returns the transform of glyph, assuming that an
// outline glyph is being used (i.e. from the `glyf` or `CFF/CFF2` table).
func (g *PositionedGlyph) OutlineTransform() Transform {
	// Outlines are mirrored by default.
	return g.Transform().
		PreConcat(path.TransformFromScale(1.0, -1.0))
}

// CbdtTransform is PositionedGlyph::cbdt_transform in usvg
// src/text/layout.rs. It returns the transform for the glyph, assuming that
// a CBTD-based raster glyph is being used.
func (g *PositionedGlyph) CbdtTransform(x, y, pixelsPerEm float32) Transform {
	return g.Transform().
		PreConcat(path.TransformFromScale(
			float32(g.unitsPerEm)/pixelsPerEm,
			float32(g.unitsPerEm)/pixelsPerEm,
		)).
		// Right now, the top-left corner of the image would be placed in
		// on the "text cursor", but we want the bottom-left corner to be there,
		// so we need to shift it up and also apply the x/y offset.
		PreTranslate(x, -y)
}

// SbixTransform is PositionedGlyph::sbix_transform in usvg
// src/text/layout.rs. It returns the transform for the glyph, assuming that
// a sbix-based raster glyph is being used.
func (g *PositionedGlyph) SbixTransform(
	x float32,
	y float32,
	bearingX float32,
	bearingY float32,
	pixelsPerEm float32,
	height float32,
) Transform {
	return g.Transform().
		PreTranslate(bearingX, -bearingY).
		PreConcat(path.TransformFromScale(
			float32(g.unitsPerEm)/pixelsPerEm,
			float32(g.unitsPerEm)/pixelsPerEm,
		)).
		// Right now, the top-left corner of the image would be placed in
		// on the "text cursor", but we want the bottom-left corner to be there,
		// so we need to shift it up and also apply the x/y offset.
		PreTranslate(x, -height-y)
}

// SvgTransform is PositionedGlyph::svg_transform in usvg src/text/layout.rs.
// It returns the transform for the glyph, assuming that an SVG glyph is
// being used.
func (g *PositionedGlyph) SvgTransform() Transform {
	return g.Transform()
}

// ColrTransform is PositionedGlyph::colr_transform in usvg
// src/text/layout.rs. It returns the transform for the glyph, assuming that
// a COLR glyph is being used.
func (g *PositionedGlyph) ColrTransform() Transform {
	return g.OutlineTransform()
}

// Span is Span in usvg src/text/layout.rs. A span contains a number of
// layouted glyphs that share the same fill, stroke, paint order and
// visibility.
//
// Port: a nil Fill, Stroke, Underline, Overline or LineThrough is None.
type Span struct {
	// Fill is the fill of the span.
	Fill *Fill
	// Stroke is the stroke of the span.
	Stroke *Stroke
	// PaintOrder is the paint order of the span.
	PaintOrder PaintOrder
	// FontSize is the font size of the span.
	FontSize NonZeroPositiveF32
	// Variations holds the font variation settings for variable fonts.
	Variations []FontVariation
	// FontOpticalSizing is the font optical sizing mode.
	FontOpticalSizing FontOpticalSizing
	// Visible is the visibility of the span.
	Visible bool
	// PositionedGlyphs holds the glyphs that make up the span.
	PositionedGlyphs []PositionedGlyph
	// Underline is an underline text decoration of the span.
	// Needs to be rendered before all glyphs.
	Underline *Path
	// Overline is an overline text decoration of the span.
	// Needs to be rendered before all glyphs.
	Overline *Path
	// LineThrough is a line-through text decoration of the span.
	// Needs to be rendered after all glyphs.
	LineThrough *Path
}

// clone is the derived Clone for Span in usvg src/text/layout.rs. It copies
// the fill, the stroke and the paths of the decorations, which the
// conversion of the paint servers changes in place.
func (s *Span) clone() Span {
	c := *s
	c.Fill = cloneFill(s.Fill)
	c.Stroke = cloneStroke(s.Stroke)
	c.Underline = clonePath(s.Underline)
	c.Overline = clonePath(s.Overline)
	c.LineThrough = clonePath(s.LineThrough)
	return c
}

// cloneFill is the Clone of an Option<Fill> of upstream. A nil fill is None.
func cloneFill(f *Fill) *Fill {
	if f == nil {
		return nil
	}
	c := *f
	return &c
}

// cloneStroke is the Clone of an Option<Stroke> of upstream. A nil stroke is
// None.
func cloneStroke(s *Stroke) *Stroke {
	if s == nil {
		return nil
	}
	c := *s
	return &c
}

// clonePath is the Clone of an Option<Path> of upstream, with a copy of its
// fill and stroke. A nil path is None.
func clonePath(p *Path) *Path {
	if p == nil {
		return nil
	}
	c := p.clone()
	c.fill = cloneFill(p.fill)
	c.stroke = cloneStroke(p.stroke)
	return c
}

// glyphCluster is GlyphCluster in usvg src/text/layout.rs.
//
// Port: byteIdx is the byte of the text at which the cluster starts. Only
// TextRun.Clusters reads it (D57).
type glyphCluster struct {
	charIdx           int
	spanIdx           int
	byteIdx           int
	codepoint         rune
	width             float32
	advance           float32
	textLengthSpacing float32
	ascent            float32
	descent           float32
	hasRelativeShift  bool
	glyphs            []PositionedGlyph
	transform         Transform
	pathTransform     Transform
	visible           bool
}

// height is GlyphCluster::height in usvg src/text/layout.rs.
func (c *glyphCluster) height() float32 {
	return c.ascent - c.descent
}

// fullTransform is GlyphCluster::transform in usvg src/text/layout.rs. It
// takes another name, because the field transform has that name.
func (c *glyphCluster) fullTransform() Transform {
	return c.pathTransform.PostConcat(c.transform)
}

// clone is the derived Clone for GlyphCluster in usvg src/text/layout.rs.
func (c *glyphCluster) clone() glyphCluster {
	n := *c
	n.glyphs = slices.Clone(c.glyphs)
	return n
}

// layoutText is layout_text in usvg src/text/layout.rs.
//
// Port: opt holds the logger (D20).
func layoutText(
	textNode *Text,
	resolver FontResolver,
	fonts *fontCache,
	shaping *shapingContext,
	opt *options,
) ([]Span, NonZeroRect, bool) {
	for i := range textNode.chunks {
		chunk := &textNode.chunks[i]
		for j := range chunk.spans {
			span := &chunk.spans[j]
			fontKey := span.font.key()
			if _, ok := fonts.resolved[fontKey]; !ok {
				key, ok := resolver.SelectFont(&span.font)
				if !ok {
					names := make([]string, len(span.font.families))
					for k, f := range span.font.families {
						names[k] = f.String()
					}
					opt.warnf("No match for '%s' font-family.", strings.Join(names, ", "))
					continue
				}

				if font, ok := resolveFont(key, span.font.variations, resolver, fonts); ok {
					fonts.resolved[fontKey] = font
				}
			}
		}
	}

	nSpans := 0
	for i := range textNode.chunks {
		nSpans += len(textNode.chunks[i].spans)
	}
	spans := make([]Span, 0, nSpans)
	charOffset := 0
	var lastX float32
	var lastY float32
	bbox := defaultBBox()
	for i := range textNode.chunks {
		chunk := &textNode.chunks[i]
		var x, y float32
		switch chunk.textFlow.Kind {
		case TextFlowLinear:
			x, y = lastX, lastY
			if chunk.x != nil {
				x = *chunk.x
			}
			if chunk.y != nil {
				y = *chunk.y
			}
		case TextFlowPath:
			x, y = 0.0, 0.0
		}

		clusters := processChunk(chunk, resolver, fonts, shaping, opt)
		if len(clusters) == 0 {
			charOffset += utf8.RuneCountInString(chunk.text)
			continue
		}

		applyWritingMode(textNode.writingMode, clusters)
		applyLetterSpacing(chunk, &clusters)
		applyWordSpacing(chunk, clusters)

		applyLengthAdjust(chunk, clusters)
		currX, currY := resolveClustersPositions(
			textNode,
			chunk,
			charOffset,
			textNode.writingMode,
			fonts.resolved,
			clusters,
		)

		textTs := path.DefaultTransform()
		if textNode.writingMode == WritingModeTopToBottom {
			if chunk.textFlow.Kind == TextFlowLinear {
				textTs = textTs.PreRotateAt(90.0, x, y)
			}
		}

		for j := range chunk.spans {
			span := &chunk.spans[j]
			font, ok := fonts.resolved[span.font.key()]
			if !ok {
				continue
			}

			decorationSpans := collectDecorationSpans(j, clusters)

			spanTs := textTs
			spanTs = spanTs.PreTranslate(x, y)
			if chunk.textFlow.Kind == TextFlowLinear {
				shift := resolveBaseline(span, font, textNode.writingMode)

				// In case of a horizontal flow, shift transform and not clusters,
				// because clusters can be rotated and an additional shift will lead
				// to invalid results.
				spanTs = spanTs.PreTranslate(0.0, shift)
			}

			var underline *Path
			var overline *Path
			var lineThrough *Path

			if decoration := span.decoration.underline; decoration != nil {
				// TODO: No idea what offset should be used for top-to-bottom layout.
				// There is
				// https://www.w3.org/TR/css-text-decor-3/#text-underline-position-property
				// but it doesn't go into details.
				var offset float32
				switch textNode.writingMode {
				case WritingModeLeftToRight:
					offset = -font.underlinePositionAt(span.fontSize.Get())
				case WritingModeTopToBottom:
					offset = font.height(span.fontSize.Get()) / 2.0
				}

				if p, ok := convertDecoration(offset, span, font, *decoration, decorationSpans, spanTs, opt); ok {
					bbox = bbox.expand(bboxFromRect(p.data.Bounds()))
					underline = p
				}
			}

			if decoration := span.decoration.overline; decoration != nil {
				var offset float32
				switch textNode.writingMode {
				case WritingModeLeftToRight:
					offset = -font.ascentAt(span.fontSize.Get())
				case WritingModeTopToBottom:
					offset = -font.height(span.fontSize.Get()) / 2.0
				}

				if p, ok := convertDecoration(offset, span, font, *decoration, decorationSpans, spanTs, opt); ok {
					bbox = bbox.expand(bboxFromRect(p.data.Bounds()))
					overline = p
				}
			}

			if decoration := span.decoration.lineThrough; decoration != nil {
				var offset float32
				switch textNode.writingMode {
				case WritingModeLeftToRight:
					offset = -font.lineThroughPositionAt(span.fontSize.Get())
				case WritingModeTopToBottom:
					offset = 0.0
				}

				if p, ok := convertDecoration(offset, span, font, *decoration, decorationSpans, spanTs, opt); ok {
					bbox = bbox.expand(bboxFromRect(p.data.Bounds()))
					lineThrough = p
				}
			}

			fill := cloneFill(span.fill)
			if fill != nil {
				// The `fill-rule` should be ignored.
				// https://www.w3.org/TR/SVG2/text.html#TextRenderingOrder
				//
				// 'Since the fill-rule property does not apply to SVG text elements,
				// the specific order of the subpaths within the equivalent path does not matter.'
				fill.rule = FillRuleNonZero
			}

			if spanFragments, spanBBox, ok := convertSpan(j, clusters, spanTs); ok {
				bbox = bbox.expand(bboxFromNonZeroRect(spanBBox))

				var positionedGlyphs []PositionedGlyph
				for k := range spanFragments {
					gc := &spanFragments[k]
					clusterTs := gc.fullTransform()
					for l := range gc.glyphs {
						gc.glyphs[l].clusterTs = clusterTs
						gc.glyphs[l].spanTs = spanTs
					}
					positionedGlyphs = append(positionedGlyphs, gc.glyphs...)

					// Port: upstream keeps no clusters. ShapeText keeps
					// them for TextRun.Clusters (D57).
					if textNode.keepClusters {
						textNode.clusters = append(textNode.clusters, newTextCluster(gc, spanTs))
					}
				}

				spans = append(spans, Span{
					Fill:              fill,
					Stroke:            cloneStroke(span.stroke),
					PaintOrder:        span.paintOrder,
					FontSize:          span.fontSize,
					Variations:        slices.Clone(span.font.variations),
					FontOpticalSizing: span.fontOpticalSizing,
					Visible:           span.visible,
					PositionedGlyphs:  positionedGlyphs,
					Underline:         underline,
					Overline:          overline,
					LineThrough:       lineThrough,
				})
			}
		}

		charOffset += utf8.RuneCountInString(chunk.text)

		if textNode.writingMode == WritingModeTopToBottom {
			if chunk.textFlow.Kind == TextFlowLinear {
				currX, currY = currY, currX
			}
		}

		lastX = x + currX
		lastY = y + currY
	}

	r, ok := bbox.toNonZeroRect()
	if !ok {
		return nil, NonZeroRect{}, false
	}

	return spans, r, true
}

// convertSpan is convert_span in usvg src/text/layout.rs.
func convertSpan(
	spanIdx int,
	clusters []glyphCluster,
	textTs Transform,
) ([]glyphCluster, NonZeroRect, bool) {
	var spanClusters []glyphCluster
	bboxesBuilder := path.NewPathBuilder()

	for i := range clusters {
		cluster := &clusters[i]
		if !cluster.visible || cluster.spanIdx != spanIdx {
			continue
		}

		spanClusters = append(spanClusters, cluster.clone())

		advance := cluster.advance
		if advance <= 0.0 {
			advance = 1.0
		}

		// We have to calculate text bbox using font metrics and not glyph shape.
		if r, ok := path.NonZeroRectFromXYWH(0.0, -cluster.ascent, advance, cluster.height()); ok {
			if r, ok := r.Transform(cluster.fullTransform()); ok {
				bboxesBuilder.PushRect(r.ToRect())
			}
		}
	}

	bboxes, ok := bboxesBuilder.Finish()
	if !ok {
		return nil, NonZeroRect{}, false
	}
	bboxes, ok = bboxes.Transform(textTs)
	if !ok {
		return nil, NonZeroRect{}, false
	}
	tight, ok := bboxes.ComputeTightBounds()
	if !ok {
		return nil, NonZeroRect{}, false
	}
	bbox, ok := tight.ToNonZeroRect()
	if !ok {
		return nil, NonZeroRect{}, false
	}

	return spanClusters, bbox, true
}

// collectDecorationSpans is collect_decoration_spans in usvg
// src/text/layout.rs.
func collectDecorationSpans(spanIdx int, clusters []glyphCluster) []decorationSpan {
	var spans []decorationSpan

	started := false
	var width float32
	transform := path.DefaultTransform()

	for i := range clusters {
		cluster := &clusters[i]
		if cluster.spanIdx == spanIdx {
			if started && cluster.hasRelativeShift {
				started = false
				spans = append(spans, decorationSpan{width, transform})
			}

			if !started {
				width = cluster.advance
				started = true
				transform = cluster.transform
			} else {
				width += cluster.advance
			}
		} else if started {
			spans = append(spans, decorationSpan{width, transform})
			started = false
		}
	}

	if started {
		spans = append(spans, decorationSpan{width, transform})
	}

	return spans
}

// convertDecoration is convert_decoration in usvg src/text/layout.rs.
//
// Port: opt holds the logger (D20).
func convertDecoration(
	dy float32,
	span *TextSpan,
	font *resolvedFont,
	decoration TextDecorationStyle,
	decorationSpans []decorationSpan,
	transform Transform,
	opt *options,
) (*Path, bool) {
	thickness := font.underlineThicknessAt(span.fontSize.Get())

	builder := path.NewPathBuilder()
	for _, decSpan := range decorationSpans {
		rect, ok := path.NonZeroRectFromXYWH(0.0, -float32(thickness/2.0), decSpan.width, thickness)
		if !ok {
			opt.warnf("a decoration span has a malformed bbox")
			continue
		}

		ts := decSpan.transform.PreTranslate(0.0, dy)

		p := path.PathFromRect(rect.ToRect())
		p, ok = p.Transform(ts)
		if !ok {
			continue
		}

		builder.PushPath(p)
	}

	pathData, ok := builder.Finish()
	if !ok {
		return nil, false
	}
	pathData, ok = pathData.Transform(transform)
	if !ok {
		return nil, false
	}

	return newPath(
		"",
		span.visible,
		cloneFill(decoration.fill),
		cloneStroke(decoration.stroke),
		decoration.paintOrder,
		DefaultShapeRendering(),
		pathData,
		path.DefaultTransform(),
	), true
}

// decorationSpan is DecorationSpan in usvg src/text/layout.rs. It is a text
// decoration span.
//
// Basically a horizontal line, that will be used for underline, overline and line-through.
// It doesn't have a height, since it depends on the Font metrics.
type decorationSpan struct {
	width     float32
	transform Transform
}

// resolveClustersPositions is resolve_clusters_positions in usvg
// src/text/layout.rs. It resolves clusters positions.
//
// Mainly sets the `transform` property.
//
// Returns the last text position. The next text chunk should start from that position.
func resolveClustersPositions(
	text *Text,
	chunk *TextChunk,
	charOffset int,
	writingMode WritingMode,
	fontsCache fontsCache,
	clusters []glyphCluster,
) (float32, float32) {
	switch chunk.textFlow.Kind {
	case TextFlowPath:
		return resolveClustersPositionsPath(
			text,
			chunk,
			charOffset,
			chunk.textFlow.Path,
			writingMode,
			fontsCache,
			clusters,
		)
	default:
		return resolveClustersPositionsHorizontal(text, chunk, charOffset, writingMode, clusters)
	}
}

// clustersLength is clusters_length in usvg src/text/layout.rs.
func clustersLength(clusters []glyphCluster) float32 {
	var w float32
	for i := range clusters {
		w += clusters[i].advance
	}
	return w
}

// shiftXY is a pair (f32, f32) of a shift in x and y.
type shiftXY struct {
	x float32
	y float32
}

// resolveRelativeShifts is resolve_relative_shifts in usvg
// src/text/layout.rs.
func resolveRelativeShifts(
	text *Text,
	offset int,
	clusters []glyphCluster,
) ([]shiftXY, []int) {
	// `dx` and `dy` shift a character and all the characters after it in logical order,
	// while the clusters are in visual order, which differs in right-to-left text.
	logicalOrder := make([]int, len(clusters))
	for i := range logicalOrder {
		logicalOrder[i] = i
	}
	slices.SortStableFunc(logicalOrder, func(a, b int) int {
		return clusters[a].charIdx - clusters[b].charIdx
	})

	shifts := make([]shiftXY, len(clusters))
	var shiftX, shiftY float32
	for _, i := range logicalOrder {
		cp := offset + clusters[i].charIdx
		shiftX += f32At(text.dx, cp)
		shiftY += f32At(text.dy, cp)
		shifts[i] = shiftXY{shiftX, shiftY}
	}

	return shifts, logicalOrder
}

// f32At is list.get(i).cloned().unwrap_or(0.0) of upstream.
func f32At(list []float32, i int) float32 {
	if i < len(list) {
		return list[i]
	}
	return 0
}

// resolveClustersPositionsHorizontal is
// resolve_clusters_positions_horizontal in usvg src/text/layout.rs.
func resolveClustersPositionsHorizontal(
	text *Text,
	chunk *TextChunk,
	offset int,
	writingMode WritingMode,
	clusters []glyphCluster,
) (float32, float32) {
	shifts, logicalOrder := resolveRelativeShifts(text, offset, clusters)
	first := logicalOrder[0]
	last := logicalOrder[len(logicalOrder)-1]

	// Vertical text is laid out horizontally and rotated by 90 degrees afterwards.
	if writingMode == WritingModeTopToBottom {
		for i := range shifts {
			shifts[i] = shiftXY{shifts[i].y, -shifts[i].x}
		}
	}

	for i := 1; i < len(clusters); i++ {
		if shifts[i] != shifts[i-1] {
			clusters[i].hasRelativeShift = true
		}
	}

	left := float32(math.Inf(1))
	right := float32(math.Inf(-1))
	var advance float32
	for i := range clusters {
		cluster := &clusters[i]
		start := advance + shifts[i].x
		end := start + cluster.advance - cluster.textLengthSpacing
		left = minF32(minF32(left, start), end)
		right = maxF32(maxF32(right, start), end)
		advance += cluster.advance
	}

	x := shifts[first].x - left + processAnchor(chunk.anchor, right-left)

	for i := range clusters {
		cluster := &clusters[i]
		cp := offset + cluster.charIdx

		cluster.transform = cluster.transform.PreTranslate(x+shifts[i].x, shifts[i].y)

		if cp < len(text.rotate) {
			angle := text.rotate[cp]
			if !ApproxZeroUlps32(angle, 4) {
				cluster.transform = cluster.transform.PreRotate(angle)
				cluster.hasRelativeShift = true
			}
		}

		x += cluster.advance
	}

	return x + shifts[last].x, shifts[last].y
}

// resolveBaseline is resolve_baseline in usvg src/text/layout.rs.
//
// Baseline resolving in SVG is a mess.
// Not only it's poorly documented, but as soon as you start mixing
// `dominant-baseline` and `alignment-baseline` each application/browser will produce
// different results.
//
// For now, resvg simply tries to match Chrome's output and not the mythical SVG spec output.
//
// See `alignment_baseline_shift` method comment for more details.
func resolveBaseline(span *TextSpan, font *resolvedFont, writingMode WritingMode) float32 {
	shift := -resolveBaselineShift(span.baselineShift, font, span.fontSize.Get())

	// TODO: support vertical layout as well
	if writingMode == WritingModeLeftToRight {
		if span.alignmentBaseline == AlignmentBaselineAuto ||
			span.alignmentBaseline == AlignmentBaselineBaseline {
			shift += font.dominantBaselineShift(span.dominantBaseline, span.fontSize.Get())
		} else {
			shift += font.alignmentBaselineShift(span.alignmentBaseline, span.fontSize.Get())
		}
	}

	return shift
}

// resolveBaselineShift is resolve_baseline_shift in usvg
// src/text/layout.rs.
func resolveBaselineShift(baselines []BaselineShift, font *resolvedFont, fontSize float32) float32 {
	var shift float32
	for _, baseline := range slices.Backward(baselines) {
		switch baseline.Kind {
		case BaselineShiftBaseline:
		case BaselineShiftSubscript:
			shift -= font.subscriptOffsetAt(fontSize)
		case BaselineShiftSuperscript:
			shift += font.superscriptOffsetAt(fontSize)
		case BaselineShiftNumber:
			shift += baseline.Number
		}
	}

	return shift
}

// resolveClustersPositionsPath is resolve_clusters_positions_path in usvg
// src/text/layout.rs.
func resolveClustersPositionsPath(
	text *Text,
	chunk *TextChunk,
	charOffset int,
	textPath *TextPath,
	writingMode WritingMode,
	fontsCache fontsCache,
	clusters []glyphCluster,
) (float32, float32) {
	var lastX float32
	var lastY float32

	shifts, _ := resolveRelativeShifts(text, charOffset, clusters)

	// In the text path mode, chunk's x/y coordinates provide an additional offset along the path.
	// The X coordinate is used in a horizontal mode, and Y in vertical.
	var chunkOffset float32
	switch writingMode {
	case WritingModeLeftToRight:
		if chunk.x != nil {
			chunkOffset = *chunk.x
		}
	case WritingModeTopToBottom:
		if chunk.y != nil {
			chunkOffset = *chunk.y
		}
	}

	startOffset := chunkOffset + textPath.startOffset + processAnchor(chunk.anchor, clustersLength(clusters))

	normals := collectNormals(text, clusters, shifts, textPath.path, startOffset)
	for i := range clusters {
		cluster := &clusters[i]
		normal := normals[i]
		dy := shifts[i].y
		if normal == nil {
			// Hide clusters that are outside the text path.
			cluster.visible = false
			continue
		}
		x, y, angle := normal.x, normal.y, normal.angle

		// We have to break a decoration line for each cluster during text-on-path.
		cluster.hasRelativeShift = true

		origTs := cluster.transform

		// Clusters should be rotated by the x-midpoint x baseline position.
		halfWidth := float32(cluster.width / 2.0)
		cluster.transform = path.DefaultTransform()
		cluster.transform = cluster.transform.PreTranslate(x-halfWidth, y)
		cluster.transform = cluster.transform.PreRotateAt(angle, halfWidth, 0.0)

		cp := charOffset + cluster.charIdx

		var baselineShift float32
		span := &chunk.spans[cluster.spanIdx]
		if font, ok := fontsCache[span.font.key()]; ok {
			baselineShift = -resolveBaseline(span, font, writingMode)
		}

		// Shift only by `dy` since we already applied `dx`
		// during offset along the path calculation.
		if !ApproxZeroUlps32(dy, 4) || !ApproxZeroUlps32(baselineShift, 4) {
			shift := kurbo.NewVec2(0.0, float64(dy-baselineShift))
			cluster.transform = cluster.transform.
				PreTranslate(float32(shift.X), float32(shift.Y))
		}

		if cp < len(text.rotate) {
			angle := text.rotate[cp]
			if !ApproxZeroUlps32(angle, 4) {
				cluster.transform = cluster.transform.PreRotate(angle)
			}
		}

		// The possible `lengthAdjust` transform should be applied after text-on-path positioning.
		cluster.transform = cluster.transform.PreConcat(origTs)

		lastX = x + cluster.advance
		lastY = y
	}

	return lastX, lastY
}

// processAnchor is process_anchor in usvg src/text/layout.rs.
func processAnchor(a TextAnchor, textWidth float32) float32 {
	switch a {
	case TextAnchorMiddle:
		return -textWidth / 2.0
	case TextAnchorEnd:
		return -textWidth
	}
	return 0.0 // Nothing.
}

// pathNormal is PathNormal in usvg src/text/layout.rs.
type pathNormal struct {
	x     float32
	y     float32
	angle float32
}

// createCurveFromLine is the inner function create_curve_from_line of
// collect_normals in usvg src/text/layout.rs.
func createCurveFromLine(px, py, x, y float32) kurbo.CubicBez {
	line := kurbo.NewLine(
		kurbo.NewPoint(float64(px), float64(py)),
		kurbo.NewPoint(float64(x), float64(y)),
	)
	p1 := line.Eval(0.33)
	p2 := line.Eval(0.66)
	return kurbo.CubicBez{
		P0: line.P0,
		P1: p1,
		P2: p2,
		P3: line.P1,
	}
}

// segmentCurve returns the curve of a segment of a path, as the match in
// collect_normals in usvg src/text/layout.rs and path_length in usvg
// src/parser/text.rs makes it. It updates the start of the subpath and the
// last point, and returns false for a MoveTo.
func segmentCurve(seg path.PathSegment, prevMX, prevMY, prevX, prevY *float32) (kurbo.CubicBez, bool) {
	switch seg.Kind {
	case path.PathSegmentMoveTo:
		p := seg.Points[0]
		*prevMX = p.X
		*prevMY = p.Y
		*prevX = p.X
		*prevY = p.Y
		return kurbo.CubicBez{}, false
	case path.PathSegmentLineTo:
		p := seg.Points[0]
		return createCurveFromLine(*prevX, *prevY, p.X, p.Y), true
	case path.PathSegmentQuadTo:
		p1, p := seg.Points[0], seg.Points[1]
		return kurbo.QuadBez{
			P0: kurbo.NewPoint(float64(*prevX), float64(*prevY)),
			P1: kurbo.NewPoint(float64(p1.X), float64(p1.Y)),
			P2: kurbo.NewPoint(float64(p.X), float64(p.Y)),
		}.Raise(), true
	case path.PathSegmentCubicTo:
		p1, p2, p := seg.Points[0], seg.Points[1], seg.Points[2]
		return kurbo.CubicBez{
			P0: kurbo.NewPoint(float64(*prevX), float64(*prevY)),
			P1: kurbo.NewPoint(float64(p1.X), float64(p1.Y)),
			P2: kurbo.NewPoint(float64(p2.X), float64(p2.Y)),
			P3: kurbo.NewPoint(float64(p.X), float64(p.Y)),
		}, true
	default:
		return createCurveFromLine(*prevX, *prevY, *prevMX, *prevMY), true
	}
}

// collectNormals is collect_normals in usvg src/text/layout.rs.
func collectNormals(
	text *Text,
	clusters []glyphCluster,
	shifts []shiftXY,
	p *path.Path,
	offset float32,
) []*pathNormal {
	offsets := make([]float64, 0, len(clusters))
	normals := make([]*pathNormal, 0, len(clusters))
	{
		advance := offset
		for i := range clusters {
			cluster := &clusters[i]
			// Clusters should be rotated by the x-midpoint x baseline position.
			halfWidth := float32(cluster.width / 2.0)

			offset := advance + shifts[i].x + halfWidth

			// Clusters outside the path have no normals.
			if offset < 0.0 {
				normals = append(normals, nil)
			}

			offsets = append(offsets, float64(offset))
			advance += cluster.advance
		}
	}

	prevMX := p.Points()[0].X
	prevMY := p.Points()[0].Y
	prevX := prevMX
	prevY := prevMY

	var length float64
	for seg := range p.Segments().All() {
		curve, ok := segmentCurve(seg, &prevMX, &prevMY, &prevX, &prevY)
		if !ok {
			continue
		}

		var arclenAccuracy float32
		{
			baseArclenAccuracy := float32(0.05)
			// Accuracy depends on a current scale.
			// When we have a tiny path scaled by a large value,
			// we have to increase out accuracy accordingly.
			sx, sy := text.absTransform.GetScale()
			// 1.0 acts as a threshold to prevent division by 0 and/or low accuracy.
			arclenAccuracy = baseArclenAccuracy / maxF32(float32(math.Sqrt(float64(sx*sy))), 1.0)
		}

		curveLen := curve.Arclen(float64(arclenAccuracy))

		for _, offset := range offsets[min(len(normals), len(offsets)):] {
			if offset >= length && offset <= length+curveLen {
				offset := curve.InvArclen(offset-length, float64(arclenAccuracy))
				// some rounding error may occur, so we give offset a little tolerance
				offset = max(0.0, min(offset, 1.0))

				pos := curve.Eval(offset)
				d := curve.Deriv().Eval(offset)
				dv := kurbo.NewVec2(-d.Y, d.X) // tangent
				angle := float64(dv.Atan2()*(180.0/math.Pi)) - 90.0

				normals = append(normals, &pathNormal{
					x:     float32(pos.X),
					y:     float32(pos.Y),
					angle: float32(angle),
				})

				if len(normals) == len(offsets) {
					break
				}
			}
		}

		length += curveLen
		prevX = float32(curve.P3.X)
		prevY = float32(curve.P3.Y)
	}

	// If path ended and we still have unresolved normals - set them to `None`.
	for len(normals) < len(offsets) {
		normals = append(normals, nil)
	}

	return normals
}

// shapingContext is ShapingContext in usvg src/text/layout.rs. It holds the
// memory that the shaping of each chunk uses again.
type shapingContext struct {
	analyzer parley.Analyzer
	analysis parley.Analysis
	shaper   parley.Shaper
	shaped   parley.ShapedText
}

// spanShapeOptions is SpanShapeOptions in usvg src/text/layout.rs. Spans with
// equal options are shaped together.
//
// Port: language is the language of ShapeText, which upstream does not have
// (D57).
type spanShapeOptions struct {
	fontSize   float32
	features   []harfbuzz.Feature
	variations []FontVariation
	language   string
}

// newSpanShapeOptions is SpanShapeOptions::new in usvg src/text/layout.rs.
func newSpanShapeOptions(span *TextSpan) spanShapeOptions {
	feature := func(tag [4]byte, value uint32) harfbuzz.Feature {
		return harfbuzz.Feature{
			Tag: ot.NewTag(tag[0], tag[1], tag[2], tag[3]), Value: value,
			Start: harfbuzz.FeatureGlobalStart, End: harfbuzz.FeatureGlobalEnd,
		}
	}

	var features []harfbuzz.Feature
	if span.smallCaps {
		features = append(features, feature([4]byte{'s', 'm', 'c', 'p'}, 1))
	}
	if !span.applyKerning {
		features = append(features, feature([4]byte{'k', 'e', 'r', 'n'}, 0))
	}
	for _, f := range span.fontFeatures {
		features = append(features, feature(f.Tag, min(f.Value, math.MaxUint16)))
	}

	fontSize := span.fontSize.Get()
	return spanShapeOptions{
		fontSize:   fontSize,
		features:   features,
		variations: withOpticalSizing(span.font.variations, span.fontOpticalSizing, fontSize),
		language:   span.language,
	}
}

// equal is the derived PartialEq for SpanShapeOptions in usvg
// src/text/layout.rs.
func (o *spanShapeOptions) equal(p *spanShapeOptions) bool {
	return o.fontSize == p.fontSize && o.language == p.language &&
		slices.Equal(o.features, p.features) && slices.Equal(o.variations, p.variations)
}

// shapeOptions is SpanShapeOptions::shape_options in usvg
// src/text/layout.rs.
func (o *spanShapeOptions) shapeOptions() parley.ShapeOptions {
	opts := parley.ShapeOptions{FontSize: o.fontSize, PointSize: o.fontSize, Features: o.features}
	if o.language != "" {
		opts.Language = language.NewLanguage(o.language)
	}
	return opts
}

// chunkAtom is an atom of the text of a chunk: its run, and the bidi level
// that orders it.
type chunkAtom struct {
	run   *parley.ShapedRun
	font  *resolvedFont
	atom  parley.Atom
	level bidi.Level
}

// processChunk is process_chunk in usvg src/text/layout.rs. It converts a
// text chunk into a list of clusters in visual order, each at the position
// 0x0.
//
// Port: opt holds the logger (D20).
func processChunk(
	chunk *TextChunk,
	resolver FontResolver,
	fonts *fontCache,
	ctx *shapingContext,
	opt *options,
) []glyphCluster {
	text := chunk.text
	if text == "" {
		return nil
	}

	spanOptions := make([]spanShapeOptions, len(chunk.spans))
	styles := make([]fontStyle, len(chunk.spans))
	var defaultFont *resolvedFont
	for i := range chunk.spans {
		span := &chunk.spans[i]
		spanOptions[i] = newSpanShapeOptions(span)
		key := span.font.key()
		styles[i] = fontStyle{
			font:     &span.font,
			fontKey:  key,
			options:  &spanOptions[i],
			resolved: fonts.resolved[key],
		}
		if defaultFont == nil {
			defaultFont = styles[i].resolved
		}
	}
	if defaultFont == nil {
		return nil
	}

	styleIndices := make([]uint16, 0, len(text))
	var items []parley.Item
	var itemOptions *spanShapeOptions
	for i := range chunk.spans {
		span := &chunk.spans[i]
		// Port: the shaper of upstream panics on an empty item.
		if span.start == span.end {
			continue
		}
		if i > math.MaxUint16 {
			opt.warnf("Text chunks with more than 65536 spans are not supported.")
			return nil
		}
		for range text[span.start:span.end] {
			styleIndices = append(styleIndices, uint16(i))
		}

		charEnd := len(styleIndices)
		if len(items) != 0 && itemOptions.equal(&spanOptions[i]) {
			items[len(items)-1].CharEnd = charEnd
		} else {
			itemOptions = &spanOptions[i]
			items = append(items, parley.Item{CharEnd: charEnd, Options: itemOptions.shapeOptions()})
		}
	}

	ctx.analyzer.Analyze(text, &ctx.analysis)

	selection := fontSelection{
		styles:      styles,
		defaultFont: defaultFont,
		resolver:    resolver,
		fonts:       fonts,
	}
	shaped := &ctx.shaped
	ctx.shaper.ShapeText(&ctx.analysis, styleIndices, items, &selection, shaped)

	var atoms []chunkAtom
	runs := shaped.Runs()
	for i := range runs {
		run := &runs[i]
		font := selection.chosenFont(shaped.StyleIndex(run.Start), run.Font)
		for _, atom := range shaped.Atoms(run) {
			atoms = append(atoms, chunkAtom{run: run, font: font, atom: atom, level: run.Level})
		}
	}

	// UAX #9 L1: whitespace at the end of a line takes the paragraph level.
	for i := len(atoms) - 1; i >= 0; i-- {
		if !shaped.IsBidiResetAtLineEnd(atoms[i].atom.Start, atoms[i].atom.End) {
			break
		}
		atoms[i].level = 0
	}
	reorderVisually(atoms)

	clusters := make([]glyphCluster, 0, len(atoms))
	var glyphs []clusterGlyph
	for i := range atoms {
		atom := &atoms[i].atom
		if atoms[i].font == nil {
			continue
		}

		glyphs = glyphs[:0]
		for n := range atom.ClusterEnd - atom.ClusterStart {
			idx := atom.ClusterStart + n
			if atoms[i].run.IsRTL() {
				idx = atom.ClusterEnd - 1 - n
			}
			cluster := shaped.Cluster(idx)
			start, end := shaped.ByteRange(cluster.Start, cluster.End)
			for j, glyph := range shaped.Glyphs(cluster) {
				// For multi-glyph shaped clusters, we let the first glyph carry the text.
				glyphText := ""
				if j == 0 {
					glyphText = text[start:end]
				}
				glyphs = append(glyphs, clusterGlyph{glyph, glyphText})
			}
		}
		if len(glyphs) == 0 {
			continue
		}

		spanIdx := shaped.StyleIndex(atom.Start)
		start, end := shaped.ByteRange(atom.Start, atom.End)
		cluster := formGlyphCluster(
			glyphs,
			atoms[i].font,
			atom.Start,
			spanIdx,
			text[start:end],
			chunk.spans[spanIdx].fontSize.Get(),
			opt,
		)
		cluster.byteIdx = start
		clusters = append(clusters, cluster)
	}

	return clusters
}

// reorderVisually is reorder_visually in usvg src/text/layout.rs.
//
// UAX #9 L2: https://www.unicode.org/reports/tr9/#L2
func reorderVisually(items []chunkAtom) {
	var highest bidi.Level
	lowestOdd := bidi.Level(math.MaxInt8)
	for i := range items {
		highest = max(highest, items[i].level)
		if items[i].level%2 == 1 {
			lowestOdd = min(lowestOdd, items[i].level)
		}
	}

	for minLevel := highest; minLevel >= lowestOdd; minLevel-- {
		for i := 0; i < len(items); {
			if items[i].level < minLevel {
				i++
				continue
			}

			start := i
			for i < len(items) && items[i].level >= minLevel {
				i++
			}
			slices.Reverse(items[start:i])
		}
	}
}

// fontStyle is FontStyle in usvg src/text/layout.rs. It holds the fonts of a
// span.
//
// Port: fontKey is font.key(). options holds the variations, which the shaper
// of upstream applies.
type fontStyle struct {
	font     *Font
	fontKey  string
	options  *spanShapeOptions
	resolved *resolvedFont
	chosen   []chosenFont
}

// chosenFont is a font that the text of a span takes, with its instance for
// the shaper.
type chosenFont struct {
	font     *resolvedFont
	instance parley.FontInstance
}

// fontSelection is FontSelection in usvg src/text/layout.rs. It selects the
// font of each grapheme cluster.
//
// Port: upstream holds the default ignorable characters of the text. okage
// calls parley.IsDefaultIgnorable for each character.
type fontSelection struct {
	styles      []fontStyle
	defaultFont *resolvedFont
	resolver    FontResolver
	fonts       *fontCache
}

// covers is FontSelection::covers in usvg src/text/layout.rs.
//
// TODO: remove the test for ignorable characters after updating to a Parley
// Engine version that includes
// <https://github.com/linebender/parley/pull/1030>.
func (s *fontSelection) covers(font *resolvedFont, c rune) bool {
	if parley.IsDefaultIgnorable(c) {
		return true
	}
	l, ok := s.fonts.get(font.key)
	return ok && l.covers(c)
}

// coverage is FontSelection::coverage in usvg src/text/layout.rs.
func (s *fontSelection) coverage(font *resolvedFont, cluster *parley.CharCluster) parley.Coverage {
	return cluster.CalculateCoverage(func(c rune) bool { return s.covers(font, c) })
}

// choose is FontSelection::choose in usvg src/text/layout.rs.
//
// Port: upstream takes the font with the best coverage. okage also looks for
// a font that draws an emoji sequence as one emoji (D40).
func (s *fontSelection) choose(style *fontStyle, cluster *parley.CharCluster) *resolvedFont {
	primary := style.resolved
	if primary == nil {
		// Text whose font failed to resolve is not rendered and only contributes advances.
		return s.defaultFont
	}

	best := primary
	bestCoverage := s.coverage(primary, cluster)
	if !bestCoverage.IsComplete() {
		for _, c := range cluster.Chars() {
			if !c.ContributesToShaping || s.covers(primary, c.Ch) {
				continue
			}
			fallback := s.fallback(style, c.Ch)
			if fallback == nil {
				continue
			}
			if coverage := s.coverage(fallback, cluster); coverage.Compare(bestCoverage) > 0 {
				best = fallback
				bestCoverage = coverage
				if bestCoverage.IsComplete() {
					break
				}
			}
		}
	}

	if isEmojiSequence(cluster.Chars()) {
		if emoji := s.emojiFont(style, cluster, best); emoji != nil {
			return emoji
		}
	}
	return best
}

// fallback is FontSelection::fallback in usvg src/text/layout.rs. A nil
// result is None.
func (s *fontSelection) fallback(style *fontStyle, c rune) *resolvedFont {
	fallbacks := s.fonts.fallbacks[style.fontKey]
	if fallback, ok := fallbacks[c]; ok {
		return fallback
	}

	var fallback *resolvedFont
	primary := style.resolved.key
	if key, ok := s.resolver.SelectFallback(c, style.font, []FontKey{primary}); ok && key != primary {
		fallback, _ = resolveFont(key, style.font.variations, s.resolver, s.fonts)
	}
	if fallbacks == nil {
		fallbacks = map[rune]*resolvedFont{}
		s.fonts.fallbacks[style.fontKey] = fallbacks
	}
	fallbacks[c] = fallback
	return fallback
}

// emojiFont returns the font that draws the emoji sequence cluster as one
// emoji: best, or else the first font of the fallback that does so. It
// returns nil when no font does.
//
// Port: usvg has no such function (D40). It takes a font that has each
// character of the sequence. For example, a text font then draws "©️" as a
// black ©.
func (s *fontSelection) emojiFont(style *fontStyle, cluster *parley.CharCluster, best *resolvedFont) *resolvedFont {
	chars := cluster.Chars()
	runes := make([]rune, len(chars))
	for i, c := range chars {
		runes[i] = c.Ch
	}
	key := emojiKey{style.fontKey, string(runes)}
	if font, ok := s.fonts.emojis[key]; ok {
		return font
	}

	var font *resolvedFont
	if s.drawsEmoji(style, best, runes) {
		font = best
	} else {
		used := []FontKey{style.resolved.key}
		for font == nil {
			key, ok := s.resolver.SelectFallback(runes[0], style.font, used)
			if !ok || slices.Contains(used, key) {
				break
			}
			used = append(used, key)
			f, ok := resolveFont(key, style.font.variations, s.resolver, s.fonts)
			if ok && s.coverage(f, cluster).IsComplete() && s.drawsEmoji(style, f, runes) {
				font = f
			}
		}
	}
	s.fonts.emojis[key] = font
	return font
}

// drawsEmoji reports if font draws the emoji sequence runes as one emoji. It
// does not when it has no glyph for a character, or when it gives more than
// one glyph with an advance. It also does not when the sequence holds U+FE0F,
// the selector of the emoji presentation, and no glyph is a color glyph.
//
// Port: usvg has no such function (D40).
func (s *fontSelection) drawsEmoji(style *fontStyle, font *resolvedFont, runes []rune) bool {
	instance, ok := s.instance(style, font)
	if !ok {
		return false
	}
	buffer := instance.Buffer
	buffer.Clear()
	buffer.AddRunes(runes, 0, -1)
	buffer.Props.Direction = harfbuzz.LeftToRight
	buffer.Props.Script = language.Common
	buffer.Shape(instance.Font, style.options.features)

	advancing, color := 0, false
	for i := range buffer.Info {
		id := GlyphID(buffer.Info[i].Glyph)
		if id == 0 {
			return false
		}
		if buffer.Pos[i].XAdvance != 0 {
			advancing++
		}
		color = color || s.fonts.hasColorGlyph(font.key, id)
	}
	return advancing <= 1 && (color || !slices.Contains(runes, 0xFE0F))
}

// isEmojiSequence reports if chars, one cluster, is an emoji sequence: more
// than one character, with a character that only an emoji sequence holds.
// These are U+FE0F, the combining keycap U+20E3, a tag from U+E0020 to
// U+E007F, and a character from U+1F000 to U+1FAFF, which holds the
// regional indicators, the skin tones and most emoji. A cluster of a script,
// such as a conjunct of Devanagari with U+200D, holds none of them.
//
// Port: usvg has no such test (D40). The test uses ranges of characters, not
// the property Extended_Pictographic, because go-text keeps its emoji data in
// an internal package.
func isEmojiSequence(chars []parley.Char) bool {
	if len(chars) < 2 {
		return false
	}
	return slices.ContainsFunc(chars, func(char parley.Char) bool {
		c := char.Ch
		return c == 0xFE0F || c == 0x20E3 ||
			(c >= 0xE0020 && c <= 0xE007F) ||
			(c >= 0x1F000 && c <= 0x1FAFF)
	})
}

// instance is LoadedFont::shaping_font in usvg src/text/cache.rs. It returns
// the instance of font that shapes the text of style.
func (s *fontSelection) instance(style *fontStyle, font *resolvedFont) (parley.FontInstance, bool) {
	l, ok := s.fonts.get(font.key)
	if !ok {
		return parley.FontInstance{}, false
	}
	hbFont, buffer := l.instance(style.options.variations).shaper()
	return parley.FontInstance{ID: font.key, Font: hbFont, Buffer: buffer}, true
}

// chosenFont is FontSelection::chosen_font in usvg src/text/layout.rs. A nil
// result is None.
func (s *fontSelection) chosenFont(styleIdx int, instance parley.FontInstance) *resolvedFont {
	for _, c := range s.styles[styleIdx].chosen {
		if c.font.key == instance.ID {
			return c.font
		}
	}
	return nil
}

// SelectFont is the impl parley_engine::FontSelector for FontSelection in
// usvg src/text/layout.rs.
func (s *fontSelection) SelectFont(cluster *parley.CharCluster) (parley.FontInstance, bool) {
	style := &s.styles[cluster.StyleIndex()]
	font := s.choose(style, cluster)
	for _, c := range style.chosen {
		if c.font == font {
			return c.instance, true
		}
	}
	instance, ok := s.instance(style, font)
	if ok {
		style.chosen = append(style.chosen, chosenFont{font, instance})
	}
	return instance, ok
}

// applyLengthAdjust is apply_length_adjust in usvg src/text/layout.rs.
func applyLengthAdjust(chunk *TextChunk, clusters []glyphCluster) {
	isHorizontal := chunk.textFlow.Kind == TextFlowLinear

	for i := range chunk.spans {
		span := &chunk.spans[i]
		if span.textLength == nil {
			continue
		}
		targetWidth := *span.textLength

		var width float32
		var clusterIndexes []int
		for j := range clusters {
			if clusters[j].spanIdx == i {
				clusterIndexes = append(clusterIndexes, j)
			}
		}

		for _, i := range clusterIndexes {
			// Use the original cluster `width` and not `advance`.
			// This method essentially discards any `word-spacing` and `letter-spacing`.
			width += clusters[i].width
		}

		if len(clusterIndexes) == 0 {
			continue
		}

		if span.lengthAdjust == LengthAdjustSpacing {
			var factor float32
			if len(clusterIndexes) > 1 {
				factor = (targetWidth - width) / float32(len(clusterIndexes)-1)
			}

			for _, i := range clusterIndexes {
				clusters[i].advance = clusters[i].width + factor
				clusters[i].textLengthSpacing = factor
			}
		} else {
			factor := targetWidth / width
			// Prevent multiplying by zero.
			if factor < 0.001 {
				continue
			}

			for _, i := range clusterIndexes {
				clusters[i].transform = clusters[i].transform.PreScale(factor, 1.0)

				// Technically just a hack to support the current text-on-path algorithm.
				if !isHorizontal {
					clusters[i].advance *= factor
					clusters[i].width *= factor
				}
			}
		}
	}
}

// applyWritingMode is apply_writing_mode in usvg src/text/layout.rs. It
// rotates clusters according to
// [Unicode Vertical_Orientation Property](https://www.unicode.org/reports/tr50/tr50-19.html).
func applyWritingMode(writingMode WritingMode, clusters []glyphCluster) {
	if writingMode != WritingModeTopToBottom {
		return
	}

	for i := range clusters {
		cluster := &clusters[i]
		if charOrientationUpright(cluster.codepoint) {
			ts := path.DefaultTransform()
			// Position glyph in the center of vertical axis.
			ts = ts.PreTranslate(0.0, (cluster.ascent+cluster.descent)/2.0)
			// Rotate by 90 degrees in the center.
			ts = ts.PreRotateAt(
				-90.0,
				cluster.width/2.0,
				-(cluster.ascent+cluster.descent)/2.0,
			)

			cluster.pathTransform = ts

			// Move "baseline" to the middle and make height equal to width.
			cluster.ascent = cluster.width / 2.0
			cluster.descent = -cluster.width / 2.0
		} else {
			// Could not find a spec that explains this,
			// but this is how other applications are shifting the "rotated" characters
			// in the top-to-bottom mode.
			cluster.transform = cluster.transform.
				PreTranslate(0.0, (cluster.ascent+cluster.descent)/2.0)
		}
	}
}

// applyLetterSpacing is apply_letter_spacing in usvg src/text/layout.rs. It
// applies the `letter-spacing` property to a text chunk clusters.
//
// [In the CSS spec](https://www.w3.org/TR/css-text-3/#letter-spacing-property).
func applyLetterSpacing(chunk *TextChunk, clusters *[]glyphCluster) {
	// At least one span should have a non-zero spacing.
	if !slices.ContainsFunc(chunk.spans, func(span TextSpan) bool {
		return !ApproxZeroUlps32(span.letterSpacing, 4)
	}) {
		return
	}

	numClusters := len(*clusters)
	for i := range *clusters {
		cluster := &(*clusters)[i]
		// Spacing must be applied only to characters that belongs to the script
		// that supports spacing.
		// We are checking only the first code point, since it should be enough.
		// https://www.w3.org/TR/css-text-3/#cursive-tracking
		script := language.LookupScript(cluster.codepoint)
		if scriptSupportsLetterSpacing(script) {
			// A space after the last cluster should be ignored,
			// since it affects the bbox and text alignment.
			if i != numClusters-1 {
				cluster.advance += chunk.spans[cluster.spanIdx].letterSpacing
			}

			// If the cluster advance became negative - clear it.
			// This is an UB so we can do whatever we want, and we mimic Chrome's behavior.
			if !isValidLength32(cluster.advance) {
				cluster.width = 0.0
				cluster.advance = 0.0
				cluster.glyphs = nil
			}
		}
	}
}

// applyWordSpacing is apply_word_spacing in usvg src/text/layout.rs. It
// applies the `word-spacing` property to a text chunk clusters.
//
// [In the CSS spec](https://www.w3.org/TR/css-text-3/#propdef-word-spacing).
func applyWordSpacing(chunk *TextChunk, clusters []glyphCluster) {
	// At least one span should have a non-zero spacing.
	if !slices.ContainsFunc(chunk.spans, func(span TextSpan) bool {
		return !ApproxZeroUlps32(span.wordSpacing, 4)
	}) {
		return
	}

	for i := range clusters {
		cluster := &clusters[i]
		if isWordSeparatorCharacters(cluster.codepoint) {
			// Technically, word spacing 'should be applied half on each
			// side of the character', but it doesn't affect us in any way,
			// so we are ignoring this.
			cluster.advance += chunk.spans[cluster.spanIdx].wordSpacing

			// After word spacing, `advance` can be negative.
		}
	}
}

// clusterGlyph is a glyph of the shaper with its text, as the tuple
// (parley_engine::Glyph, &str) of upstream.
type clusterGlyph struct {
	glyph parley.Glyph
	text  string
}

// formGlyphCluster is form_glyph_cluster in usvg src/text/layout.rs.
//
// Port: opt holds the logger (D20).
func formGlyphCluster(
	glyphs []clusterGlyph,
	font *resolvedFont,
	charIdx int,
	spanIdx int,
	text string,
	fontSize float32,
	opt *options,
) glyphCluster {
	var x float32
	var width float32
	var advance float32

	positionedGlyphs := make([]PositionedGlyph, 0, len(glyphs))

	if slices.ContainsFunc(glyphs, func(g clusterGlyph) bool { return g.glyph.ID == 0 }) {
		opt.warnf("No fonts with glyphs for '%s' were found.", text)
	}

	for i := range glyphs {
		glyph := &glyphs[i].glyph
		positionedGlyphs = append(positionedGlyphs, PositionedGlyph{
			glyphTs: path.TransformFromTranslate(x+glyph.X, glyph.Y),
			// Will be set later.
			clusterTs: path.DefaultTransform(),
			// Will be set later.
			spanTs:     path.DefaultTransform(),
			unitsPerEm: font.unitsPerEm,
			fontSize:   fontSize,
			Font:       font.key,
			Text:       glyphs[i].text,
			ID:         GlyphID(glyph.ID),
		})

		x += glyph.Advance
		advance += glyph.Advance
		if glyph.Advance > width {
			width = glyph.Advance
		}
	}

	codepoint, _ := utf8.DecodeRuneInString(text)
	return glyphCluster{
		charIdx:           charIdx,
		spanIdx:           spanIdx,
		codepoint:         codepoint,
		width:             width,
		advance:           advance,
		textLengthSpacing: 0.0,
		ascent:            font.ascentAt(fontSize),
		descent:           font.descentAt(fontSize),
		hasRelativeShift:  false,
		transform:         path.DefaultTransform(),
		pathTransform:     path.DefaultTransform(),
		glyphs:            positionedGlyphs,
		visible:           true,
	}
}

// lineBox is LineBox of read-fonts src/model/metrics/global.rs: the
// ascender, the descender and the line gap from one table, in font units.
// The ascender is above the baseline and the descender below it, whatever
// sign a font stores them with.
type lineBox struct {
	ascender  f48Dot16
	descender f48Dot16
	lineGap   f48Dot16
}

// f48Dot16 is F48Dot16 of font-types src/fixed.rs: a number in the 48.16
// fixed-point format, an int64 with 16 bits of fraction. read-fonts keeps
// each metric of a font in it, with the delta of MVAR added, and usvg
// converts it to a float32 only when it reads it (D100).
type f48Dot16 int64

// f48Dot16FromI32 is F48Dot16::from_i32 of font-types.
func f48Dot16FromI32(i int32) f48Dot16 { return f48Dot16(int64(i) << 16) }

// toF32 is F48Dot16::to_f32 of font-types.
func (f f48Dot16) toF32() float32 { return float32(float64(f) * (1.0 / 65536)) }

// abs is F48Dot16::abs of font-types, which wraps at the smallest value.
func (f f48Dot16) abs() f48Dot16 {
	if f < 0 {
		return -f
	}
	return f
}

// hasNonzeroExtent is LineBox::has_nonzero_extent of read-fonts. It reports
// whether either end of the line is away from the baseline.
func (l lineBox) hasNonzeroExtent() bool {
	return l.ascender != 0 || l.descender != 0
}

// newLineBox is line_box of read-fonts src/model/metrics/global.rs. It
// returns a line with its ascender above the baseline and its descender
// below it.
func newLineBox(ascender, descender, lineGap f48Dot16) lineBox {
	return lineBox{
		ascender:  ascender.abs(),
		descender: -descender.abs(),
		lineGap:   lineGap,
	}
}

// abs32 is f32::abs.
func abs32(x float32) float32 {
	return math.Float32frombits(math.Float32bits(x) &^ (1 << 31))
}

// fontMetrics is Metrics of read-fonts src/model/metrics/global.rs, which
// usvg reads with font.metrics(), with the fields that usvg reads. A nil
// field is None.
type fontMetrics struct {
	rawUnitsPerEm  uint16
	hheaLine       *lineBox
	typoLine       *lineBox
	useTypoMetrics bool
	winLine        *lineBox
	xHeight        *f48Dot16
}

// decorationMetrics is Decoration of read-fonts
// src/model/metrics/style.rs: the position and the thickness of an
// underline or a strikethrough, in font units.
type decorationMetrics struct {
	position  f48Dot16
	thickness f48Dot16
}

// styleMetrics is StyleMetrics of read-fonts src/model/metrics/style.rs,
// which usvg reads with font.style_metrics(), with the fields that usvg
// reads. A nil field is None. Of a script, usvg reads only the vertical
// offset.
type styleMetrics struct {
	subscriptYOffset   *f48Dot16
	superscriptYOffset *f48Dot16
	underline          *decorationMetrics
	strikeThrough      *decorationMetrics
}

// The minimum sizes of the tables that read-fonts reads, below which it
// fails to read a table.
const (
	headMinSize = 54
	hheaMinSize = 36
	postMinSize = 32
)

// os2MinSize is the size of the OS/2 table for its version, below which
// read-fonts fails to read it.
func os2MinSize(version uint16) int {
	switch version {
	case 0:
		return 78
	case 1:
		return 86
	case 2, 3, 4:
		return 96
	}
	return 100
}

// readOS2 returns the OS/2 table of face, or nil when the face has none or
// read-fonts cannot read it.
func readOS2(face *parsedFace) []byte {
	os2 := face.rawTable("OS/2")
	if len(os2) < 2 || len(os2) < os2MinSize(binary.BigEndian.Uint16(os2)) {
		return nil
	}
	return os2
}

// readMVAR returns the MVAR table of face, or false when it has none.
func readMVAR(face *parsedFace) (tables.MVAR, bool) {
	raw := face.rawTable("MVAR")
	if raw == nil {
		return tables.MVAR{}, false
	}
	mvar, _, err := tables.ParseMVAR(raw)
	return mvar, err == nil
}

// mvarMetricDelta is MvarInstance::get of read-fonts src/tables/mvar.rs,
// with unwrap_or_default. It returns the delta of the metric tag at coords,
// unrounded, or 0 for a metric that the font does not vary (D100).
//
// Port: MvarInstance::get finds the record with binary_search_by of the
// Rust standard library. The port follows that search, so that it finds
// the same record in a table whose records are not sorted.
func mvarMetricDelta(mvar tables.MVAR, tag string, coords []tables.Coord) f48Dot16 {
	t := ot.MustNewTag(tag)
	records := mvar.ValueRecords
	size := len(records)
	if size == 0 {
		return 0
	}
	base := 0
	for size > 1 {
		half := size / 2
		if mid := base + half; records[mid].ValueTag <= t {
			base = mid
		}
		size -= half
	}
	if records[base].ValueTag != t {
		return 0
	}
	return itemVariationDelta(mvar.ItemVariationStore, records[base].Index, coords)
}

// itemVariationDelta is ItemVariationStore::compute_delta of read-fonts
// src/tables/variations.rs, with unwrap_or_default. It adds the product of
// each delta and the scalar of its region in the 48.16 format, and does not
// round the sum (D100). An index or a region that is not in the store gives
// 0, where read-fonts gives None.
//
// Port: tables.ItemVarStore.GetDelta computes the same sum, but returns it
// as a float32, which loses bits that read-fonts keeps.
func itemVariationDelta(store tables.ItemVarStore, index tables.VariationStoreIndex, coords []tables.Coord) f48Dot16 {
	const noVariationIndex = 0xFFFF
	if len(coords) == 0 || index.DeltaSetOuter == noVariationIndex && index.DeltaSetInner == noVariationIndex {
		return 0
	}
	if int(index.DeltaSetOuter) >= len(store.ItemVariationDatas) {
		return 0
	}
	data := store.ItemVariationDatas[index.DeltaSetOuter]
	if int(index.DeltaSetInner) >= len(data.DeltaSets) {
		return 0
	}
	deltaSet := data.DeltaSets[index.DeltaSetInner]
	regions := store.VariationRegionList.VariationRegions
	var accum f48Dot16
	for i, regionIndex := range data.RegionIndexes {
		if i >= len(deltaSet) {
			break
		}
		if int(regionIndex) >= len(regions) {
			return 0
		}
		if deltaSet[i] == 0 {
			continue
		}
		accum += f48Dot16(int64(regions[regionIndex].EvaluateFixed(coords)) * int64(deltaSet[i]))
	}
	return accum
}

// metricDeltas returns the function metric of read-fonts
// src/model/metrics.rs: a design-unit metric with the delta of its location
// added in the 48.16 format (D100). At the default location, MVAR is not
// read.
func metricDeltas(face *parsedFace, coords []tables.Coord) func(value int32, tag string) f48Dot16 {
	if !allZero(coords) {
		if mvar, ok := readMVAR(face); ok {
			return func(value int32, tag string) f48Dot16 {
				return f48Dot16FromI32(value) + mvarMetricDelta(mvar, tag, coords)
			}
		}
	}
	return func(value int32, _ string) f48Dot16 { return f48Dot16FromI32(value) }
}

// newFontMetrics is Metrics::from_sfnt of read-fonts
// src/model/metrics/global.rs. coords is the location of the face in its
// normalized variation space.
func newFontMetrics(face *parsedFace, coords []tables.Coord) fontMetrics {
	metric := metricDeltas(face, coords)
	i16 := func(b []byte, off int) int32 {
		return int32(int16(binary.BigEndian.Uint16(b[off:])))
	}
	u16 := func(b []byte, off int) int32 {
		return int32(binary.BigEndian.Uint16(b[off:]))
	}

	var metrics fontMetrics
	if head := face.rawTable("head"); len(head) >= headMinSize {
		metrics.rawUnitsPerEm = binary.BigEndian.Uint16(head[18:])
	}
	if hhea := face.rawTable("hhea"); len(hhea) >= hheaMinSize {
		// `MVAR` names one horizontal ascender, descender and line gap
		// between them, so the same delta applies to whichever of these
		// two sets a caller goes on to believe.
		l := newLineBox(
			metric(i16(hhea, 4), "hasc"),
			metric(i16(hhea, 6), "hdsc"),
			metric(i16(hhea, 8), "hlgp"),
		)
		metrics.hheaLine = &l
	}
	if os2 := readOS2(face); os2 != nil {
		typo := newLineBox(
			metric(i16(os2, 68), "hasc"),
			metric(i16(os2, 70), "hdsc"),
			metric(i16(os2, 72), "hlgp"),
		)
		metrics.typoLine = &typo
		metrics.winLine = &lineBox{
			ascender:  metric(u16(os2, 74), "hcla"),
			descender: -metric(u16(os2, 76), "hcld"),
		}
		const useTypoMetrics = 1 << 7
		metrics.useTypoMetrics = binary.BigEndian.Uint16(os2[62:])&useTypoMetrics != 0
		if binary.BigEndian.Uint16(os2) >= 2 {
			xHeight := metric(i16(os2, 86), "xhgt")
			metrics.xHeight = &xHeight
		}
	}
	return metrics
}

// hLine is Metrics::h_line of read-fonts src/model/metrics/global.rs. It
// returns the ascender, descender and gap for horizontal text.
//
// The line is the first of these that applies:
//
//  1. The typographic line, if `OS/2` sets `USE_TYPO_METRICS`.
//  2. The `hhea` line, if either end is nonzero.
//  3. The typographic line, if either end is nonzero.
//  4. The `OS/2` clipping line, with no gap.
//
// It returns false if the font has no line metrics.
func (m *fontMetrics) hLine() (lineBox, bool) {
	switch {
	case m.typoLine != nil && m.useTypoMetrics:
		return *m.typoLine, true
	case m.hheaLine != nil && m.hheaLine.hasNonzeroExtent():
		return *m.hheaLine, true
	case m.typoLine != nil && m.typoLine.hasNonzeroExtent():
		return *m.typoLine, true
	case m.winLine != nil:
		// The clipping line has no gap between one line and the next, so
		// there is none to report.
		return lineBox{ascender: m.winLine.ascender, descender: m.winLine.descender}, true
	case m.hheaLine != nil:
		return *m.hheaLine, true
	}
	return lineBox{}, false
}

// newStyleMetrics is StyleMetrics::from_sfnt of read-fonts
// src/model/metrics/style.rs. coords is the location of the face in its
// normalized variation space.
func newStyleMetrics(face *parsedFace, coords []tables.Coord) styleMetrics {
	metric := metricDeltas(face, coords)
	i16 := func(b []byte, off int) int32 {
		return int32(int16(binary.BigEndian.Uint16(b[off:])))
	}

	var metrics styleMetrics
	if os2 := readOS2(face); os2 != nil {
		subscript := metric(i16(os2, 16), "sbyo")
		metrics.subscriptYOffset = &subscript
		superscript := metric(i16(os2, 24), "spyo")
		metrics.superscriptYOffset = &superscript
		metrics.strikeThrough = &decorationMetrics{
			position:  metric(i16(os2, 28), "stro"),
			thickness: metric(i16(os2, 26), "strs"),
		}
	}
	if post := face.rawTable("post"); len(post) >= postMinSize {
		metrics.underline = &decorationMetrics{
			position:  metric(i16(post, 8), "undo"),
			thickness: metric(i16(post, 10), "unds"),
		}
	}
	return metrics
}

// allZero reports whether coords is empty or holds only zeros: the default
// location, where read-fonts reads no MVAR.
func allZero(coords []tables.Coord) bool {
	for _, c := range coords {
		if c != 0 {
			return false
		}
	}
	return true
}

// toGoTextVariations converts variations to the variations of go-text.
func toGoTextVariations(variations []FontVariation) []font.Variation {
	vs := make([]font.Variation, len(variations))
	for i, v := range variations {
		vs[i] = font.Variation{Tag: ot.NewTag(v.Tag[0], v.Tag[1], v.Tag[2], v.Tag[3]), Value: v.Value}
	}
	return vs
}

// resolveFont is resolve_font in usvg src/text/layout.rs.
//
// Port: font.metrics() becomes newFontMetrics, and font.style_metrics()
// becomes newStyleMetrics, at the coordinates of the face of the instance.
func resolveFont(key FontKey, variations []FontVariation, resolver FontResolver, fonts *fontCache) (*resolvedFont, bool) {
	l, ok := fonts.load(key, resolver)
	if !ok {
		return nil, false
	}
	face := l.instance(variations).face
	metrics := newFontMetrics(l.pf, face.Coords())

	// Reject fonts with an out-of-range unitsPerEm, like `ttf-parser` did.
	if metrics.rawUnitsPerEm < 16 || metrics.rawUnitsPerEm > 16384 {
		return nil, false
	}
	unitsPerEm := metrics.rawUnitsPerEm

	line, ok := metrics.hLine()
	if !ok {
		// unwrap_or_default
		line = lineBox{}
	}
	ascent := line.ascender.toF32()
	descent := line.descender.toF32()

	var xHeight uint16
	if metrics.xHeight != nil && metrics.xHeight.toF32() > 0.0 {
		if v := wide.TruncI32(round32(metrics.xHeight.toF32())); v >= 0 && v <= math.MaxUint16 {
			xHeight = uint16(v)
		}
	}
	if xHeight == 0 {
		// If not set - fallback to height * 45%.
		// 45% is what Firefox uses.
		v := wide.TruncI32(round32((ascent - descent) * 0.45))
		if v <= 0 || v > math.MaxUint16 {
			return nil, false
		}
		xHeight = uint16(v)
	}

	style := newStyleMetrics(l.pf, face.Coords())

	var lineThroughPosition int16
	if style.strikeThrough != nil {
		lineThroughPosition = asI16(round32(style.strikeThrough.position.toF32()))
	} else {
		lineThroughPosition = int16(xHeight) / 2
	}

	var underlinePosition int16
	var underlineThickness uint16
	if style.underline != nil {
		thickness := wide.TruncI32(round32(style.underline.thickness.toF32()))
		if thickness > 0 && thickness <= math.MaxUint16 {
			underlineThickness = uint16(thickness)
		} else {
			underlineThickness = unitsPerEm / 12
		}

		underlinePosition = asI16(round32(style.underline.position.toF32()))
	} else {
		underlinePosition = -int16(unitsPerEm) / 9
		underlineThickness = unitsPerEm / 12
	}

	// The defaults from CSS Inline 3: one fifth of the font size for `sub`, one third for `super`.
	var subscriptOffset int16
	if style.subscriptYOffset != nil {
		subscriptOffset = asI16(round32(style.subscriptYOffset.toF32()))
	} else {
		subscriptOffset = asI16(round32(float32(unitsPerEm) / 5.0))
	}
	var superscriptOffset int16
	if style.superscriptYOffset != nil {
		superscriptOffset = asI16(round32(style.superscriptYOffset.toF32()))
	} else {
		superscriptOffset = asI16(round32(float32(unitsPerEm) / 3.0))
	}

	return &resolvedFont{
		key:                 key,
		unitsPerEm:          unitsPerEm,
		ascent:              asI16(round32(ascent)),
		descent:             asI16(round32(descent)),
		xHeight:             xHeight,
		underlinePosition:   underlinePosition,
		underlineThickness:  underlineThickness,
		lineThroughPosition: lineThroughPosition,
		subscriptOffset:     subscriptOffset,
		superscriptOffset:   superscriptOffset,
	}, true
}

// asI16 is the Rust cast "x as i16" of an f32: it truncates and saturates,
// and NaN gives 0.
func asI16(x float32) int16 {
	switch {
	case x != x:
		return 0
	case x <= math.MinInt16:
		return math.MinInt16
	case x >= math.MaxInt16:
		return math.MaxInt16
	}
	return int16(x)
}

// scriptSupportsLetterSpacing is script_supports_letter_spacing in usvg
// src/text/layout.rs. It checks that selected script supports letter
// spacing.
//
// [In the CSS spec](https://www.w3.org/TR/css-text-3/#cursive-tracking).
//
// The list itself is from: https://github.com/harfbuzz/harfbuzz/issues/64
//
// Port: unicode_script::Script becomes the script of the package language
// of go-text.
func scriptSupportsLetterSpacing(script language.Script) bool {
	switch script {
	case language.Arabic,
		language.Syriac,
		language.Nko,
		language.Manichaean,
		language.Psalter_Pahlavi,
		language.Mandaic,
		language.Mongolian,
		language.Phags_Pa,
		language.Devanagari,
		language.Bengali,
		language.Gurmukhi,
		language.Modi,
		language.Sharada,
		language.Syloti_Nagri,
		language.Tirhuta,
		language.Ogham:
		return false
	}
	return true
}

// resolvedFont is ResolvedFont in usvg src/text/layout.rs.
//
//nolint:dupword // the comments of upstream
type resolvedFont struct {
	key FontKey

	unitsPerEm uint16

	// All values below are in font units.
	ascent  int16
	descent int16
	xHeight uint16

	underlinePosition  int16
	underlineThickness uint16

	// line-through thickness should be the the same as underline thickness
	// according to the TrueType spec:
	// https://docs.microsoft.com/en-us/typography/opentype/spec/os2#ystrikeoutsize
	lineThroughPosition int16

	subscriptOffset   int16
	superscriptOffset int16
}

// isWordSeparatorCharacters is is_word_separator_characters in usvg
// src/text/layout.rs. It checks that the selected character is a word
// separator.
//
// According to: https://www.w3.org/TR/css-text-3/#word-separator
func isWordSeparatorCharacters(c rune) bool {
	switch c {
	case 0x0020, 0x00A0, 0x1361, 0x010100, 0x010101, 0x01039F, 0x01091F:
		return true
	}
	return false
}

// scale is ResolvedFont::scale in usvg src/text/layout.rs.
func (f *resolvedFont) scale(fontSize float32) float32 {
	return fontSize / float32(f.unitsPerEm)
}

// ascentAt is ResolvedFont::ascent in usvg src/text/layout.rs. It takes
// another name, because the field ascent has that name.
func (f *resolvedFont) ascentAt(fontSize float32) float32 {
	return float32(float32(f.ascent) * f.scale(fontSize))
}

// descentAt is ResolvedFont::descent in usvg src/text/layout.rs.
func (f *resolvedFont) descentAt(fontSize float32) float32 {
	return float32(float32(f.descent) * f.scale(fontSize))
}

// height is ResolvedFont::height in usvg src/text/layout.rs.
func (f *resolvedFont) height(fontSize float32) float32 {
	return f.ascentAt(fontSize) - f.descentAt(fontSize)
}

// xHeightAt is ResolvedFont::x_height in usvg src/text/layout.rs.
func (f *resolvedFont) xHeightAt(fontSize float32) float32 {
	return float32(float32(f.xHeight) * f.scale(fontSize))
}

// underlinePositionAt is ResolvedFont::underline_position in usvg
// src/text/layout.rs.
func (f *resolvedFont) underlinePositionAt(fontSize float32) float32 {
	return float32(float32(f.underlinePosition) * f.scale(fontSize))
}

// underlineThicknessAt is ResolvedFont::underline_thickness in usvg
// src/text/layout.rs.
func (f *resolvedFont) underlineThicknessAt(fontSize float32) float32 {
	return float32(float32(f.underlineThickness) * f.scale(fontSize))
}

// lineThroughPositionAt is ResolvedFont::line_through_position in usvg
// src/text/layout.rs.
func (f *resolvedFont) lineThroughPositionAt(fontSize float32) float32 {
	return float32(float32(f.lineThroughPosition) * f.scale(fontSize))
}

// subscriptOffsetAt is ResolvedFont::subscript_offset in usvg
// src/text/layout.rs.
func (f *resolvedFont) subscriptOffsetAt(fontSize float32) float32 {
	return float32(float32(f.subscriptOffset) * f.scale(fontSize))
}

// superscriptOffsetAt is ResolvedFont::superscript_offset in usvg
// src/text/layout.rs.
func (f *resolvedFont) superscriptOffsetAt(fontSize float32) float32 {
	return float32(float32(f.superscriptOffset) * f.scale(fontSize))
}

// dominantBaselineShift is ResolvedFont::dominant_baseline_shift in usvg
// src/text/layout.rs.
func (f *resolvedFont) dominantBaselineShift(baseline DominantBaseline, fontSize float32) float32 {
	var alignment AlignmentBaseline
	switch baseline {
	case DominantBaselineAuto:
		alignment = AlignmentBaselineAuto
	case DominantBaselineUseScript:
		alignment = AlignmentBaselineAuto // unsupported
	case DominantBaselineNoChange:
		alignment = AlignmentBaselineAuto // already resolved
	case DominantBaselineResetSize:
		alignment = AlignmentBaselineAuto // unsupported
	case DominantBaselineIdeographic:
		alignment = AlignmentBaselineIdeographic
	case DominantBaselineAlphabetic:
		alignment = AlignmentBaselineAlphabetic
	case DominantBaselineHanging:
		alignment = AlignmentBaselineHanging
	case DominantBaselineMathematical:
		alignment = AlignmentBaselineMathematical
	case DominantBaselineCentral:
		alignment = AlignmentBaselineCentral
	case DominantBaselineMiddle:
		alignment = AlignmentBaselineMiddle
	case DominantBaselineTextAfterEdge:
		alignment = AlignmentBaselineTextAfterEdge
	case DominantBaselineTextBeforeEdge:
		alignment = AlignmentBaselineTextBeforeEdge
	}

	return f.alignmentBaselineShift(alignment, fontSize)
}

// alignmentBaselineShift is ResolvedFont::alignment_baseline_shift in usvg
// src/text/layout.rs.
//
// The `alignment-baseline` property is a mess.
//
// The SVG 1.1 spec (https://www.w3.org/TR/SVG11/text.html#BaselineAlignmentProperties)
// goes on and on about what this property suppose to do, but doesn't actually explain
// how it should be implemented. It's just a very verbose overview.
//
// As of Nov 2022, only Chrome and Safari support `alignment-baseline`. Firefox isn't.
// Same goes for basically every SVG library in existence.
// Meaning we have no idea how exactly it should be implemented.
//
// And even Chrome and Safari cannot agree on how to handle `baseline`, `after-edge`,
// `text-after-edge` and `ideographic` variants. Producing vastly different output.
//
// As per spec, a proper implementation should get baseline values from the font itself,
// using `BASE` and `bsln` TrueType tables. If those tables are not present,
// we have to synthesize them (https://drafts.csswg.org/css-inline/#baseline-synthesis-fonts).
// And in the worst case scenario simply fallback to hardcoded values.
//
// Also, most fonts do not provide `BASE` and `bsln` tables to begin with.
//
// Again, as of Nov 2022, Chrome does only the latter:
// https://github.com/chromium/chromium/blob/main/third_party/blink/renderer/platform/fonts/font_metrics.cc#L153
//
// Since baseline TrueType tables parsing and baseline synthesis are pretty hard,
// we do what Chrome does - use hardcoded values. And it seems like Safari does the same.
//
// But that's not all! SVG 2 and CSS Inline Layout 3 did a baseline handling overhaul,
// and it's far more complex now. Not sure if anyone actually supports it.
func (f *resolvedFont) alignmentBaselineShift(alignment AlignmentBaseline, fontSize float32) float32 {
	switch alignment {
	case AlignmentBaselineAuto:
		return 0.0
	case AlignmentBaselineBaseline:
		return 0.0
	case AlignmentBaselineBeforeEdge, AlignmentBaselineTextBeforeEdge:
		return f.ascentAt(fontSize)
	case AlignmentBaselineMiddle:
		return f.xHeightAt(fontSize) * 0.5
	case AlignmentBaselineCentral:
		return f.ascentAt(fontSize) - float32(f.height(fontSize)*0.5)
	case AlignmentBaselineAfterEdge, AlignmentBaselineTextAfterEdge:
		return f.descentAt(fontSize)
	case AlignmentBaselineIdeographic:
		return f.descentAt(fontSize)
	case AlignmentBaselineAlphabetic:
		return 0.0
	case AlignmentBaselineHanging:
		return f.ascentAt(fontSize) * 0.8
	case AlignmentBaselineMathematical:
		return f.ascentAt(fontSize) * 0.5
	}
	return 0.0
}

// fontsCache is FontsCache in usvg src/text/layout.rs.
//
// Port: Go keys the map with Font.key, because a Font holds slices.
type fontsCache map[string]*resolvedFont

// key returns a text that is equal for two fonts when the derived Eq of Font
// in usvg src/tree/text.rs is true, so that it keys a map as the derived
// Hash does.
func (f *Font) key() string {
	var b strings.Builder
	for _, family := range f.families {
		fmt.Fprintf(&b, "%d:%q,", family.Kind, family.Name)
	}
	fmt.Fprintf(&b, "|%d|%d|%d|", f.style, f.stretch, f.weight)
	for _, v := range f.variations {
		fmt.Fprintf(&b, "%q=%08x,", v.Tag[:], math.Float32bits(v.Value))
	}
	return b.String()
}
