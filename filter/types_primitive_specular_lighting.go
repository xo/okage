// Copyright 2026 the filtra Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package filter

// This file ports filtra_types src/primitive/specular_lighting.rs.

// SpecularLighting is SpecularLighting in filtra_types
// src/primitive/specular_lighting.rs. It lights the alpha of the input as a
// bump map with a specular term, as feSpecularLighting does.
type SpecularLighting struct {
	// SurfaceScale is the height of the surface where the alpha of the input
	// is 1.
	SurfaceScale float32
	// SpecularConstant is the specular lighting constant ks.
	SpecularConstant float32
	// SpecularExponent is the exponent of the specular term. A larger one
	// is shinier.
	SpecularExponent float32
	// KernelUnitLength is the distance between the samples of the normal, as
	// dx and dy. No value means one pixel.
	KernelUnitLength Optional[[2]float32]
	// LightingColor is the property lighting-color.
	LightingColor Color
	// LightSource is the light source.
	LightSource LightSource
}

// NewSpecularLighting is SpecularLighting::new in filtra_types
// src/primitive/specular_lighting.rs. It creates the primitive with
// lightSource and the initial values otherwise.
func NewSpecularLighting(lightSource LightSource) SpecularLighting {
	return SpecularLighting{
		SurfaceScale:     1,
		SpecularConstant: 1,
		SpecularExponent: 1,
		LightingColor:    ColorWhite,
		LightSource:      lightSource,
	}
}
