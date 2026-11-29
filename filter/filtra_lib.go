// Copyright 2026 the filtra Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package filter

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
	p := plan(f, transform, target.bounds())
	subregions := f.Subregions()

	pool.execute(&p, target, func(node int, rect IntRect, data []byte) {
		if image, ok := f.nodes[node].Primitive.(Image[I]); ok && renderImage != nil {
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
