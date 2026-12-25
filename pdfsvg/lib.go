// Copyright 2024 The krilla Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package pdfsvg

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
	"strings"
	"unicode/utf8"

	"github.com/xo/okage/path"
	"github.com/xo/okage/pdf"
	"github.com/xo/okage/roxmltree"
	"github.com/xo/okage/svg"
)

// This file ports krilla-svg src/lib.rs. The documentation of the crate is
// the package comment in doc.go.

// svgSettings is SvgSettings in krilla-svg src/lib.rs. The options
// WithEmbedText, WithFilterDPI and WithFilterMaxSize set its fields (D20).
//
// Settings that should be applied when converting a SVG.
type svgSettings struct {
	// embedText is whether text should be embedded as properly selectable
	// text. Otherwise, it will be drawn as outlined paths instead.
	embedText bool
	// filter holds the settings for filters, which are rasterized because
	// they cannot be represented natively in PDF.
	filter filterSettings
}

// defaultSVGSettings is the impl Default for SvgSettings in krilla-svg
// src/lib.rs.
func defaultSVGSettings() svgSettings {
	return svgSettings{
		embedText: true,
		filter:    defaultFilterSettings(),
	}
}

// filterSettings is FilterSettings in krilla-svg src/lib.rs.
//
// Settings that control how filters are rasterized.
type filterSettings struct {
	// dpi is the resolution in dots per inch at which filters are
	// rasterized. Higher values mean better quality, but also bigger file
	// sizes.
	dpi float32
	// maxSize is the maximum width and height in pixels of a rasterized
	// filter. If a filter would exceed it at the requested resolution, its
	// resolution is lowered accordingly. 0 is None of upstream, and means
	// that there is no limit.
	maxSize uint32
}

// defaultFilterSettings is the impl Default for FilterSettings in krilla-svg
// src/lib.rs.
func defaultFilterSettings() filterSettings {
	return filterSettings{
		dpi:     72.0,
		maxSize: 5000,
	}
}

// Option is an option of Draw. Each option sets a field of SvgSettings of
// krilla-svg (D20).
type Option func(*svgSettings)

// WithEmbedText is the field embed_text of SvgSettings in krilla-svg
// src/lib.rs. The default is true.
//
// Whether text should be embedded as properly selectable text. Otherwise,
// it will be drawn as outlined paths instead.
func WithEmbedText(embed bool) Option {
	return func(s *svgSettings) {
		s.embedText = embed
	}
}

// WithFilterDPI is the field dpi of FilterSettings in krilla-svg src/lib.rs.
// The default is 72, which gives one pixel for each unit of the page. The
// raster fallback of a group that PDF cannot express takes the same
// resolution (D62).
//
// The resolution in dots per inch at which filters are rasterized. Higher
// values mean better quality, but also bigger file sizes.
func WithFilterDPI(dpi float32) Option {
	return func(s *svgSettings) {
		s.filter.dpi = dpi
	}
}

// WithFilterMaxSize is the field max_size of FilterSettings in krilla-svg
// src/lib.rs. The default is 5000. A size of 0 is None of upstream, and
// removes the limit. Keep a limit for a file that you do not trust, because
// a small file can then ask for a very large image.
//
// The maximum width and height in pixels of a rasterized filter. If a filter
// would exceed it at the requested resolution, its resolution is lowered
// accordingly.
func WithFilterMaxSize(pixels uint32) Option {
	return func(s *svgSettings) {
		s.filter.maxSize = pixels
	}
}

// Draw is SurfaceExt::draw_svg in krilla-svg src/lib.rs. It returns false
// where upstream returns None. Upstream always returns Some, and so does
// Draw, except for a tree whose size gives no rectangle, where upstream
// panics.
//
// Draw a tree of svg onto a surface with the given size and settings.
func Draw(s *pdf.Surface, tree *svg.Tree, size pdf.Size, opts ...Option) bool {
	settings := defaultSVGSettings()
	for _, opt := range opts {
		opt(&settings)
	}

	// okage: krilla-svg unwraps the rectangle of the tree, and panics for a
	// size that gives none. Draw returns false first (D62).
	r, ok := path.RectFromXYWH(0, 0, tree.Size().Width(), tree.Size().Height())
	if !ok {
		return false
	}

	oldFill := s.GetFill()
	oldStroke := s.GetStroke()
	oldFontPalette := s.GetFontPalette()
	s.SetFontPalette(nil)

	transform := path.TransformFromScale(
		size.Width()/tree.Size().Width(),
		size.Height()/tree.Size().Height(),
	)
	s.PushTransform(transform)
	s.PushClipPath(rectToClipPath(r), pdf.FillRuleNonZero)
	renderTree(tree, settings, s)
	s.Pop()
	s.Pop()

	s.SetFill(oldFill)
	s.SetStroke(oldStroke)
	s.SetFontPalette(oldFontPalette)

	return true
}

