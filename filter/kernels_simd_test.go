// Copyright 2026 the filtra Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package filter

import (
	"math"
	"testing"
)

// This file ports the tests of filtra_kernels src/simd.rs.

// TestPowMatchesF64 is pow_matches_f64.
func TestPowMatchesF64(t *testing.T) {
	exponents := []float32{-2, -1, 0, 0.25, 0.5, 1, 2, 7.5, 20, 128, 1000}
	var bases []float32
	for i := range 4097 {
		bases = append(bases, float32(i)/4096)
	}
	bases = append(bases, 1e-30, 1e-10, 1.5, 3, 1e10)

	for _, exponent := range exponents {
		for _, base := range bases {
			actual := powSIMD(base, exponent)
			expected := math.Pow(float64(base), float64(exponent))
			if exponent == 0 {
				expected = 1
			}
			e := math.Abs(float64(actual) - expected)

			if !(e <= 2e-5*math.Max(expected, 1.0/255.0) || (expected > 1e30 && actual > 1e30)) {
				t.Errorf("%v^%v: got %v, expected %v", base, exponent, actual, expected)
			}
		}
	}
}
