// Copyright 2026 the filtra Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package filter

// This file ports filtra_kernels src/blur.rs, at the level Fallback.
//
// filtra computes 8 pixels at a time, and the horizontal step of a pass
// reads them with shuffles of the lanes. The result of each output pixel
// and channel is the same arithmetic on 16-bit lanes, and the port computes
// it for each pixel and each channel, in the same order of operations. The
// rows, the ring and the planes of filtra stay.
//
// Port: the functions also blur a pixmap of one channel, with 1 byte for
// each pixel, for BlurMask (D108). A channel of filtra is blurred alone, so
// it gives the alpha of a blur of RGBA pixels whose colors are 0.

// gaussianBlur is gaussian_blur in filtra_kernels src/blur.rs:
// feGaussianBlur and blur(), with the standard deviations in pixels.
func gaussianBlur(src kernelSource, dst kernelTarget, stdDev [2]float32) {
	b := newBlurCore(stdDev, src.rect(), dst.rect())
	switch b.kind {
	case blurUnchanged:
		offset(src, dst, [2]int64{0, 0})
	case blurTransparent:
		flood(dst, [4]byte{})
	default:
		decimated(src, dst, b.passes, &b.weights)
	}
}

// The constants of filtra_kernels src/blur.rs.
const (
	// pad is the number of transparent pixels on each side of every row of
	// an intermediate image.
	pad = 32
	// maxTaps is the largest number of rows that a vertical step reads.
	maxTaps = 13
	// gaussFraction is the number of fractional bits of a horizontal
	// Gaussian, which leaves room for the sum of two of them.
	gaussFraction = 6
)

// decimated is decimated in filtra_kernels src/blur.rs.
func decimated(src kernelSource, dst kernelTarget, passes []passCore, weights *[2][]uint16) {
	bpp := dst.layout.bpp
	ops := func(pass *passCore) [2]opKernel {
		var o [2]opKernel
		for a := range 2 {
			o[a] = opKernel{kind: pass.ops[a]}
			if pass.ops[a] == opGauss {
				o[a].weights = weights[a]
			}
		}
		return o
	}
	last, passes := &passes[len(passes)-1], passes[:len(passes)-1]
	var current *plane
	// Only the image a pass reads and the one it writes are alive at a time, so the memory of the
	// image before goes to the next one.
	var spare []byte

	for i := range passes {
		pass := &passes[i]
		p := newPlane(pass.spans, spare, bpp)
		spare = nil
		input := inputKernels{source: src}
		if current != nil {
			input = inputKernels{plane: current}
		}
		fillPlane(input, ops(pass), p, bpp)

		if current != nil {
			spare = current.data
		}
		current = p
	}

	input := inputKernels{source: src}
	if current != nil {
		input = inputKernels{plane: current}
	}
	fillTarget(input, ops(last), last.spans, dst)
}

// plane is Plane in filtra_kernels src/blur.rs: an intermediate image on x
// × y with transparent padding.
type plane struct {
	x, y   span
	stride int
	data   []byte
	bpp    int
}

// newPlane is Plane::new in filtra_kernels src/blur.rs.
func newPlane(s [2]span, data []byte, bpp int) *plane {
	x, y := s[0], s[1]
	stride := (x.len() + 2*pad) * bpp
	n := stride * y.len()
	if cap(data) >= n {
		data = data[:n]
	} else {
		data = append(data[:cap(data)], make([]byte, n-cap(data))...)
	}

	// Only the padding is cleared, as a pass writes every pixel in between.
	for row := 0; row+stride <= len(data); row += stride {
		clear(data[row : row+pad*bpp])
		clear(data[row+stride-pad*bpp : row+stride])
	}

	return &plane{x: x, y: y, stride: stride, data: data, bpp: bpp}
}

// row is Plane::row in filtra_kernels src/blur.rs. It returns the padded
// row y, and the column of its first pixel, or nil.
func (p *plane) row(y int64) ([]byte, int64) {
	if !p.y.contains(y) {
		return nil, 0
	}
	start := int(y-p.y.start) * p.stride
	return p.data[start : start+p.stride : start+p.stride], p.x.start - pad
}

// rowMut is Plane::row_mut in filtra_kernels src/blur.rs.
func (p *plane) rowMut(y int64) []byte {
	start := int(y-p.y.start)*p.stride + pad*p.bpp
	return p.data[start : start+p.x.len()*p.bpp]
}

// inputKernels is Input in filtra_kernels src/blur.rs: the source, or a
// plane when plane is not nil. It takes the suffix of its crate, because
// the public Input has its name (D10).
type inputKernels struct {
	source kernelSource
	plane  *plane
}

// opKernel is Op in filtra_kernels src/blur.rs: a horizontal or vertical
// step of a pass. weights holds the symmetric weights in 15-bit fixed point,
// from the centre outwards, of an opGauss. It takes the suffix Kernel,
// because filtra_core has an Op too (D10).
type opKernel struct {
	kind    opCore
	weights []uint16
}

