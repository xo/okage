// Copyright 2026 the Parley Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package parley

import (
	"bytes"
	"os"
	"slices"
	"testing"

	"github.com/xo/okage/typesetting/font"
	"github.com/xo/okage/typesetting/harfbuzz"
	"github.com/xo/okage/typesetting/language"
)

// This file ports the tests of parley_engine src/itemize.rs,
// src/shape/cluster.rs and src/shape/shaped_text.rs for the code that the
// package holds.
//
// Port: the fonts are those of the tests of svg.

// segments returns the segments of text.
func segments(text string) []segment {
	var a Analysis
	new(Analyzer).Analyze(text, &a)
	z := a.itemize()
	var out []segment
	for {
		s, ok := z.next(a.Len())
		if !ok {
			return out
		}
		out = append(out, s)
	}
}

func TestItemizeEmpty(t *testing.T) {
	if got := segments(""); len(got) != 0 {
		t.Errorf("got %v, want no segment", got)
	}
}

func TestItemizeMixedDirection(t *testing.T) {
	text := "hello مرحبا"
	items := segments(text)
	if len(items) < 2 {
		t.Fatalf("got %d segments, want 2 or more", len(items))
	}
	if items[0].script != language.Latin || isRTL(items[0].level) {
		t.Errorf("the first segment is %+v, want left-to-right Latin", items[0])
	}
	if !slices.ContainsFunc(items, func(s segment) bool { return s.script == language.Arabic && isRTL(s.level) }) {
		t.Errorf("got %+v, want a right-to-left Arabic segment", items)
	}

	// Items tile the text contiguously.
	cursor := 0
	for _, item := range items {
		if item.start != cursor {
			t.Errorf("a segment starts at %d, want %d", item.start, cursor)
		}
		cursor = item.end
	}
	if want := len([]rune(text)); cursor != want {
		t.Errorf("the segments end at %d, want %d", cursor, want)
	}
}

// TestItemizeLimit is the test predicate of upstream. The port splits at the
// end of an item.
func TestItemizeLimit(t *testing.T) {
	var a Analysis
	new(Analyzer).Analyze("abcdef", &a)
	z := a.itemize()
	for _, want := range [][2]int{{0, 3}, {3, 6}} {
		s, ok := z.next(want[1])
		if !ok || s.start != want[0] || s.end != want[1] {
			t.Errorf("got %+v, %v, want %v", s, ok, want)
		}
	}
	if s, ok := z.next(6); ok {
		t.Errorf("got %+v after the end of the text", s)
	}
}

