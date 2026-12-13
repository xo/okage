// SPDX-License-Identifier: Unlicense OR BSD-3-Clause

package font

// okage: this file is not in go-text. It tests D111 on the glyphs of a
// Face, which go-text now parses on demand in the same way.

import "testing"

// TestBrokenGlyphKeepsOtherOutlines checks that a glyph of glyf that does
// not parse has no outline, and that the other glyphs keep theirs (D111).
// The glyph .notdef of the font has only its header of 10 bytes, as in the
// subset of the file bug1175962.pdf of pdf.js.
func TestBrokenGlyphKeepsOtherOutlines(t *testing.T) {
	face := loadFace(t, readFile(t, "testdata/Roboto-BrokenGlyph.ttf"))
	if out, ok := face.GlyphDataOutline(0); ok && len(out.Segments) != 0 {
		t.Errorf("the glyph .notdef has %d segments, want none", len(out.Segments))
	}
	for _, r := range "AB" {
		gid := glyph(t, face, r)
		out, ok := face.GlyphDataOutline(gid)
		if !ok || len(out.Segments) == 0 {
			t.Errorf("the glyph of %q has no outline", r)
		}
	}
}
