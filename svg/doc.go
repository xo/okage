// Copyright 2018 the Resvg Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Package svg is a port of the Rust crates usvg 0.49.0 and resvg 0.49.0, in
// one package (D5).
//
// usvg (micro SVG) parses an SVG file into a tree of strongly typed nodes. It
// resolves the elements, the attributes, the references and the other features
// of SVG, so that the tree holds them in the simplest form. A caller does not
// have to handle most of the complexity of SVG, and can work on the rendering
// only. resvg renders that tree into a Pixmap of the package okage.
//
// The tree types of usvg are exported, because a user reads them, as upstream
// does. Most fields are private, and a method with the name of the Rust getter
// returns each one, such as Group.ID for Group::id.
//
// A Renderer renders SVG data into an *image.RGBA in one call (D36):
//
//	r := svg.New(svg.WithBackground(color.White), svg.WithWidth(800), svg.WithScaleMode(svg.ScaleBestFit))
//	img, err := r.Render(data)
//
// A Renderer loads the fonts of the system and of the home directory on its
// first call, and sets each generic family to the first of its candidates
// that is installed, such as SerifCandidates. It reads no configuration of
// fontconfig. It is safe for concurrent use. The package registers the format
// svg with image.RegisterFormat, so image.Decode reads SVG data after a
// program imports the package.
//
// ShapeText lays out a run of text without SVG data, and gives its advance
// width and the outlines of its glyphs as a path, with the same fonts,
// fallback and shaping as a <text> element (D37).
//
// The functions of the parser, such as FromData, read no font of the system.
// They lay out text with the fonts of a FontResolver, which the caller gives
// with WithFontResolver, as the Resolvers of usvg give it (D9, D118). A
// resolver selects a face for a font and for the fallback of a character,
// and loads the data of a face. A FontDatabase is a resolver. To use the
// fonts of a system with the parser, load the fonts into the database with
// LoadOSFonts, which loads the same fonts as the Renderer, and set the
// generic families:
//
//	db := svg.NewFontDatabase()
//	db.LoadOSFonts()
//	db.SetSansSerifFamily("Noto Sans")
//	tree, err := svg.FromData(data, svg.WithFontResolver(db))
//
// Without WithFontResolver, the parser has no fonts. A text whose families
// match no font of the resolver is not drawn, as in resvg. The database
// reads only the names and the styles of each font file when it loads it,
// and reads the rest of a file when a face of it is used. A glyph of the
// tree names its face with a FontKey, and Tree.Font gives the data of each
// face that a glyph of the tree uses.
//
// A layout of documents, such as the layout of ivy, reads the size of an
// image with ReadDimensions before it parses the whole image. It parses an
// svg element that another parser read with FromXMLTree or FromXMLNode, with
// a document of roxmltree, and WithZeroSize accepts an image of size zero
// (D58):
//
//	dims, err := svg.ReadDimensions(data)
//	tree, err := svg.FromXMLTree(doc, svg.WithZeroSize(true))
package svg
