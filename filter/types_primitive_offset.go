// Copyright 2026 the filtra Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package filter

// This file ports filtra_types src/primitive/offset.rs.

// Offset is Offset in filtra_types src/primitive/offset.rs. It moves the
// input, as feOffset does.
type Offset struct {
	// Dx is the offset along the x-axis.
	Dx float32
	// Dy is the offset along the y-axis.
	Dy float32
}