// processContext is ProcessContext in krilla-svg src/lib.rs.
type processContext struct {
	fonts         *fonts
	svgSettings   svgSettings
	scratchGlyphs []pdf.Glyph
	scratchText   []byte
}

// newProcessContext is ProcessContext::new in krilla-svg src/lib.rs.
func newProcessContext(tree *svg.Tree, settings svgSettings) *processContext {
	return &processContext{
		fonts:       newFonts(tree),
		svgSettings: settings,
	}
}

// renderTree is render_tree in krilla-svg src/lib.rs.
func renderTree(tree *svg.Tree, settings svgSettings, surface *pdf.Surface) {
	fc := newProcessContext(tree, settings)
	renderRoot(tree.Root(), surface, fc)
}

// renderNodeLib is render_node in krilla-svg src/lib.rs. It takes the suffix
// of its module, because group.rs has a function of the same name (D10).
func renderNodeLib(node svg.Node, tree *svg.Tree, settings svgSettings, surface *pdf.Surface) {
	fc := newProcessContext(tree, settings)
	// okage: the node is drawn alone, so a group is the root of its own
	// blending, as renderRoot says (D62).
	if g, ok := node.(*svg.Group); ok {
		renderRoot(g, surface, fc)
		return
	}
	renderNodeGroup(node, surface, fc)
}

// RenderGlyph is render_svg_glyph in krilla-svg src/lib.rs. It has the type
// pdf.SVGGlyphFunc, and a program gives it to pdf.WithSVGGlyphs. It returns
// false where upstream returns None. Upstream panics where width or height
// is not positive, and RenderGlyph returns false.
//
// Render an SVG glyph from an OpenType font into a surface. You can plug
// this function into pdf.WithSVGGlyphs.
func RenderGlyph(data []byte, contextColor pdf.ColorRGB, glyph pdf.GlyphID, width, height float32, surface *pdf.Surface) bool {
	settings := defaultSVGSettings()

	defaultSize, ok := path.SizeFromWH(width, height)
	if !ok {
		return false
	}

	if bytes.HasPrefix(data, []byte{0x1f, 0x8b}) {
		decoded, err := gunzip(data)
		if err != nil {
			return false
		}
		data = decoded
	}

	if !utf8.Valid(data) {
		return false
	}
	xml := string(data)
	// Incredibly hacky, but hopefully that's enough for SVG glyphs.
	hasViewBox := strings.Contains(xml, "viewBox")
	document, err := roxmltree.Parse(xml)
	if err != nil {
		return false
	}

	// Reparsing every time might be pretty slow in some cases, because Noto
	// Color Emoji for example contains hundreds of glyphs in the same SVG
	// document, meaning that we have to reparse it every time. However,
	// Twitter Color Emoji does have each glyph in a separate SVG document,
	// and since we use COLRv1 for Noto Color Emoji anyway, this is good
	// enough.
	tree, err := svg.FromXMLTree(document,
		svg.WithStyleSheet(fmt.Sprintf("svg { color: rgb(%d, %d, %d) }",
			contextColor.Red(), contextColor.Green(), contextColor.Blue())),
		svg.WithDefaultSize(defaultSize),
		// SVG glyphs can only embed image data, they can't reference
		// external files.
		svg.WithImageHrefResolver(svg.ImageHrefResolver{
			ResolveString: func(string) (svg.ImageKind, bool) { return nil, false },
		}),
	)
	if err != nil {
		return false
	}

	applyScale := defaultSize != tree.Size() && hasViewBox

	// From the specification:
	//
	// The size of the initial viewport for the SVG document is the em
	// square: height and width both equal to head.unitsPerEm. If a viewBox
	// attribute is specified on the <svg> element with width or height
	// values different from the unitsPerEm value, this will have the effect
	// of a scale transformation on the SVG “user” coordinate system.
	if applyScale {
		scale := min(defaultSize.Width()/tree.Size().Width(),
			defaultSize.Height()/tree.Size().Height())
		surface.PushTransform(path.TransformFromScale(scale, scale))
	}

	if node, ok := tree.NodeByID(fmt.Sprintf("glyph%d", uint32(glyph))); ok {
		renderNodeLib(node, tree, settings, surface)
	} else {
		// Twitter Color Emoji SVGs contain the glyph ID on the root element,
		// which isn't saved by usvg. So in this case, we simply draw the
		// whole document.
		renderTree(tree, settings, surface)
	}

	if applyScale {
		surface.Pop()
	}

	return true
}

// gunzip is flate2::read::GzDecoder with read_to_end, which RenderGlyph
// calls for a compressed document. GzDecoder reads one member of a gzip
// file, so the reader does too.
func gunzip(data []byte) ([]byte, error) {
	zr, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("reading the gzip header: %w", err)
	}
	zr.Multistream(false)
	b, err := io.ReadAll(zr)
	if err != nil {
		return nil, fmt.Errorf("decompressing the document: %w", err)
	}
	return b, nil
}
