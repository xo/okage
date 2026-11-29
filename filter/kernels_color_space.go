// Copyright 2026 the filtra Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package filter

import (
	"sync"

	"github.com/xo/okage/internal/crmath"
	"github.com/xo/okage/internal/wide"
)

// This file ports filtra_kernels src/color_space.rs.

// convert is convert in filtra_kernels src/color_space.rs: the conversion
// between the color spaces of color-interpolation-filters.
func convert(src kernelSource, dst kernelTarget, from, to colorSpace) {
	var table *[256][256]byte
	if from != to {
		table = colorSpaceTable(to == colorSpaceLinearRGB)
	}

	forEachSegment(dst, []IntRect{src.rect()}, func(y, x0, x1 int32, output []byte) {
		source := src.row(y, x0, x1)
		switch {
		case source == nil:
			clear(output)
		case table == nil:
			copy(output, source)
		default:
			for i := 0; i+4 <= len(output); i += 4 {
				results := &table[source[i+3]]
				output[i] = results[source[i]]
				output[i+1] = results[source[i+1]]
				output[i+2] = results[source[i+2]]
				output[i+3] = source[i+3]
			}
		}
	})
}

// The tables of colorSpaceTable, made on first use.
var (
	toLinearOnce, toSRGBOnce   sync.Once
	toLinearTable, toSRGBTable *[256][256]byte
)

// colorSpaceTable is table in filtra_kernels src/color_space.rs. It holds
// one exact result for every combination of alpha (outer index) and
// premultiplied color value. It takes the suffix of its module, because the
// name table is too general for the package (D10).
func colorSpaceTable(toLinear bool) *[256][256]byte {
	build := func() *[256][256]byte {
		table := new([256][256]byte)

		for a := 1; a < 256; a++ {
			row := &table[a]
			alpha := float32(a)

			for color := range a {
				c := float32(color) / alpha
				var converted float32
				if toLinear {
					converted = srgbToLinear(c)
				} else {
					converted = linearToSRGB(c)
				}

				row[color] = wide.TruncU8(float32(converted*alpha) + 0.5)
			}

			for color := a; color < 256; color++ {
				row[color] = byte(a)
			}
		}

		return table
	}

	if toLinear {
		toLinearOnce.Do(func() { toLinearTable = build() })
		return toLinearTable
	}
	toSRGBOnce.Do(func() { toSRGBTable = build() })
	return toSRGBTable
}

// srgbToLinear is srgb_to_linear in filtra_kernels src/color_space.rs.
func srgbToLinear(c float32) float32 {
	if c <= 0.04045 {
		return c / 12.92
	}
	return crmath.Pow32((c+0.055)/1.055, 2.4)
}

// linearToSRGB is linear_to_srgb in filtra_kernels src/color_space.rs.
func linearToSRGB(c float32) float32 {
	if c <= 0.0031308 {
		return c * 12.92
	}
	one, d := float32(1), float32(2.4)
	return float32(1.055*crmath.Pow32(c, one/d)) - 0.055
}