// fraction is Op::fraction in filtra_kernels src/blur.rs: the number of
// fractional bits of the horizontal result.
func (o opKernel) fraction() uint {
	switch o.kind {
	case opHalve:
		return 3
	case opDouble:
		return 2
	case opGauss:
		return gaussFraction
	}
	return 0
}

// rows is Op::rows in filtra_kernels src/blur.rs. It returns the first input
// row and the number of rows that the output row y reads.
func (o opKernel) rows(y int64) (int64, int) {
	switch o.kind {
	case opHalve:
		return 2*y - 1, 4
	case opDouble:
		return divEuclid2(y) - 1, 3
	case opGauss:
		return y - int64(len(o.weights)-1), 2*len(o.weights) - 1
	}
	return y, 1
}

// reads is Op::reads in filtra_kernels src/blur.rs. It returns the input
// columns that the outputs from x0 to x1 read.
//
// Port: for a doubling, the port computes each output alone, so the span
// starts at the column that the first output reads, with the division of
// Euclid. filtra starts the doubling at an even column, where x0 / 2 is
// the same.
func (o opKernel) reads(x0, x1 int64) span {
	switch o.kind {
	case opHalve:
		return span{x0, x1}.doubled()
	case opDouble:
		return span{divEuclid2(x0) - 1, divEuclid2(x1-1) + 2}
	case opGauss:
		return span{x0, x1}.grow(int64(len(o.weights) - 1))
	}
	return span{x0, x1}
}

// fillPlane is fill_plane in filtra_kernels src/blur.rs.
func fillPlane(input inputKernels, ops [2]opKernel, p *plane, bpp int) {
	pass := newPassKernel(input, ops, p.x, bpp)

	for y := p.y.start; y < p.y.end; y++ {
		pass.row(y, p.rowMut(y))
	}
}

// fillTarget is fill_target in filtra_kernels src/blur.rs.
func fillTarget(input inputKernels, ops [2]opKernel, s [2]span, dst kernelTarget) {
	x, y := s[0], s[1]
	bpp := dst.layout.bpp
	rect := dst.rect()
	pass := newPassKernel(input, ops, x, bpp)
	offsetOf := func(x int64) int { return int(x-int64(rect.X0)) * bpp }
	start, end := offsetOf(x.start), offsetOf(x.end)

	for i := range dst.rowCount() {
		rowY, row := dst.rowMut(i)
		ry := int64(rowY)

		if !y.contains(ry) {
			clear(row)
			continue
		}

		clear(row[:start])
		pass.row(ry, row[start:end])
		clear(row[end:])
	}
}

// passKernel is Pass in filtra_kernels src/blur.rs: one pass, a horizontal
// step into 16-bit rows, then a vertical step that combines them. It takes
// the suffix Kernel, because filtra_core has a Pass too (D10).
type passKernel struct {
	input inputKernels
	ops   [2]opKernel
	x     span
	bpp   int
	// reads holds the input columns that the horizontal step reads.
	reads span
	// padded holds a source row over reads.
	padded []byte
	// rows holds the horizontal results in a ring, each one for the columns
	// of x, and held the input row that each one holds.
	rows [][]uint16
	held []heldSlot
	// slots holds the slots of the rows of one vertical step.
	slots [maxTaps]int
}

// heldSlot is the input row that a slot of the ring holds, an Option<i64>
// of Rust.
type heldSlot struct {
	set bool
	y   int64
}

// newPassKernel is Pass::new in filtra_kernels src/blur.rs.
func newPassKernel(input inputKernels, ops [2]opKernel, x span, bpp int) *passKernel {
	_, ring := ops[1].rows(0)
	reads := ops[0].reads(x.start, x.end)
	var padded []byte
	if input.plane == nil {
		padded = make([]byte, reads.len()*bpp)
	}
	rows := make([][]uint16, ring)
	for i := range rows {
		rows[i] = make([]uint16, x.len()*bpp)
	}

	return &passKernel{
		input:  input,
		ops:    ops,
		x:      x,
		bpp:    bpp,
		reads:  reads,
		padded: padded,
		rows:   rows,
		held:   make([]heldSlot, ring),
	}
}

// row is Pass::row and Pass::row_inner in filtra_kernels src/blur.rs. It
// writes the output row y into out, which covers the columns of the pass.
func (p *passKernel) row(y int64, out []byte) {
	top, count := p.ops[1].rows(y)

	for i := range count {
		p.slots[i] = p.horizontal(top + int64(i))
	}

	odd := remEuclid64(y, 2) == 1
	fraction := p.ops[0].fraction()
	verticalBlur(p.ops[1], fraction, p.rows, p.slots[:count], odd, p.bpp, out)
}

