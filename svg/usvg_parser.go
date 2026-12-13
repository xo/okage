// Copyright 2018 the Resvg Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package svg

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
	"unicode/utf8"

	"github.com/xo/okage"
	"github.com/xo/okage/roxmltree"
)

// This file ports usvg src/parser/mod.rs, without the items of the feature
// text.
//
// Port: the enum Error becomes the sentinel errors ErrSVG* of the root
// package (D21). The case SvgzFeatureNotEnabled has no port, because okage
// always reads SVGZ data with compress/gzip (D7). The case
// ParsingFailed(roxmltree::Error) wraps okage.ErrSVGParsingFailed with the
// error of the XML parser. The impl From<roxmltree::Error> for Error is the
// function parsingFailed, and the impl Display for Error is the message of
// each sentinel error.

// parsingFailed is the impl From<roxmltree::Error> for Error in usvg
// src/parser/mod.rs. It wraps okage.ErrSVGParsingFailed with err.
func parsingFailed(err error) error {
	return fmt.Errorf("%w: %w", okage.ErrSVGParsingFailed, err)
}

// logNone is OptionLog::log_none for Option<T> in usvg src/parser/mod.rs. It
// calls f when ok is false, and returns v and ok as they are.
func logNone[T any](v T, ok bool, f func()) (T, bool) {
	if !ok {
		f()
	}
	return v, ok
}

// FromData is Tree::from_data in usvg src/parser/mod.rs. It parses `Tree`
// from an SVG data.
//
// Can contain an SVG string or a gzip compressed data.
func FromData(data []byte, opts ...Option) (*Tree, error) {
	return fromData(data, newOptions(opts...))
}

// fromData is FromData with the options already made.
func fromData(data []byte, opt *options) (*Tree, error) {
	if bytes.HasPrefix(data, []byte{0x1f, 0x8b}) {
		decoded, err := DecompressSVGZ(data)
		if err != nil {
			return nil, err
		}
		if !utf8.Valid(decoded) {
			return nil, okage.ErrSVGNotAnUTF8Str
		}
		return fromStr(string(decoded), opt)
	}
	if !utf8.Valid(data) {
		return nil, okage.ErrSVGNotAnUTF8Str
	}
	return fromStr(string(data), opt)
}

// FromDataNested is Tree::from_data_nested in usvg src/parser/mod.rs.
//
// Similar to the `from_data` method, except that it ignores all `image` elements linking to
// external files, as required by the SVG specification when SVG files are loaded
// for `<image href="..." />` tags.
func FromDataNested(data []byte, opts ...Option) (*Tree, error) {
	return fromDataNested(data, newOptions(opts...))
}

// fromDataNested is FromDataNested with the options already made.
func fromDataNested(data []byte, opt *options) (*Tree, error) {
	nestedOpt := defaultOptions()
	nestedOpt.resourcesDir = ""
	nestedOpt.dpi = opt.dpi
	nestedOpt.fontSize = opt.fontSize
	nestedOpt.languages = opt.languages
	nestedOpt.shapeRendering = opt.shapeRendering
	nestedOpt.textRendering = opt.textRendering
	nestedOpt.imageRendering = opt.imageRendering
	nestedOpt.defaultSize = opt.defaultSize
	nestedOpt.imageHrefResolver = ImageHrefResolver{
		ResolveData: opt.imageHrefResolver.ResolveData,
		// External images should be ignored.
		ResolveString: func(string) (ImageKind, bool) { return nil, false },
	}
	// Port: the logger is not a field of upstream. The nested tree logs to
	// the same logger (D20).
	nestedOpt.logger = opt.logger
	// In the referenced SVG, we start with the unmodified user-provided
	// fontdb, not the one from the cache.
	nestedOpt.fontdb = opt.fontdb
	// Can't clone the resolver, so we create a new one that forwards to it.
	//
	// Port: a Go FontResolver holds functions, which a copy shares.
	nestedOpt.fontResolver = opt.fontResolver
	nestedOpt.maxDepth = opt.maxDepth

	return fromData(data, &nestedOpt)
}

// FromStr is Tree::from_str in usvg src/parser/mod.rs. It parses `Tree` from
// an SVG string.
func FromStr(text string, opts ...Option) (*Tree, error) {
	return fromStr(text, newOptions(opts...))
}

// fromStr is FromStr with the options already made.
//
// Port: Rust has a &str, which is always UTF-8. A Go string can hold other
// bytes, and the XML parser reads a byte of invalid UTF-8 as U+FFFD.
func fromStr(text string, opt *options) (*Tree, error) {
	xmlOpt := roxmltree.DefaultParsingOptions()
	xmlOpt.AllowDTD = true

	// The XML document is no longer needed once `svgtree` is built, so drop it
	// before the conversion to lower the peak memory usage.
	//
	// Port: Go has no block that drops a value. The garbage collector frees
	// the XML document once no live variable holds it, which is after
	// parseTree returns.
	xml, err := roxmltree.ParseWithOptions(text, xmlOpt)
	if err != nil {
		return nil, parsingFailed(err)
	}
	doc, err := parseTree(xml, opt.styleSheet, opt.maxDepth, opt)
	if err != nil {
		return nil, parsingFailed(err)
	}

	return convertDoc(doc, opt)
}

// FromXMLTree is Tree::from_xmltree in usvg src/parser/mod.rs. It parses
// `Tree` from `roxmltree::Document`.
//
// A program makes the document with roxmltree.Parse, or from the tree of
// another parser with roxmltree.Builder, without XML text (D58).
// FromXMLNode parses an svg element inside a larger document.
func FromXMLTree(doc *roxmltree.Document, opts ...Option) (*Tree, error) {
	return fromXMLTree(doc, newOptions(opts...))
}

// fromXMLTree is FromXMLTree with the options already made.
func fromXMLTree(doc *roxmltree.Document, opt *options) (*Tree, error) {
	svgDoc, err := parseTree(doc, opt.styleSheet, opt.maxDepth, opt)
	if err != nil {
		return nil, parsingFailed(err)
	}
	return convertDoc(svgDoc, opt)
}

// TODO: The limit applies to each decompression separately. A nested SVGZ image in a `data:` URL
// gets its own limit while its parent's decompressed data is still alive, so the total can grow
// with the nesting depth. A budget shared by the whole document would bound it.
//
// svgzDecompressionLimit is SVGZ_DECOMPRESSION_LIMIT in usvg
// src/parser/mod.rs.
const svgzDecompressionLimit uint64 = 1024 * 1024 * 1024

// DecompressSVGZ is decompress_svgz in usvg src/parser/mod.rs. It
// decompresses an SVGZ file.
//
// Port: compress/gzip takes the place of the crate flate2 (D7). Like the
// GzDecoder of flate2, it reads only the first member of the gzip data.
func DecompressSVGZ(data []byte) ([]byte, error) {
	return decompressSvgzWithLimit(data, svgzDecompressionLimit)
}

// decompressSvgzWithLimit is decompress_svgz_with_limit in usvg
// src/parser/mod.rs.
func decompressSvgzWithLimit(data []byte, limit uint64) ([]byte, error) {
	decoder, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, okage.ErrSVGMalformedGZip
	}
	decoder.Multistream(false)
	decoded := bytes.NewBuffer(make([]byte, 0, len(data)*2))
	if _, err := io.Copy(decoded, io.LimitReader(decoder, int64(limit+1))); err != nil {
		return nil, okage.ErrSVGMalformedGZip
	}

	if uint64(decoded.Len()) > limit {
		return nil, okage.ErrSVGSvgzDecompressionLimitReached
	}

	return decoded.Bytes(), nil
}
