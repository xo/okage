package okage_test

// This file ports no upstream test. It checks the ink of a thin stroke, the
// sum of the coverage of its pixels, against its width times its length
// (D121).

import (
	"fmt"
	"math"
	"testing"

	"github.com/xo/okage"
)

// strokeInk strokes a line of the given length, width and angle in degrees
// around the point (50+off, 50+off) with coverage, and returns the sum of the coverage.
func strokeInk(coverage okage.Coverage, length float64, width float32, angle, off float64) float64 {
	sin, cos := math.Sincos(angle * math.Pi / 180)
	c, dx, dy := 50+off, cos*length/2, sin*length/2
	pb := okage.NewPathBuilder()
	pb.MoveTo(float32(c-dx), float32(c-dy))
	pb.LineTo(float32(c+dx), float32(c+dy))
	paint := okage.DefaultPaint()
	paint.Coverage = coverage
	stroke := okage.DefaultStroke()
	stroke.Width = width
	pixmap := must(okage.NewPixmap(100, 100))
	pixmap.StrokePath(must(pb.Finish()), &paint, &stroke, okage.IdentityTransform(), nil)
	var sum float64
	for i := 3; i < len(pixmap.Data()); i += 4 {
		sum += float64(pixmap.Data()[i]) / 255
	}
	return sum
}

// TestStrokeInk checks that StrokePath does not widen a thin stroke to a
// pixel. The ink of a horizontal or vertical stroke, and of a stroke that is
// wider than a pixel, is its width times its length.
//
// A hairline at an angle has less ink. tiny-skia gives it the coverage of its
// width in each column, or in each row when it is steep, and not across the
// line. So its ink is the width times the longer side of its bounds: 0.71 of
// the exact ink at 45 degrees. The renderer keeps the bytes of tiny-skia
// (D16), so the test expects that ink. CoverageExact has the exact ink (D121).
func TestStrokeInk(t *testing.T) {
	const length = 60
	for _, width := range []float32{0.25, 0.5, 0.72, 0.96, 1.5} {
		for _, angle := range []float64{0, 90, 17, 30, 45} {
			t.Run(fmt.Sprintf("width=%v angle=%v", width, angle), func(t *testing.T) {
				want := float64(width) * length
				if width <= 1 {
					sin, cos := math.Sincos(angle * math.Pi / 180)
					want *= max(math.Abs(sin), math.Abs(cos))
				}
				for _, off := range []float64{0, 0.25, 0.5} {
					got := strokeInk(okage.Coverage8x8, length, width, angle, off)
					if math.Abs(got-want) > 0.02*want {
						t.Errorf("off=%v: the ink is %.3f, want %.3f", off, got, want)
					}
				}
			})
		}
	}
}

// TestStrokeInkExact checks that the ink of a stroke with CoverageExact is
// its width times its length at each angle. Each pixel rounds its coverage
// to a step of 1/255, so the test accepts half a step for each of the two
// pixels that a thin stroke covers across its width.
func TestStrokeInkExact(t *testing.T) {
	const length = 60
	for _, width := range []float32{0.1, 0.25, 0.5, 0.72, 0.96, 1, 1.04, 1.5, 4} {
		for angle := 0.0; angle < 180; angle += 7.5 {
			for _, off := range []float64{0, 0.25, 0.5, 0.61} {
				want := float64(width) * length
				got := strokeInk(okage.CoverageExact, length, width, angle, off)
				if math.Abs(got-want) > 0.002*want+2*length*0.5/255 {
					t.Errorf("width=%v angle=%v off=%v: the ink is %.3f, want %.3f", width, angle, off, got, want)
				}
			}
		}
	}
}
