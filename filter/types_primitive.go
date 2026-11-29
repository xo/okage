// Copyright 2026 the filtra Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package filter

// This file ports filtra_types src/primitive/mod.rs.

// Primitive is Primitive<I> in filtra_types src/primitive/mod.rs: a filter
// primitive (D27). Its values are Blend, ColorMatrix, ComponentTransfer,
// Composite, ConvolveMatrix, DiffuseLighting, DisplacementMap, DropShadow,
// Flood, GaussianBlur, Image, Merge, Morphology, Offset, SpecularLighting,
// Tile and Turbulence. The type parameter I of Rust is the type parameter of
// Image.
type Primitive interface {
	isPrimitive()
}

// Image is Primitive::Image in filtra_types src/primitive/mod.rs: feImage,
// with the content that it renders.
type Image[I any] struct {
	// Content is the content that the node renders.
	Content I
}

func (Blend) isPrimitive()             {}
func (ColorMatrix) isPrimitive()       {}
func (ComponentTransfer) isPrimitive() {}
func (Composite) isPrimitive()         {}
func (ConvolveMatrix) isPrimitive()    {}
func (DiffuseLighting) isPrimitive()   {}
func (DisplacementMap) isPrimitive()   {}
func (DropShadow) isPrimitive()        {}
func (Flood) isPrimitive()             {}
func (GaussianBlur) isPrimitive()      {}
func (Image[I]) isPrimitive()          {}
func (Merge) isPrimitive()             {}
func (Morphology) isPrimitive()        {}
func (Offset) isPrimitive()            {}
func (SpecularLighting) isPrimitive()  {}
func (Tile) isPrimitive()              {}
func (Turbulence) isPrimitive()        {}

// PrimitiveAsRef is Primitive::as_ref in filtra_types
// src/primitive/mod.rs. It converts an Image[I] to an Image[*I] that points
// at a copy of the content of p, and returns every other primitive as it is.
func PrimitiveAsRef[I any](p Primitive) Primitive {
	if image, ok := p.(Image[I]); ok {
		return Image[*I]{Content: &image.Content}
	}
	return p
}

// PrimitiveTryMapImage is Primitive::try_map_image in filtra_types
// src/primitive/mod.rs. It returns the primitive with the content of an
// Image[I] mapped by fn, and every other primitive as it is.
func PrimitiveTryMapImage[I, J any](p Primitive, fn func(I) (J, error)) (Primitive, error) {
	image, ok := p.(Image[I])
	if !ok {
		return p, nil
	}
	content, err := fn(image.Content)
	if err != nil {
		return nil, err
	}
	return Image[J]{Content: content}, nil
}
