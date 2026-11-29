// Copyright 2026 the filtra Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package filter

// This file ports filtra_core src/turbulence.rs.

// turbulenceCore is Turbulence in filtra_core src/turbulence.rs: Perlin
// turbulence, as feTurbulence makes it. It takes the suffix of its crate,
// because the primitive Turbulence has its name (D10).
type turbulenceCore struct {
	// baseFrequency holds the base frequencies along the x-axis and the
	// y-axis, in cycles for each pixel.
	baseFrequency [2]float32
	// octaves is the number of octaves.
	octaves uint32
	// seed is the seed of the random numbers.
	seed int64
	// stitchTile holds the pixels that the noise tiles, if it is stitched.
	stitchTile Optional[IntRect]
	// fractalNoise reports whether to sum the octaves (fractalNoise) in
	// place of their absolute values.
	fractalNoise bool
	// origin is the position of the origin of the noise in pixels.
	origin [2]float32
}
