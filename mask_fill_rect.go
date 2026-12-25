package okage

import (
	"github.com/xo/okage/internal/wide"
	"github.com/xo/okage/path"
)

// This file ports no upstream file. It fills a rectangle along the axes into
// a mask without the scan converter, with the same bytes (D127).

// axisRect returns the sides of the path p with transform when the path is a
// rectangle along the axes, as PathFromRect makes it. It returns false for
// another path, and for a rectangle that the checks of fillPath or the scan
// converter treat in their own way: one with a side that is not finite or
// past scanBoundsLimit, or one that is nearly empty.
func axisRect(p *Path, transform Transform) (left, top, right, bottom float32, ok bool) {
	verbs, src := p.Verbs(), p.Points()
	if len(verbs) != 5 || len(src) != 4 || verbs[0] != path.PathVerbMove || verbs[1] != path.PathVerbLine ||
		verbs[2] != path.PathVerbLine || verbs[3] != path.PathVerbLine || verbs[4] != path.PathVerbClose {
		return 0, 0, 0, 0, false
	}
	pts := [4]Point(src)
	transform.MapPoints(pts[:])
	a, b, c, d := pts[0], pts[1], pts[2], pts[3]
	if !(a.Y == b.Y && b.X == c.X && c.Y == d.Y && d.X == a.X) &&
		!(a.X == b.X && b.Y == c.Y && c.X == d.X && d.Y == a.Y) {
		return 0, 0, 0, 0, false
	}
	left, right = min(a.X, c.X), max(a.X, c.X)
	top, bottom = min(a.Y, c.Y), max(a.Y, c.Y)
	// A comparison with NaN is false, so NaN gives false here.
	ok = left >= -scanBoundsLimit && top >= -scanBoundsLimit && right <= scanBoundsLimit && bottom <= scanBoundsLimit &&
		!path.IsNearlyZero(right-left) && !path.IsNearlyZero(bottom-top)
	return left, top, right, bottom, ok
}

// fillAxisRect fills the path p with transform into the pixels that data
// holds, when the path is a rectangle along the axes. It returns false, and
// changes nothing, when the scan converter must fill the path.
//
// The bytes are those of the scan converter. An edge of the rectangle is on
// the sample that newLineEdge rounds it to, in a grid of 4 by 4 samples in
// each pixel with anti-aliasing. The coverage of a pixel is the sum that
// superBlitter gives it. The fill rule changes nothing for one rectangle.
func (m *Mask) fillAxisRect(p *Path, antiAlias bool, transform Transform) bool {
	if drawTilerRequired(m.Width(), m.Height()) {
		return false
	}
	left, top, right, bottom, ok := axisRect(p, transform)
	if !ok {
		return false
	}
	shift := uint32(0)
	if antiAlias {
		shift = shiftPathAA
	}
	// sample returns the sample of an edge at v, as the clip of the edges to
	// the mask and newLineEdge give it.
	sample := func(v float32, limit uint32) int {
		v = min(max(v, 0), float32(limit))
		return int(fdot6Round(wide.TruncI32(float32(v * float32(int32(1)<<(shift+6))))))
	}
	x0, x1 := sample(left, m.Width()), sample(right, m.Width())
	y0, y1 := sample(top, m.Height()), sample(bottom, m.Height())
	if x0 >= x1 || y0 >= y1 {
		return true
	}
	scale := 1 << shift
	mask := scale - 1
	// The pixels from px0 to px1, without px1, have a sample in the
	// rectangle, and the pixels from full0 to full1 have all the samples of
	// a row in it.
	px0, px1 := x0>>shift, (x1+mask)>>shift
	full0, full1 := (x0+mask)>>shift, x1>>shift
	rowTop, rowBottom := m.rows()
	for y := max(y0>>shift, rowTop); y < min((y1+mask)>>shift, rowBottom); y++ {
		if !antiAlias {
			m.lerpRow(y, px0, px1, 255)
			continue
		}
		// The rows of samples from s0 to s1 of this row of pixels are in
		// the rectangle.
		s0, s1 := max(y0-y<<shift, 0), min(y1-y<<shift, scale)
		rows := s1 - s0
		// blitH adds 64 for each row of samples to a pixel with all its
		// samples in the rectangle, and 63 for the last row.
		whole := rows << (8 - shift)
		if s1 == scale {
			whole--
		}
		// It adds 16 for each sample to a pixel with fewer samples.
		one := rows << (8 - 2*shift)
		if full0 > full1 {
			// Both sides are in one pixel.
			m.lerpRow(y, px0, px1, uint8((x1-x0)*one))
			continue
		}
		m.lerpRow(y, px0, full0, uint8((full0<<shift-x0)*one))
		m.lerpRow(y, full0, full1, uint8(whole))
		m.lerpRow(y, full1, px1, uint8((x1-full1<<shift)*one))
	}
	return true
}

// lerpRow draws the pixels from x0 to x1, without x1, of the row y, which
// data holds, with the coverage alpha. It gives the bytes of blitAntiH of the
// blitter of newRasterPipelineBlitterMask, whose stages are
// load_destination_u8, lerp_1_float and store_u8 of lowp. A pixel that data
// does not hold does not change.
func (m *Mask) lerpRow(y, x0, x1 int, alpha uint8) {
	left, right := m.columns()
	x0, x1 = max(x0, left), min(x1, right)
	if x0 >= x1 || alpha == 0 {
		return
	}
	row := m.row(y)[x0-left : x1-left]
	if alpha == 255 {
		fill255(row)
		return
	}
	for i, d := range row {
		row[i] = uint8(lerpl(uint16(d), 255, uint16(alpha)))
	}
}