// horizontal is Pass::horizontal in filtra_kernels src/blur.rs. It returns
// the slot of the ring that holds the horizontal result of the input row y.
func (p *passKernel) horizontal(y int64) int {
	slot := int(remEuclid64(y, int64(len(p.rows))))

	if h := p.held[slot]; h.set && h.y == y {
		return slot
	}

	var row []byte
	var origin int64
	if p.input.plane != nil {
		row, origin = p.input.plane.row(y)
	} else if spans(p.input.source.rect())[1].contains(y) {
		p.input.source.copyRow(y, p.reads.start, p.padded)
		row, origin = p.padded, p.reads.start
	}

	horizontalBlur(p.ops[0], row, origin, p.x, p.bpp, p.rows[slot])

	p.held[slot] = heldSlot{set: true, y: y}

	return slot
}

// horizontalBlur is horizontal and gauss_horizontal in filtra_kernels
// src/blur.rs, for the columns of x. row holds the pixels from the column
// origin, or is nil for a transparent row. It takes the suffix of its
// module, because the morphology has a horizontal too (D10).
func horizontalBlur(op opKernel, row []byte, origin int64, x span, bpp int, out []uint16) {
	if row == nil {
		clear(out)
		return
	}

	px := func(col int64, ch int) uint16 {
		return uint16(row[int(col-origin)*bpp+ch])
	}

	for col := x.start; col < x.end; col++ {
		o := out[int(col-x.start)*bpp:]
		for ch := range bpp {
			var v uint16
			switch op.kind {
			case opCopy:
				v = px(col, ch)
			case opHalve:
				a, b, c, d := px(2*col-1, ch), px(2*col, ch), px(2*col+1, ch), px(2*col+2, ch)
				v = a + d + times3(b+c)
			case opDouble:
				// Doubling makes two outputs, an even and an odd one, per input pixel.
				c := divEuclid2(col)
				centre := times3(px(c, ch))
				if col-2*c == 0 {
					v = px(c-1, ch) + centre
				} else {
					v = px(c+1, ch) + centre
				}
			default:
				// Every product is rounded, so the pixels get fractional bits first to keep that small.
				w := op.weights
				v = weighted(px(col, ch)<<gaussFraction, w[0])
				for i := 1; i < len(w); i++ {
					pair := px(col+int64(i), ch) + px(col-int64(i), ch)
					v += weighted(pair<<gaussFraction, w[i])
				}
			}
			o[ch] = v
		}
	}
}

// verticalBlur is vertical and gauss_vertical in filtra_kernels
// src/blur.rs: the vertical step into out, from the horizontal results in
// the slots of the ring, with fraction fractional bits. It takes the suffix
// of its module, because the morphology has a vertical too (D10).
func verticalBlur(op opKernel, fraction uint, ring [][]uint16, slots []int, odd bool, bpp int, out []byte) {
	n := len(out) / bpp
	values := make([]uint16, bpp)

	for col := range n {
		at := func(i, ch int) uint16 {
			return ring[slots[i]][col*bpp+ch]
		}

		for ch := range bpp {
			var v uint16
			switch op.kind {
			case opCopy:
				v = roundBlur(at(0, ch), fraction)
			case opHalve:
				a, b, c, d := at(0, ch), at(1, ch), at(2, ch), at(3, ch)
				v = roundBlur(a+d+times3(b+c), fraction+3)
			case opDouble:
				// An even row is a quarter of the row above and three quarters of the one below
				// it, an odd row three quarters of that one and a quarter of the next.
				outer, inner := at(0, ch), at(1, ch)
				if odd {
					outer = at(2, ch)
				}
				v = roundBlur(outer+times3(inner), fraction+2)
			default:
				w := op.weights
				r := len(w) - 1
				scale := gaussFraction - fraction
				sum := weighted(at(r, ch)<<scale, w[0])
				for i := range r {
					pair := at(r-1-i, ch) + at(r+1+i, ch)
					sum += weighted(pair<<scale, w[i+1])
				}
				v = roundBlur(sum, gaussFraction)
			}
			values[ch] = v
		}

		if bpp == 1 {
			out[col] = byte(values[0])
		} else {
			storeWide(out[col*4:col*4+4], [4]uint16{values[0], values[1], values[2], values[3]})
		}
	}
}

// weighted is weighted in filtra_kernels src/blur.rs, for one lane: v
// times the Q15 weight, rounded.
func weighted(v, weight uint16) uint16 {
	return uint16(mulQ15(int16(v), int16(weight)))
}

// times3 is times3 in filtra_kernels src/blur.rs, for one lane.
func times3(v uint16) uint16 {
	return v + (v << 1)
}

// roundBlur is round in filtra_kernels src/blur.rs, for one lane. It takes
// the suffix of its module, because the name round is too general for the
// package (D10).
func roundBlur(v uint16, bits uint) uint16 {
	return (v + ((1 << bits) >> 1)) >> bits
}
