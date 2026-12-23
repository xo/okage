package okage

import (
	"cmp"
	"log/slog"
	"math"
	"slices"
	"sync"
)

// This file ports no upstream file. It fills a path with CoverageExact, where
// the coverage of a pixel is the area of the path in it (D121).
//
// The path becomes lines. Each row of pixels is cut into bands, so that no
// line starts, ends or crosses another line inside a band. The filled part of
// a band is then a list of trapezoids, and the area of a trapezoid in each
// pixel has a closed form. The winding rule applies to the order of the lines
// in the band, so a part that a path covers twice counts once.

// exactTicks is the number of steps of the y axis in a pixel. The ends of the
// lines and of the bands are on this grid, which bounds the bands of a row.
const exactTicks = 1024

// exactFineBands is the number of crossings in a row that end a band at a
// step of the grid. The crossings after them end a band at a multiple of
// exactCoarseStep only, so that a path of many crossings does not take a
// time without a bound.
const (
	exactFineBands  = 64
	exactCoarseStep = 16
)

// exactFlatness is the largest distance of a curve from its lines, in pixels,
// and exactMaxLines is the largest number of lines of a curve.
const (
	exactFlatness = 1.0 / 128
	exactMaxLines = 4096
)

// exactClipBound is the largest coordinate of a path, in pixels, that the
// filler clips itself. The edge clipper of upstream clips a larger path. It
// finds the point where a curve enters the clip in float32, so a pixel at
// the side of the clip can be off by a few percent.
const exactClipBound = 1 << 16

// exactEdge is a line from (x0, y0) to (x1, y1), with y0 above y1. The y
// coordinates are in ticks, and the x coordinates in pixels from the left
// side of the clip.
type exactEdge struct {
	y0, y1  int32
	winding int32
	x0, x1  float64
	slope   float64 // the change of x in a tick

	// top and bottom are the x coordinates at the two sides of the band.
	top, bottom float64
}

// at returns the x coordinate of the edge at the tick y.
func (e *exactEdge) at(y int32) float64 {
	if y >= e.y1 {
		return e.x1
	}
	return e.x0 + float64(float64(y-e.y0)*e.slope)
}

// compareExactEdges orders two edges from left to right in a band.
func compareExactEdges(a, b *exactEdge) int {
	if c := cmp.Compare(a.top, b.top); c != 0 {
		return c
	}
	return cmp.Compare(a.bottom, b.bottom)
}

// exactFiller fills a path with its exact coverage. Its buffers go back to
// exactPool after a fill.
type exactFiller struct {
	edges  []exactEdge
	active []*exactEdge

	// deltas holds the coverage of each pixel of the row, less the coverage
	// of the pixel at its left. Only the values from low to high, without
	// high, can be other than zero.
	deltas    []float64
	low, high int

	alpha []alphaU8
	runs  []alphaRun

	left        float64 // the left side of the clip
	top, bottom int32   // the rows of the clip, in ticks
	rowEnd      int32   // the end of the last row, in ticks
	width       int     // the width of the clip
}

// exactPool holds the fillers of the fills that are done.
var exactPool = sync.Pool{New: func() any { return new(exactFiller) }}

