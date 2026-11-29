// Copyright 2026 the filtra Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package filter

import "github.com/xo/okage/internal/wide"

// This file ports filtra_kernels src/component_transfer.rs.

// componentTransfer is component_transfer in filtra_kernels
// src/component_transfer.rs: feComponentTransfer, with each function given
// as linear segments.
func componentTransfer(src kernelSource, dst kernelTarget, functions *[4][][2]float32) {
	forEachPixelChunk(src, dst, func(source, output []byte) {
		c := unpack(source)
		divisor := fmax32(c[3], 1)
		remapped := [4]float32{
			remap(c[0], divisor, functions[0]),
			remap(c[1], divisor, functions[1]),
			remap(c[2], divisor, functions[2]),
			remap(c[3], 255, functions[3]),
		}

		pack(premultiply(remapped), output)
	})
}

// remap is the closure remap of component_transfer_inner in filtra_kernels
// src/component_transfer.rs, for one lane.
func remap(value, alpha float32, regions [][2]float32) float32 {
	count := float32(len(regions))
	// A quotient of whole numbers is exact on a region boundary, so values on one don't
	// fall into the region before it.
	position := value * count / alpha
	region := floor32(fmin32(position, count-1))
	start, end := regionValues(regions, region)

	return float32((position-region)*(end-start)) + start
}

// regionValues is region_values in filtra_kernels src/component_transfer.rs,
// for one lane.
func regionValues(regions [][2]float32, region float32) (float32, float32) {
	if len(regions) == 1 {
		return regions[0][0], regions[0][1]
	}

	index := wide.TruncI32(region)
	values := regions[index]
	return values[0], values[1]
}
