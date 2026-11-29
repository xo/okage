// Copyright 2026 the filtra Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package filter

// This file ports filtra_types src/color.rs.

// Color is Color in filtra_types src/color.rs. It is a color in
// gamma-encoded sRGB with unpremultiplied alpha.
type Color struct {
	// R is the red component.
	R float32
	// G is the green component.
	G float32
	// B is the blue component.
	B float32
	// A is the alpha component.
	A float32
}

// The colors of Color in filtra_types src/color.rs.
var (
	// ColorBlack is Color::BLACK: opaque black.
	ColorBlack = NewColor(0, 0, 0, 1)
	// ColorWhite is Color::WHITE: opaque white.
	ColorWhite = NewColor(1, 1, 1, 1)
	// ColorTransparent is Color::TRANSPARENT: fully transparent black.
	ColorTransparent = NewColor(0, 0, 0, 0)
)

// NewColor is Color::new in filtra_types src/color.rs. It creates a color
// from its components.
func NewColor(r, g, b, a float32) Color {
	return Color{R: r, G: g, B: b, A: a}
}

// WithOpacity is Color::with_opacity in filtra_types src/color.rs. It
// returns the color with its alpha multiplied by opacity.
func (c Color) WithOpacity(opacity float32) Color {
	c.A = clamp32(c.A, 0, 1) * clamp32(opacity, 0, 1)
	return c
}

// ColorInterpolation is ColorInterpolation in filtra_types src/color.rs. It
// is the color space that a filter primitive works in, the property
// color-interpolation-filters. NewNode sets ColorInterpolationLinearRGB,
// the default of filtra.
type ColorInterpolation uint8

// The values of ColorInterpolation.
const (
	// ColorInterpolationAuto lets the implementation choose.
	ColorInterpolationAuto ColorInterpolation = iota
	// ColorInterpolationSRGB is gamma-encoded sRGB.
	ColorInterpolationSRGB
	// ColorInterpolationLinearRGB is linear-light sRGB.
	ColorInterpolationLinearRGB
)

// Keyword is ColorInterpolation::keyword in filtra_types src/color.rs. It
// returns the value of the property color-interpolation-filters.
func (c ColorInterpolation) Keyword() string {
	switch c {
	case ColorInterpolationAuto:
		return "auto"
	case ColorInterpolationSRGB:
		return "sRGB"
	}
	return "linearRGB"
}

// String returns the keyword of c.
func (c ColorInterpolation) String() string {
	return c.Keyword()
}
