package okage

// This file ports no upstream file. It tests the fast paths of the masks of
// D127 against the scan converter, the pipeline and the loop of upstream.

import (
	"bytes"
	"math"
	"math/rand/v2"
	"testing"

	"github.com/xo/okage/internal/wide"
	"github.com/xo/okage/path"
)

// slowRect returns the rectangle of p, a path of PathFromRect, with one more
// line of no length at its end. axisRect does not take such a path, so the
// scan converter fills it, and the line adds no edge.
func slowRect(t *testing.T, p *Path) *Path {
	t.Helper()
	pts := p.Points()
	pb := path.NewPathBuilder()
	pb.MoveTo(pts[0].X, pts[0].Y)
	for _, pt := range append(pts[1:4:4], pts[0]) {
		pb.LineTo(pt.X, pt.Y)
	}
	pb.Close()
	slow, ok := pb.Finish()
	if !ok {
		t.Fatal("the path is empty")
	}
	if _, _, _, _, ok := axisRect(slow, IdentityTransform()); ok {
		t.Fatal("axisRect takes the path of the scan converter")
	}
	return slow
}

// randomSide returns a side of a rectangle: on the grid of the pixels, on
// or near the grid of the samples, or at any place, also out of the mask.
func randomSide(r *rand.Rand, size int) float32 {
	v := r.Float32()*float32(size+20) - 10
	switch r.IntN(6) {
	case 0:
		return float32(math.Round(float64(v)))
	case 1:
		return float32(math.Round(float64(v)*8) / 8)
	case 2:
		return float32(math.Round(float64(v)*8)/8) + (r.Float32()-0.5)/64
	case 3:
		return v * 1000
	}
	return v
}

// randomAxisRect returns the path of a rectangle and a transform that keeps
// its sides along the axes.
func randomAxisRect(r *rand.Rand, w, h int) (*Path, Transform, bool) {
	x0, x1 := randomSide(r, w), randomSide(r, w)
	y0, y1 := randomSide(r, h), randomSide(r, h)
	if r.IntN(3) == 0 {
		x1 = x0 + r.Float32()*1.5
	}
	if r.IntN(3) == 0 {
		y1 = y0 + r.Float32()*1.5
	}
	rect, ok := path.RectFromLTRB(min(x0, x1), min(y0, y1), max(x0, x1), max(y0, y1))
	if !ok {
		return nil, Transform{}, false
	}
	ts := IdentityTransform()
	switch r.IntN(5) {
	case 0:
		ts = path.TransformFromTranslate(r.Float32()*8-4, r.Float32()*8-4)
	case 1:
		ts = path.TransformFromRow(0.3+r.Float32(), 0, 0, 0.3+r.Float32(), r.Float32()*8, r.Float32()*8)
	case 2:
		ts = path.TransformFromRow(1, 0, 0, -1, 0, float32(h))
	case 3:
		ts = path.TransformFromRow(0, 1, -1, 0, float32(w), 0)
	}
	return path.PathFromRect(rect), ts, true
}

