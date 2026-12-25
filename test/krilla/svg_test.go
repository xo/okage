package krilla

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/xo/okage/path"
	"github.com/xo/okage/pdf"
	"github.com/xo/okage/pdfsvg"
	"github.com/xo/okage/svg"
)

// The tests of this file compare pdfsvg with krilla-svg, through the
// question "svg" of the oracle (the gate of phase 17 of the PDF writer in
// docs/PLAN.md, item 4 of "Testing"). Each SVG file of the tests of resvg in
// svg/testdata/tests is drawn as the test svg_impl of krilla draws it: one
// page with the size of the tree, the fonts of svg/testdata/fonts, and the
// filter scale 2. When the objects of the two files are the same after the
// reader decodes the streams, the file passes. Otherwise MuPDF and Poppler
// render both files, and the metric of D31 compares the pixels of each
// renderer. A file without text and without a raster image must give 0
// pixels that differ. A file with text or a raster image can differ in at
// most 1 percent of its pixels. A file that differs because svg follows a
// later usvg than krilla-svg is in svgDifferences, with the reason.

// svgFontsDir is the folder of the fonts of the tests of resvg.
var svgFontsDir = filepath.Join(root, "svg", "testdata", "fonts")

// svgFonts gives the fonts of the tests of resvg, with the generic families
// of globalFonts of the tests of svg.
func svgFonts() *fontsSpec {
	dir, err := filepath.Abs(svgFontsDir)
	if err != nil {
		panic(err)
	}
	return &fontsSpec{
		Dirs:      []string{dir},
		Serif:     "Noto Serif",
		SansSerif: "Noto Sans",
		Cursive:   "Yellowtail",
		Fantasy:   "Sedgwick Ave Display",
		Monospace: "Noto Mono",
	}
}

// svgFontDB is the font database of svgFonts, which the files of the
// tests share.
var svgFontDB = sync.OnceValue(func() *svg.FontDatabase {
	db, err := goFontDB(svgFonts())
	if err != nil {
		panic(err)
	}
	return db
})

// svgOracleTimeout is the time that the oracle has for one SVG file.
const svgOracleTimeout = time.Minute

// svgSlowFiles holds the SVG files for which the oracle can take about as
// long as svgOracleTimeout, so that it answers on a fast machine and does not
// answer on a slow one. The test passes when the oracle gives the same
// objects, and when it does not answer in time.
var svgSlowFiles = map[string]string{}

// svgFilterDPI is the resolution of the filters in the test svg_impl of
// krilla.
const svgFilterDPI = 144

// svgQuestionFor gives the question of the oracle for an SVG file, with the
// fonts and the settings of svgFile.
func svgQuestionFor(file string) svgQuestion {
	dpi := float32(svgFilterDPI)
	return svgQuestion{Svg: svgSpec{
		File:      file,
		FilterDPI: &dpi,
		Fonts:     svgFonts(),
		Settings:  map[string]any{"xmp_metadata": false},
	}}
}