// fillPathExact fills p on clip with the exact coverage of each pixel. The
// painter splits a large pixmap into tiles, so clip is no larger than 32767
// pixels. A nil logger logs nothing.
func fillPathExact(p *Path, fillRule FillRule, clip *screenIntRect, b blitter, logger *slog.Logger) {
	f, ok := exactPool.Get().(*exactFiller)
	if !ok {
		f = new(exactFiller)
	}
	defer exactPool.Put(f)

	f.left = float64(clip.Left())
	f.top = int32(clip.Top()) * exactTicks
	f.bottom = int32(clip.Bottom()) * exactTicks
	f.width = int(clip.Width())
	f.edges = f.edges[:0]
	if !f.addPath(p, clip) {
		warn(logger, "infinite or NaN segments detected during edges building")
		return
	}
	// One edge is enough: an edge at the right of the clip is left out.
	if len(f.edges) == 0 {
		return
	}
	slices.SortFunc(f.edges, func(a, b exactEdge) int {
		if c := cmp.Compare(a.y0, b.y0); c != 0 {
			return c
		}
		return cmp.Compare(a.x0, b.x0)
	})

	if len(f.deltas) < f.width+1 {
		f.deltas = make([]float64, f.width+1)
		f.alpha = make([]alphaU8, f.width+1)
		f.runs = make([]alphaRun, f.width+1)
	}
	f.low, f.high = f.width+1, 0
	f.fill(fillRule, clip.Left(), b)

	// The filler in the pool must not hold pointers to the edges.
	clear(f.active[:cap(f.active)])
	f.active = f.active[:0]
}

// addPath adds the edges of p, clipped to clip. It returns false when a point
// is not finite.
func (f *exactFiller) addPath(p *Path, clip *screenIntRect) bool {
	bounds := p.Bounds()
	if bounds.Left() >= -exactClipBound && bounds.Top() >= -exactClipBound &&
		bounds.Right() <= exactClipBound && bounds.Bottom() <= exactClipBound {
		it := edgeIter(p)
		for e, ok := it.next(); ok; e, ok = it.next() {
			if !f.addEdge(&e) {
				return false
			}
		}
		return true
	}
	it := newEdgeClipperIter(p, clip.ToRect(), false)
	for edges, ok := it.next(); ok; edges, ok = it.next() {
		for _, e := range edges.slice() {
			if !f.addEdge(&e) {
				return false
			}
		}
	}
	return true
}

// addEdge adds the lines of e. It returns false when a point is not finite.
func (f *exactFiller) addEdge(e *pathEdge) bool {
	n := 2
	switch e.kind {
	case pathEdgeKindQuadTo:
		n = 3
	case pathEdgeKindCubicTo:
		n = 4
	}
	var x, y [4]float64
	for i, pt := range e.points[:n] {
		if !pt.IsFinite() {
			return false
		}
		x[i], y[i] = float64(pt.X)-f.left, float64(pt.Y)
	}

	// An edge above, below or at the right of the clip has no area in it.
	// An edge at the left of the clip has the area of a line.
	xs, ys := x[:n], y[:n]
	if slices.Max(ys) <= float64(f.top/exactTicks) || slices.Min(ys) >= float64(f.bottom/exactTicks) ||
		slices.Min(xs) >= float64(f.width) {
		return true
	}
	if slices.Max(xs) <= 0 {
		f.addLine(x[0], y[0], x[n-1], y[n-1])
		return true
	}

	// The second differences of the points bound the distance of a curve of
	// the degree d from n equal parts: d*(d-1)/8 times the largest one, over
	// n squared.
	var second float64
	for i := 0; i+2 < n; i++ {
		dx := x[i] - float64(2*x[i+1]) + x[i+2]
		dy := y[i] - float64(2*y[i+1]) + y[i+2]
		second = max(second, math.Sqrt(float64(dx*dx)+float64(dy*dy)))
	}
	lines := 1
	if n > 2 {
		bound := float64((n-1)*(n-2)) / 8
		lines = int(min(max(math.Ceil(math.Sqrt(float64(bound*second)/exactFlatness)), 1), exactMaxLines))
	}

	px, py := x[0], y[0]
	for i := 1; i < lines; i++ {
		t := float64(i) / float64(lines)
		cx, cy := x, y
		for k := n - 1; k > 0; k-- {
			for j := range k {
				cx[j] += float64((cx[j+1] - cx[j]) * t)
				cy[j] += float64((cy[j+1] - cy[j]) * t)
			}
		}
		f.addLine(px, py, cx[0], cy[0])
		px, py = cx[0], cy[0]
	}
	f.addLine(px, py, x[n-1], y[n-1])
	return true
}

