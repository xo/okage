package filtra

import (
	"encoding/json"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/xo/okage"
	"github.com/xo/okage/filter"
	"github.com/xo/okage/path"
)

// parseQuestion is a question of the kind "parse".
type parseQuestion struct {
	Kind string `json:"kind"`
	SVG  string `json:"svg"`
}

// document is the answer of the oracle to a parseQuestion: the document of
// tests/src/svg.rs of filtra.
type document struct {
	Width     uint32    `json:"width"`
	Height    uint32    `json:"height"`
	Transform [4]uint32 `json:"transform"`
	Shapes    []shape   `json:"shapes"`
	Filter    *filterJ  `json:"filter"`
	Images    [][]shape `json:"images"`
}

// shape is a filled path of a document, with its path data as kurbo writes
// it and its color, which is not premultiplied.
type shape struct {
	D     string    `json:"d"`
	Color [4]uint32 `json:"color"`
}

// TestScenes compares okage with filtra on the filter of each SVG file of
// the tests of filtra.
func TestScenes(t *testing.T) {
	if skipReason != "" {
		t.Skip(skipReason)
	}
	dir := filepath.Join(upstreamDir, "tests", "svg")
	var names []string
	var questions []parseQuestion
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".svg") {
			return err
		}
		text, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		names = append(names, strings.TrimSuffix(filepath.ToSlash(rel), ".svg"))
		questions = append(questions, parseQuestion{Kind: "parse", SVG: string(text)})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(questions) == 0 {
		t.Fatalf("no SVG file in %s", dir)
	}

	var applyNames []string
	var applies []applyQuestion
	var results []result
	plain := 0
	for i, a := range ask(t, questions) {
		if a.status != statusOK {
			t.Errorf("%s: the oracle cannot parse the file: %s", names[i], a.data)
			continue
		}
		var doc document
		if err := json.Unmarshal(a.data, &doc); err != nil {
			t.Fatalf("%s: %v", names[i], err)
		}
		if doc.Filter == nil {
			plain++
			continue
		}
		f, err := fromJSON(doc.Filter)
		if err != nil {
			t.Fatalf("%s: %v", names[i], err)
		}
		ts := filter.NewTransform(fb(doc.Transform[:], 0), fb(doc.Transform[:], 1), fb(doc.Transform[:], 2), fb(doc.Transform[:], 3))
		pixels := rasterize(t, doc.Shapes, doc.Width, doc.Height, ts.Sx, ts.Sy, ts.Tx, ts.Ty)
		draw := func(node int, subregion filter.Rect, rect filter.IntRect, data []byte) {
			shapes := doc.Images[doc.Filter.Nodes[node].I[0]]
			// Like `<use>`, a referenced element is placed at the subregion's origin.
			tx := float64(ts.Sx)*float64(subregion.X) + float64(ts.Tx) - float64(rect.X0)
			ty := float64(ts.Sy)*float64(subregion.Y) + float64(ts.Ty) - float64(rect.Y0)
			copy(data, rasterize(t, shapes, rect.Width(), rect.Height(), ts.Sx, ts.Sy, float32(tx), float32(ty)))
		}
		q, r := applyOkage(&f, pixels, doc.Width, doc.Height, ts, draw)
		applyNames = append(applyNames, names[i])
		applies = append(applies, q)
		results = append(results, r)
	}

	c := compare(t, applies, results, func(i int) string { return applyNames[i] })
	t.Logf("%d SVG files, %d without a filter; filters: %v", len(questions), plain, c)
}

// rasterize fills shapes into a transparent pixmap of width by height
// pixels with okage, with the transform that scales by sx and sy and moves
// by tx and ty. It returns the premultiplied pixels.
func rasterize(t *testing.T, shapes []shape, width, height uint32, sx, sy, tx, ty float32) []byte {
	t.Helper()
	if width == 0 || height == 0 {
		return nil
	}
	p, ok := okage.NewPixmap(width, height)
	if !ok {
		t.Fatalf("a pixmap of %dx%d", width, height)
	}
	ts := okage.TransformFromRow(sx, 0, 0, sy, tx, ty)
	for _, s := range shapes {
		pa, ok := parsePath(t, s.D)
		if !ok {
			continue
		}
		var c [4]uint8
		for i := range c {
			c[i] = uint8(math.Round(float64(fb(s.Color[:], i) * 255)))
		}
		paint := okage.DefaultPaint()
		paint.SetColorRGBA8(c[0], c[1], c[2], c[3])
		p.FillPath(pa, &paint, okage.FillRuleWinding, ts, nil)
	}
	return append([]byte(nil), p.Data()...)
}

// parsePath reads path data as BezPath::to_svg of kurbo writes it.
func parsePath(t *testing.T, d string) (*okage.Path, bool) {
	t.Helper()
	pb := path.NewPathBuilder()
	var cmd byte
	var pts []float32
	flush := func() {
		switch {
		case cmd == 'M' && len(pts) == 2:
			pb.MoveTo(pts[0], pts[1])
		case cmd == 'L' && len(pts) == 2:
			pb.LineTo(pts[0], pts[1])
		case cmd == 'Q' && len(pts) == 4:
			pb.QuadTo(pts[0], pts[1], pts[2], pts[3])
		case cmd == 'C' && len(pts) == 6:
			pb.CubicTo(pts[0], pts[1], pts[2], pts[3], pts[4], pts[5])
		case cmd == 'Z':
			pb.Close()
		default:
			return
		}
		pts = pts[:0]
	}
	for token := range strings.FieldsSeq(d) {
		if c := token[0]; c >= 'A' && c <= 'Z' {
			cmd, token = c, token[1:]
			pts = pts[:0]
			if cmd == 'Z' {
				flush()
				continue
			}
		}
		for part := range strings.SplitSeq(token, ",") {
			v, err := strconv.ParseFloat(part, 64)
			if err != nil {
				t.Fatalf("path data %q: %v", d, err)
			}
			pts = append(pts, float32(v))
		}
		flush()
	}
	return pb.Finish()
}
