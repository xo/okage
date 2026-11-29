// Copyright 2026 the filtra Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package filter

// This file ports filtra_types src/primitive/morphology.rs.

// Morphology is Morphology in filtra_types src/primitive/morphology.rs. It
// makes the input thinner or fatter, as feMorphology does.
type Morphology struct {
	// Operator chooses to erode or to dilate.
	Operator MorphologyOperator
	// RadiusX is the radius of the kernel along the x-axis.
	RadiusX float32
	// RadiusY is the radius of the kernel along the y-axis.
	RadiusY float32
}

// MorphologyOperator is MorphologyOperator in filtra_types
// src/primitive/morphology.rs: whether a Morphology makes the input thinner
// or fatter.
type MorphologyOperator uint8

// The values of MorphologyOperator.
const (
	// MorphologyErode takes the minimum of each component over the kernel.
	MorphologyErode MorphologyOperator = iota
	// MorphologyDilate takes the maximum of each component over the kernel.
	MorphologyDilate
)

// Keyword is MorphologyOperator::keyword in filtra_types
// src/primitive/morphology.rs. It returns the value of the attribute
// operator.
func (o MorphologyOperator) Keyword() string {
	if o == MorphologyDilate {
		return "dilate"
	}
	return "erode"
}

// String returns the keyword of o.
func (o MorphologyOperator) String() string {
	return o.Keyword()
}
