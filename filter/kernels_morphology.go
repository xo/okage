// Copyright 2026 the filtra Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package filter

// This file ports filtra_kernels src/morphology.rs.

// morphology is morphology in filtra_kernels src/morphology.rs:
// feMorphology, with the radii in pixels.
func morphology(src kernelSource, dst kernelTarget, operator MorphologyOperator, radius [2]uint32) {
	rx, ry := radius[0], radius[1]
	dilate := operator == MorphologyDilate

	morphologyInner(dilate, src, dst, rx, ry)
}

// band is BAND in filtra_kernels src/morphology.rs.
const band = 8

// morphologyInner is morphology_inner in filtra_kernels
// src/morphology.rs.
func morphologyInner(dilate bool, src kernelSource, dst kernelTarget, rx, ry uint32) {
	rect, source := dst.rect(), src.rect()
	x0 := max(int64(rect.X0)-int64(rx), int64(source.X0))
	x1 := min(int64(rect.X1)+int64(rx), int64(source.X1))
	cx0, cx1 := int32(x0), int32(max(x1, x0))
	width, height := uint32(cx1-cx0), rect.Height()
	columns := make([]byte, int(width)*int(height)*4)
	var scratch []byte

	target := newKernelTarget(columns, width, height, cx0, rect.Y0)
	verticalMorphology(dilate, src, target, ry, &scratch)
	columnSource := newKernelSource(columns, width, height, cx0, rect.Y0)
	horizontalMorphology(dilate, columnSource, dst, rx, &scratch)
}

// verticalMorphology is vertical in filtra_kernels src/morphology.rs. It
// takes the suffix of its module, because the blur has a vertical too
// (D10).
func verticalMorphology(dilate bool, src kernelSource, dst kernelTarget, r uint32, scratch *[]byte) {
	rect, source := dst.rect(), src.rect()
	first := int64(rect.Y0) - int64(r)
	rows := func(y int64) []byte {
		row := src.row(int32(y), rect.X0, rect.X1)
		if row == nil {
			panic("filter: morphology reads a row outside its source")
		}
		return row
	}
	present := [2]int64{int64(source.Y0), int64(source.Y1)}
	n := int(rect.Width()) * 4
	outputs := make([][]byte, dst.rowCount())
	for i := range outputs {
		_, outputs[i] = dst.rowMut(i)
	}

	sliding(dilate, rows, present, first, r, n, scratch, outputs)
}

// horizontalMorphology is horizontal in filtra_kernels src/morphology.rs.
// It takes the suffix of its module, because the blur has a horizontal too
// (D10).
func horizontalMorphology(dilate bool, src kernelSource, dst kernelTarget, r uint32, scratch *[]byte) {
	rect, source := dst.rect(), src.rect()
	width := int(rect.Width())
	first := int64(rect.X0) - int64(r)
	columns := make([]byte, int(source.Width())*band*4)
	results := make([]byte, width*band*4)
	outputs := make([][]byte, width)
	for i := range outputs {
		outputs[i] = results[i*band*4 : (i+1)*band*4 : (i+1)*band*4]
	}
	rowCount := dst.rowCount()

	for next := 0; next < rowCount; next += band {
		var bandRows [band][]byte
		var inputs [band][]byte
		y, _ := dst.rowMut(next)
		for k := range band {
			if next+k >= rowCount {
				continue
			}
			_, bandRows[k] = dst.rowMut(next + k)
			inputs[k] = src.row(y+int32(k), source.X0, source.X1)
		}
		transpose(inputs, columns)

		column := func(x int64) []byte {
			off := int(x-int64(source.X0)) * band * 4
			return columns[off : off+band*4 : off+band*4]
		}
		present := [2]int64{int64(source.X0), int64(source.X1)}
		sliding(dilate, column, present, first, r, band*4, scratch, outputs)

		untranspose(results, &bandRows)
	}
}

