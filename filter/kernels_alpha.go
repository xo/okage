// Copyright 2026 the filtra Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package filter

// This file ports filtra_kernels src/alpha.rs.

// alpha is alpha in filtra_kernels src/alpha.rs: the input SourceAlpha.
func alpha(src kernelSource, dst kernelTarget) {
	forEachPixelChunk(src, dst, func(source, output []byte) {
		output[0], output[1], output[2], output[3] = 0, 0, 0, source[3]
	})
}