// addLine adds the line from (x0, y0) to (x1, y1), in pixels, clipped to the
// rows of the clip. A line with both ends on one tick has no area at its
// side, and is left out.
func (f *exactFiller) addLine(x0, y0, x1, y1 float64) {
	winding := int32(1)
	if y0 > y1 {
		x0, y0, x1, y1, winding = x1, y1, x0, y0, -1
	}
	top, bottom := float64(f.top/exactTicks), float64(f.bottom/exactTicks)
	if y1 <= top || y0 >= bottom {
		return
	}
	slope := (x1 - x0) / (y1 - y0)
	if y1 > bottom {
		x1, y1 = x0+float64((bottom-y0)*slope), bottom
	}
	if y0 < top {
		x0, y0 = x0+float64((top-y0)*slope), top
	}
	e := exactEdge{y0: f.tick(y0), y1: f.tick(y1), x0: x0, x1: x1, winding: winding}
	if e.y0 == e.y1 {
		return
	}
	e.slope = (e.x1 - e.x0) / float64(e.y1-e.y0)
	f.edges = append(f.edges, e)
}

// tick returns the tick that is nearest to y, on the rows of the clip.
func (f *exactFiller) tick(y float64) int32 {
	v := math.Floor(float64(y*exactTicks) + 0.5)
	return int32(min(max(v, float64(f.top)), float64(f.bottom)))
}

// fill blits the rows of the edges, which are in the order of their tops.
func (f *exactFiller) fill(fillRule FillRule, left uint32, b blitter) {
	f.active = f.active[:0]
	next := 0
	for next < len(f.edges) || len(f.active) > 0 {
		y := f.edges[min(next, len(f.edges)-1)].y0
		if len(f.active) > 0 {
			// Each active edge goes on at the end of the last row.
			y = f.rowEnd
		}
		row := y / exactTicks
		f.rowEnd = (row + 1) * exactTicks
		crossings := 0
		for y < f.rowEnd {
			kept := f.active[:0]
			for _, e := range f.active {
				if e.y1 > y {
					kept = append(kept, e)
				}
			}
			f.active = kept
			for next < len(f.edges) && f.edges[next].y0 <= y {
				f.active = append(f.active, &f.edges[next])
				next++
			}
			end := f.rowEnd
			if next < len(f.edges) {
				end = min(end, f.edges[next].y0)
			}
			if len(f.active) == 0 {
				y = end
				continue
			}
			for _, e := range f.active {
				end = min(end, e.y1)
			}
			end = f.sortBand(y, end, &crossings)
			f.addBand(fillRule, float64(end-y)/exactTicks)
			y = end
		}
		f.blitRow(left, uint32(row), b)
	}
}

// sortBand sorts the active edges from left to right in the band from the
// tick y to the tick end, and returns the end of the band. The band ends
// before the first crossing of two edges, and is one step tall at least.
func (f *exactFiller) sortBand(y, end int32, crossings *int) int32 {
	for _, e := range f.active {
		e.top, e.bottom = e.at(y), e.at(end)
	}
	f.sortActive()

	// Two edges that cross first are neighbors until they cross.
	first := end
	for i := 1; i < len(f.active); i++ {
		a, b := f.active[i-1], f.active[i]
		if a.bottom <= b.bottom {
			continue
		}
		d0, d1 := b.top-a.top, a.bottom-b.bottom
		first = min(first, y+int32(float64(float64(end-y)*(d0/(d0+d1)))))
	}
	if first == end {
		return end
	}
	step := int32(1)
	if *crossings >= exactFineBands {
		step = exactCoarseStep
	}
	*crossings++
	first = min(max(first, y+step), end)
	for _, e := range f.active {
		e.bottom = e.at(first)
	}
	return first
}

