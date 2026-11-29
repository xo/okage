// Copyright 2026 the filtra Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package filter

// This file ports filtra_types src/primitive/convolve_matrix.rs.

// ConvolveMatrix is ConvolveMatrix in filtra_types
// src/primitive/convolve_matrix.rs. It combines each pixel with its
// neighbors with a convolution kernel, as feConvolveMatrix does.
// DefaultConvolveMatrix gives its default.
type ConvolveMatrix struct {
	// OrderX is the number of columns of the kernel.
	OrderX uint32
	// OrderY is the number of rows of the kernel.
	OrderY uint32
	// Kernel holds the values of the kernel, row by row.
	Kernel []float32
	// Divisor is the divisor. No value means the sum of the values of the
	// kernel.
	Divisor Optional[float32]
	// Bias is the value added to each component after the division.
	Bias float32
	// TargetX is the column of the kernel over the target pixel. No value
	// means OrderX / 2.
	TargetX Optional[int32]
	// TargetY is the row of the kernel over the target pixel. No value
	// means OrderY / 2.
	TargetY Optional[int32]
	// EdgeMode is how the input is extended beyond its borders.
	EdgeMode EdgeMode
	// KernelUnitLength is the distance between the cells of the kernel, as
	// dx and dy. No value means one pixel.
	KernelUnitLength Optional[[2]float32]
	// PreserveAlpha reports whether the alpha stays as it is.
	PreserveAlpha bool
}

// DefaultConvolveMatrix is impl Default for ConvolveMatrix in filtra_types
// src/primitive/convolve_matrix.rs.
func DefaultConvolveMatrix() ConvolveMatrix {
	return ConvolveMatrix{OrderX: 3, OrderY: 3, EdgeMode: EdgeModeDuplicate}
}
