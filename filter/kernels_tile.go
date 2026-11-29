// Copyright 2026 the filtra Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package filter

// This file ports filtra_kernels src/tile.rs.

// tile is tile in filtra_kernels src/tile.rs: feTile.
func tile(src kernelSource, dst kernelTarget, cell IntRect) {
	rect := dst.rect()

	if cell.IsEmpty() {
		flood(dst, [4]byte{})
		return
	}

	period := int(min(uint64(cell.Width())*4, uint64(^uint(0)>>1)))
	first := wrapTile(rect.X0, cell.X0, cell.Width())

	for i := range min(dst.rowCount(), int(cell.Height())) {
		y, row := dst.rowMut(i)
		sourceY := wrapTile(y, cell.Y0, cell.Height())
		filled := min(period, len(row))
		head := int(min((int64(cell.X1)-int64(first))*4, int64(filled)))

		src.copyRow(int64(sourceY), int64(first), row[:head])
		src.copyRow(int64(sourceY), int64(cell.X0), row[head:filled])
		repeat(row, filled)
	}

	dst.repeatRows(int(cell.Height()))
}

// wrapTile is wrap in filtra_kernels src/tile.rs. It takes the suffix of its
// module, because the kernel of turbulence has a wrap too (D10).
func wrapTile(x, start int32, n uint32) int32 {
	return int32(int64(start) + remEuclid64(int64(x)-int64(start), int64(n)))
}

// repeat is repeat in filtra_kernels src/tile.rs.
func repeat(data []byte, filled int) {
	for filled < len(data) {
		n := min(filled, len(data)-filled)
		copy(data[filled:filled+n], data[:n])
		filled += n
	}
}
