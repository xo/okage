// Copyright 2026 the filtra Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package filter

import (
	"math"

	"github.com/xo/okage/internal/crmath"
	"github.com/xo/okage/internal/wide"
)

// This file ports filtra_core src/blur.rs, the decimation of Gaussian
// blurs. The names of the module take the suffix Core where the kernel of
// the blur has the same name (D10).

// blurKind is the kind of a blurCore.
type blurKind uint8

// The kinds of a blurCore.
const (
	// blurUnchanged is the input unchanged.
	blurUnchanged blurKind = iota
	// blurTransparent is a transparent result.
	blurTransparent
	// blurDecimated is the input decimated.
	blurDecimated
)

// blurCore is Blur in filtra_core src/blur.rs: a Gaussian blur as the passes
// that apply it.
type blurCore struct {
	kind blurKind
	// passes holds the passes of a decimated blur in the order that they
	// run.
	passes []passCore
	// weights holds the weights of the Gaussian along x and y from the
	// centre outwards, in units of 2^-15.
	weights [2][]uint16
}

// newBlurCore is Blur::new in filtra_core src/blur.rs. It returns the blur
// of source into target with the standard deviations stdDev in pixels.
func newBlurCore(stdDev [2]float32, source, target IntRect) blurCore {
	axes := [2]axisBlur{newAxisBlur(stdDev[0]), newAxisBlur(stdDev[1])}

	if len(axes[0].weights) == 0 && len(axes[1].weights) == 0 {
		return blurCore{kind: blurUnchanged}
	}

	// The blur is decimated: each axis is halved with [1, 3, 3, 1] / 8 until a variance of at
	// most 4 is left, that rest is a small Gaussian on the coarsest image, and the image is
	// then doubled back with [1, 3] / 4 interpolation. Halving and doubling each add a
	// variance of 0.75 in the finer grid, and a variance in the coarser grid is four times as
	// large in the finer one, so the passes add up to the requested variance. Each level has
	// half the pixels of the one before along every halved axis, which keeps the work per
	// pixel constant for any blur.
	levels := max(axes[0].halvings, axes[1].halvings)
	sourceSpans, targetSpans := spans(source), spans(target)
	var layout [2]layoutBlur
	for a := range 2 {
		layout[a] = newLayoutBlur(&axes[a], levels, sourceSpans[a], targetSpans[a])
	}

	if layout[0].up[0].isEmpty() || layout[1].up[0].isEmpty() {
		return blurCore{kind: blurTransparent}
	}

	resampling := func(level int, op opCore) [2]opCore {
		var ops [2]opCore
		for a := range 2 {
			if level < axes[a].halvings {
				ops[a] = op
			} else {
				ops[a] = opCopy
			}
		}
		return ops
	}
	gauss := func(axis *axisBlur) opCore {
		if len(axis.weights) == 0 {
			return opCopy
		}
		return opGauss
	}
	down := func(level int) [2]span { return [2]span{layout[0].down[level], layout[1].down[level]} }
	up := func(level int) [2]span { return [2]span{layout[0].up[level], layout[1].up[level]} }

	passes := make([]passCore, 0, 2*levels+1)
	for level := range levels {
		passes = append(passes, passCore{ops: resampling(level, opHalve), spans: down(level + 1)})
	}
	passes = append(passes, passCore{ops: [2]opCore{gauss(&axes[0]), gauss(&axes[1])}, spans: up(levels)})
	for level := levels - 1; level >= 0; level-- {
		passes = append(passes, passCore{ops: resampling(level, opDouble), spans: up(level)})
	}

	return blurCore{
		kind:    blurDecimated,
		passes:  passes,
		weights: [2][]uint16{axes[0].weights, axes[1].weights},
	}
}

// passCore is Pass in filtra_core src/blur.rs: one pass of a blur.
type passCore struct {
	// ops holds the operations along x and y.
	ops [2]opCore
	// spans holds the pixels that the pass computes along x and y.
	spans [2]span
}

// opCore is Op in filtra_core src/blur.rs: the operation of a pass along
// one axis.
type opCore uint8

// The values of opCore.
const (
	// opCopy keeps the pixels unchanged.
	opCopy opCore = iota
	// opHalve applies [1, 3, 3, 1] / 8 to every other pixel.
	opHalve
	// opDouble applies [1, 3] / 4 and [3, 1] / 4 between the pixels.
	opDouble
	// opGauss applies the Gaussian with the weights of the axis.
	opGauss
)

// span is Span in filtra_core src/blur.rs: the columns or rows from start
// inclusive to end exclusive.
type span struct {
	start, end int64
}

// spanEmpty is Span::EMPTY in filtra_core src/blur.rs: the span without
// pixels.
var spanEmpty = span{}

// newSpan is Span::new in filtra_core src/blur.rs. It returns the span from
// start to end.
func newSpan(start, end int64) span {
	if start < end {
		return span{start, end}
	}
	return spanEmpty
}

// len is Span::len in filtra_core src/blur.rs: the number of pixels.
func (s span) len() int {
	return int(s.end - s.start)
}

// isEmpty is Span::is_empty in filtra_core src/blur.rs. It reports whether
// the span has no pixels.
func (s span) isEmpty() bool {
	return s.start >= s.end
}

// contains is Span::contains in filtra_core src/blur.rs. It reports whether
// the span holds pixel i.
func (s span) contains(i int64) bool {
	return s.start <= i && i < s.end
}

