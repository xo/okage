// Copyright 2024 The krilla Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package pdf

import (
	"encoding/binary"
	"errors"
	"io"
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/xo/okage"
	"github.com/xo/okage/internal/pdfcompat"
	"github.com/xo/okage/path"
)

// The tests of this file write the snapshots of krilla for text and fonts:
// the snapshot tests of tests/src/text.rs and tests/src/font.rs. Each font
// file is a stream that krilla compresses, so the tests compare the decoded
// streams with checkSnapshotDecoded. The subsets of the fonts and the tags
// of their names are then the bytes of krilla.

// testFont reads a font of testdata/fonts, the fonts of krilla
// assets/fonts.
func testFont(tb testing.TB, name string, opts ...FontOption) *Font {
	tb.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "fonts", name))
	if err != nil {
		tb.Fatal(err)
	}
	f, err := NewFont(data, 0, opts...)
	if err != nil {
		tb.Fatal(err)
	}
	return f
}

// textSnapshotPage starts a document with settings_1 and a page of 200 by
// 200, as the macro snapshot of krilla does, and gives the surface of the
// page. It turns the second CIDs and the empty ActualText of D102 off for
// the test, so that the document has the bytes of krilla.
// Document.Finish finishes the page and its surface.
func textSnapshotPage(t *testing.T, opts ...Option) (*Document, *Surface) {
	t.Helper()
	pdfcompat.Krilla = true
	t.Cleanup(func() { pdfcompat.Krilla = false })
	d := NewDocument(append(settings1(), opts...)...)
	ps, _ := PageSettingsFromWH(200, 200)
	return d, d.StartPage(ps).Surface()
}

// TestTextDirectionAuto is the snapshot test text_direction_auto of krilla
// tests/src/text.rs.
func TestTextDirectionAuto(t *testing.T) {
	d, s := textSnapshotPage(t)
	s.DrawText(path.PointFromXY(0, 100), testFont(t, "NotoSansArabic-Regular.ttf"), 32, "مرحبا بالعالم", false, TextDirectionAuto)
	checkSnapshotDecoded(t, "text_direction_auto", d)
}

// simpleTextImpl is simple_text_impl of krilla tests/src/text.rs.
func simpleTextImpl(t *testing.T, name, font string) {
	t.Helper()
	d, s := textSnapshotPage(t)
	s.DrawText(path.PointFromXY(0, 50), testFont(t, font), 16, "A line of text.", false, TextDirectionAuto)
	checkSnapshotDecoded(t, name, d)
}

// TestTextSimpleCFF is the snapshot test text_simple_cff of krilla
// tests/src/text.rs.
func TestTextSimpleCFF(t *testing.T) {
	simpleTextImpl(t, "text_simple_cff", "LatinModernRoman-Regular.otf")
}

// TestTextSimpleTTF is the snapshot test text_simple_ttf of krilla
// tests/src/text.rs.
func TestTextSimpleTTF(t *testing.T) {
	simpleTextImpl(t, "text_simple_ttf", "NotoSans-Regular.ttf")
}

// TestTextNotDef is the snapshot tests text_notdef_cff and text_notdef_ttf
// of krilla tests/src/text.rs, text_notdef_impl with two fonts.
func TestTextNotDef(t *testing.T) {
	for _, c := range []struct{ name, font string }{
		{"text_notdef_cff", "LatinModernRoman-Regular.otf"},
		{"text_notdef_ttf", "NotoSans-Regular.ttf"},
	} {
		t.Run(c.name, func(t *testing.T) {
			d, s := textSnapshotPage(t)
			s.DrawText(path.PointFromXY(0, 50), testFont(t, c.font), 16, "a你好你", false, TextDirectionAuto) //nolint:gosmopolitan // the text of the test of krilla
			checkSnapshotDecoded(t, c.name, d)
		})
	}
}

// TestTextComplex is the snapshot tests text_complex to text_complex_4 of
// krilla tests/src/text.rs.
func TestTextComplex(t *testing.T) {
	for _, c := range []struct {
		name string
		size float32
		text string
	}{
		{"text_complex", 16, "यह कुछ जटिल पाठ है."},
		{"text_complex_2", 16, "यु॒धा नर॑ ऋ॒ष्वा"},
		{"text_complex_3", 12, "आ रु॒क्मैरा यु॒धा नर॑ ऋ॒ष्वा ऋ॒ष्टीर॑सृक्षत ।"},
		{"text_complex_4", 10, "अन्वे॑नाँ॒ अह॑ वि॒द्युतो॑ म॒रुतो॒ जज्झ॑तीरव भनर॑र्त॒ त्मना॑ दि॒वः ॥"},
	} {
		t.Run(c.name, func(t *testing.T) {
			d, s := textSnapshotPage(t)
			s.DrawText(path.PointFromXY(0, 50), testFont(t, "NotoSansDevanagari-Regular.ttf"), c.size, c.text, false, TextDirectionAuto)
			checkSnapshotDecoded(t, c.name, d)
		})
	}
}

