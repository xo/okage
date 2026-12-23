package okage_test

// This file ports no upstream test. It checks CoverageExact, which fills a
// path with the exact area in each pixel (D121).

import (
	"crypto/sha256"
	"encoding/hex"
	"math"
	"math/rand/v2"
	"testing"
	"time"

	"github.com/xo/okage"
)

// fillExact fills p with CoverageExact on a pixmap of w by h pixels.
func fillExact(p *okage.Path, w, h uint32, rule okage.FillRule, ts okage.Transform) *okage.Pixmap {
	paint := okage.DefaultPaint()
	paint.Coverage = okage.CoverageExact
	pixmap := must(okage.NewPixmap(w, h))
	pixmap.FillPath(p, &paint, rule, ts, nil)
	return pixmap
}

// alphaAt returns the alpha of the pixel (x, y) of p.
func alphaAt(p *okage.Pixmap, x, y int) float64 {
	return float64(p.Data()[(y*int(p.Width())+x)*4+3])
}

// polygonPath returns the closed path of the points.
func polygonPath(points [][2]float64) *okage.Path {
	pb := okage.NewPathBuilder()
	for i, pt := range points {
		if i == 0 {
			pb.MoveTo(float32(pt[0]), float32(pt[1]))
			continue
		}
		pb.LineTo(float32(pt[0]), float32(pt[1]))
	}
	pb.Close()
	return must(pb.Finish())
}

// sampledAlpha returns the alpha of each pixel of a polygon on n by n
// pixels, from grid by grid samples that each take the winding number of
// their point. It shares no code with the renderer.
func sampledAlpha(points [][2]float64, n, grid int, evenOdd bool) []float64 {
	alpha := make([]float64, n*n)
	step := 1 / float64(grid)
	for sy := range n * grid {
		y := (float64(sy) + 0.5) * step
		row := make([]int, n*grid+1)
		for i, p := range points {
			q, w := points[(i+1)%len(points)], 1
			if p[1] > q[1] {
				p, q, w = q, p, -1
			}
			if y < p[1] || y >= q[1] {
				continue
			}
			x := p[0] + (y-p[1])*(q[0]-p[0])/(q[1]-p[1])
			row[int(min(max(math.Ceil(x/step-0.5), 0), float64(n*grid)))] += w
		}
		w := 0
		for sx := range n * grid {
			w += row[sx]
			if (evenOdd && w&1 != 0) || (!evenOdd && w != 0) {
				alpha[sy/grid*n+sx/grid] += 255 * step * step
			}
		}
	}
	return alpha
}

// TestCoverageExactPolygons compares random polygons, which cross
// themselves and leave the pixmap, with a grid of 64 by 64 samples.
func TestCoverageExactPolygons(t *testing.T) {
	const n = 16
	rnd := rand.New(rand.NewPCG(1, 121))
	for i := range 300 {
		points := make([][2]float64, 3+rnd.IntN(8))
		for j := range points {
			points[j] = [2]float64{
				float64(float32(rnd.Float64()*24 - 4)),
				float64(float32(rnd.Float64()*24 - 4)),
			}
		}
		for _, rule := range []okage.FillRule{okage.FillRuleWinding, okage.FillRuleEvenOdd} {
			got := fillExact(polygonPath(points), n, n, rule, okage.IdentityTransform())
			want := sampledAlpha(points, n, 64, rule == okage.FillRuleEvenOdd)
			for k, w := range want {
				if g := alphaAt(got, k%n, k/n); math.Abs(g-w) > 5 {
					t.Fatalf("polygon %d %v, pixel (%d, %d): the alpha is %v, want %.2f: %v", i, rule, k%n, k/n, g, w, points)
				}
			}
		}
	}
}

// TestCoverageExactRect checks a rectangle on fractions of pixels, and two
// that overlap in a part of a pixel, which counts once.
func TestCoverageExactRect(t *testing.T) {
	pb := okage.NewPathBuilder()
	pb.PushRect(must(okage.RectFromLTRB(1.25, 1.5, 3.75, 3)))
	got := fillExact(must(pb.Finish()), 5, 5, okage.FillRuleWinding, okage.IdentityTransform())
	for y, row := range [][]float64{{0, 0, 0, 0, 0}, {0, 96, 128, 96, 0}, {0, 191, 255, 191, 0}, {0, 0, 0, 0, 0}} {
		for x, want := range row {
			if a := alphaAt(got, x, y); a != want {
				t.Errorf("pixel (%d, %d): the alpha is %v, want %v", x, y, a, want)
			}
		}
	}
	pb = okage.NewPathBuilder()
	pb.PushRect(must(okage.RectFromLTRB(1, 1, 1.5, 2)))
	pb.PushRect(must(okage.RectFromLTRB(1.25, 1, 1.75, 2)))
	p := must(pb.Finish())
	if a := alphaAt(fillExact(p, 3, 3, okage.FillRuleWinding, okage.IdentityTransform()), 1, 1); a != 191 {
		t.Errorf("Winding: the alpha of the overlap is %v, want 191", a)
	}
	if a := alphaAt(fillExact(p, 3, 3, okage.FillRuleEvenOdd, okage.IdentityTransform()), 1, 1); a != 128 {
		t.Errorf("EvenOdd: the alpha of the overlap is %v, want 128", a)
	}
}

