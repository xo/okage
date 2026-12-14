package svg

import (
	"os"
	"slices"
	"testing"
)

// This file tests the FontResolver of usvg src/text/mod.rs, which upstream
// tests only through the tests of the renderer.

// resolverText is an SVG file with one text that needs the fallback for its
// Japanese and its Devanagari characters, which no one font of the tests
// draws.
const resolverText = `<svg xmlns="http://www.w3.org/2000/svg" width="200" height="100">
  <text x="10" y="50" font-family="Noto Sans" font-size="20">Text あ न</text>
</svg>`

// countingResolver is a FontResolver that takes its fonts from a
// FontDatabase, and counts the calls of Load for each key. Its data does not
// come from the database, so the layout parses each face itself.
type countingResolver struct {
	db    *FontDatabase
	loads map[FontKey]int
}

func (r *countingResolver) SelectFont(font *Font) (FontKey, bool) {
	return r.db.SelectFont(font)
}

func (r *countingResolver) SelectFallback(c rune, font *Font, used []FontKey) (FontKey, bool) {
	return r.db.SelectFallback(c, font, used)
}

func (r *countingResolver) Load(key FontKey) (FontData, bool) {
	r.loads[key]++
	d, ok := r.db.Load(key)
	if !ok {
		return FontData{}, false
	}
	return NewFontData(d.Data, d.Index), true
}

// textGlyphs returns the glyphs of the first text of tree.
func textGlyphs(t *testing.T, tree *Tree) []PositionedGlyph {
	t.Helper()
	var glyphs []PositionedGlyph
	for _, n := range tree.Root().Children() {
		text, ok := n.(*Text)
		if !ok {
			continue
		}
		for _, span := range text.Layouted() {
			glyphs = append(glyphs, span.PositionedGlyphs...)
		}
	}
	return glyphs
}

// TestTreeFont checks that Tree.Font gives the data of each font that a
// glyph of the tree refers to, and nothing for another key.
func TestTreeFont(t *testing.T) {
	db := writeFonts()
	tree, err := FromStr(resolverText, WithFontResolver(db))
	if err != nil {
		t.Fatal(err)
	}
	glyphs := textGlyphs(t, tree)
	if len(glyphs) == 0 {
		t.Fatal("no glyphs")
	}
	var keys []FontKey
	for _, g := range glyphs {
		if !slices.Contains(keys, g.Font) {
			keys = append(keys, g.Font)
		}
	}
	if len(keys) < 2 {
		t.Fatalf("the glyphs have %d fonts, want more with the fallback", len(keys))
	}
	for _, key := range keys {
		data, ok := tree.Font(key)
		want, _ := db.Load(key)
		if !ok || len(data.Data) == 0 || &data.Data[0] != &want.Data[0] || data.Index != want.Index {
			t.Errorf("Font(%d) = %v, %t, want the data of the database", key, data, ok)
		}
	}
	for i := range FontKey(db.Len()) {
		if slices.Contains(keys, i) {
			continue
		}
		if _, ok := tree.Font(i); ok {
			t.Errorf("Font(%d) is true for a font that no glyph uses", i)
		}
	}
}

// TestCustomFontResolver checks that the parser takes its fonts from a
// FontResolver that is not a FontDatabase, gives the same glyphs, and loads
// each face at most once for a tree.
func TestCustomFontResolver(t *testing.T) {
	db := writeFonts()
	want, err := FromStr(resolverText, WithFontResolver(db))
	if err != nil {
		t.Fatal(err)
	}
	r := &countingResolver{db: db, loads: map[FontKey]int{}}
	tree, err := FromStr(resolverText, WithFontResolver(r))
	if err != nil {
		t.Fatal(err)
	}
	got, wantGlyphs := textGlyphs(t, tree), textGlyphs(t, want)
	if len(got) != len(wantGlyphs) {
		t.Fatalf("%d glyphs, want %d", len(got), len(wantGlyphs))
	}
	for i := range got {
		if got[i].ID != wantGlyphs[i].ID || got[i].Font != wantGlyphs[i].Font || got[i].Transform() != wantGlyphs[i].Transform() {
			t.Errorf("glyph %d = %d of font %d, want %d of font %d", i, got[i].ID, got[i].Font, wantGlyphs[i].ID, wantGlyphs[i].Font)
		}
	}
	for key, n := range r.loads {
		if n != 1 {
			t.Errorf("Load(%d) was called %d times, want 1", key, n)
		}
	}
	for _, g := range got {
		if _, ok := tree.Font(g.Font); !ok {
			t.Errorf("Font(%d) is false for a font of a glyph", g.Font)
		}
	}
}

// TestNoFontResolver checks that the parser without WithFontResolver has no
// fonts, as Resolvers::default of upstream, so that text draws nothing. The
// font options of the renderer do not give the parser fonts (D118).
func TestNoFontResolver(t *testing.T) {
	tree, err := FromStr(resolverText, WithFontFS(os.DirFS("testdata/fonts")))
	if err != nil {
		t.Fatal(err)
	}
	if glyphs := textGlyphs(t, tree); len(glyphs) != 0 {
		t.Errorf("%d glyphs without fonts, want none", len(glyphs))
	}
	if _, err := ShapeText("Text", TextStyle{Size: 10}); err == nil {
		t.Error("ShapeText without fonts gives no error")
	}
}
