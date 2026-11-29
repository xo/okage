// Copyright 2026 the filtra Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package filter

import (
	"math"

	"github.com/xo/okage/internal/wide"
)

// This file ports filtra_kernels src/displacement_map.rs.

// displacementMap is displacement_map in filtra_kernels
// src/displacement_map.rs: feDisplacementMap, with scale in pixels.
func displacementMap(src, mapSource kernelSource, dst kernelTarget, scale [2]float32, channels [2]ColorChannel) {
	// An infinite scale would make a channel of one half displace by NaN.
	scaleX := clamp32(scale[0], -math.MaxFloat32, math.MaxFloat32)
	scaleY := clamp32(scale[1], -math.MaxFloat32, math.MaxFloat32)
	channelX, channelY := int(channels[0]), int(channels[1])

	forEachSegment(dst, []IntRect{mapSource.rect()}, func(y, x0, x1 int32, output []byte) {
		pixelY := float32(y)
		row := mapSource.row(y, x0, x1)

		for p := 0; p+4 <= len(output); p += 4 {
			m := zeroPixel[:]
			if row != nil {
				m = row[p : p+4 : p+4]
			}
			i, lane := p/4/8, p/4%8
			c := unpremultiply(unpack(m))
			pixelX := float32(lane) + float32(x0+8*int32(i))
			// Rounding the displacement half away from zero treats both directions alike,
			// so that flipping an axis mirrors the result.
			source := func(scale float32, channel int, pixel float32) int32 {
				displacement := scale * (c[channel] - 0.5)
				return wide.TruncI32(round32(displacement) + pixel)
			}
			sourceX := source(scaleX, channelX, pixelX)
			sourceY := source(scaleY, channelY, pixelY)

			if pixel := src.pixel(sourceX, sourceY); pixel != nil {
				copy(output[p:p+4], pixel)
			} else {
				clear(output[p : p+4])
			}
		}
	})
}
