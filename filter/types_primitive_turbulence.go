// Copyright 2026 the filtra Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package filter

// This file ports filtra_types src/primitive/turbulence.rs.

// Turbulence is Turbulence in filtra_types src/primitive/turbulence.rs. It
// makes Perlin turbulence, as feTurbulence does. DefaultTurbulence gives its
// default.
type Turbulence struct {
	// BaseFrequencyX is the base frequency along the x-axis.
	BaseFrequencyX float32
	// BaseFrequencyY is the base frequency along the y-axis.
	BaseFrequencyY float32
	// NumOctaves is the number of octaves.
	NumOctaves int32
	// Seed is the random seed, truncated towards zero.
	Seed float32
	// StitchTiles reports whether the noise tiles across the subregion
	// with no seam.
	StitchTiles bool
	// Kind is the noise function.
	Kind TurbulenceType
}

// DefaultTurbulence is impl Default for Turbulence in filtra_types
// src/primitive/turbulence.rs.
func DefaultTurbulence() Turbulence {
	return Turbulence{NumOctaves: 1, Kind: TurbulenceTypeTurbulence}
}

// TurbulenceType is TurbulenceType in filtra_types
// src/primitive/turbulence.rs: the noise function of a Turbulence.
type TurbulenceType uint8

// The values of TurbulenceType.
const (
	// TurbulenceTypeFractalNoise is the sum of the octaves of the noise.
	TurbulenceTypeFractalNoise TurbulenceType = iota
	// TurbulenceTypeTurbulence is the sum of the absolute values of the
	// octaves of the noise.
	TurbulenceTypeTurbulence
)

// Keyword is TurbulenceType::keyword in filtra_types
// src/primitive/turbulence.rs. It returns the value of the attribute type.
func (t TurbulenceType) Keyword() string {
	if t == TurbulenceTypeFractalNoise {
		return "fractalNoise"
	}
	return "turbulence"
}

// String returns the keyword of t.
func (t TurbulenceType) String() string {
	return t.Keyword()
}
