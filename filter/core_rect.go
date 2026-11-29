// Copyright 2026 the filtra Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package filter

import "math"

// This file ports filtra_core src/rect.rs.

// IntRect is IntRect in filtra_core src/rect.rs: a rectangle of whole
// pixels, from (X0, Y0) inclusive to (X1, Y1) exclusive.
type IntRect struct {
	// X0 is the left edge.
	X0 int32
	// Y0 is the top edge.
	Y0 int32
	// X1 is the right edge.
	X1 int32
	// Y1 is the bottom edge.
	Y1 int32
}

// NewIntRect is IntRect::new in filtra_core src/rect.rs. It creates a
// rectangle from its edges.
func NewIntRect(x0, y0, x1, y1 int32) IntRect {
	return IntRect{X0: x0, Y0: y0, X1: x1, Y1: y1}
}

// Width is IntRect::width in filtra_core src/rect.rs. It returns the width,
// or 0 if the rectangle is empty.
func (r IntRect) Width() uint32 {
	return uint32(clampI64(int64(r.X1)-int64(r.X0), 0, math.MaxUint32))
}

// Height is IntRect::height in filtra_core src/rect.rs. It returns the
// height, or 0 if the rectangle is empty.
func (r IntRect) Height() uint32 {
	return uint32(clampI64(int64(r.Y1)-int64(r.Y0), 0, math.MaxUint32))
}

// IsEmpty is IntRect::is_empty in filtra_core src/rect.rs. It reports
// whether the rectangle holds no pixels.
func (r IntRect) IsEmpty() bool {
	return r.X0 >= r.X1 || r.Y0 >= r.Y1
}

// Intersect is IntRect::intersect in filtra_core src/rect.rs. It returns the
// pixels in both rectangles.
func (r IntRect) Intersect(other IntRect) IntRect {
	return NewIntRect(max(r.X0, other.X0), max(r.Y0, other.Y0), min(r.X1, other.X1), min(r.Y1, other.Y1))
}