// goSVG writes the PDF file of an SVG file with svg and pdfsvg, as the
// oracle writes it with usvg and krilla-svg. The document draws the SVG
// glyphs of fonts with pdfsvg.RenderGlyph.
func goSVG(file string) ([]byte, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	tree, err := svg.FromData(data,
		svg.WithResourcesDir(filepath.Dir(file)),
		svg.WithFontResolver(svgFontDB()))
	if err != nil {
		return nil, fmt.Errorf("parsing %s: %w", file, err)
	}
	d := pdf.NewDocument(pdf.WithSVGGlyphs(pdfsvg.RenderGlyph), pdf.WithXMPMetadata(false))
	ps, ok := pdf.PageSettingsFromWH(tree.Size().Width(), tree.Size().Height())
	if !ok {
		return nil, fmt.Errorf("the size of %s is not valid", file)
	}
	page := d.StartPage(ps)
	s := page.Surface()
	if !pdfsvg.Draw(s, tree, tree.Size(), pdfsvg.WithFilterDPI(svgFilterDPI)) {
		return nil, fmt.Errorf("pdfsvg cannot draw %s", file)
	}
	s.Finish()
	page.Finish()
	var buf bytes.Buffer
	if err := d.Finish(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// svgDifferences holds the files of the tests of resvg, by their path in
// svg/testdata/tests without the suffix, that differ because svg follows a
// later usvg than krilla-svg, with the reason (item 4 of "Testing"). The
// reason names the commit of resvg after 0.51 that svg ports and that changes
// the output for the file, or the difference of pdfsvg. Most often that
// commit changed the reference image of the test. The commit 1d40edd3 also
// changes the font of the fallback for some tests that it did not change.
var svgDifferences = map[string]string{
	"filters/filter-functions/one-invalid-url-in-list":             "resvg ae024530 (#1265): Ignore unresolved SVG filter references",
	"filters/filter/FuncIRI-to-a-non-filter-element":               "resvg ae024530 (#1265): Ignore unresolved SVG filter references",
	"filters/filter/invalid-FuncIRI":                               "resvg ae024530 (#1265): Ignore unresolved SVG filter references",
	"masking/mask/mask-mode-on-mask-with-mask":                     "resvg b71631c6 (#1268): Honor CSS mask-mode for SVG mask references",
	"masking/mask/mask-mode-on-shared-mask":                        "resvg b71631c6 (#1268): Honor CSS mask-mode for SVG mask references",
	"masking/mask/mask-mode-with-multiple-values":                  "resvg b71631c6 (#1268): Honor CSS mask-mode for SVG mask references",
	"masking/mask/mask-mode=alpha":                                 "resvg b71631c6 (#1268): Honor CSS mask-mode for SVG mask references",
	"masking/mask/mask-mode=luminance":                             "resvg b71631c6 (#1268): Honor CSS mask-mode for SVG mask references",
	"painting/marker/recursive-reference-via-display-none-element": "resvg 01dd5806 (#1271): Ignore references from `display=\"none\"` elements when detecting circular references",
	"painting/marker/with-filter":                                  "resvg eae72823 (#1267): Exclude SVG markers from object bounding boxes",
	"painting/mix-blend-mode/plus-lighter":                         "resvg b12646b2 (#1142): Add support for plus-lighter and lighter. pdfsvg draws the group with the raster fallback (D62), and krilla-svg draws it as normal",
	"structure/image/percent-encoded-href":                         "resvg 488f4497 (#1259): Percent-decode image hrefs",
	"structure/transform-origin/on-text-path":                      "resvg e4496a4d (#1166): Improve text-path positioning accuracy",
	"text/alignment-baseline/middle-on-textPath":                   "resvg e4496a4d (#1166): Improve text-path positioning accuracy",
	"text/alignment-baseline/two-textPath-with-middle-on-first":    "resvg e4496a4d (#1166): Improve text-path positioning accuracy",
	"text/baseline-shift/object-bounding-box":                      "resvg d08bae06 (#1293): Compute a text span's bounding box from its own glyphs",
	"text/color-font/compound-emoji-fallback":                      "resvg 41e156d1 (#1294): Shape text with `parley_engine`",
	"text/color-font/compound-emoji-in-tspan":                      "resvg 41e156d1 (#1294): Shape text with `parley_engine`. usvg 0.51 panics for this file",
	"text/color-font/mixed-text":                                   "resvg 1d40edd3 (#1290): Skip last-resort fonts in font fallback. usvg 0.51 falls back to the font LastResortTest",
	"text/font-family/fallback-does-not-depend-on-earlier-text":    "resvg 41e156d1 (#1294): Shape text with `parley_engine`",
	"text/font-family/fallback-for-a-combining-sequence":           "resvg 41e156d1 (#1294): Shape text with `parley_engine`",
	"text/font-family/fallback-for-the-second-missing-character":   "resvg 41e156d1 (#1294): Shape text with `parley_engine`",
	"text/font-family/fallback-keeps-supported-characters":         "resvg 41e156d1 (#1294): Shape text with `parley_engine`",
	"text/font-family/fallback-skips-last-resort-font":             "resvg 1d40edd3 (#1290): Skip last-resort fonts in font fallback",
	"text/font-feature-settings/multiple-features":                 "resvg 8dd99d3b (#1277): Support `font-feature-settings` and `font-variant-numeric`",
	"text/font-feature-settings/overrides-small-caps":              "resvg 8dd99d3b (#1277): Support `font-feature-settings` and `font-variant-numeric`",
	"text/font-variant-numeric/diagonal-fractions":                 "resvg 8dd99d3b (#1277): Support `font-feature-settings` and `font-variant-numeric`",
	"text/font-variant-numeric/oldstyle-nums":                      "resvg 8dd99d3b (#1277): Support `font-feature-settings` and `font-variant-numeric`",
	"text/font-variant-numeric/ordinal":                            "resvg 8dd99d3b (#1277): Support `font-feature-settings` and `font-variant-numeric`",
	"text/font-variant-numeric/proportional-nums":                  "resvg 8dd99d3b (#1277): Support `font-feature-settings` and `font-variant-numeric`",
	"text/lengthAdjust/text-on-path":                               "resvg e4496a4d (#1166): Improve text-path positioning accuracy",
	"text/letter-spacing/mixed-scripts":                            "resvg 41e156d1 (#1294): Shape text with `parley_engine`",
	"text/text/glyph-splitting":                                    "resvg 1d40edd3 (#1290): Skip last-resort fonts in font fallback. usvg 0.51 falls back to the font LastResortTest",
	"text/text/mixed-scripts-in-one-run":                           "resvg 41e156d1 (#1294): Shape text with `parley_engine`",
	"text/text/xml-lang=ja":                                        "resvg 1d40edd3 (#1290): Skip last-resort fonts in font fallback. usvg 0.51 falls back to the font LastResortTest",
	"text/textPath/closed-path":                                    "resvg e4496a4d (#1166): Improve text-path positioning accuracy",
	"text/textPath/complex":                                        "resvg e4496a4d (#1166): Improve text-path positioning accuracy",
	"text/textPath/dy-with-tiny-coordinates":                       "resvg e4496a4d (#1166): Improve text-path positioning accuracy",
	"text/textPath/link-to-rect":                                   "resvg e4496a4d (#1166): Improve text-path positioning accuracy",
	"text/textPath/m-A-path":                                       "resvg e4496a4d (#1166): Improve text-path positioning accuracy",
	"text/textPath/m-L-Z-path":                                     "resvg e4496a4d (#1166): Improve text-path positioning accuracy",
	"text/textPath/method=stretch":                                 "resvg e4496a4d (#1166): Improve text-path positioning accuracy",
	"text/textPath/mixed-children-1":                               "resvg e4496a4d (#1166): Improve text-path positioning accuracy",
	"text/textPath/mixed-children-2":                               "resvg e4496a4d (#1166): Improve text-path positioning accuracy",
	"text/textPath/nested":                                         "resvg e4496a4d (#1166): Improve text-path positioning accuracy",
	"text/textPath/path-with-ClosePath":                            "resvg e4496a4d (#1166): Improve text-path positioning accuracy",
	"text/textPath/path-with-subpaths":                             "resvg e4496a4d (#1166): Improve text-path positioning accuracy",
	"text/textPath/side=right":                                     "resvg e4496a4d (#1166): Improve text-path positioning accuracy",
	"text/textPath/simple-case":                                    "resvg e4496a4d (#1166): Improve text-path positioning accuracy",
	"text/textPath/spacing=auto":                                   "resvg e4496a4d (#1166): Improve text-path positioning accuracy",
	"text/textPath/startOffset=10percent":                          "resvg e4496a4d (#1166): Improve text-path positioning accuracy",
	"text/textPath/startOffset=30":                                 "resvg e4496a4d (#1166): Improve text-path positioning accuracy",
	"text/textPath/startOffset=5mm":                                "resvg e4496a4d (#1166): Improve text-path positioning accuracy",
	"text/textPath/tspan-with-absolute-position":                   "resvg e4496a4d (#1166): Improve text-path positioning accuracy",
	"text/textPath/tspan-with-relative-position":                   "resvg e4496a4d (#1166): Improve text-path positioning accuracy",
	"text/textPath/two-paths":                                      "resvg e4496a4d (#1166): Improve text-path positioning accuracy",
	"text/textPath/very-long-text":                                 "resvg e4496a4d (#1166): Improve text-path positioning accuracy",
	"text/textPath/with-baseline-shift":                            "resvg e4496a4d (#1166): Improve text-path positioning accuracy",
	"text/textPath/with-baseline-shift-and-rotate":                 "resvg e4496a4d (#1166): Improve text-path positioning accuracy",
	"text/textPath/with-coordinates-on-text":                       "resvg e4496a4d (#1166): Improve text-path positioning accuracy",
	"text/textPath/with-coordinates-on-textPath":                   "resvg e4496a4d (#1166): Improve text-path positioning accuracy",
	"text/textPath/with-filter":                                    "resvg e4496a4d (#1166): Improve text-path positioning accuracy",
	"text/textPath/with-invalid-path-and-xlink-href":               "resvg e4496a4d (#1166): Improve text-path positioning accuracy",
	"text/textPath/with-letter-spacing":                            "resvg e4496a4d (#1166): Improve text-path positioning accuracy",
	"text/textPath/with-path":                                      "resvg e4496a4d (#1166): Improve text-path positioning accuracy",
	"text/textPath/with-path-and-xlink-href":                       "resvg e4496a4d (#1166): Improve text-path positioning accuracy",
	"text/textPath/with-rotate":                                    "resvg e4496a4d (#1166): Improve text-path positioning accuracy",
	"text/textPath/with-transform-on-a-referenced-path":            "resvg e4496a4d (#1166): Improve text-path positioning accuracy",
	"text/textPath/with-transform-outside-a-referenced-path":       "resvg e4496a4d (#1166): Improve text-path positioning accuracy",
	"text/textPath/with-underline":                                 "resvg e4496a4d (#1166): Improve text-path positioning accuracy",
	"text/textPath/writing-mode=tb":                                "resvg e4496a4d (#1166): Improve text-path positioning accuracy",
	"text/tspan/mixed-font-size":                                   "resvg 41e156d1 (#1294): Shape text with `parley_engine`",
	"text/tspan/text-shaping-across-multiple-tspan-2":              "resvg 41e156d1 (#1294): Shape text with `parley_engine`",
	"text/writing-mode/mixed-languages-with-tb-and-underline":      "resvg 1d40edd3 (#1290): Skip last-resort fonts in font fallback. usvg 0.51 falls back to the font LastResortTest",
	"text/writing-mode/tb-with-rotate-and-underline":               "resvg 1d40edd3 (#1290): Skip last-resort fonts in font fallback. usvg 0.51 falls back to the font LastResortTest",
}

// The outcomes of a file of TestSVGFiles.
const (
	outcomeSameObjects  = "the same objects"
	outcomeSamePixels   = "objects differ, 0 pixels differ"
	outcomeWithinRaster = "text or a raster image, at most 1 percent of the pixels differ"
	outcomeBothFail     = "neither usvg nor svg parses the file"
	outcomeListed       = "differs, in the list of later usvg"
	outcomeFail         = "fails"
)

// TestSVGFiles compares the PDF file of each SVG file of the tests of resvg
// with the file of krilla-svg, and logs the number of files of each
// outcome.
func TestSVGFiles(t *testing.T) {
	needOracle(t)
	needProgram(t, "mutool")
	needProgram(t, "pdftoppm")
	dir := filepath.Join(root, "svg", "testdata", "tests")
	var files []string
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && strings.HasSuffix(p, ".svg") {
			files = append(files, p)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if testing.Short() {
		// One file in 20 in short mode.
		var short []string
		for i, f := range files {
			if i%20 == 0 {
				short = append(short, f)
			}
		}
		files = short
	}

	var mu sync.Mutex
	counts := map[string]int{}
	seen := map[string]bool{}
	t.Run("files", func(t *testing.T) {
		for _, file := range files {
			name, err := filepath.Rel(dir, file)
			if err != nil {
				t.Fatal(err)
			}
			name = filepath.ToSlash(strings.TrimSuffix(name, ".svg"))
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				outcome := compareSVGFile(t, name, abs(t, "svg", "testdata", "tests", filepath.FromSlash(name)+".svg"))
				mu.Lock()
				counts[outcome]++
				seen[name] = true
				mu.Unlock()
			})
		}
	})
	var lines []string
	for k, v := range counts {
		lines = append(lines, fmt.Sprintf("%5d %s", v, k))
	}
	sort.Strings(lines)
	t.Logf("%d SVG files:\n%s", len(files), strings.Join(lines, "\n"))
	if !testing.Short() {
		for name := range svgDifferences {
			if !seen[name] {
				t.Errorf("the list of later usvg holds %s, which is not a test", name)
			}
		}
		for name := range svgSlowFiles {
			if !seen[name] {
				t.Errorf("the list of slow files holds %s, which is not a test", name)
			}
		}
	}
}

// compareSVGFile compares the PDF file of pdfsvg for an SVG file with the
// file of krilla-svg, and returns the outcome.
func compareSVGFile(t *testing.T, name, file string) string {
	t.Helper()
	reason, listed := svgDifferences[name]
	fail := func(format string, args ...any) string {
		if listed {
			t.Logf("listed (%s): "+format, append([]any{reason}, args...)...)
			return outcomeListed
		}
		t.Errorf(format, args...)
		return outcomeFail
	}
	got, goErr := goSVG(file)
	// The oracle has a limit, so that a file on which usvg does not end fails.
	ctx, cancel := context.WithTimeout(t.Context(), svgOracleTimeout)
	defer cancel()
	answers, err := tryAsk(ctx, t, svgQuestionFor(file))
	if err != nil {
		if goErr != nil {
			t.Errorf("pdfsvg gives an error, and the oracle does not answer: %v", goErr)
			return outcomeFail
		}
		if why, slow := svgSlowFiles[name]; slow {
			t.Logf("the oracle does not answer in time (%s): %v", why, err)
			return outcomeListed
		}
		return fail("the oracle does not answer: %v", err)
	}
	a := answers[0]
	switch {
	case a.Err != "" && goErr != nil:
		return outcomeBothFail
	case a.Err != "":
		return fail("krilla-svg gives an error and pdfsvg does not: %s", a.Err)
	case goErr != nil:
		return fail("pdfsvg gives an error and krilla-svg does not: %v", goErr)
	}
	gotFile, err := readPDF(got)
	if err != nil {
		t.Fatalf("reading the file of pdfsvg: %v", err)
	}
	for _, o := range gotFile.Objects {
		if o.DecodeErr != nil {
			t.Errorf("object %d of the file of pdfsvg: %v", o.Ref.Num, o.DecodeErr)
		}
	}
	wantFile, err := readPDF(a.Data)
	if err != nil {
		t.Fatalf("reading the file of krilla-svg: %v", err)
	}
	diffs := comparePDF(gotFile, wantFile)
	if len(diffs) == 0 {
		if listed {
			t.Errorf("the file is in the list of later usvg (%s), but the objects are the same", reason)
		}
		return outcomeSameObjects
	}
	rasterOrText := hasRasterOrText(gotFile) || hasRasterOrText(wantFile)
	gotPath := writeTemp(t, "pdfsvg.pdf", got)
	wantPath := writeTemp(t, "krilla.pdf", a.Data)
	worst := 0.0
	var notes []string
	for _, r := range []struct {
		name   string
		render func(*testing.T, string, int, float64) *image.NRGBA
	}{{"MuPDF", renderMuPDF}, {"Poppler", renderPoppler}} {
		g, w := r.render(t, gotPath, 1, 72), r.render(t, wantPath, 1, 72)
		n := diffPixels(g, w, 1)
		b := w.Bounds()
		share := float64(n) / float64(max(1, b.Dx()*b.Dy()))
		worst = max(worst, share)
		notes = append(notes, fmt.Sprintf("%s: %d of %d pixels differ", r.name, n, b.Dx()*b.Dy()))
	}
	summary := fmt.Sprintf("%s. %d objects differ, the first: %s", strings.Join(notes, ", "), len(diffs), diffs[0])
	switch {
	case worst == 0:
		if listed {
			t.Errorf("the file is in the list of later usvg (%s), but 0 pixels differ", reason)
		}
		return outcomeSamePixels
	case rasterOrText && worst <= 0.01:
		if listed {
			t.Errorf("the file is in the list of later usvg (%s), but it is within the gate: %s", reason, summary)
		}
		return outcomeWithinRaster
	}
	return fail("%s", summary)
}

// hasRasterOrText reports whether a PDF file holds an image or a font.
func hasRasterOrText(f *pdfFile) bool {
	for _, o := range f.Objects {
		c := canon(o.Value)
		if strings.Contains(c, "/Subtype /Image") || strings.Contains(c, "/Type /Font") {
			return true
		}
	}
	return false
}

// goFontDB fills a font database as load_svg of the oracle fills the
// database of usvg: the fonts of each folder in the order of their names,
// then each file, then the generic families. A nil spec gives an empty
// database, the default of usvg.
func goFontDB(f *fontsSpec) (*svg.FontDatabase, error) {
	db := svg.NewFontDatabase()
	if f == nil {
		return db, nil
	}
	var files []string
	for _, d := range f.Dirs {
		entries, err := os.ReadDir(d)
		if err != nil {
			return nil, err
		}
		var names []string
		for _, e := range entries {
			switch strings.ToLower(filepath.Ext(e.Name())) {
			case ".ttf", ".ttc", ".otf", ".otc":
				names = append(names, filepath.Join(d, e.Name()))
			}
		}
		slices.Sort(names)
		files = append(files, names...)
	}
	files = append(files, f.Files...)
	for _, name := range files {
		data, err := os.ReadFile(name)
		if err != nil {
			return nil, err
		}
		db.LoadFontData(data)
	}
	for _, s := range []struct {
		family string
		set    func(string)
	}{
		{f.Serif, db.SetSerifFamily},
		{f.SansSerif, db.SetSansSerifFamily},
		{f.Cursive, db.SetCursiveFamily},
		{f.Fantasy, db.SetFantasyFamily},
		{f.Monospace, db.SetMonospaceFamily},
	} {
		if s.family != "" {
			s.set(s.family)
		}
	}
	return db, nil
}

// goDrawSVG makes the call draw_svg of a scene with pdfsvg, as the oracle
// makes it with krilla-svg. A width or a height of 0 takes the size of the
// tree.
func goDrawSVG(s *pdf.Surface, o opSpec) error {
	data, err := os.ReadFile(o.File)
	if err != nil {
		return err
	}
	db, err := goFontDB(o.Fonts)
	if err != nil {
		return err
	}
	tree, err := svg.FromData(data, svg.WithResourcesDir(filepath.Dir(o.File)), svg.WithFontResolver(db))
	if err != nil {
		return fmt.Errorf("parsing %s: %w", o.File, err)
	}
	w, h := o.Width, o.Height
	if w == 0 {
		w = tree.Size().Width()
	}
	if h == 0 {
		h = tree.Size().Height()
	}
	size, ok := path.SizeFromWH(w, h)
	if !ok {
		return errors.New("the size of the SVG file is not valid")
	}
	var opts []pdfsvg.Option
	if o.EmbedText != nil {
		opts = append(opts, pdfsvg.WithEmbedText(*o.EmbedText))
	}
	if o.FilterDPI != nil {
		opts = append(opts, pdfsvg.WithFilterDPI(*o.FilterDPI))
	}
	if o.FilterMaxSize != nil {
		opts = append(opts, pdfsvg.WithFilterMaxSize(*o.FilterMaxSize))
	}
	if !pdfsvg.Draw(s, tree, size, opts...) {
		return errors.New("pdfsvg cannot draw the tree")
	}
	return nil
}

// TestSceneDrawSVG compares the call draw_svg of a scene, which goDrawSVG
// makes with pdfsvg, with krilla-svg: an SVG file at another size than its
// own, after a transform, with a filter, which both draw into an image, and
// with the settings of SvgSettings.
//
// The filter is a color matrix. svg draws the filters with filtra since resvg
// d950e16b (#1255), and resvg 0.51, which krilla-svg uses, does too (D108).
func TestSceneDrawSVG(t *testing.T) {
	pattern := abs(t, "svg", "testdata", "tests", "paint-servers", "pattern", "simple-case.svg")
	hueRotate := abs(t, "svg", "testdata", "tests", "filters", "filter-functions", "hue-rotate-function-45.svg")
	text := abs(t, "svg", "testdata", "tests", "text", "text", "simple-case.svg")
	withText := drawSVG(text, 100, 100)
	withText["fonts"] = svgFonts()
	outlinedText := drawSVG(text, 100, 100)
	outlinedText["fonts"] = svgFonts()
	outlinedText["embed_text"] = false
	scaled := drawSVG(hueRotate, 50, 50)
	// This resolution divided by 72 is not exact in a float32, so the order
	// of the product changes the pixels. The limit of the second one applies.
	scaled["filter_dpi"] = 170.1
	limited := drawSVG(hueRotate, 50, 50)
	limited["filter_dpi"] = 300
	limited["filter_max_size"] = 37
	unlimited := drawSVG(hueRotate, 50, 50)
	unlimited["filter_dpi"] = 300
	unlimited["filter_max_size"] = 0
	q := sceneQuestion{Krilla: scene{
		Settings: map[string]any{"xmp_metadata": false},
		Pages: []pageSpec{{Width: 200, Height: 200, Ops: []op{
			drawSVG(pattern, 200, 89),
			pushTransform(1, 0, 0, 1, 100, 100),
			drawSVG(hueRotate, 50, 50),
			pop(),
			pushTransform(0.5, 0, 0, 0.5, 150, 150),
			scaled,
			pop(),
			limited,
			unlimited,
		}}, {Width: 200, Height: 200, Ops: []op{
			withText,
			pushTransform(1, 0, 0, 1, 100, 100),
			outlinedText,
			pop(),
		}}},
	}}
	compareScene(t, documentCase{"draw_svg", q.Krilla}, ask(t, q)[0])
}
