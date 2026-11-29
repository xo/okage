// Copyright 2026 the filtra Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package filter

// This file ports filtra_kernels src/color_matrix.rs.

// colorMatrix is color_matrix in filtra_kernels src/color_matrix.rs:
// feColorMatrix, with each type given as its matrix.
func colorMatrix(src kernelSource, dst kernelTarget, matrix *[20]float32) {
	forEachPixelChunk(src, dst, func(source, output []byte) {
		color := unpremultiply(unpack(source))
		pack(premultiply(colorMatrixTransform(matrix, color)), output)
	})
}

// colorMatrixTransform is the closure transform of color_matrix_inner in
// filtra_kernels src/color_matrix.rs, for the four channels of one pixel.
func colorMatrixTransform(matrix *[20]float32, c [4]float32) [4]float32 {
	var out [4]float32
	for channel := range 4 {
		m := matrix[channel*5 : channel*5+5 : channel*5+5]
		v := float32(m[3]*c[3]) + m[4]
		v = float32(m[2]*c[2]) + v
		v = float32(m[1]*c[1]) + v
		out[channel] = float32(m[0]*c[0]) + v
	}
	return out
}