// TestTextSmallCaps is the snapshot test text_small_caps of krilla
// tests/src/text.rs. It tests https://github.com/typst/typst/issues/5654.
func TestTextSmallCaps(t *testing.T) {
	glyphs := []Glyph{
		{GlyphID: 2464, TextRange: TextRange{0, 1}, XAdvance: 0.529},
		{GlyphID: 2464, TextRange: TextRange{1, 2}, XAdvance: 0.529},
	}
	d, s := textSnapshotPage(t)
	s.DrawGlyphs(path.PointFromXY(0, 50), glyphs, testFont(t, "LibertinusSerif-Regular.otf"), "Tt", 12, false)
	checkSnapshotDecoded(t, "text_small_caps", d)
}

// TestTextFill is the snapshot test text_fill of krilla tests/src/text.rs.
func TestTextFill(t *testing.T) {
	d, s := textSnapshotPage(t)
	s.DrawText(path.PointFromXY(0, 50), testFont(t, "NotoSans-Regular.ttf"), 16, "hi there", false, TextDirectionAuto)
	checkSnapshotDecoded(t, "text_fill", d)
}

// TestTextStroke is the snapshot test text_stroke of krilla
// tests/src/text.rs.
func TestTextStroke(t *testing.T) {
	d, s := textSnapshotPage(t)
	stroke := DefaultStroke()
	s.SetStroke(&stroke)
	s.DrawText(path.PointFromXY(0, 50), testFont(t, "NotoSans-Regular.ttf"), 16, "hi there", false, TextDirectionAuto)
	checkSnapshotDecoded(t, "text_stroke", d)
}

// TestFontWrongMetrics is the snapshot tests font_wrong_metrics to
// font_wrong_metrics_3 of krilla tests/src/font.rs. See
// https://github.com/typst/typst/issues/6185 and
// https://github.com/typst/typst/issues/6671.
func TestFontWrongMetrics(t *testing.T) {
	for _, c := range []struct {
		name string
		font string
		y    float32
		text string
	}{
		{"font_wrong_metrics", "NotoSerifSC_subset1.ttf", 25, "智"}, //nolint:gosmopolitan // the text of the test of krilla
		{"font_wrong_metrics_2", "DejaVuSansMono.ttf", 25, "H"},
		{"font_wrong_metrics_3", "NewCMMath-Regular.otf", 50, "a + b = c"},
	} {
		t.Run(c.name, func(t *testing.T) {
			d, s := textSnapshotPage(t)
			s.DrawText(path.PointFromXY(0, c.y), testFont(t, c.font), 25, c.text, false, TextDirectionAuto)
			checkSnapshotDecoded(t, c.name, d)
		})
	}
}

// TestType3MoreThan256Glyphs is the test type3_more_than_256_glyphs of
// krilla src/text/type3.rs.
func TestType3MoreThan256Glyphs(t *testing.T) {
	font := testFont(t, "NotoColorEmoji.COLR.subset.ttf")
	t3 := newType3FontMapper(font)

	for i := GlyphID(2); i < 258; i++ {
		t3.addGlyph(coloredGlyph{glyphID: i, contextColor: ColorRGBBlack()})
	}

	if len(t3.fonts) != 1 {
		t.Fatalf("got %d fonts, want 1", len(t3.fonts))
	}
	if got := t3.fonts[0].addGlyph(coloredGlyph{glyphID: 20, contextColor: ColorRGBBlack()}); got != 18 {
		t.Errorf("got the gid %d, want 18", got)
	}

	t3.addGlyph(coloredGlyph{glyphID: 512, contextColor: ColorRGBBlack()})
	if len(t3.fonts) != 2 {
		t.Fatalf("got %d fonts, want 2", len(t3.fonts))
	}
}

