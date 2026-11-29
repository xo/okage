// Copyright 2026 the filtra Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package filter

// This file ports filtra_types src/primitive/blend.rs.

// Blend is Blend in filtra_types src/primitive/blend.rs. It blends the first
// input (the source) onto the second (the backdrop), as feBlend does.
type Blend struct {
	// Mode is the blend mode.
	Mode BlendMode
	// NoComposite is the attribute no-composite.
	NoComposite bool
}

// BlendMode is BlendMode in filtra_types src/primitive/blend.rs: a blend
// mode of Compositing and Blending Level 1.
type BlendMode uint8

// The values of BlendMode.
const (
	BlendModeNormal BlendMode = iota
	BlendModeMultiply
	BlendModeScreen
	BlendModeOverlay
	BlendModeDarken
	BlendModeLighten
	BlendModeColorDodge
	BlendModeColorBurn
	BlendModeHardLight
	BlendModeSoftLight
	BlendModeDifference
	BlendModeExclusion
	BlendModeHue
	BlendModeSaturation
	BlendModeColor
	BlendModeLuminosity
)

// Keyword is BlendMode::keyword in filtra_types src/primitive/blend.rs. It
// returns the keyword of the mode in the attribute mode and in CSS.
func (m BlendMode) Keyword() string {
	switch m {
	case BlendModeMultiply:
		return "multiply"
	case BlendModeScreen:
		return "screen"
	case BlendModeOverlay:
		return "overlay"
	case BlendModeDarken:
		return "darken"
	case BlendModeLighten:
		return "lighten"
	case BlendModeColorDodge:
		return "color-dodge"
	case BlendModeColorBurn:
		return "color-burn"
	case BlendModeHardLight:
		return "hard-light"
	case BlendModeSoftLight:
		return "soft-light"
	case BlendModeDifference:
		return "difference"
	case BlendModeExclusion:
		return "exclusion"
	case BlendModeHue:
		return "hue"
	case BlendModeSaturation:
		return "saturation"
	case BlendModeColor:
		return "color"
	case BlendModeLuminosity:
		return "luminosity"
	}
	return "normal"
}

// String returns the keyword of m.
func (m BlendMode) String() string {
	return m.Keyword()
}
