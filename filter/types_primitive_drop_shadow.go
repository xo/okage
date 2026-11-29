// Copyright 2026 the filtra Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package filter

// This file ports filtra_types src/primitive/drop_shadow.rs.

// DropShadow is DropShadow in filtra_types src/primitive/drop_shadow.rs. It
// draws a blurred, offset and colored copy of the alpha of the input
// beneath it, as feDropShadow does. DefaultDropShadow gives its default.
type DropShadow struct {
	// Dx is the offset along the x-axis.
	Dx float32
	// Dy is the offset along the y-axis.
	Dy float32
	// StdDevX is the standard deviation of the blur along the x-axis.
	StdDevX float32
	// StdDevY is the standard deviation of the blur along the y-axis.
	StdDevY float32
	// Color is the property flood-color.
	Color Color
	// Opacity is the property flood-opacity.
	Opacity float32
}

// DefaultDropShadow is impl Default for DropShadow in filtra_types
// src/primitive/drop_shadow.rs.
func DefaultDropShadow() DropShadow {
	return DropShadow{Dx: 2, Dy: 2, StdDevX: 2, StdDevY: 2, Color: ColorBlack, Opacity: 1}
}
