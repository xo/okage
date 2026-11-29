// Copyright 2026 the filtra Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package filter

// This file ports filtra_kernels src/merge.rs.

// merge is merge in filtra_kernels src/merge.rs: feMerge.
func merge(inputs []kernelSource, dst kernelTarget) {
	rects := make([]IntRect, len(inputs))
	for i, input := range inputs {
		rects[i] = input.rect()
	}
	rows := make([][]byte, 0, len(inputs))

	forEachSegment(dst, rects, func(y, x0, x1 int32, output []byte) {
		// Inputs that don't cover the segment are transparent, which source over leaves out.
		rows = rows[:0]
		for _, input := range inputs {
			if row := input.row(y, x0, x1); row != nil {
				rows = append(rows, row)
			}
		}

		if len(rows) == 0 {
			clear(output)
			return
		}

		copy(output, rows[0])

		for _, source := range rows[1:] {
			forEachChunk(source, output, func(source, output []byte) {
				backdrop := loadWide(output)
				storeWide(output, combine(loadWide(source), backdrop, sourceOver))
			})
		}
	})
}
