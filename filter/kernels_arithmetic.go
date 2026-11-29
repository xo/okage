// Copyright 2026 the filtra Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package filter

// This file ports filtra_kernels src/arithmetic.rs.

// arithmetic is arithmetic in filtra_kernels src/arithmetic.rs: the
// operator arithmetic of feComposite.
func arithmetic(inputs [2]kernelSource, dst kernelTarget, k [4]float32) {
	k1 := k[0] / 255.0
	k2 := k[1]
	k3 := k[2]
	k4 := k[3] * 255.0

	formula := func(i1, i2 float32) float32 {
		inner := float32(k3*i2) + k4
		inner = float32(k2*i1) + inner
		return float32(float32(k1*i1)*i2) + inner
	}

	forEachPixelChunk2(inputs[0], inputs[1], dst, func(s, b, output []byte) {
		sp, bp := unpack(s), unpack(b)
		alpha := fmin32(fmax32(formula(sp[3], bp[3]), 0), 255)
		color := func(i1, i2 float32) float32 {
			return fmin32(fmax32(formula(i1, i2), 0), alpha)
		}

		pack([4]float32{color(sp[0], bp[0]), color(sp[1], bp[1]), color(sp[2], bp[2]), alpha}, output)
	})
}
