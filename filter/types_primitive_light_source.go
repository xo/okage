// Copyright 2026 the filtra Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package filter

// This file ports filtra_types src/primitive/light_source.rs.

// LightSource is LightSource in filtra_types
// src/primitive/light_source.rs: the light source of a lighting primitive.
// Its values are DistantLight, PointLight and SpotLight (D27).
type LightSource interface {
	isLightSource()
}

func (DistantLight) isLightSource() {}
func (PointLight) isLightSource()   {}
func (SpotLight) isLightSource()    {}

// DistantLight is DistantLight in filtra_types
// src/primitive/light_source.rs: a light that is infinitely far away, as
// feDistantLight.
type DistantLight struct {
	// Azimuth is the direction in the XY plane in degrees, clockwise from
	// the x-axis.
	Azimuth float32
	// Elevation is the direction from the XY plane towards the z-axis in
	// degrees.
	Elevation float32
}

// PointLight is PointLight in filtra_types src/primitive/light_source.rs: a
// light at a position, as fePointLight.
type PointLight struct {
	// X is the x position.
	X float32
	// Y is the y position.
	Y float32
	// Z is the z position. A positive z points towards the viewer.
	Z float32
}

// SpotLight is SpotLight in filtra_types src/primitive/light_source.rs: a
// light at a position that throws a cone, as feSpotLight.
// DefaultSpotLight gives its default.
type SpotLight struct {
	// X is the x position.
	X float32
	// Y is the y position.
	Y float32
	// Z is the z position. A positive z points towards the viewer.
	Z float32
	// PointsAtX is the x position that the light points at.
	PointsAtX float32
	// PointsAtY is the y position that the light points at.
	PointsAtY float32
	// PointsAtZ is the z position that the light points at.
	PointsAtZ float32
	// SpecularExponent is the exponent that controls how focused the light
	// is.
	SpecularExponent float32
	// LimitingConeAngle is the half-angle of the cone in degrees. No value
	// means no cone.
	LimitingConeAngle Optional[float32]
}

// DefaultSpotLight is impl Default for SpotLight in filtra_types
// src/primitive/light_source.rs.
func DefaultSpotLight() SpotLight {
	return SpotLight{SpecularExponent: 1}
}
