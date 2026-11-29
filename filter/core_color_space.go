// Copyright 2026 the filtra Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package filter

// This file ports filtra_core src/color_space.rs.

// colorSpace is ColorSpace in filtra_core src/color_space.rs: the color
// space of an image.
type colorSpace uint8

// The values of colorSpace.
const (
	// colorSpaceSRGB is gamma-encoded sRGB.
	colorSpaceSRGB colorSpace = iota
	// colorSpaceLinearRGB is linear-light sRGB.
	colorSpaceLinearRGB
)
