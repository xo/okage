// Copyright 2026 the filtra Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package filter

// This file ports filtra_types src/primitive/color_matrix.rs.

// ColorMatrix is ColorMatrix in filtra_types src/primitive/color_matrix.rs.
// It changes the unpremultiplied color of each pixel with a matrix, as
// feColorMatrix does. NewColorMatrix, SaturateMatrix, HueRotateMatrix and
// LuminanceToAlphaMatrix make its four kinds.
//
// The zero value is the default of filtra, the identity matrix of the kind
// ColorMatrixMatrix. It changes no color (D88).
type ColorMatrix struct {
	kind   ColorMatrixKind
	matrix [20]float32
	value  float32
	// set is false for the zero value, which stands for the identity.
	set bool
}

// ColorMatrixKind is the kind of a ColorMatrix, its attribute type.
type ColorMatrixKind uint8

// The kinds of a ColorMatrix.
const (
	// ColorMatrixMatrix is ColorMatrix::Matrix: a matrix of 5 by 4 numbers,
	// row by row, applied to [R, G, B, A, 1].
	ColorMatrixMatrix ColorMatrixKind = iota
	// ColorMatrixSaturate is ColorMatrix::Saturate: a change of the
	// saturation, where 0 is gray and 1 changes nothing.
	ColorMatrixSaturate
	// ColorMatrixHueRotate is ColorMatrix::HueRotate: a rotation of the hue
	// in degrees.
	ColorMatrixHueRotate
	// ColorMatrixLuminanceToAlpha is ColorMatrix::LuminanceToAlpha. It sets
	// the alpha to the luminance and the color to black.
	ColorMatrixLuminanceToAlpha
)

// ColorMatrixIdentity is ColorMatrix::IDENTITY in filtra_types
// src/primitive/color_matrix.rs: the identity matrix.
var ColorMatrixIdentity = [20]float32{
	1, 0, 0, 0, 0,
	0, 1, 0, 0, 0,
	0, 0, 1, 0, 0,
	0, 0, 0, 1, 0,
}

// NewColorMatrix returns ColorMatrix::Matrix of filtra_types: the matrix m
// of 4 rows of 5 numbers, row by row, as type="matrix" gives it. Each row
// gives a channel of R, G, B and A, from the channels R, G, B and A from 0
// to 1, and a constant.
func NewColorMatrix(m [20]float32) ColorMatrix {
	return ColorMatrix{kind: ColorMatrixMatrix, matrix: m, set: true}
}

// SaturateMatrix returns ColorMatrix::Saturate of filtra_types, the matrix
// of type="saturate" for the value v. 0 makes the colors gray, and 1 changes
// nothing. The matrix keeps the alpha.
func SaturateMatrix(v float32) ColorMatrix {
	return ColorMatrix{kind: ColorMatrixSaturate, value: v, set: true}
}

// HueRotateMatrix returns ColorMatrix::HueRotate of filtra_types, the matrix
// of type="hueRotate", which turns the hue of the colors by degrees. The
// matrix keeps the alpha.
func HueRotateMatrix(degrees float32) ColorMatrix {
	return ColorMatrix{kind: ColorMatrixHueRotate, value: degrees, set: true}
}

// LuminanceToAlphaMatrix returns ColorMatrix::LuminanceToAlpha of
// filtra_types, the matrix of type="luminanceToAlpha". It sets the alpha to
// the luminance of the color and the color to black.
func LuminanceToAlphaMatrix() ColorMatrix {
	return ColorMatrix{kind: ColorMatrixLuminanceToAlpha, set: true}
}

// Kind returns the kind of m.
func (m ColorMatrix) Kind() ColorMatrixKind {
	return m.kind
}

// Values returns the matrix of a ColorMatrix of the kind ColorMatrixMatrix.
// For the zero value, it returns ColorMatrixIdentity.
func (m ColorMatrix) Values() [20]float32 {
	if !m.set {
		return ColorMatrixIdentity
	}
	return m.matrix
}

// Value returns the value of a ColorMatrix of the kind ColorMatrixSaturate
// or ColorMatrixHueRotate.
func (m ColorMatrix) Value() float32 {
	return m.value
}

// Keyword is ColorMatrix::keyword in filtra_types
// src/primitive/color_matrix.rs. It returns the value of the attribute type.
func (m ColorMatrix) Keyword() string {
	switch m.kind {
	case ColorMatrixSaturate:
		return "saturate"
	case ColorMatrixHueRotate:
		return "hueRotate"
	case ColorMatrixLuminanceToAlpha:
		return "luminanceToAlpha"
	}
	return "matrix"
}
