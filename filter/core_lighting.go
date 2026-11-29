// Copyright 2026 the filtra Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package filter

// This file ports filtra_core src/lighting.rs.

// lightingCore is Lighting in filtra_core src/lighting.rs: the lighting of
// the alpha of an image as a height map, as feDiffuseLighting and
// feSpecularLighting do. It takes the suffix of its crate, because the
// kernel lighting has its name (D10).
type lightingCore struct {
	// reflection is the model of the reflection.
	reflection reflection
	// surfaceScale is the height of the surface where alpha is 1, in user
	// units.
	surfaceScale float32
	// light is the light source in user space.
	light lightCore
	// color is the color of the light in the color space of the result.
	color [3]float32
	// scale is the number of pixels for each user unit along the x-axis and
	// the y-axis.
	scale [2]float32
	// origin is the position of the origin of user space in pixels.
	origin [2]float32
}

// reflection is Reflection in filtra_core src/lighting.rs: the model of the
// reflection of a lighting primitive. exponent means something only for a
// specular reflection.
type reflection struct {
	// specular is false for the diffuse term of the Phong model, which is
	// opaque, and true for the specular term of the Blinn-Phong model,
	// whose alpha is its largest color.
	specular bool
	// constant is the diffuse constant kd or the specular constant ks.
	constant float32
	// exponent is the specular exponent.
	exponent float32
}

// lightKind is the kind of a lightCore.
type lightKind uint8

// The kinds of a lightCore.
const (
	// lightDistant is a light that is infinitely far away.
	lightDistant lightKind = iota
	// lightPoint is a light at a position.
	lightPoint
	// lightSpot is a light at a position that throws a cone.
	lightSpot
)

// lightCore is Light in filtra_core src/lighting.rs: the light source of a
// lighting primitive, in user space. It takes the suffix of its crate,
// because the function light of the planner has its name (D10).
type lightCore struct {
	kind lightKind
	// direction is, for a distant light, the unit vector that points to the
	// light. For a spot light, it is the unit vector that the light points
	// along, or zero if it points at itself.
	direction [3]float32
	// position is the position of a point light or a spot light.
	position [3]float32
	// exponent controls how focused a spot light is.
	exponent float32
	// cone is the cosine of the half-angle of the cone of a spot light, if
	// the light has a cone.
	cone Optional[float32]
}
