// Copyright 2026 the Parley Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package parley

import (
	"math"

	"github.com/xo/okage/typesetting/harfbuzz"
)

// This file ports parley_engine src/shape/cluster.rs.

// Char is Char in parley_engine src/shape/cluster.rs.
type Char struct {
	// Ch is the character.
	Ch rune
	// ContributesToShaping reports if the character counts when a font is
	// selected.
	ContributesToShaping bool
}

// CharCluster is CharCluster in parley_engine src/shape/cluster.rs. It is the
// grapheme cluster that a FontSelector selects a font for.
//
// Port: upstream does not count U+FE0E and U+FE0F of an emoji. The one
// caller, usvg, takes each default ignorable character as covered, so the
// count has no effect, and the port does not look for emoji. Upstream also
// keeps the normal forms of the cluster between the calls.
type CharCluster struct {
	chars          []Char
	styleIndex     uint16
	forceNormalize bool
}

// Chars is CharCluster::chars in parley_engine src/shape/cluster.rs.
func (c *CharCluster) Chars() []Char {
	return c.chars
}

// StyleIndex is CharCluster::style_index in parley_engine
// src/shape/cluster.rs. It returns the style of the first character.
func (c *CharCluster) StyleIndex() int {
	return int(c.styleIndex)
}

// Coverage is Coverage in parley_engine src/shape/cluster.rs. It is the
// fraction of the characters of a cluster that a font covers. The counts stop
// at 255.
type Coverage struct {
	// Covered is the number of characters that the font covers.
	Covered uint8
	// Total is the number of characters that count.
	Total uint8
}

// IsComplete is Coverage::is_complete in parley_engine
// src/shape/cluster.rs. It reports if the font covers all characters.
func (c Coverage) IsComplete() bool {
	return c.Covered >= c.Total
}

// Compare is the impl Ord for Coverage in parley_engine
// src/shape/cluster.rs. It orders by the value of the fraction, and 0/0 is
// complete.
func (c Coverage) Compare(o Coverage) int {
	switch a, b := c.IsComplete(), o.IsComplete(); {
	case a && b:
		return 0
	case a:
		return 1
	case b:
		return -1
	}
	return int(c.Covered)*int(o.Total) - int(o.Covered)*int(c.Total)
}

// CalculateCoverage is CharCluster::calculate_coverage in parley_engine
// src/shape/cluster.rs. It returns the best coverage of the characters of the
// cluster, or of its composed or decomposed form. covers reports if the font
// covers a character.
func (c *CharCluster) CalculateCoverage(covers func(rune) bool) Coverage {
	best := coverage(c.chars, covers)
	if best.IsComplete() {
		return best
	}
	try := func(form []Char, ok bool) bool {
		if ok {
			if cov := coverage(form, covers); cov.Compare(best) > 0 {
				best = cov
			}
		}
		return best.IsComplete()
	}
	if c.forceNormalize && try(c.composed()) {
		return best
	}
	if form, ok := c.decomposed(); ok {
		if try(form, true) {
			return best
		}
		if !c.forceNormalize {
			try(c.composed())
		}
	}
	return best
}

// decomposed is CharCluster::decomposed in parley_engine
// src/shape/cluster.rs. It only takes a cluster of one character that
// decomposes into two.
func (c *CharCluster) decomposed() ([]Char, bool) {
	if len(c.chars) != 1 {
		return nil, false
	}
	a, b, ok := harfbuzz.Decompose(c.chars[0].Ch)
	if !ok {
		return nil, false
	}
	return []Char{{a, harfbuzz.NeedsGlyph(a)}, {b, harfbuzz.NeedsGlyph(b)}}, true
}

// composed is CharCluster::composed in parley_engine src/shape/cluster.rs. It
// only takes a cluster of two characters that compose into one.
func (c *CharCluster) composed() ([]Char, bool) {
	if len(c.chars) != 2 {
		return nil, false
	}
	ch, ok := harfbuzz.Compose(c.chars[0].Ch, c.chars[1].Ch)
	if !ok {
		return nil, false
	}
	return []Char{{ch, harfbuzz.NeedsGlyph(ch)}}, true
}

// coverage is Mapper::coverage in parley_engine src/shape/cluster.rs.
//
// Port: upstream counts the total of a normal form over the characters that
// are not control characters. No normal form holds a character where the two
// counts differ.
func coverage(chars []Char, covers func(rune) bool) Coverage {
	var c Coverage
	for _, ch := range chars {
		if !ch.ContributesToShaping {
			continue
		}
		if c.Total < math.MaxUint8 {
			c.Total++
		}
		if c.Covered < math.MaxUint8 && covers(ch.Ch) {
			c.Covered++
		}
	}
	return c
}

// fill is CharCluster::fill in parley_engine src/shape/cluster.rs. It makes c
// the cluster of the characters from start to end.
func (c *CharCluster) fill(a *Analysis, styles []uint16, start, end int) {
	c.chars = c.chars[:0]
	c.styleIndex = styles[start]
	c.forceNormalize = false
	for i := start; i < end; i++ {
		info := &a.info[i]
		c.forceNormalize = c.forceNormalize || info.forceNormalize
		c.chars = append(c.chars, Char{Ch: a.runes[i], ContributesToShaping: info.contributesToShaping})
	}
}
