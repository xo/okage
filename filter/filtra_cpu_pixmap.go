// Copyright 2026 the filtra Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package filter

import "math"

// This file ports filtra src/cpu/pixmap.rs.

// PixmapMut is PixmapMut in filtra src/cpu/pixmap.rs: premultiplied RGBA8
// pixels that the caller holds, stored row by row. The data of an
// okage.Pixmap, from its method DataMut, is such pixels.
type PixmapMut struct {
	width  uint32
	height uint32
	data   []byte
}

// NewPixmapMut is PixmapMut::from_data in filtra src/cpu/pixmap.rs. It uses
// data, which holds premultiplied RGBA8 pixels, as a pixmap of width by
// height pixels. It panics if the length of data is not width * height * 4.
func NewPixmapMut(data []byte, width, height uint32) PixmapMut {
	n := uint64(width) * uint64(height) * 4
	if uint64(len(data)) != n {
		panic("filter: the data length doesn't match the size")
	}

	return PixmapMut{width: width, height: height, data: data}
}

// bounds is PixmapMut::bounds in filtra src/cpu/pixmap.rs.
func (p PixmapMut) bounds() IntRect {
	return NewIntRect(0, 0, int32(min(p.width, math.MaxInt32)), int32(min(p.height, math.MaxInt32)))
}

// source is PixmapMut::source in filtra src/cpu/pixmap.rs.
func (p PixmapMut) source() kernelSource {
	return newKernelSource(p.data, p.width, p.height, 0, 0)
}

// target is PixmapMut::target in filtra src/cpu/pixmap.rs.
func (p PixmapMut) target() kernelTarget {
	return newKernelTarget(p.data, p.width, p.height, 0, 0)
}
