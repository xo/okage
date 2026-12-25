// Copyright 2026 the Parley Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package parley

import (
	"github.com/xo/okage/typesetting/bidi"
	"github.com/xo/okage/typesetting/language"
)

// This file ports parley_engine src/itemize.rs. Itemization breaks text into
// parts that the shaper can shape one by one.

// segment is Segment in parley_engine src/itemize.rs. It is a span of text
// inside an Item with one script and one bidi level.
//
// Port: start and end count characters. Upstream also holds the range of
// bytes.
type segment struct {
	start, end int
	// level is the bidi level of the characters.
	level bidi.Level
	// script is the script of the characters.
	//
	// A character without a real script inherits the script of the character
	// before it. Such characters at the start of the text take the script of
	// the first character with a real script.
	script language.Script
}

// Item is Item in parley_engine src/itemize.rs. It is a span of text that is
// shaped with one ShapeOptions.
//
// A grapheme cluster always ends at the end of an item.
type Item struct {
	// CharEnd is the character of the text at which this item ends. It is
	// larger than the end of the item before it.
	CharEnd int
	// Options are the options to shape this item with.
	Options ShapeOptions
}

// itemizer is Itemizer in parley_engine src/itemize.rs. It gives the
// segments of a text.
type itemizer struct {
	analysis *Analysis
	// pos is the end of the last segment.
	pos int
	// script is the script of the last segment.
	script language.Script
}

// itemize is Analysis::itemize in parley_engine src/itemize.rs.
func (a *Analysis) itemize() itemizer {
	first := language.Latin
	for i := range a.info {
		if realScript(a.info[i].script) {
			first = a.info[i].script
			break
		}
	}
	return itemizer{analysis: a, script: first}
}

// next is Itemizer::next in parley_engine src/itemize.rs. It returns the next
// segment, and false at the end of the text.
//
// Port: upstream takes a predicate that splits the text. The shaper only
// splits at the end of an item, which limit gives.
func (z *itemizer) next(limit int) (segment, bool) {
	info := z.analysis.info
	limit = min(limit, len(info))
	if z.pos >= limit {
		return segment{}, false
	}

	start := z.pos
	var level bidi.Level
	i := start
	for ; i < limit; i++ {
		var l bidi.Level
		if len(z.analysis.levels) != 0 {
			l = z.analysis.levels[i]
		}
		script := info[i].script
		if !realScript(script) {
			// This is a very simple heuristic, where if a character does not
			// have a "real script," it inherits the script of the preceding
			// character. UAX 24 paragraph 5.1 says this "works well in many
			// cases", but also suggests performing, e.g., bracket matching.
			script = z.script
		}

		// First iteration of the loop, initialize item properties.
		if i == start {
			level = l
			z.script = script
		}

		if l != level || script != z.script {
			break
		}
	}
	z.pos = i
	return segment{start: start, end: i, level: level, script: z.script}, true
}

// realScript is real_script in parley_engine src/itemize.rs.
func realScript(s language.Script) bool {
	return s != language.Common && s != language.Unknown && s != language.Inherited
}
