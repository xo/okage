// Copyright 2026 the Parley Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package parley

import (
	"math"
	"slices"

	"github.com/xo/okage/typesetting/bidi"
	"github.com/xo/okage/typesetting/harfbuzz"
)

// This file ports parley_engine src/glyph.rs, src/shape/shaped_text.rs,
// src/shape/data.rs and src/shape/atom.rs.

// Glyph is Glyph in parley_engine src/glyph.rs. It is a glyph with its offset
// and its advance, scaled by the font size. y grows down.
type Glyph struct {
	ID      uint32
	X, Y    float32
	Advance float32
}

// ShapedCluster is ShapedCluster in parley_engine src/shape/data.rs. It is a
// span of characters and the glyphs that the shaper made from them.
type ShapedCluster struct {
	// Start and End are the range of the characters.
	Start, End int

	glyphStart, glyphEnd int
}

// ShapedRun is ShapedRun in parley_engine src/shape/shaped_text.rs. It is a
// run of characters with one font and one bidi level.
type ShapedRun struct {
	// Font is the font of the run.
	Font FontInstance
	// Level is the bidi level of the run.
	Level bidi.Level
	// Start and End are the range of the characters.
	Start, End int

	clusterStart, clusterEnd int
}

// IsRTL reports if the run is right-to-left.
func (r *ShapedRun) IsRTL() bool {
	return isRTL(r.Level)
}

// ShapedText is ShapedText in parley_engine src/shape/shaped_text.rs. It is
// the result of Shaper.ShapeText.
//
// Port: upstream copies the data of each character. The port reads it from
// the analysis, so the analysis must not change while a ShapedText is in use.
type ShapedText struct {
	analysis      *Analysis
	styles        []uint16
	graphemeStart []bool
	runs          []ShapedRun
	clusters      []ShapedCluster
	glyphs        []Glyph
}

// reset is ShapedText::clear in parley_engine src/shape/shaped_text.rs, and
// it takes the characters of analysis.
func (t *ShapedText) reset(analysis *Analysis, styles []uint16) {
	t.analysis = analysis
	t.styles = styles
	t.graphemeStart = t.graphemeStart[:0]
	for i := range analysis.info {
		t.graphemeStart = append(t.graphemeStart, analysis.info[i].graphemeStart)
	}
	t.runs = t.runs[:0]
	t.clusters = t.clusters[:0]
	t.glyphs = t.glyphs[:0]
}

// Runs is ShapedText::runs in parley_engine src/shape/shaped_text.rs. It
// returns the runs in the order of the text.
func (t *ShapedText) Runs() []ShapedRun {
	return t.runs
}

// StyleIndex returns the style index of the character i.
func (t *ShapedText) StyleIndex(i int) int {
	return int(t.styles[i])
}

// ByteRange is ShapedSlice::text_byte_range in parley_engine
// src/shape/atom.rs. It returns the range of bytes of the characters from
// start to end.
func (t *ShapedText) ByteRange(start, end int) (int, int) {
	return t.analysis.byteAt(start), t.analysis.byteAt(end)
}

// IsBidiResetAtLineEnd is CharacterFlags::is_bidi_reset_at_line_end in
// parley_engine src/shape/data.rs, for all characters from start to end.
func (t *ShapedText) IsBidiResetAtLineEnd(start, end int) bool {
	for i := start; i < end; i++ {
		if !t.analysis.info[i].bidiResetAtLineEnd {
			return false
		}
	}
	return true
}

// Cluster returns the shaped cluster at index i.
func (t *ShapedText) Cluster(i int) ShapedCluster {
	return t.clusters[i]
}

// Glyphs is ShapedSlice::shaped_cluster_glyphs in parley_engine
// src/shape/atom.rs. It returns the glyphs of a cluster in visual order.
func (t *ShapedText) Glyphs(c ShapedCluster) []Glyph {
	return t.glyphs[c.glyphStart:c.glyphEnd]
}

