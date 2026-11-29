// Copyright 2026 the filtra Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package filter

// This file ports filtra_types src/primitive/flood.rs.

// Flood is Flood in filtra_types src/primitive/flood.rs. It fills the filter
// primitive subregion with a color, as feFlood does. DefaultFlood gives its
// default.
type Flood struct {
	// Color is the property flood-color.
	Color Color
	// Opacity is the property flood-opacity.
	Opacity float32
}

// DefaultFlood is impl Default for Flood in filtra_types
// src/primitive/flood.rs.
func DefaultFlood() Flood {
	return Flood{Color: ColorBlack, Opacity: 1}
}
