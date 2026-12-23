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
// around the point (50+off, 50+off), and returns the sum of the coverage.
func strokeInk(length float64, width float32, angle, off float64) float64 {
	sin, cos := math.Sincos(angle * math.Pi / 180)
	c, dx, dy := 50+off, cos*length/2, sin*length/2
	pb := okage.NewPathBuilder()
	pb.MoveTo(float32(c-dx), float32(c-dy))
	pb.LineTo(float32(c+dx), float32(c+dy))
	paint := okage.DefaultPaint()
	paint.Coverage = okage.Coverage8x8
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
// (D16), so the test expects that ink. D121 adds CoverageExact for the exact
// ink, which is not written yet.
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
					got := strokeInk(length, width, angle, off)
					if math.Abs(got-want) > 0.02*want {
						t.Errorf("off=%v: the ink is %.3f, want %.3f", off, got, want)
					}
				}
			})
		}
	}
}
