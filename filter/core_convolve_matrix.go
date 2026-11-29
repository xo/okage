// Copyright 2026 the filtra Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package filter

// This file ports filtra_core src/convolve_matrix.rs.

// convolution is Convolution in filtra_core src/convolve_matrix.rs: a
// convolution with a matrix of weights, as feConvolveMatrix does.
type convolution struct {
	// size is the number of columns and rows of weights.
	size [2]uint32
	// weights holds the weights row by row, each multiplying the pixel that
	// it covers.
	weights []float32
	// target is the column and the row of the weight that covers the pixel
	// being computed.
	target [2]uint32
	// bias is the value added to alpha, and times alpha to each color.
	bias float32
	// edgeMode is how the input is extended beyond the edges of the target.
	edgeMode EdgeMode
	// preserveAlpha reports whether only the unpremultiplied colors are
	// convolved, keeping alpha.
	preserveAlpha bool
}