// sliding is sliding in filtra_kernels src/morphology.rs. It writes each of
// outputs in turn.
func sliding(dilate bool, rows func(int64) []byte, present [2]int64, first int64, r uint32, n int, scratch *[]byte, outputs [][]byte) {
	// van Herk/Gil-Werman: each window is a suffix of one block of `2 r + 1` rows combined with
	// a prefix of the next, so the cost doesn't depend on `r`. Only suffixes starting at present
	// rows are stored, since the others are transparent or equal to the first stored one, which
	// bounds the memory by the input instead of the radius.
	window := 2*int64(r) + 1
	row := func(i int64) []byte {
		if present[0] <= i && i < present[1] {
			return rows(i)
		}
		return nil
	}
	next := 0
	block := first

	for next < len(outputs) {
		lo, hi := max(block, present[0]), min(block+window, present[1])
		stored := int(max(hi-lo, 0))

		if need := (stored + 1) * n; len(*scratch) < need {
			*scratch = append(*scratch, make([]byte, need-len(*scratch))...)
		} else {
			*scratch = (*scratch)[:need]
		}

		suffixes := (*scratch)[:stored*n]
		prefix := (*scratch)[stored*n : stored*n+n]

		for k := stored - 1; k >= 0; k-- {
			output := suffixes[k*n : (k+1)*n]
			current := rows(lo + int64(k))

			switch {
			case k+1 < stored:
				minMax(dilate, current, suffixes[(k+1)*n:(k+2)*n], output)
			case hi < block+window:
				minMax(dilate, current, nil, output)
			default:
				copy(output, current)
			}
		}

		suffix := func(i int64) []byte {
			transparent := i >= hi || stored == 0 || (i < lo && !dilate)
			if transparent {
				return nil
			}
			off := int(max(i, lo)-lo) * n
			return suffixes[off : off+n]
		}

		fill := byte(255)
		if dilate {
			fill = 0
		}
		for i := range prefix {
			prefix[i] = fill
		}

		for j := range window {
			if next >= len(outputs) {
				return
			}
			output := outputs[next]
			next++

			if j > 0 {
				accumulate(dilate, row(block+window+j-1), prefix)
			}

			minMax(dilate, suffix(block+j), prefix, output)
		}

		block += window
	}
}

// accumulate is accumulate in filtra_kernels src/morphology.rs. A missing
// row, which is nil, is transparent.
func accumulate(dilate bool, row, output []byte) {
	for i := range output {
		var v byte
		if row != nil {
			v = row[i]
		}
		output[i] = applyMorphology(dilate, output[i], v)
	}
}

// minMax is min_max in filtra_kernels src/morphology.rs. A missing input,
// which is nil, is transparent.
func minMax(dilate bool, a, b, output []byte) {
	for i := range output {
		var va, vb byte
		if a != nil {
			va = a[i]
		}
		if b != nil {
			vb = b[i]
		}
		output[i] = applyMorphology(dilate, va, vb)
	}
}

// applyMorphology is apply in filtra_kernels src/morphology.rs, for one
// byte. It takes the suffix of its module, because the name apply is too
// general for the package (D10).
func applyMorphology(dilate bool, a, b byte) byte {
	if dilate {
		return max(a, b)
	}
	return min(a, b)
}

// transpose is transpose in filtra_kernels src/morphology.rs. It puts the
// pixel x of row k at index x * band + k of columns.
func transpose(rows [band][]byte, columns []byte) {
	width := len(columns) / (band * 4)

	for x := range width {
		for k, row := range rows {
			pixel := columns[(x*band+k)*4 : (x*band+k)*4+4]
			if row != nil {
				copy(pixel, row[x*4:x*4+4])
			} else {
				clear(pixel)
			}
		}
	}
}

// untranspose is untranspose in filtra_kernels src/morphology.rs.
func untranspose(columns []byte, rows *[band][]byte) {
	width := len(columns) / (band * 4)

	for x := range width {
		for k, row := range rows {
			if row != nil {
				copy(row[x*4:x*4+4], columns[(x*band+k)*4:(x*band+k)*4+4])
			}
		}
	}
}