// Atom is Atom in parley_engine src/shape/atom.rs. It is the smallest part of
// a run that starts and ends at a shaped cluster, and also at a grapheme
// cluster or at an end of the run.
type Atom struct {
	// Start and End are the range of the characters.
	Start, End int
	// ClusterStart and ClusterEnd are the range of the shaped clusters, in
	// the order of the text.
	ClusterStart, ClusterEnd int
}

// Atoms is ShapedSlice::atoms_start in parley_engine src/shape/atom.rs. It
// returns the atoms of a run in the order of the text.
func (t *ShapedText) Atoms(run *ShapedRun) []Atom {
	var atoms []Atom
	for i := run.clusterStart; i < run.clusterEnd; {
		j := i + 1
		for j < run.clusterEnd && !t.graphemeStart[t.clusters[j].Start] {
			j++
		}
		atoms = append(atoms, Atom{
			Start: t.clusters[i].Start, End: t.clusters[j-1].End,
			ClusterStart: i, ClusterEnd: j,
		})
		i = j
	}
	return atoms
}

// pushRun is ShapedText::push_run and push_glyph_buffer in parley_engine
// src/shape/shaped_text.rs.
func (t *ShapedText) pushRun(font FontInstance, level bidi.Level, start, end int, fontSize float32, buffer *harfbuzz.Buffer) {
	scale := fontSize / float32(font.Font.Face().Upem())
	clusterStart := len(t.clusters)
	infos, positions := buffer.Info, buffer.Pos

	// The shaper returns glyphs in visual order, so we need to process them as
	// such while maintaining logical ordering of clusters.
	rtl := isRTL(level)
	at := func(i int) int {
		if rtl {
			return len(infos) - 1 - i
		}
		return i
	}

	charStart, glyphStart := start, len(t.glyphs)
	for i := range infos {
		info, pos := &infos[at(i)], &positions[at(i)]
		// Port: upstream tests for another cluster. The clusters of the shaper
		// are in order, and a cluster out of order joins the one before it.
		if info.Cluster > charStart {
			t.pushCluster(charStart, info.Cluster, glyphStart, rtl)
			charStart, glyphStart = info.Cluster, len(t.glyphs)
		}
		t.glyphs = append(t.glyphs, Glyph{
			ID: uint32(info.Glyph),
			X:  float32(float32(pos.XOffset) * scale),
			// Convert from font space (Y-up) to layout space (Y-down)
			Y:       float32(-float32(pos.YOffset) * scale),
			Advance: float32(float32(pos.XAdvance) * scale),
		})
	}
	// Flush the final cluster.
	t.pushCluster(charStart, end, glyphStart, rtl)

	t.runs = append(t.runs, ShapedRun{
		Font: font, Level: level, Start: start, End: end,
		clusterStart: clusterStart, clusterEnd: len(t.clusters),
	})
}

// pushCluster is the function flush of process_shaped_clusters in
// parley_engine src/shape/shaped_text.rs. It appends the cluster of the
// characters from start to end, whose glyphs start at glyphStart.
func (t *ShapedText) pushCluster(start, end, glyphStart int, rtl bool) {
	switch {
	case isNewline(t.analysis.runes[start]):
		// Elide glyphs and advances of newlines.
		t.glyphs = t.glyphs[:glyphStart]
	case len(t.glyphs)-glyphStart > math.MaxUint8:
		// If more than 255 glyphs were produced, we keep only the first 255.
		// This should only happen with artificial input, like 255+ invisible
		// characters inside a ligature, or a hostile font.
		t.glyphs = t.glyphs[:glyphStart+math.MaxUint8]
	}
	if rtl {
		// Reverse each cluster's glyphs, such that they are in paint order.
		slices.Reverse(t.glyphs[glyphStart:])
	}
	t.clusters = append(t.clusters, ShapedCluster{
		Start: start, End: end,
		glyphStart: glyphStart, glyphEnd: len(t.glyphs),
	})
}

// isNewline is the case Whitespace::Newline of Whitespace::from_char in
// parley_engine src/shape/cluster.rs.
func isNewline(r rune) bool {
	return r == '\n' || r == '\r' || r == 0x2028 || r == 0x2029
}
