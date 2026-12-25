package okage_test

// This file ports no upstream file. It holds the benchmarks of the masks of
// D127.

import (
	"math/rand/v2"
	"testing"

	"github.com/xo/okage"
)

// BenchmarkMaskFromLuminance makes a soft mask of a page over a white
// backdrop. Opaque is a page of opaque pixels, and Mixed one of pixels of
// each alpha.
func BenchmarkMaskFromLuminance(b *testing.B) {
	for _, bb := range []struct {
		name   string
		opaque bool
	}{{"Opaque", true}, {"Mixed", false}} {
		b.Run(bb.name, func(b *testing.B) {
			r := rand.New(rand.NewPCG(1, 2))
			pixmap := must(okage.NewPixmap(1000, 1000))
			data := pixmap.DataMut()
			for i := 0; i < len(data); i += 4 {
				a := 255
				if !bb.opaque {
					a = r.IntN(256)
				}
				for k := range 3 {
					data[i+k] = uint8(r.IntN(a + 1))
				}
				data[i+3] = uint8(a)
			}
			b.ReportAllocs()
			for b.Loop() {
				okage.MaskFromLuminance(pixmap.AsRef(), okage.ColorWhite)
			}
		})
	}
}

// maskPaths are the small paths of the benchmarks of the masks.
func maskPaths() map[string]*okage.Path {
	return map[string]*okage.Path{
		"Rect":   okage.PathFromRect(must(okage.RectFromXYWH(100.3, 200.6, 60, 20))),
		"Circle": must(okage.PathFromCircle(130, 210, 10)),
	}
}

// BenchmarkMaskFillPath fills a small path into a mask of a page that holds
// its pixels.
func BenchmarkMaskFillPath(b *testing.B) {
	for name, p := range maskPaths() {
		b.Run(name, func(b *testing.B) {
			mask := must(okage.NewMask(1200, 800))
			mask.DataMut()
			b.ReportAllocs()
			for b.Loop() {
				mask.FillPath(p, okage.FillRuleWinding, true, okage.IdentityTransform())
			}
		})
	}
}

// BenchmarkMaskIntersectPath intersects a clip of a page with a small path.
// Pixels starts from a mask that holds the pixels of the page, and RectMask
// from a mask of NewRectMask of the page.
func BenchmarkMaskIntersectPath(b *testing.B) {
	page := must(okage.IntRectFromXYWH(2, 2, 1196, 796))
	rectMask := must(okage.NewRectMask(1200, 800, page))
	pixels := must(okage.NewMask(1200, 800))
	pixels.FillPath(okage.PathFromRect(page.ToRect()), okage.FillRuleWinding, false, okage.IdentityTransform())
	for _, m := range []struct {
		name string
		mask *okage.Mask
	}{{"Pixels", pixels}, {"RectMask", rectMask}} {
		for name, p := range maskPaths() {
			b.Run(m.name+"/"+name, func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					m.mask.Clone().IntersectPath(p, okage.FillRuleWinding, true, okage.IdentityTransform())
				}
			})
		}
	}
}
