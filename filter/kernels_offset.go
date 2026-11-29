// Copyright 2026 the filtra Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package filter

// This file ports filtra_kernels src/offset.rs.

// offset is offset in filtra_kernels src/offset.rs: feOffset, by whole
// pixels.
func offset(src kernelSource, dst kernelTarget, offset [2]int64) {
	dx, dy := offset[0], offset[1]
	x := saturatingSub64(int64(dst.rect().X0), dx)

	for i := range dst.rowCount() {
		y, row := dst.rowMut(i)
		src.copyRow(saturatingSub64(int64(y), dy), x, row)
	}
}