// TestCoverageExactCircle compares the ink of a circle, which has curves,
// with its area.
func TestCoverageExactCircle(t *testing.T) {
	for _, r := range []float64{0.4, 1, 3.3, 20, 45} {
		p := must(okage.PathFromCircle(50.3, 49.6, float32(r)))
		got := fillExact(p, 100, 100, okage.FillRuleWinding, okage.IdentityTransform())
		var sum float64
		for i := 3; i < len(got.Data()); i += 4 {
			sum += float64(got.Data()[i]) / 255
		}
		// The lines are inside the circle by a part of 1/128 of a pixel.
		if want := math.Pi * r * r; math.Abs(sum-want) > 2*math.Pi*r/128+0.01 {
			t.Errorf("r=%v: the ink is %.3f, want %.3f", r, sum, want)
		}
	}
}

// TestCoverageExactClip checks that a path that leaves the pixmap, and a
// path on a pixmap of more than one tile, give the pixels of the same path
// in the middle of a small pixmap.
func TestCoverageExactClip(t *testing.T) {
	pb := okage.NewPathBuilder()
	pb.MoveTo(3.2, 2.1)
	pb.CubicTo(60, 5, -10, 40, 37.7, 38.4)
	pb.LineTo(12.5, 30.25)
	pb.QuadTo(30, 12, 3.2, 2.1)
	p := must(pb.Finish())
	want := fillExact(p, 48, 48, okage.FillRuleWinding, okage.IdentityTransform())
	for _, d := range []struct{ dx, dy int }{{-20, 0}, {0, -20}, {-16, -9}, {8184 - 20, 3}} {
		w := uint32(24)
		if d.dx > 0 {
			w = 8300
		}
		got := fillExact(p, w, 24, okage.FillRuleWinding, okage.TransformFromTranslate(float32(d.dx), float32(d.dy)))
		for y := range 48 {
			for x := range 48 {
				gx, gy := x+d.dx, y+d.dy
				if gx < 0 || gy < 0 || gx >= int(w) || gy >= 24 {
					continue
				}
				if a, b := alphaAt(got, gx, gy), alphaAt(want, x, y); math.Abs(a-b) > 1 {
					t.Fatalf("moved by %v, pixel (%d, %d): the alpha is %v, want %v", d, x, y, a, b)
				}
			}
		}
	}
}

// TestCoverageExactHostile checks that a path with many crossings in each
// row, and a path with huge coordinates, end soon.
func TestCoverageExactHostile(t *testing.T) {
	rnd := rand.New(rand.NewPCG(2, 121))
	points := make([][2]float64, 2000)
	for i := range points {
		points[i] = [2]float64{rnd.Float64() * 100, rnd.Float64() * 100}
	}
	start := time.Now()
	fillExact(polygonPath(points), 100, 100, okage.FillRuleEvenOdd, okage.IdentityTransform())
	d := time.Since(start)
	t.Logf("2000 lines took %v", d)
	if d > 20*time.Second {
		t.Errorf("2000 lines took %v, want at most 20s", d)
	}

	for _, far := range []float64{1e6, 3e8, 1e12, 1e30} {
		got := fillExact(polygonPath([][2]float64{{-far, 3.5}, {far, 3.5}, {far, far}, {-far, far}}), 8, 8, okage.FillRuleWinding, okage.IdentityTransform())
		for y, want := range []float64{0, 0, 0, 128, 255, 255, 255, 255} {
			if a := alphaAt(got, 5, y); a != want {
				t.Errorf("far=%v: the alpha of the row %d is %v, want %v", far, y, a, want)
			}
		}
	}
}

// TestCoverageExactBytes checks the bytes of fills and strokes, which are
// the same in each build and on each architecture (D16).
func TestCoverageExactBytes(t *testing.T) {
	paint := okage.DefaultPaint()
	paint.SetColorRGBA8(50, 127, 150, 200)
	paint.Coverage = okage.CoverageExact
	pb := okage.NewPathBuilder()
	pb.MoveTo(50, 7.5)
	pb.LineTo(75, 87.5)
	pb.QuadTo(10, 60, 10, 37.5)
	pb.CubicTo(30, 0, 60, 90, 90, 37.5)
	pb.LineTo(25, 87.5)
	pb.Close()
	p := must(pb.Finish())
	pixmap := must(okage.NewPixmap(100, 100))
	pixmap.FillPath(p, &paint, okage.FillRuleEvenOdd, okage.IdentityTransform(), nil)
	paint.SetColorRGBA8(200, 20, 40, 255)
	for i, width := range []float32{0.3, 0.96, 2.5} {
		stroke := okage.DefaultStroke()
		stroke.Width = width
		stroke.LineJoin = okage.LineJoinRound
		pixmap.StrokePath(p, &paint, &stroke, okage.TransformFromRotateAt(float32(i)*25, 50, 50), nil)
	}
	const want = "87f539a6140b82b4e5c42bb9e06553117450f85c4b13cf02ddd49b548c4d0a47"
	sum := sha256.Sum256(pixmap.Data())
	if got := hex.EncodeToString(sum[:]); got != want {
		t.Errorf("expected the hash %s, got %s", want, got)
	}
}