func TestItemizeNeutralBackward(t *testing.T) {
	// Latin, a space (`Common`), then Greek. The space attaches to the Latin
	// run.
	want := []segment{
		{start: 0, end: 4, script: language.Latin},
		{start: 4, end: 7, script: language.Greek},
	}
	if got := segments("abc αβγ"); !slices.Equal(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

// TestItemizeNeutralStart checks that characters without a real script at the
// start take the script of the first character with one. It is a test of
// okage.
func TestItemizeNeutralStart(t *testing.T) {
	want := []segment{{start: 0, end: 5, script: language.Greek}}
	if got := segments("1. αβ"); !slices.Equal(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestCoverageOrdering(t *testing.T) {
	none, complete := Coverage{0, 1}, Coverage{1, 1}
	for _, c := range []struct {
		a, b Coverage
		want int
	}{
		{none, complete, -1},
		{Coverage{0, 0}, complete, 0},
		{Coverage{5, 5}, complete, 0},
		{Coverage{3, 2}, complete, 0},
		{Coverage{255, 255}, complete, 0},
		{Coverage{4, 5}, none, 1},
		{Coverage{4, 5}, complete, -1},
		{Coverage{254, 255}, none, 1},
		{Coverage{254, 255}, complete, -1},
	} {
		if got := c.a.Compare(c.b); sign(got) != c.want {
			t.Errorf("%v.Compare(%v) = %d, want the sign %d", c.a, c.b, got, c.want)
		}
		if got := c.b.Compare(c.a); sign(got) != -c.want {
			t.Errorf("%v.Compare(%v) = %d, want the sign %d", c.b, c.a, got, -c.want)
		}
	}
}

func sign(v int) int {
	return min(max(v, -1), 1)
}

// TestCalculateCoverage checks that a font covers a cluster when it covers
// its composed or its decomposed form. It is a test of okage.
func TestCalculateCoverage(t *testing.T) {
	for _, c := range []struct {
		name, text, font string
		want             Coverage
	}{
		{"as it is", "e\u0301", "e\u0301", Coverage{2, 2}},
		{"composed", "e\u0301", "\u00e9", Coverage{1, 1}},
		{"decomposed", "\u00e9", "e\u0301", Coverage{2, 2}},
		{"half of the decomposed form", "\u00e9", "e", Coverage{1, 2}},
		{"nothing", "\u00e9", "x", Coverage{0, 1}},
		{"control characters do not count", "\r\n", "", Coverage{0, 0}},
	} {
		var a Analysis
		new(Analyzer).Analyze(c.text, &a)
		var cluster CharCluster
		cluster.fill(&a, make([]uint16, a.Len()), 0, a.Len())
		got := cluster.CalculateCoverage(func(r rune) bool { return slices.Contains([]rune(c.font), r) })
		if got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

// loadFont returns the instance of a font of the tests of svg.
func loadFont(t *testing.T, name string) FontInstance {
	t.Helper()
	data, err := os.ReadFile("../../svg/testdata/fonts/" + name)
	if err != nil {
		t.Fatal(err)
	}
	face, err := font.ParseTTF(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	return FontInstance{ID: name, Font: harfbuzz.NewFont(face), Buffer: harfbuzz.NewBuffer()}
}

// selectFunc is a FontSelector.
type selectFunc func(cluster *CharCluster) FontInstance

func (f selectFunc) SelectFont(cluster *CharCluster) (FontInstance, bool) {
	return f(cluster), true
}

func singleFont(f FontInstance) selectFunc {
	return func(*CharCluster) FontInstance { return f }
}

// shape shapes text with the size 32, with an item that ends at each of ends
// and one that ends at the end of the text.
func shape(text string, sel FontSelector, ends ...int) *ShapedText {
	a, shaped := new(Analysis), new(ShapedText)
	new(Analyzer).Analyze(text, a)
	opts := ShapeOptions{FontSize: 32, PointSize: 32}
	var items []Item
	for _, end := range append(ends, a.Len()) {
		items = append(items, Item{CharEnd: end, Options: opts})
	}
	new(Shaper).ShapeText(a, make([]uint16, a.Len()), items, sel, shaped)
	return shaped
}

// ranges returns the range of characters of each cluster of shaped.
func ranges(shaped *ShapedText) [][2]int {
	var out [][2]int
	for _, c := range shaped.clusters {
		out = append(out, [2]int{c.Start, c.End})
	}
	return out
}

func TestRunWithoutGlyphsIsKept(t *testing.T) {
	// The soft hyphen is `default-ignorable`, and is a grapheme of its own, so
	// font selection gives it a run of its own.
	//
	// Port: harfbuzz deletes the character when the font has no space
	// character, as HarfRust does.
	text := loadFont(t, "NotoSans-Regular.ttf")
	emoji := loadFont(t, "TwitterColorEmoji.subset.ttf")
	if _, ok := emoji.Font.Face().NominalGlyph(' '); ok {
		t.Fatal("the emoji font has a space character")
	}
	shaped := shape("a\u00ADb", selectFunc(func(c *CharCluster) FontInstance {
		if c.Chars()[0].Ch == '\u00AD' {
			return emoji
		}
		return text
	}))
	runs := shaped.Runs()
	if len(runs) != 3 {
		t.Fatalf("got %d runs, want 3", len(runs))
	}
	for i := range runs {
		if runs[i].Start != i || runs[i].End != i+1 {
			t.Errorf("run %d holds the characters %d to %d", i, runs[i].Start, runs[i].End)
		}
	}
	// The soft-hyphen's run should have a single cluster, and it must be
	// without glyphs.
	atoms := shaped.Atoms(&runs[1])
	if len(atoms) != 1 || atoms[0].ClusterEnd-atoms[0].ClusterStart != 1 {
		t.Fatalf("got the atoms %+v, want one with one cluster", atoms)
	}
	if got := shaped.Glyphs(shaped.Cluster(atoms[0].ClusterStart)); len(got) != 0 {
		t.Errorf("got the glyphs %v, want none", got)
	}
}

// TestOneGraphemeSplitAcrossSegments checks a grapheme cluster whose
// characters have two bidi levels. The end of a segment does not start a
// grapheme cluster.
func TestOneGraphemeSplitAcrossSegments(t *testing.T) {
	shaped := shape("\u0600\u0623\u064F", singleFont(loadFont(t, "Amiri-Regular.ttf")))
	if want := []bool{true, false, false}; !slices.Equal(shaped.graphemeStart, want) {
		t.Errorf("got the grapheme starts %v, want %v", shaped.graphemeStart, want)
	}
	if want := [][2]int{{0, 1}, {1, 3}}; !slices.Equal(ranges(shaped), want) {
		t.Errorf("got the clusters %v, want %v", ranges(shaped), want)
	}
	runs := shaped.Runs()
	if len(runs) != 2 {
		t.Fatalf("got %d runs, want 2", len(runs))
	}
	// The atoms stop at the run edges.
	for i, want := range [][2]int{{0, 1}, {1, 3}} {
		atoms := shaped.Atoms(&runs[i])
		if len(atoms) != 1 || atoms[0].Start != want[0] || atoms[0].End != want[1] {
			t.Errorf("run %d: got the atoms %+v, want %v", i, atoms, want)
		}
	}
}

// TestThreeGraphemesOneCluster checks that "ffi" is three graphemes but
// shapes into one cluster.
func TestThreeGraphemesOneCluster(t *testing.T) {
	shaped := shape("ffi", singleFont(loadFont(t, "NotoSerif-Regular.ttf")))
	if want := []bool{true, true, true}; !slices.Equal(shaped.graphemeStart, want) {
		t.Errorf("got the grapheme starts %v, want %v", shaped.graphemeStart, want)
	}
	if want := [][2]int{{0, 3}}; !slices.Equal(ranges(shaped), want) {
		t.Errorf("got the clusters %v, want %v", ranges(shaped), want)
	}
}

func TestNewlinesRemoved(t *testing.T) {
	f := loadFont(t, "NotoSans-Regular.ttf")
	for _, newline := range []string{"\n", "\r", "\u2028", "\u2029"} {
		shaped := shape("a"+newline+"b", singleFont(f))
		if want := [][2]int{{0, 1}, {1, 2}, {2, 3}}; !slices.Equal(ranges(shaped), want) {
			t.Fatalf("%+q: got the clusters %v, want %v", newline, ranges(shaped), want)
		}
		if got := shaped.Glyphs(shaped.Cluster(1)); len(got) != 0 {
			t.Errorf("%+q: got the glyphs %v, want none", newline, got)
		}
	}
}

func TestItemBoundariesForceGraphemeStart(t *testing.T) {
	// Two regional indicators forming a single flag grapheme...
	const text = "\U0001F1E6\U0001F1E7"
	f := singleFont(loadFont(t, "NotoSans-Regular.ttf"))
	if got, want := shape(text, f).graphemeStart, []bool{true, false}; !slices.Equal(got, want) {
		t.Errorf("one item: got the grapheme starts %v, want %v", got, want)
	}
	// ...split over two items.
	shaped := shape(text, f, 1)
	if want := []bool{true, true}; !slices.Equal(shaped.graphemeStart, want) {
		t.Errorf("two items: got the grapheme starts %v, want %v", shaped.graphemeStart, want)
	}
	if got := len(shaped.Runs()); got != 2 {
		t.Errorf("got %d runs, want 2", got)
	}
}

// TestRightToLeftClusters checks that the clusters of a right-to-left run
// with marks are in the order of the text, and that they cover it. It is a
// test of okage: a mark without a precomposed glyph gives its cluster more
// than one character (D123).
func TestRightToLeftClusters(t *testing.T) {
	for _, name := range []string{"Amiri-Regular.ttf", "NotoSans-Regular.ttf"} {
		f := singleFont(loadFont(t, name))
		for _, text := range []string{"\u05d0\u05b8\u05d1", "\u0628\u064e\u0651\u062a\u064f", "\u202e\u2212\u0591a\u0301\u202c"} {
			shaped := shape(text, f)
			pos := 0
			for _, r := range ranges(shaped) {
				if r[0] != pos || r[1] <= r[0] {
					t.Errorf("%s: %+q: the cluster %v starts after %d", name, text, r, pos)
				}
				pos = r[1]
			}
			if want := len([]rune(text)); pos != want {
				t.Errorf("%s: %+q: the clusters end at %d, want %d", name, text, pos, want)
			}
		}
	}
}

// TestShapeTextUncoveredText checks that ShapeText refuses items that do not
// cover the text.
func TestShapeTextUncoveredText(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("ShapeText did not panic")
		}
	}()
	var a Analysis
	new(Analyzer).Analyze("ab", &a)
	items := []Item{{CharEnd: 1, Options: ShapeOptions{FontSize: 1}}}
	new(Shaper).ShapeText(&a, make([]uint16, 2), items, singleFont(loadFont(t, "NotoSans-Regular.ttf")), new(ShapedText))
}
