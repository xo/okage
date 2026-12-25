// Copyright 2026 the Parley Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Package parley is a port of the part of the Rust crate parley_engine
// 0.14.0 that usvg calls, at the commit 030e8f77 of the repository
// linebender/parley. It splits a text into runs, selects a font for each
// grapheme cluster, and shapes each run.
//
// The calls have this order. Analyzer.Analyze finds the properties of each
// character. Shaper.ShapeText splits the text and shapes it into a
// ShapedText. ShapedText.Atoms then gives the smallest parts of a run that
// start and end at a grapheme cluster and at a cluster of the shaper.
//
// typesetting takes the place of the crates under parley_engine (D9): its
// harfbuzz is harfrust, its bidi is the module bidi of parley_engine, its
// segmenter is icu_segmenter, and its language holds the scripts.
//
// The port leaves out what usvg does not use (D123): the shaping of a changed
// line, line breaks, word breaks, inline objects, font metrics, the synthesis
// of fonts, the flags of safe breaks, and the caches of fonts. The caller
// keeps its fonts.
package parley