// TestFillAxisRectBytes tests that FillPath and IntersectPath with a
// rectangle along the axes give the bytes of the scan converter, on a mask
// that a caller can hold and on a mask that holds only some rows.
func TestFillAxisRectBytes(t *testing.T) {
	r := rand.New(rand.NewPCG(127, 1))
	taken := 0
	for i := range 20000 {
		w, h := 1+r.IntN(50), 1+r.IntN(40)
		p, ts, ok := randomAxisRect(r, w, h)
		if !ok {
			continue
		}
		if _, _, _, _, ok := axisRect(p, ts); ok {
			taken++
		}
		slow := slowRect(t, p)
		rule, antiAlias := FillRule(r.IntN(2)), r.IntN(3) > 0
		mask := sparseMask(t, r, uint32(w), uint32(h))
		rows := mask.Clone()
		inter, interRows := mask.Clone(), mask.Clone()
		want, wantInter := mask.Clone(), mask.Clone()

		want.FillPath(slow, rule, antiAlias, ts)
		mask.FillPath(p, rule, antiAlias, ts)
		rows.FillPath(p, rule, antiAlias, ts)
		if !bytes.Equal(mask.Data(), want.Data()) || !bytes.Equal(rows.Data(), want.Data()) {
			t.Fatalf("case %d: %dx%d, %v with %v, anti-alias %t: the fills differ", i, w, h, p.Bounds(), ts, antiAlias)
		}
		wantInter.IntersectPath(slow, rule, antiAlias, ts)
		inter.DataMut()
		inter.IntersectPath(p, rule, antiAlias, ts)
		interRows.IntersectPath(p, rule, antiAlias, ts)
		if !bytes.Equal(inter.Data(), wantInter.Data()) || !bytes.Equal(interRows.Data(), wantInter.Data()) {
			t.Fatalf("case %d: %dx%d, %v with %v, anti-alias %t: the intersections differ", i, w, h, p.Bounds(), ts, antiAlias)
		}
	}
	if taken < 15000 {
		t.Errorf("the fast path took %d rectangles of 20000", taken)
	}
}

// TestFillAxisRectLarge tests a mask with a side at the limit of the tiles,
// and one past it, which the scan converter fills.
func TestFillAxisRectLarge(t *testing.T) {
	for _, w := range []uint32{drawTilerMaxDimensions, drawTilerMaxDimensions + 9} {
		for _, sides := range [][2]float32{{0.3, float32(w) - 0.4}, {8180.6, 8190.9}, {8190.2, 9000}, {-1e9, 1e9}} {
			rect, ok := path.RectFromLTRB(sides[0], 0.4, sides[1], 2.6)
			if !ok {
				t.Fatal("no rectangle")
			}
			p := path.PathFromRect(rect)
			got, _ := NewMask(w, 3)
			want, _ := NewMask(w, 3)
			got.FillPath(p, FillRuleWinding, true, IdentityTransform())
			want.FillPath(slowRect(t, p), FillRuleWinding, true, IdentityTransform())
			if !bytes.Equal(got.Data(), want.Data()) {
				t.Errorf("width %d, sides %v: the masks differ", w, sides)
			}
		}
	}
}

// TestLerpRow tests lerpRow against the pipeline of the blitter of a mask,
// for each value of a pixel and each coverage.
func TestLerpRow(t *testing.T) {
	size, _ := path.IntSizeFromWH(256, 1)
	for alpha := range 256 {
		data := make([]byte, 256)
		for i := range data {
			data[i] = uint8(i)
		}
		got, _ := MaskFromVec(bytes.Clone(data), size)
		want, _ := MaskFromVec(data, size)
		got.lerpRow(0, 0, 256, uint8(alpha))
		subpix := want.asSubpixmap()
		blitter, _ := newRasterPipelineBlitterMask(&subpix)
		aa, runs := make([]alphaU8, 257), make([]alphaRun, 257)
		aa[0], runs[0] = uint8(alpha), 256
		blitter.blitAntiH(0, 0, aa, runs)
		blitter.releaseMask()
		if !bytes.Equal(got.data, want.data) {
			t.Fatalf("coverage %d: the rows differ", alpha)
		}
	}
}

