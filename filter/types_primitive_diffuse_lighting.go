// Copyright 2026 the filtra Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package filter

// This file ports filtra_types src/primitive/diffuse_lighting.rs.

// DiffuseLighting is DiffuseLighting in filtra_types
// src/primitive/diffuse_lighting.rs. It lights the alpha of the input as a
// bump map with a diffuse term, as feDiffuseLighting does.
type DiffuseLighting struct {
	// SurfaceScale is the height of the surface where the alpha of the input
	// is 1.
	SurfaceScale float32
	// DiffuseConstant is the diffuse lighting constant kd.
	DiffuseConstant float32
	// KernelUnitLength is the distance between the samples of the normal, as
	// dx and dy. No value means one pixel.
	KernelUnitLength Optional[[2]float32]
	// LightingColor is the property lighting-color.
	LightingColor Color
	// LightSource is the light source.
	LightSource LightSource
}

// NewDiffuseLighting is DiffuseLighting::new in filtra_types
// src/primitive/diffuse_lighting.rs. It creates the primitive with
// lightSource and the initial values otherwise.
func NewDiffuseLighting(lightSource LightSource) DiffuseLighting {
	return DiffuseLighting{
		SurfaceScale:    1,
		DiffuseConstant: 1,
		LightingColor:   ColorWhite,
		LightSource:     lightSource,
	}
}
