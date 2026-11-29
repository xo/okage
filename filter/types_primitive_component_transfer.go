// Copyright 2026 the filtra Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package filter

// This file ports filtra_types src/primitive/component_transfer.rs.

// ComponentTransfer is ComponentTransfer in filtra_types
// src/primitive/component_transfer.rs. It maps each unpremultiplied color
// and alpha component, as feComponentTransfer does. The zero value changes
// nothing.
type ComponentTransfer struct {
	// Red is the function applied to red.
	Red TransferFunction
	// Green is the function applied to green.
	Green TransferFunction
	// Blue is the function applied to blue.
	Blue TransferFunction
	// Alpha is the function applied to alpha.
	Alpha TransferFunction
}

// TransferFunction is TransferFunction in filtra_types
// src/primitive/component_transfer.rs. It maps one component, from 0 to 1,
// as feFuncR, feFuncG, feFuncB and feFuncA do. TransferTable,
// TransferDiscrete, TransferLinear and TransferGamma make its kinds. The
// zero value is the identity.
type TransferFunction struct {
	kind   TransferKind
	values []float32

	slope, intercept            float32
	amplitude, exponent, offset float32
}

// TransferKind is the kind of a TransferFunction, its attribute type.
type TransferKind uint8

// The kinds of a TransferFunction.
const (
	// TransferIdentity is TransferFunction::Identity. It changes nothing.
	TransferIdentity TransferKind = iota
	// TransferTableKind is TransferFunction::Table.
	TransferTableKind
	// TransferDiscreteKind is TransferFunction::Discrete.
	TransferDiscreteKind
	// TransferLinearKind is TransferFunction::Linear.
	TransferLinearKind
	// TransferGammaKind is TransferFunction::Gamma.
	TransferGammaKind
)

// TransferTable returns TransferFunction::Table of filtra_types, the
// function of type="table". It maps the component along the straight lines
// between the values, which split the range from 0 to 1 in equal parts. No
// value gives the identity. The function holds a copy of values.
func TransferTable(values []float32) TransferFunction {
	return TransferFunction{kind: TransferTableKind, values: append([]float32(nil), values...)}
}

// TransferDiscrete returns TransferFunction::Discrete of filtra_types, the
// function of type="discrete". It splits the range from 0 to 1 into as many
// equal steps as values, and maps each step to its value. No value gives
// the identity. The function holds a copy of values.
func TransferDiscrete(values []float32) TransferFunction {
	return TransferFunction{kind: TransferDiscreteKind, values: append([]float32(nil), values...)}
}

// TransferLinear returns TransferFunction::Linear of filtra_types, the
// function of type="linear": slope * C + intercept.
func TransferLinear(slope, intercept float32) TransferFunction {
	return TransferFunction{kind: TransferLinearKind, slope: slope, intercept: intercept}
}

// TransferGamma returns TransferFunction::Gamma of filtra_types, the
// function of type="gamma": amplitude * pow(C, exponent) + offset.
func TransferGamma(amplitude, exponent, offset float32) TransferFunction {
	return TransferFunction{kind: TransferGammaKind, amplitude: amplitude, exponent: exponent, offset: offset}
}

// Kind returns the kind of f.
func (f TransferFunction) Kind() TransferKind {
	return f.kind
}

// Values returns a copy of the values of a table or a discrete function.
func (f TransferFunction) Values() []float32 {
	return append([]float32(nil), f.values...)
}

// Linear returns the slope and the intercept of a linear function.
func (f TransferFunction) Linear() (slope, intercept float32) {
	return f.slope, f.intercept
}

// Gamma returns the amplitude, the exponent and the offset of a gamma
// function.
func (f TransferFunction) Gamma() (amplitude, exponent, offset float32) {
	return f.amplitude, f.exponent, f.offset
}

// Keyword is TransferFunction::keyword in filtra_types
// src/primitive/component_transfer.rs. It returns the value of the
// attribute type.
func (f TransferFunction) Keyword() string {
	switch f.kind {
	case TransferTableKind:
		return "table"
	case TransferDiscreteKind:
		return "discrete"
	case TransferLinearKind:
		return "linear"
	case TransferGammaKind:
		return "gamma"
	}
	return "identity"
}
