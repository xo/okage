// Copyright 2026 the filtra Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package filter

// This file ports filtra src/plan/mod.rs. It turns a filter into steps on
// images of pixels, which settle everything that affects the result.
//
// Every step writes all pixels of its destination image. Pixels outside of a source image are
// transparent black.

// planSteps is Steps in filtra src/plan/mod.rs: the steps that evaluate a
// filter. It takes the prefix plan, because steps is the name of its field
// and of many variables (D10).
type planSteps struct {
	// steps holds the steps in the order that they run.
	steps []step
	// rects holds the pixels of each image, indexed by imageID.
	rects []IntRect
	// output is the result in sRGB.
	output imageID
}

// step is Step in filtra src/plan/mod.rs: an operation that computes the
// result of a primitive (D27). Its values are the types step*.
type step interface {
	// reads is Step::reads. It appends the images that the step reads to
	// ids.
	reads(ids []imageID) []imageID
	// writes is Step::writes. It returns the image that the step writes.
	writes() imageID
}

// stepAlpha is Step::Alpha. It copies the alpha channel of an image with
// black color.
type stepAlpha struct{ src, dst imageID }

// stepConvert is Step::Convert. It converts the colors of an image.
type stepConvert struct {
	src, dst imageID
	from, to colorSpace
}

// stepFlood is Step::Flood. It fills with a premultiplied color.
type stepFlood struct {
	dst   imageID
	color [4]byte
}

// stepImage is Step::Image. It fills with the image of a node of feImage,
// which the caller renders. node is the index of the node in the filter.
type stepImage struct {
	dst  imageID
	node int
}

// stepOffset is Step::Offset. It moves an image by whole pixels.
type stepOffset struct {
	src, dst imageID
	dx, dy   int64
}

// stepTile is Step::Tile. It repeats the cell part of an image.
type stepTile struct {
	src  imageID
	cell IntRect
	dst  imageID
}

// stepComposite is Step::Composite. It composites src onto backdrop.
type stepComposite struct {
	src, backdrop imageID
	operator      CompositeOperator
	dst           imageID
}

// stepBlend is Step::Blend. It blends src into backdrop. composite reports
// whether the result is composited onto the backdrop with source over.
type stepBlend struct {
	src, backdrop imageID
	mode          BlendMode
	composite     bool
	dst           imageID
}

// stepMerge is Step::Merge. It stacks images with source over, the first
// one at the bottom.
type stepMerge struct {
	srcs []imageID
	dst  imageID
}

// stepMorphology is Step::Morphology. It sets each pixel to the minimum or
// the maximum of each component of an image over the 2 rx + 1 by 2 ry + 1
// pixels around it.
type stepMorphology struct {
	src, dst imageID
	operator MorphologyOperator
	rx, ry   uint32
}

// stepDisplacementMap is Step::DisplacementMap. It moves the pixels of src
// by the channels of mapImage, with scale in pixels.
type stepDisplacementMap struct {
	src, mapImage, dst imageID
	scale              [2]float32
	channels           [2]ColorChannel
}

// stepTurbulence is Step::Turbulence. It fills with Perlin turbulence.
type stepTurbulence struct {
	dst        imageID
	turbulence turbulenceCore
}

// stepColorMatrix is Step::ColorMatrix. It changes the unpremultiplied
// colors of an image with a matrix of 4 by 5 numbers, row by row, applied to
// [R, G, B, A, 1].
type stepColorMatrix struct {
	src, dst imageID
	matrix   [20]float32
}

// stepComponentTransfer is Step::ComponentTransfer. It maps the
// unpremultiplied channels of an image with a function for each channel.
// functions holds the functions of red, green, blue and alpha, as the
// values at the start and the end of equal regions of [0, 1].
type stepComponentTransfer struct {
	src, dst  imageID
	functions [4][][2]float32
}

// stepConvolveMatrix is Step::ConvolveMatrix. It sets each pixel to the sum
// of the pixels of src around it, weighted by a matrix.
type stepConvolveMatrix struct {
	src, dst    imageID
	convolution convolution
}

// stepLighting is Step::Lighting. It lights the alpha of src as a height
// map, sampled at the corner of each pixel with the smallest coordinates of
// user space.
type stepLighting struct {
	src, dst imageID
	lighting lightingCore
}

// stepGaussianBlur is Step::GaussianBlur. It blurs an image with a
// Gaussian, with the standard deviations along x and y in pixels.
type stepGaussianBlur struct {
	src, dst imageID
	stdDev   [2]float32
}

func (s stepAlpha) reads(ids []imageID) []imageID             { return append(ids, s.src) }
func (s stepConvert) reads(ids []imageID) []imageID           { return append(ids, s.src) }
func (s stepFlood) reads(ids []imageID) []imageID             { return ids }
func (s stepImage) reads(ids []imageID) []imageID             { return ids }
func (s stepOffset) reads(ids []imageID) []imageID            { return append(ids, s.src) }
func (s stepTile) reads(ids []imageID) []imageID              { return append(ids, s.src) }
func (s stepComposite) reads(ids []imageID) []imageID         { return append(ids, s.src, s.backdrop) }
func (s stepBlend) reads(ids []imageID) []imageID             { return append(ids, s.src, s.backdrop) }
func (s stepMerge) reads(ids []imageID) []imageID             { return append(ids, s.srcs...) }
func (s stepMorphology) reads(ids []imageID) []imageID        { return append(ids, s.src) }
func (s stepDisplacementMap) reads(ids []imageID) []imageID   { return append(ids, s.src, s.mapImage) }
func (s stepTurbulence) reads(ids []imageID) []imageID        { return ids }
func (s stepColorMatrix) reads(ids []imageID) []imageID       { return append(ids, s.src) }
func (s stepComponentTransfer) reads(ids []imageID) []imageID { return append(ids, s.src) }
func (s stepConvolveMatrix) reads(ids []imageID) []imageID    { return append(ids, s.src) }
func (s stepLighting) reads(ids []imageID) []imageID          { return append(ids, s.src) }
func (s stepGaussianBlur) reads(ids []imageID) []imageID      { return append(ids, s.src) }

func (s stepAlpha) writes() imageID             { return s.dst }
func (s stepConvert) writes() imageID           { return s.dst }
func (s stepFlood) writes() imageID             { return s.dst }
func (s stepImage) writes() imageID             { return s.dst }
func (s stepOffset) writes() imageID            { return s.dst }
func (s stepTile) writes() imageID              { return s.dst }
func (s stepComposite) writes() imageID         { return s.dst }
func (s stepBlend) writes() imageID             { return s.dst }
func (s stepMerge) writes() imageID             { return s.dst }
func (s stepMorphology) writes() imageID        { return s.dst }
func (s stepDisplacementMap) writes() imageID   { return s.dst }
func (s stepTurbulence) writes() imageID        { return s.dst }
func (s stepColorMatrix) writes() imageID       { return s.dst }
func (s stepComponentTransfer) writes() imageID { return s.dst }
func (s stepConvolveMatrix) writes() imageID    { return s.dst }
func (s stepLighting) writes() imageID          { return s.dst }
func (s stepGaussianBlur) writes() imageID      { return s.dst }

// imageID is ImageId in filtra src/plan/mod.rs: an image that a step reads
// or writes.
type imageID int
