// Copyright 2026 the filtra Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package filter

// This file ports filtra_types src/primitive/edge_mode.rs.

// EdgeMode is EdgeMode in filtra_types src/primitive/edge_mode.rs: how an
// input is extended beyond its borders, the attribute edgeMode.
type EdgeMode uint8

// The values of EdgeMode.
const (
	// EdgeModeDuplicate repeats the color values at the nearest edge.
	EdgeModeDuplicate EdgeMode = iota
	// EdgeModeWrap takes the color values from the opposite edge.
	EdgeModeWrap
	// EdgeModeMirror takes the color values mirrored across the edge.
	EdgeModeMirror
	// EdgeModeNone extends with transparent black.
	EdgeModeNone
)

// Keyword is EdgeMode::keyword in filtra_types src/primitive/edge_mode.rs.
// It returns the value of the attribute edgeMode.
func (m EdgeMode) Keyword() string {
	switch m {
	case EdgeModeDuplicate:
		return "duplicate"
	case EdgeModeWrap:
		return "wrap"
	case EdgeModeMirror:
		return "mirror"
	}
	return "none"
}

// String returns the keyword of m.
func (m EdgeMode) String() string {
	return m.Keyword()
}
