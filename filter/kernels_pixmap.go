// Copyright 2026 the filtra Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package filter

import "math"

// This file ports filtra_kernels src/pixmap.rs. Source and Target are
// kernelSource and kernelTarget, because they are not public in Go and the
// names source and target are the names of many variables (D10).
//
// Port: a pixmap of filtra holds 4 bytes for each pixel. The layout here
// also holds a pixmap of one channel, with 1 byte for each pixel, which
// BlurMask blurs (D108). Each function that filtra has works for both.

// checkLen is check_len in filtra_kernels src/pixmap.rs.
func checkLen(n int, width, height uint32, bpp int) {
	expected := uint64(width) * uint64(height) * uint64(bpp)
	if uint64(n) != expected || expected > math.MaxInt {
		panic("filter: the data length doesn't match the size")
	}
}

// stridePixmap is stride in filtra_kernels src/pixmap.rs.
func stridePixmap(width uint32, bpp int) int {
	return max(int(width)*bpp, 1)
}

// kernelSource is Source in filtra_kernels src/pixmap.rs: a placed pixmap
// that a kernel reads. The pixels outside of it are transparent black.
type kernelSource struct {
	data   []byte
	layout layoutPixmap
}

// newKernelSource is Source::new in filtra_kernels src/pixmap.rs. It places
// premultiplied RGBA8 data with its top-left pixel at (x, y). It panics if
// the length of data does not match.
func newKernelSource(data []byte, width, height uint32, x, y int32) kernelSource {
	return newKernelSourceBPP(data, width, height, x, y, 4)
}

// newKernelSourceBPP is newKernelSource for data with bpp bytes for each
// pixel. It ports no function of filtra.
func newKernelSourceBPP(data []byte, width, height uint32, x, y int32, bpp int) kernelSource {
	checkLen(len(data), width, height, bpp)
	return kernelSource{data: data, layout: newLayoutPixmap(width, height, x, y, bpp)}
}

// rect is Source::rect in filtra_kernels src/pixmap.rs. It returns the
// pixels that the pixmap covers.
func (s kernelSource) rect() IntRect {
	return s.layout.rect
}

// clip is Source::clip in filtra_kernels src/pixmap.rs. It returns the part
// of the pixmap within rect.
func (s kernelSource) clip(rect IntRect) kernelSource {
	s.layout = s.layout.clip(rect)
	return s
}

// row is Source::row in filtra_kernels src/pixmap.rs. It returns nil where
// Rust returns None.
func (s kernelSource) row(y, x0, x1 int32) []byte {
	rect := s.layout.rect
	covered := rect.Y0 <= y && y < rect.Y1 && x0 >= rect.X0 && x1 <= rect.X1 && x0 < x1

	if !covered {
		return nil
	}

	start := s.layout.index(x0, y)
	n := int(x1-x0) * s.layout.bpp

	return s.data[start : start+n : start+n]
}

// copyRow is Source::copy_row in filtra_kernels src/pixmap.rs.
func (s kernelSource) copyRow(y, x0 int64, out []byte) {
	bpp := s.layout.bpp
	rect := s.layout.rect
	x1 := saturatingAdd64(x0, int64(len(out)/bpp))
	from := min(max(x0, int64(rect.X0)), x1)
	to := max(min(x1, int64(rect.X1)), from)
	start, stop := int(from-x0)*bpp, int(to-x0)*bpp
	var row []byte
	if y >= math.MinInt32 && y <= math.MaxInt32 {
		row = s.row(int32(y), int32(from), int32(to))
	}

	clear(out[:start])

	if row != nil {
		copy(out[start:stop], row)
	} else {
		clear(out[start:stop])
	}

	clear(out[stop:])
}

// pixel is Source::pixel in filtra_kernels src/pixmap.rs. It returns nil
// where Rust returns None.
func (s kernelSource) pixel(x, y int32) []byte {
	rect := s.layout.rect
	covered := rect.X0 <= x && x < rect.X1 && rect.Y0 <= y && y < rect.Y1

	if !covered {
		return nil
	}

	i := s.layout.index(x, y)
	return s.data[i : i+4 : i+4]
}

// kernelTarget is Target in filtra_kernels src/pixmap.rs: a placed pixmap
// that a kernel writes completely.
type kernelTarget struct {
	data   []byte
	layout layoutPixmap
}

// newKernelTarget is Target::new in filtra_kernels src/pixmap.rs. It places
// premultiplied RGBA8 data with its top-left pixel at (x, y). It panics if
// the length of data does not match.
func newKernelTarget(data []byte, width, height uint32, x, y int32) kernelTarget {
	return newKernelTargetBPP(data, width, height, x, y, 4)
}

