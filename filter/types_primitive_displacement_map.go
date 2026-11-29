// Copyright 2026 the filtra Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package filter

// This file ports filtra_types src/primitive/displacement_map.rs.

// DisplacementMap is DisplacementMap in filtra_types
// src/primitive/displacement_map.rs. It moves the pixels of the first input
// by the values of the channels of the second, as feDisplacementMap does.
// Use ColorChannelA for each channel to get the default of filtra.
type DisplacementMap struct {
	// Scale is the scale of the displacement.
	Scale float32
	// XChannel is the channel of the second input that moves the pixels
	// along x.
	XChannel ColorChannel
	// YChannel is the channel of the second input that moves the pixels
	// along y.
	YChannel ColorChannel
}

// ColorChannel is ColorChannel in filtra_types
// src/primitive/displacement_map.rs: a color or alpha channel of an image.
// The values are the indexes of the channels in a pixel.
type ColorChannel uint8

// The values of ColorChannel.
const (
	// ColorChannelR is red.
	ColorChannelR ColorChannel = iota
	// ColorChannelG is green.
	ColorChannelG
	// ColorChannelB is blue.
	ColorChannelB
	// ColorChannelA is alpha.
	ColorChannelA
)

// Keyword is ColorChannel::keyword in filtra_types
// src/primitive/displacement_map.rs. It returns the value of the attributes
// xChannelSelector and yChannelSelector.
func (c ColorChannel) Keyword() string {
	switch c {
	case ColorChannelR:
		return "R"
	case ColorChannelG:
		return "G"
	case ColorChannelB:
		return "B"
	}
	return "A"
}

// String returns the keyword of c.
func (c ColorChannel) String() string {
	return c.Keyword()
}
