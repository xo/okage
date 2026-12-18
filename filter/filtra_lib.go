// Copyright 2026 the filtra Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package filter

import "math"

// This file ports filtra src/lib.rs.

// Apply is apply in filtra src/lib.rs. It applies f to target in place,
// with transform mapping user space to the pixels of target.
//
// Before the call, target holds the input SourceGraphic, as premultiplied
// RGBA8 pixels in sRGB. After it, target holds the result, and each pixel
// outside the filter region is transparent. pool holds the memory of the
// intermediate images between calls.
//
// For each node of feImage that the result needs, Apply calls renderImage
// with the content of the node, its filter primitive subregion in user
// space, and the pixels to render the content into: a rectangle in the
// pixels of target, and a transparent buffer of that size in premultiplied
// RGBA8. renderImage can be nil when f has no such node.
//
// Apply does not support the inputs BackgroundImage, BackgroundAlpha,
// FillPaint and StrokePaint. It ignores edgeMode of feGaussianBlur, and
// kernelUnitLength of feConvolveMatrix, feDiffuseLighting and
// feSpecularLighting, as filtra does.
func Apply[I any](f *Filter[I], target PixmapMut, pool *BufferPool, transform Transform, renderImage func(image I, subregion Rect, rect IntRect, data []byte)) {
	width, height := target.size()
	p := NewPlan(f, transform, width, height)

	p.Apply(target, pool, renderImage)
}

// Plan is Plan in filtra src/lib.rs: a filter planned for a target of a
// given size. BufferCount and BufferSize tell how many buffers for
// intermediate images its steps need, and how large the largest one is,
// before Apply runs it.
type Plan[I any] struct {
	filter  *Filter[I]
	width   uint32
	height  uint32
	steps   planSteps
	buffers buffers
}

// NewPlan is Plan::new in filtra src/lib.rs. It plans f for a target of
// width by height pixels, with transform mapping user space to its pixels.
func NewPlan[I any](f *Filter[I], transform Transform, width, height uint32) *Plan[I] {
	bounds := NewIntRect(0, 0, int32(min(width, math.MaxInt32)), int32(min(height, math.MaxInt32)))
	steps := plan(f, transform, bounds)
	buffers := assignBuffers(steps.steps, steps.rects, steps.output)

	return &Plan[I]{
		filter:  f,
		width:   width,
		height:  height,
		steps:   steps,
		buffers: buffers,
	}
}

// BufferCount is Plan::buffer_count in filtra src/lib.rs. It returns the
// number of buffers for intermediate images.
func (p *Plan[I]) BufferCount() int {
	return len(p.buffers.sizes)
}

// BufferSize is Plan::buffer_size in filtra src/lib.rs. It returns the
// number of pixels of the largest buffer for intermediate images, or 0 when
// the plan needs no buffer.
func (p *Plan[I]) BufferSize() uint64 {
	var size uint64
	for _, s := range p.buffers.sizes {
		size = max(size, s)
	}
	return size
}

// Apply is Plan::apply in filtra src/lib.rs. It applies the filter to
// target in place, as the function Apply says. It panics if target does
// not have the size that the filter was planned for.
func (p *Plan[I]) Apply(target PixmapMut, pool *BufferPool, renderImage func(image I, subregion Rect, rect IntRect, data []byte)) {
	if width, height := target.size(); width != p.width || height != p.height {
		panic("filter: the target has a different size")
	}

	subregions := p.filter.Subregions()
	nodes := p.filter.nodes

	pool.execute(&p.steps, &p.buffers, target, func(node int, rect IntRect, data []byte) {
		if image, ok := nodes[node].Primitive.(Image[I]); ok && renderImage != nil {
			renderImage(image.Content, subregions[node], rect, data)
		}
	})
}

// Transform is Transform in filtra src/lib.rs: a scale and a translation
// that map user space to pixels. A negative scale flips an axis.
type Transform struct {
	// Sx is the horizontal scale.
	Sx float32
	// Sy is the vertical scale.
	Sy float32
	// Tx is the horizontal translation in pixels.
	Tx float32
	// Ty is the vertical translation in pixels.
	Ty float32
}

// NewTransform is Transform::new in filtra src/lib.rs. It creates a
// transform from its scales and translations.
func NewTransform(sx, sy, tx, ty float32) Transform {
	return Transform{Sx: sx, Sy: sy, Tx: tx, Ty: ty}
}