// sortActive sorts the active edges. They are almost in order from the last
// band, so it inserts each one in its place, and sorts them all when that
// takes too many moves.
func (f *exactFiller) sortActive() {
	moves := 0
	for i := 1; i < len(f.active); i++ {
		e := f.active[i]
		j := i
		for ; j > 0 && compareExactEdges(f.active[j-1], e) > 0; j-- {
			f.active[j] = f.active[j-1]
		}
		f.active[j] = e
		if moves += i - j; moves > 8*len(f.active) {
			slices.SortStableFunc(f.active, compareExactEdges)
			return
		}
	}
}

// addBand adds the filled part of a band of the height h, in pixels, to the
// row. The active edges are in order.
func (f *exactFiller) addBand(fillRule FillRule, h float64) {
	mask := int32(-1)
	if fillRule == FillRuleEvenOdd {
		mask = 1
	}
	var winding int32
	for _, e := range f.active {
		was := winding&mask != 0
		winding += e.winding
		switch is := winding&mask != 0; {
		case is && !was:
			f.addSide(e.top, e.bottom, h)
		case was && !is:
			f.addSide(e.top, e.bottom, -h)
		}
	}
}

// addSide adds the area at the right of a line from x0 to x1 in a band of
// the height h. A negative h takes the area away.
func (f *exactFiller) addSide(x0, x1, h float64) {
	if x0 > x1 {
		x0, x1 = x1, x0
	}
	w := float64(f.width)
	if x0 >= w {
		return
	}
	if x1 <= 0 {
		f.add(0, h)
		return
	}
	if x0 < 0 {
		part := float64(h * (-x0 / (x1 - x0)))
		f.add(0, part)
		h -= part
		x0 = 0
	}
	if x1 > w {
		h = float64(h * ((w - x0) / (x1 - x0)))
		x1 = w
	}

	i := int(x0)
	if x1 <= float64(i+1) {
		// The line is in one column.
		right := float64(h * (float64((x0+x1)*0.5) - float64(i)))
		f.add(i, h-right)
		f.add(i+1, right)
		return
	}
	// area is the area at the right of the line in the column i, and last
	// the one in the column before.
	perColumn := h / (x1 - x0)
	d := float64(i+1) - x0
	area := float64(0.5 * float64(perColumn*float64(d*d)))
	f.add(i, area)
	last := area
	for i++; float64(i+1) < x1; i++ {
		area = float64(perColumn * (float64(i) + 0.5 - x0))
		f.add(i, area-last)
		last = area
	}
	d = x1 - float64(i)
	area = h - float64(0.5*float64(perColumn*float64(d*d)))
	f.add(i, area-last)
	f.add(i+1, h-area)
}

// add adds v to the coverage of the pixel i of the row and of each pixel at
// its right.
func (f *exactFiller) add(i int, v float64) {
	f.deltas[i] += v
	f.low = min(f.low, i)
	f.high = max(f.high, i+1)
}

// blitRow blits the row y, and clears it.
func (f *exactFiller) blitRow(left, y uint32, b blitter) {
	low, high := f.low, min(f.high, f.width)
	if low < high {
		// A run starts at start, and has the alpha value last.
		start, last, visible := 0, alphaU8(0), false
		var sum float64
		for i := low; i < high; i++ {
			d := f.deltas[i]
			if d == 0 {
				continue
			}
			sum += d
			a := alphaU8(min(max(float64(sum*255)+0.5, 0), 255))
			if a == last {
				continue
			}
			if i > start {
				f.runs[start], f.alpha[start] = alphaRun(i-start), last
			}
			start, last, visible = i, a, true
		}
		// The coverage is the same from the last change to the right side.
		f.runs[start], f.alpha[start] = alphaRun(f.width-start), last
		f.runs[f.width] = 0
		if visible {
			b.blitAntiH(left, y, f.alpha, f.runs)
		}
	}
	if low < f.high {
		clear(f.deltas[low:f.high])
	}
	f.low, f.high = f.width+1, 0
}
