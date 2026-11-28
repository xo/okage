package texmath

import (
	"github.com/xo/okage/typesetting/font"
	ot "github.com/xo/okage/typesetting/font/opentype"
	"github.com/xo/okage/typesetting/font/opentype/tables"
)

// This file holds the alternates of the feature ssty, the script style of
// the OpenType registered features, which glyphBoxLevel of math.go sets.
// It is glyphBoxLevel of the source, with the lookups of the face of
// typesetting in place of Face.ShapeAlternate of go-opentype.

// sstyTag is the tag of the feature ssty.
var sstyTag = ot.MustNewTag("ssty")

// scriptLevel returns the script level of the style st: 0 for display and
// text style, 1 for the style Script and 2 for the style ScriptScript. The
// source keeps it as style.level.
func scriptLevel(st Style) int {
	switch st {
	case Script:
		return 1
	case ScriptScript:
		return 2
	}
	return 0
}

// sstyLookups returns the subtables of the lookups of the feature ssty of
// the face, in the order of the lookups, and reads them once.
func (l *layout) sstyLookups() []tables.GSUBLookup {
	if l.sstyRead {
		return l.ssty
	}
	l.sstyRead = true
	gsub := &l.face.GSUB
	seen := map[uint16]bool{}
	for _, f := range gsub.Features {
		if f.Tag != sstyTag {
			continue
		}
		for _, i := range f.LookupListIndices {
			if seen[i] || int(i) >= len(gsub.Lookups) {
				continue
			}
			seen[i] = true
			l.ssty = append(l.ssty, gsub.Lookups[i].Subtables...)
		}
	}
	return l.ssty
}

// scriptAlternate returns the alternate of ssty of gid at the script level
// level, which is at least 1, or gid when the feature does not cover it. An
// alternate substitution gives its alternate level-1, and a single
// substitution its glyph at each level. Like HarfBuzz, it keeps gid when the
// set has no alternate level-1.
func (l *layout) scriptAlternate(gid font.GID, level int) font.GID {
	if gid > 0xFFFF {
		return gid
	}
	g := tables.GlyphID(gid)
	for _, st := range l.sstyLookups() {
		switch st := st.(type) {
		case tables.AlternateSubs:
			i, ok := st.Coverage.Index(g)
			if !ok || i >= len(st.AlternateSets) {
				continue
			}
			if alts := st.AlternateSets[i].AlternateGlyphIDs; level-1 < len(alts) {
				return font.GID(alts[level-1])
			}
			return gid
		case tables.SingleSubs:
			switch d := st.Data.(type) {
			case tables.SingleSubstData1:
				if _, ok := d.Coverage.Index(g); ok {
					return font.GID(uint16(int(g) + int(d.DeltaGlyphID)))
				}
			case tables.SingleSubstData2:
				if i, ok := d.Coverage.Index(g); ok && i < len(d.SubstituteGlyphIDs) {
					return font.GID(d.SubstituteGlyphIDs[i])
				}
			}
		}
	}
	return gid
}
