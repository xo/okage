// Copyright 2026 the filtra Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package filter

// This file ports filtra_kernels src/composite.rs.

// composite is composite in filtra_kernels src/composite.rs: feComposite.
func composite(src, backdrop kernelSource, dst kernelTarget, operator CompositeOperator) {
	inputs := [2]kernelSource{src, backdrop}

	switch operator.Kind {
	case CompositeLighter:
		lighter(inputs, dst)
	case CompositeArithmetic:
		arithmetic(inputs, dst, [4]float32{operator.K1, operator.K2, operator.K3, operator.K4})
	default:
		var f func(cs, sa, cb, ba uint16) uint16
		switch operator.Kind {
		case CompositeIn:
			f = func(cs, _, _, ba uint16) uint16 { return div255(cs * ba) }
		case CompositeOut:
			f = func(cs, _, _, ba uint16) uint16 { return div255(cs * (255 - ba)) }
		case CompositeAtop:
			f = func(cs, sa, cb, ba uint16) uint16 { return div255(cs*ba + cb*(255-sa)) }
		case CompositeXor:
			f = func(cs, sa, cb, ba uint16) uint16 { return div255(cs*(255-ba) + cb*(255-sa)) }
		default:
			f = sourceOver
		}
		porterDuff(inputs, dst, f)
	}
}

// lighter is lighter in filtra_kernels src/composite.rs.
func lighter(inputs [2]kernelSource, dst kernelTarget) {
	forEachPixelChunk2(inputs[0], inputs[1], dst, func(s, b, output []byte) {
		for i := range 4 {
			output[i] = byte(min(uint16(s[i])+uint16(b[i]), 255))
		}
	})
}

// porterDuff is porter_duff in filtra_kernels src/composite.rs.
func porterDuff(inputs [2]kernelSource, dst kernelTarget, f func(cs, sa, cb, ba uint16) uint16) {
	forEachPixelChunk2(inputs[0], inputs[1], dst, func(s, b, output []byte) {
		storeWide(output, combine(loadWide(s), loadWide(b), f))
	})
}
