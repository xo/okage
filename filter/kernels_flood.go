// Copyright 2026 the filtra Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package filter

// This file ports filtra_kernels src/flood.rs.

// flood is flood in filtra_kernels src/flood.rs: feFlood. On a pixmap of
// one channel, it fills with the alpha of color.
func flood(dst kernelTarget, color [4]byte) {
	for i := range dst.rowCount() {
		_, row := dst.rowMut(i)
		if dst.layout.bpp == 1 {
			for j := range row {
				row[j] = color[3]
			}
			continue
		}
		for j := 0; j+4 <= len(row); j += 4 {
			copy(row[j:j+4], color[:])
		}
	}
}
