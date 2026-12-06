// Copyright 2026 the filtra Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package filter

// This file ports filtra_kernels src/convolve_matrix.rs.

// convolveMatrix is convolve_matrix in filtra_kernels
// src/convolve_matrix.rs: feConvolveMatrix, in pixels.
func convolveMatrix(src kernelSource, dst kernelTarget, c *convolution) {
	columns, rows := c.size[0], c.size[1]
	targetX, targetY := c.target[0], c.target[1]

	if uint64(len(c.weights)) != uint64(columns)*uint64(rows) {
		panic("filter: the number of weights doesn't match the size")
	}
	if !(targetX < columns && targetY < rows) {
		panic("filter: the target is outside the weights")
	}

	convolveMatrixInner(src, dst, c)
}

// heldRow is the row of the input that a slot of the ring holds. It is an
// Option<Option<usize>> of Rust.
type heldRow struct {
	set  bool
	row  int
	some bool
}

// convolveMatrixInner is convolve_matrix_inner in filtra_kernels
// src/convolve_matrix.rs.
func convolveMatrixInner(src kernelSource, dst kernelTarget, c *convolution) {
	rect := dst.rect()

	if rect.IsEmpty() {
		return
	}

	// The rows of the input that the weights cover, extended by the edge mode, are kept as
	// channel planes of `f32` in a ring with one slot per row of weights. Each chunk of 8 output
	// pixels then sums its weighted neighbors in registers.
	columns, rows := int(c.size[0]), int(c.size[1])
	height := int(rect.Height())
	input := newExtendedRows(rect, c)
	slotLen := 4 * input.stride
	cache := make([]float32, rows*slotLen)
	held := make([]heldRow, rows)
	preserveAlpha := c.preserveAlpha
	channels := 4
	if preserveAlpha {
		channels = 3
	}
	bias := c.bias
	slots := make([]int, rows)
	// Rows are converted in whole chunks, so the pixels past the width stay transparent.
	pixels := make([]byte, (input.width+7)/8*8*4)

	for y := range dst.rowCount() {
		_, output := dst.rowMut(y)
		for i := range slots {
			row := y + i
			inputRow, some := extend(int64(row)-int64(c.target[1]), height, c.edgeMode)
			index := row % rows

			if h := held[index]; !h.set || h.some != some || (some && h.row != inputRow) {
				planes := cache[index*slotLen : index*slotLen+slotLen]
				input.fill(src, inputRow, some, pixels, planes, preserveAlpha)
				held[index] = heldRow{set: true, row: inputRow, some: some}
			}

			slots[i] = index * slotLen
		}

		center := slots[c.target[1]] + 3*input.stride + input.targetX

		for x := 0; x+4 <= len(output); x += 4 {
			px := x / 4
			var sums [4]float32

			for r, slot := range slots {
				weights := c.weights[r*columns : (r+1)*columns]
				for j, weight := range weights {
					if weight == 0 {
						continue
					}

					for channel := range channels {
						v := cache[slot+channel*input.stride+px+j]
						sums[channel] = float32(v*weight) + sums[channel]
					}
				}
			}

			r, g, b, a := sums[0], sums[1], sums[2], sums[3]
			var result [4]float32
			if preserveAlpha {
				alpha := cache[center+px]
				biasAlpha := float32(bias * alpha)
				result = premultiply([4]float32{r + biasAlpha, g + biasAlpha, b + biasAlpha, alpha})
			} else {
				alpha := fmin32(fmax32(a+bias, 0), 1)
				biasAlpha := float32(bias * alpha)
				color := func(sum float32) float32 {
					return fmin32(fmax32(sum+biasAlpha, 0), alpha) * 255
				}
				result = [4]float32{color(r), color(g), color(b), alpha * 255}
			}

			pack(result, output[x:x+4])
		}
	}
}

// extendedRows is ExtendedRows in filtra_kernels src/convolve_matrix.rs.
type extendedRows struct {
	rect     IntRect
	width    int
	extended int
	// stride leaves room for reading a full chunk past the last pixel.
	stride   int
	targetX  int
	edgeMode EdgeMode
}

// newExtendedRows is ExtendedRows::new in filtra_kernels
// src/convolve_matrix.rs.
func newExtendedRows(rect IntRect, c *convolution) extendedRows {
	width := int(rect.Width())
	extended := width + int(c.size[0]) - 1

	return extendedRows{
		rect:     rect,
		width:    width,
		extended: extended,
		stride:   extended + 8,
		targetX:  int(c.target[0]),
		edgeMode: c.edgeMode,
	}
}

// fill is ExtendedRows::fill in filtra_kernels src/convolve_matrix.rs. some
// is false where row is None in Rust.
func (e *extendedRows) fill(src kernelSource, row int, some bool, pixels []byte, planes []float32, preserveAlpha bool) {
	clear(planes)

	if !some {
		return
	}

	y := int64(e.rect.Y0) + int64(row)
	src.copyRow(y, int64(e.rect.X0), pixels[:e.width*4])

	for p := 0; p+4 <= len(pixels); p += 4 {
		start := e.targetX + p/4
		channels := unpack(pixels[p : p+4])
		var values [4]float32
		if preserveAlpha {
			values = unpremultiply(channels)
		} else {
			const scale = float32(1.0 / 255.0)
			values = [4]float32{channels[0] * scale, channels[1] * scale, channels[2] * scale, channels[3] * scale}
		}

		for channel, value := range values {
			planes[channel*e.stride+start] = value
		}
	}

	border := func(column int) {
		x := column - e.targetX
		x, ok := extend(int64(x), e.width, e.edgeMode)
		if !ok {
			return
		}

		for channel := range 4 {
			plane := planes[channel*e.stride : (channel+1)*e.stride]
			plane[column] = plane[e.targetX+x]
		}
	}
	for column := range e.targetX {
		border(column)
	}
	for column := e.targetX + e.width; column < e.extended; column++ {
		border(column)
	}
}

// extend is extend in filtra_kernels src/convolve_matrix.rs. The second
// result is false where Rust returns None.
func extend(index int64, n int, edgeMode EdgeMode) (int, bool) {
	ln := int64(n)

	if 0 <= index && index < ln {
		return int(index), true
	}

	switch edgeMode {
	case EdgeModeDuplicate:
		index = clampI64(index, 0, ln-1)
	case EdgeModeWrap:
		index = remEuclid64(index, ln)
	case EdgeModeMirror:
		reflected := remEuclid64(index, 2*ln)
		if reflected < ln {
			index = reflected
		} else {
			index = 2*ln - 1 - reflected
		}
	default:
		return 0, false
	}

	return int(index), true
}