// newKernelTargetBPP is newKernelTarget for data with bpp bytes for each
// pixel. It ports no function of filtra.
func newKernelTargetBPP(data []byte, width, height uint32, x, y int32, bpp int) kernelTarget {
	checkLen(len(data), width, height, bpp)
	return kernelTarget{data: data, layout: newLayoutPixmap(width, height, x, y, bpp)}
}

// rect is Target::rect in filtra_kernels src/pixmap.rs. It returns the
// pixels that the pixmap covers.
func (t kernelTarget) rect() IntRect {
	return t.layout.rect
}

// clip is Target::clip in filtra_kernels src/pixmap.rs. It returns the part
// of the pixmap within rect.
func (t kernelTarget) clip(rect IntRect) kernelTarget {
	t.layout = t.layout.clip(rect)
	return t
}

// rowCount returns the number of rows that rowMut gives. With rowMut, it is
// Target::rows_mut in filtra_kernels src/pixmap.rs.
func (t kernelTarget) rowCount() int {
	rows, _ := t.layout.rows()
	return rows
}

// rowMut returns the row i of the rows that Target::rows_mut gives, with
// its y.
func (t kernelTarget) rowMut(i int) (int32, []byte) {
	_, start := t.layout.rows()
	width := int(t.layout.rect.Width()) * t.layout.bpp
	off := start + i*t.layout.stride
	return t.layout.rect.Y0 + int32(i), t.data[off : off+width : off+width]
}

// repeatRows is Target::repeat_rows in filtra_kernels src/pixmap.rs.
func (t kernelTarget) repeatRows(period int) {
	rows, start := t.layout.rows()
	width, stride := int(t.layout.rect.Width())*t.layout.bpp, t.layout.stride

	for row := period; row < rows; row++ {
		from := start + (row-period)*stride
		copy(t.data[start+row*stride:start+row*stride+width], t.data[from:from+width])
	}
}

// layoutPixmap is Layout in filtra_kernels src/pixmap.rs. It takes the
// suffix of its module, because filtra_core has a Layout too (D10).
type layoutPixmap struct {
	stride  int
	originX int32
	originY int32
	rect    IntRect
	// bpp is the number of bytes of each pixel, 4 in filtra.
	bpp int
}

// newLayoutPixmap is Layout::new in filtra_kernels src/pixmap.rs.
func newLayoutPixmap(width, height uint32, x, y int32, bpp int) layoutPixmap {
	return layoutPixmap{
		stride:  stridePixmap(width, bpp),
		originX: x,
		originY: y,
		rect:    extent(x, y, width, height),
		bpp:     bpp,
	}
}

// clip is Layout::clip in filtra_kernels src/pixmap.rs.
func (l layoutPixmap) clip(rect IntRect) layoutPixmap {
	l.rect = l.rect.Intersect(rect)
	return l
}

// index is Layout::index in filtra_kernels src/pixmap.rs.
func (l layoutPixmap) index(x, y int32) int {
	return int(y-l.originY)*l.stride + int(x-l.originX)*l.bpp
}

// rows is Layout::rows in filtra_kernels src/pixmap.rs.
func (l layoutPixmap) rows() (int, int) {
	if l.rect.IsEmpty() {
		return 0, 0
	}

	return int(l.rect.Height()), l.index(l.rect.X0, l.rect.Y0)
}

// forEachSegment is for_each_segment in filtra_kernels src/pixmap.rs. It
// calls f for each part of each row of dst that lies between the edges of
// rects.
func forEachSegment(dst kernelTarget, rects []IntRect, f func(y, x0, x1 int32, output []byte)) {
	rect := dst.rect()
	bpp := dst.layout.bpp

	for i := range dst.rowCount() {
		y, row := dst.rowMut(i)
		x := rect.X0
		for x < rect.X1 {
			x0, x1 := segment(x, rect.X1, rects)
			f(y, x0, x1, row[int(x0-rect.X0)*bpp:int(x1-rect.X0)*bpp])
			x = x1
		}
	}
}

// segment is one step of the iterator of segments in filtra_kernels
// src/pixmap.rs. It returns the segment that starts at x.
func segment(x, x1 int32, rects []IntRect) (int32, int32) {
	end := x1

	for _, rect := range rects {
		if rect.IsEmpty() {
			continue
		}

		for _, edge := range [2]int32{rect.X0, rect.X1} {
			if edge > x && edge < end {
				end = edge
			}
		}
	}

	return x, end
}

// extent is extent in filtra_kernels src/pixmap.rs.
func extent(x, y int32, width, height uint32) IntRect {
	end := func(start int32, n uint32) int32 {
		return int32(min(int64(start)+int64(n), math.MaxInt32))
	}

	return NewIntRect(x, y, end(x, width), end(y, height))
}
