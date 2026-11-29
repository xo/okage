// Copyright 2026 the filtra Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package filter

// This file ports filtra_types src/primitive/gaussian_blur.rs.

// GaussianBlur is GaussianBlur in filtra_types
// src/primitive/gaussian_blur.rs. It blurs the input with a Gaussian kernel,
// as feGaussianBlur does. DefaultGaussianBlur gives its default.
type GaussianBlur struct {
	// StdDevX is the standard deviation along the x-axis.
	StdDevX float32
	// StdDevY is the standard deviation along the y-axis.
	StdDevY float32
	// EdgeMode is how the input is extended beyond its borders.
	EdgeMode EdgeMode
}

// DefaultGaussianBlur is impl Default for GaussianBlur in filtra_types
// src/primitive/gaussian_blur.rs.
func DefaultGaussianBlur() GaussianBlur {
	return GaussianBlur{EdgeMode: EdgeModeNone}
}
