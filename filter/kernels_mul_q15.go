// Copyright 2026 the filtra Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package filter

// This file ports filtra_kernels src/mul_q15.rs, at the level Fallback.

// mulQ15 is MulQ15::mul_q15 for Fallback in filtra_kernels src/mul_q15.rs,
// for one lane: the product of signed Q15 numbers, rounded to nearest.
// -32768 * -32768 overflows, so callers must avoid it.
func mulQ15(a, b int16) int16 {
	return int16((int32(a)*int32(b) + (1 << 14)) >> 15)
}