// TestPalette checks Palette of krilla src/text/font.rs: the default
// palette, the overrides, of which the last wins, and the colors of a font,
// with the first palette for an index that the font does not have.
func TestPalette(t *testing.T) {
	if NewPalette(0) != (Palette{}) || !NewPalette(0).isDefault() || NewPalette(1).isDefault() {
		t.Error("NewPalette(0) is not the default palette")
	}
	half, _ := NewNormalizedF32(0.5)
	purple := NewColorRGB(128, 0, 128)
	p := NewPaletteWithOverrides(1, []PaletteOverride{
		{Index: 3, Color: ColorRGBBlack(), Opacity: NormalizedF32One},
		{Index: 1, Color: ColorRGBBlack(), Opacity: NormalizedF32One},
		{Index: 1, Color: purple, Opacity: half},
		{Index: 0xFFFF, Color: purple, Opacity: half},
	})
	q := NewPaletteWithOverrides(1, []PaletteOverride{
		{Index: 0xFFFF, Color: purple, Opacity: half},
		{Index: 1, Color: purple, Opacity: half},
		{Index: 3, Color: ColorRGBBlack(), Opacity: NormalizedF32One},
	})
	if p != q || p.isDefault() {
		t.Errorf("the palettes %v and %v differ", p, q)
	}

	font := testFont(t, "NotoColorEmoji.COLR.subset.ttf")
	cpal := font.ft.CPAL
	if len(cpal) == 0 || len(cpal[0]) < 4 {
		t.Fatalf("the font has the palettes %v", cpal)
	}
	if c, o, ok := p.color(font, 1); !ok || c != purple || o != half {
		t.Errorf("the color 1 is %v, %v, %t", c, o, ok)
	}
	want := cpal[0][2]
	wantOpacity, _ := NewNormalizedF32(float32(want.Alpha) / 255)
	if c, o, ok := NewPalette(uint16(len(cpal))).color(font, 2); !ok ||
		c != NewColorRGB(want.Red, want.Green, want.Blue) || o != wantOpacity {
		t.Errorf("the color 2 of a palette that does not exist is %v, %v, %t", c, o, ok)
	}
	if _, _, ok := p.color(font, 0xFFFF); ok {
		t.Error("an override of a color that does not exist gives a color")
	}
}

// TestTextFontWithZeroUnitsPerEm is the test
// text_font_with_zero_units_per_em of krilla tests/src/text.rs.
func TestTextFontWithZeroUnitsPerEm(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("testdata", "fonts", "NotoSans-Regular.ttf"))
	if err != nil {
		t.Fatal(err)
	}
	numTables := int(binary.BigEndian.Uint16(data[4:]))
	head := -1
	for i := range numTables {
		record := 12 + i*16
		if string(data[record:record+4]) == "head" {
			head = int(binary.BigEndian.Uint32(data[record+8:]))
			break
		}
	}
	if head < 0 {
		t.Fatal("the font has no table head")
	}
	binary.BigEndian.PutUint16(data[head+18:], 0)

	if _, err := NewFont(data, 0); !errors.Is(err, okage.ErrPDFInvalidFont) {
		t.Errorf("NewFont gives the error %v for 0 units per em", err)
	}
}

// TestTextNonFiniteFontSize is the test text_non_finite_font_size of krilla
// tests/src/text.rs.
func TestTextNonFiniteFontSize(t *testing.T) {
	d := NewDocument()
	page := d.StartPage(DefaultPageSettings())
	surface := page.Surface()
	half, _ := NewNormalizedF32(0.5)

	for _, size := range []float32{float32(math.NaN()), float32(math.Inf(1))} {
		font := testFont(t, "NotoSans-Regular.ttf")
		surface.PushOpacity(half)
		surface.DrawText(path.PointFromXY(0.0, 50.0), font, size, "Text", false, TextDirectionAuto)
		surface.Pop()
	}

	surface.Finish()
	page.Finish()
	if err := d.Finish(io.Discard); err != nil {
		t.Fatal(err)
	}
}

// TestTextVariableFontSubsetTags is the snapshot test
// text_variable_font_subset_tags of krilla tests/src/text.rs. It draws
// NotoSans-Regular_var.ttf of internal/subsetter/testdata, which is
// NotoSans_variable.ttf of krilla, at the default and at two instances.
func TestTextVariableFontSubsetTags(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "internal", "subsetter", "testdata", "NotoSans-Regular_var.ttf"))
	if err != nil {
		t.Fatal(err)
	}
	wght, wdth := Tag{'w', 'g', 'h', 't'}, Tag{'w', 'd', 't', 'h'}
	coords := [][]VariationCoord{
		nil,
		{{Tag: wght, Value: 100}},
		{{Tag: wght, Value: 650}, {Tag: wdth, Value: 80}},
	}

	d, s := textSnapshotPage(t)
	curY := float32(17)
	for _, c := range coords {
		font, err := NewFont(data, 0, WithVariations(c...))
		if err != nil {
			t.Fatal(err)
		}
		s.DrawText(path.PointFromXY(4, curY), font, 16, "Hi", false, TextDirectionAuto)
		curY += 20
	}
	checkSnapshotDecoded(t, "text_variable_font_subset_tags", d)
}
