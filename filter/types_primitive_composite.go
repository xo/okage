// Copyright 2026 the filtra Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package filter

// This file ports filtra_types src/primitive/composite.rs.

// Composite is Composite in filtra_types src/primitive/composite.rs. It
// composites the first input (the source) onto the second (the
// destination), as feComposite does.
type Composite struct {
	// Operator is the compositing operator.
	Operator CompositeOperator
}

// CompositeOperator is CompositeOperator in filtra_types
// src/primitive/composite.rs: the operator of a Composite. K1, K2, K3 and K4
// mean something only for CompositeArithmetic.
type CompositeOperator struct {
	// Kind is the operator.
	Kind CompositeOperatorKind
	// K1 is the attribute k1.
	K1 float32
	// K2 is the attribute k2.
	K2 float32
	// K3 is the attribute k3.
	K3 float32
	// K4 is the attribute k4.
	K4 float32
}

// CompositeOperatorKind is the kind of a CompositeOperator.
type CompositeOperatorKind uint8

// The kinds of a CompositeOperator.
const (
	// CompositeOver is Porter-Duff source over.
	CompositeOver CompositeOperatorKind = iota
	// CompositeIn is Porter-Duff source in.
	CompositeIn
	// CompositeOut is Porter-Duff source out.
	CompositeOut
	// CompositeAtop is Porter-Duff source atop.
	CompositeAtop
	// CompositeXor is Porter-Duff XOR.
	CompositeXor
	// CompositeLighter is Porter-Duff lighter (plus).
	CompositeLighter
	// CompositeArithmetic is k1 * i1 * i2 + k2 * i1 + k3 * i2 + k4 for each
	// channel.
	CompositeArithmetic
)

// Keyword is CompositeOperator::keyword in filtra_types
// src/primitive/composite.rs. It returns the value of the attribute
// operator.
func (o CompositeOperator) Keyword() string {
	switch o.Kind {
	case CompositeIn:
		return "in"
	case CompositeOut:
		return "out"
	case CompositeAtop:
		return "atop"
	case CompositeXor:
		return "xor"
	case CompositeLighter:
		return "lighter"
	case CompositeArithmetic:
		return "arithmetic"
	}
	return "over"
}