// TestIntersectRectMask tests IntersectPath on a mask of NewRectMask against
// the same mask in pixels, for rectangles and for curves.
func TestIntersectRectMask(t *testing.T) {
	r := rand.New(rand.NewPCG(127, 2))
	for i := range 5000 {
		w, h := 1+r.IntN(70), 1+r.IntN(50)
		rect, ok := path.IntRectFromXYWH(int32(r.IntN(w+10)-5), int32(r.IntN(h+10)-5), uint32(1+r.IntN(w)), uint32(1+r.IntN(h)))
		if !ok {
			t.Fatal("no rectangle")
		}
		p, ts, ok := randomAxisRect(r, w, h)
		if !ok {
			continue
		}
		if r.IntN(2) == 0 {
			circle, ok := path.PathFromCircle(r.Float32()*float32(w), r.Float32()*float32(h), 0.1+r.Float32()*30)
			if !ok {
				t.Fatal("no circle")
			}
			p = circle
		}
		rule, antiAlias := FillRule(r.IntN(2)), r.IntN(3) > 0
		got, ok := NewRectMask(uint32(w), uint32(h), rect)
		if !ok {
			t.Fatal("NewRectMask failed")
		}
		want, other := got.Clone(), got.Clone()
		want.unrect()
		before := bytes.Clone(want.Clone().Data())
		got.IntersectPath(p, rule, antiAlias, ts)
		want.IntersectPath(p, rule, antiAlias, ts)
		held := 0
		if top, bottom := got.rows(); top < bottom {
			held = (bottom - top) * got.stride
			_, y0, _, y1 := pathPixelBounds(p, ts, w, h)
			if top < y0 || bottom > y1 {
				t.Fatalf("case %d: the mask holds the rows %d to %d, and the path covers %d to %d", i, top, bottom, y0, y1)
			}
		}
		if !bytes.Equal(got.Data(), want.Data()) {
			t.Fatalf("case %d: %dx%d with %v: the masks differ, %d pixels held", i, w, h, rect, held)
		}
		if !bytes.Equal(other.Data(), before) {
			t.Fatalf("case %d: IntersectPath changed a clone", i)
		}
	}
}

// TestMaskBlitterReuse tests that a blitter of the pool holds no pixels, and
// that a fill of a rectangle and a fill with the scan converter allocate no
// pipeline.
func TestMaskBlitterReuse(t *testing.T) {
	mask, _ := NewMask(40, 40)
	mask.DataMut()
	subpix := mask.asSubpixmap()
	b, _ := newRasterPipelineBlitterMask(&subpix)
	b.releaseMask()
	if b.pixmap != nil || b.blitAntiHRp.lowp.pixmap != nil {
		t.Error("a blitter of the pool holds pixels")
	}
	rect, _ := path.RectFromXYWH(3.3, 4.4, 20, 10)
	p := path.PathFromRect(rect)
	if n := testing.AllocsPerRun(100, func() { mask.FillPath(p, FillRuleWinding, true, IdentityTransform()) }); n != 0 {
		t.Errorf("a fill of a rectangle makes %v allocations, want 0", n)
	}
}

// TestLuminanceBytes tests the table and the opaque pixels of luminance
// against the loop of upstream with the divisions.
func TestLuminanceBytes(t *testing.T) {
	r := rand.New(rand.NewPCG(127, 3))
	pixmap, _ := NewPixmap(256, 256)
	for i := 0; i < len(pixmap.data); i += 4 {
		a := i / 4 / 256
		if r.IntN(2) == 0 {
			a = 255
		}
		for k := range 3 {
			pixmap.data[i+k] = uint8(r.IntN(a + 1))
		}
		pixmap.data[i+3] = uint8(a)
	}
	for _, backdrop := range []Color{ColorBlack, ColorWhite, ColorFromRGBA8(10, 200, 77, 255)} {
		lumaBC := float32(backdrop.Red()*0.2126) + float32(backdrop.Green()*0.7152) + float32(backdrop.Blue()*0.0722)
		got := MaskFromLuminance(pixmap.AsRef(), backdrop).Data()
		for i := range got {
			px := pixmap.data[i*4 : i*4+4]
			cr, cg, cb, a := float32(px[0])/255.0, float32(px[1])/255.0, float32(px[2])/255.0, float32(px[3])/255.0
			if px[3] != 0 {
				cr /= a
				cg /= a
				cb /= a
			}
			luma := float32(cr*0.2126) + float32(cg*0.7152) + float32(cb*0.0722)
			v := float32(luma*a) + float32(lumaBC*(1.0-a))
			if want := wide.TruncU8(ceilF32(clampF32(float32(v*255.0), 0.0, 255.0))); got[i] != want {
				t.Fatalf("pixel %v over %v: %d, want %d", px, backdrop, got[i], want)
			}
		}
	}
}