// intersect is Span::intersect in filtra_core src/blur.rs. It returns the
// pixels in both spans.
func (s span) intersect(other span) span {
	return newSpan(max(s.start, other.start), min(s.end, other.end))
}

// grow is Span::grow in filtra_core src/blur.rs. It returns the span
// extended by the number by of pixels on both sides.
func (s span) grow(by int64) span {
	if s.isEmpty() {
		return spanEmpty
	}
	return newSpan(s.start-by, s.end+by)
}

// halved is Span::halved in filtra_core src/blur.rs. It returns the pixels
// that halving this span makes non-zero.
func (s span) halved() span {
	if s.isEmpty() {
		return spanEmpty
	}
	return newSpan(divEuclid2(s.start-1), divEuclid2(s.end)+1)
}

// doubled is Span::doubled in filtra_core src/blur.rs. It returns the pixels
// that doubling this span makes non-zero, and that halving reads for it.
func (s span) doubled() span {
	if s.isEmpty() {
		return spanEmpty
	}
	return newSpan(2*s.start-1, 2*s.end+1)
}

// doublingReads is Span::doubling_reads in filtra_core src/blur.rs. It
// returns the coarser pixels that doubling into this span reads.
func (s span) doublingReads() span {
	if s.isEmpty() {
		return spanEmpty
	}
	return newSpan(divEuclid2(s.start)-1, divEuclid2(s.end-1)+2)
}

// spans is spans in filtra_core src/blur.rs. It returns the columns and the
// rows of rect.
func spans(rect IntRect) [2]span {
	return [2]span{
		newSpan(int64(rect.X0), int64(rect.X1)),
		newSpan(int64(rect.Y0), int64(rect.Y1)),
	}
}

// axisBlur is Axis in filtra_core src/blur.rs.
type axisBlur struct {
	halvings int
	// weights holds the weight of the centre followed by those of the
	// distances 1, 2, …, summing to 2^15 over both sides. It is empty for
	// an axis that is not blurred.
	weights []uint16
}

// newAxisBlur is Axis::new in filtra_core src/blur.rs.
func newAxisBlur(stdDev float32) axisBlur {
	if stdDev != stdDev || stdDev <= 0 {
		return axisBlur{}
	}

	sd := float64(fmin32(stdDev, maxStdDev))
	variance := sd * sd
	halvings := 0

	for variance > 4 {
		variance = (variance - 1.5) / 4
		halvings++
	}

	radius := int(math.Ceil(3 * math.Sqrt(variance)))
	exact := make([]float64, radius+1)
	for i := range exact {
		// Port: crmath.Exp64 is correctly rounded, so that each build gives
		// the same weights (D16).
		exact[i] = crmath.Exp64(-float64(i*i) / (2 * variance))
	}
	var rest float64
	for _, w := range exact[1:] {
		rest += w
	}
	total := exact[0] + 2*rest
	weights := make([]uint16, len(exact))
	for i, w := range exact {
		weights[i] = uint16(wide.Trunc64I32(math.Round(w / total * 32768)))
	}
	sum := uint32(weights[0])
	var sides uint32
	for _, w := range weights[1:] {
		sides += uint32(w)
	}
	sum += 2 * sides
	// The rounding error goes to the centre. A lone centre weight of 2^15 doesn't fit the
	// 15-bit range, and 2^15 - 1 leaves every 8-bit value unchanged.
	weights[0] = uint16(min(uint32(weights[0])+32768-sum, 32767))

	return axisBlur{halvings: halvings, weights: weights}
}

// layoutBlur is Layout in filtra_core src/blur.rs: the pixels that each
// pass computes along one axis.
type layoutBlur struct {
	// down holds the halved levels, indexed by level from 1.
	down []span
	// up holds the Gaussian on the coarsest level and the levels doubled
	// from it, indexed by level.
	up []span
}

// newLayoutBlur is Layout::new in filtra_core src/blur.rs.
func newLayoutBlur(axis *axisBlur, levels int, source, target span) layoutBlur {
	resampled := func(level int, s span, resample func(span) span) span {
		if level < axis.halvings {
			return resample(s)
		}
		return s
	}
	data := []span{source}
	needed := []span{target}

	for level := range levels {
		data = append(data, resampled(level, data[level], span.halved))
		needed = append(needed, resampled(level, needed[level], span.doublingReads))
	}

	radius := int64(max(len(axis.weights)-1, 0))
	gauss := needed[levels].intersect(data[levels].grow(radius))
	down := make([]span, levels+1)

	if levels > 0 {
		down[levels] = gauss.grow(radius).intersect(data[levels])
	}

	for level := levels - 1; level >= 1; level-- {
		read := resampled(level, down[level+1], span.doubled)
		down[level] = read.intersect(data[level])
	}

	up := make([]span, levels+1)
	for i := range up {
		up[i] = gauss
	}

	for level := levels - 1; level >= 0; level-- {
		spread := resampled(level, up[level+1], span.doubled)
		up[level] = needed[level].intersect(spread)
	}

	return layoutBlur{down: down, up: up}
}

// maxStdDev is MAX_STD_DEV in filtra_core src/blur.rs. Beyond it, a blur
// spreads any image too thin to leave a visible pixel.
const maxStdDev float32 = 1e11
