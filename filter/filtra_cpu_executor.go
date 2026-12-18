// Copyright 2026 the filtra Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package filter

// This file ports filtra src/cpu/executor.rs.

// execute is BufferPool::execute in filtra src/cpu/executor.rs. A Go method
// has no type parameters, so it takes the steps and the buffers of a Plan,
// which are all that it reads, in place of the Plan.
func (p *BufferPool) execute(steps *planSteps, assignment *buffers, pixmap PixmapMut, renderImage func(node int, rect IntRect, data []byte)) {
	images := make([]storedImage, len(steps.rects))
	for i, rect := range steps.rects {
		images[i] = storedImage{location: locationSource, rect: rect}
		if b := assignment.images[i]; b.Valid {
			images[i] = storedImage{location: locationBuffer, buffer: b.Value, rect: rect}
		}
	}

	inPlace := false
	if n := len(steps.steps); n > 0 {
		last := steps.steps[n-1]
		_, isImage := last.(stepImage)
		// `render_image` needs the rows of the image to be contiguous.
		inPlace = last.writes() == steps.output && !isImage
		for _, read := range last.reads(nil) {
			if !assignment.images[read].Valid {
				inPlace = false
			}
		}
	}

	if inPlace {
		images[steps.output].location = locationOutput
	}

	s := &store{
		pixmap:  pixmap,
		images:  images,
		buffers: p.take(len(assignment.sizes)),
	}

	for _, st := range steps.steps {
		executeStep(st, s, renderImage)
	}

	if !inPlace {
		rect := s.images[steps.output].rect
		s.writePixmap(rect, func(inputs inputImages, target kernelTarget) {
			offset(inputs.read(steps.output), target, [2]int64{0, 0})
		})
	}

	p.keep(s.buffers)
}

// storedImage is Image in filtra src/cpu/executor.rs. It takes another
// name, because the primitive Image has its name (D10).
type storedImage struct {
	location location
	buffer   int
	rect     IntRect
}

// location is Location in filtra src/cpu/executor.rs.
type location uint8

// The values of location.
const (
	locationSource location = iota
	locationBuffer
	locationOutput
)

// store is Store in filtra src/cpu/executor.rs.
type store struct {
	pixmap  PixmapMut
	images  []storedImage
	buffers [][]byte
}

// write is Store::write in filtra src/cpu/executor.rs.
func (s *store) write(id imageID, f func(inputs inputImages, target kernelTarget)) {
	img := s.images[id]

	switch img.location {
	case locationBuffer:
		data := s.buffers[img.buffer]
		s.buffers[img.buffer] = nil
		source := s.pixmap.source()
		inputs := inputImages{images: s.images, buffers: s.buffers, source: &source}
		rect := img.rect
		f(inputs, newKernelTarget(sized(&data, rect), rect.Width(), rect.Height(), rect.X0, rect.Y0))
		s.buffers[img.buffer] = data
	case locationOutput:
		s.writePixmap(img.rect, f)
	default:
		panic("filter: no step writes the source")
	}
}

// buffer is Store::buffer in filtra src/cpu/executor.rs.
func (s *store) buffer(id imageID) (IntRect, []byte) {
	img := s.images[id]
	if img.location != locationBuffer {
		panic("filter: the image is not held by a buffer")
	}

	return img.rect, sized(&s.buffers[img.buffer], img.rect)
}

// writePixmap is Store::write_pixmap in filtra src/cpu/executor.rs.
func (s *store) writePixmap(rect IntRect, f func(inputs inputImages, target kernelTarget)) {
	bounds := s.pixmap.target().rect()

	for _, outside := range [4]IntRect{
		NewIntRect(bounds.X0, bounds.Y0, bounds.X1, rect.Y0),
		NewIntRect(bounds.X0, rect.Y1, bounds.X1, bounds.Y1),
		NewIntRect(bounds.X0, rect.Y0, rect.X0, rect.Y1),
		NewIntRect(rect.X1, rect.Y0, bounds.X1, rect.Y1),
	} {
		flood(s.pixmap.target().clip(outside), [4]byte{})
	}

	inputs := inputImages{images: s.images, buffers: s.buffers}
	f(inputs, s.pixmap.target().clip(rect))
}

// inputImages is Inputs in filtra src/cpu/executor.rs. source is nil where
// Rust holds None.
type inputImages struct {
	images  []storedImage
	buffers [][]byte
	source  *kernelSource
}

// read is Inputs::read in filtra src/cpu/executor.rs.
func (in inputImages) read(id imageID) kernelSource {
	img := in.images[id]

	switch img.location {
	case locationSource:
		if in.source == nil {
			panic("filter: the pixmap holds the source")
		}
		return in.source.clip(img.rect)
	case locationBuffer:
		rect := img.rect
		return newKernelSource(in.buffers[img.buffer][:rectLen(rect)], rect.Width(), rect.Height(), rect.X0, rect.Y0)
	}
	panic("filter: no step reads the output")
}

// executeStep is execute_step in filtra src/cpu/executor.rs.
func executeStep(st step, s *store, renderImage func(node int, rect IntRect, data []byte)) {
	switch st := st.(type) {
	case stepAlpha:
		s.write(st.dst, func(inputs inputImages, target kernelTarget) {
			alpha(inputs.read(st.src), target)
		})
	case stepConvert:
		s.write(st.dst, func(inputs inputImages, target kernelTarget) {
			convert(inputs.read(st.src), target, st.from, st.to)
		})
	case stepFlood:
		s.write(st.dst, func(_ inputImages, target kernelTarget) {
			flood(target, st.color)
		})
	case stepImage:
		rect, data := s.buffer(st.dst)
		clear(data)

		if !rect.IsEmpty() {
			renderImage(st.node, rect, data)
		}
	case stepOffset:
		s.write(st.dst, func(inputs inputImages, target kernelTarget) {
			offset(inputs.read(st.src), target, [2]int64{st.dx, st.dy})
		})
	case stepTile:
		s.write(st.dst, func(inputs inputImages, target kernelTarget) {
			tile(inputs.read(st.src), target, st.cell)
		})
	case stepComposite:
		s.write(st.dst, func(inputs inputImages, target kernelTarget) {
			composite(inputs.read(st.src), inputs.read(st.backdrop), target, st.operator)
		})
	case stepBlend:
		s.write(st.dst, func(inputs inputImages, target kernelTarget) {
			blend(inputs.read(st.src), inputs.read(st.backdrop), target, st.mode, st.composite)
		})
	case stepMerge:
		s.write(st.dst, func(inputs inputImages, target kernelTarget) {
			srcs := make([]kernelSource, len(st.srcs))
			for i, src := range st.srcs {
				srcs[i] = inputs.read(src)
			}
			merge(srcs, target)
		})
	case stepMorphology:
		s.write(st.dst, func(inputs inputImages, target kernelTarget) {
			morphology(inputs.read(st.src), target, st.operator, [2]uint32{st.rx, st.ry})
		})
	case stepDisplacementMap:
		s.write(st.dst, func(inputs inputImages, target kernelTarget) {
			displacementMap(inputs.read(st.src), inputs.read(st.mapImage), target, st.scale, st.channels)
		})
	case stepTurbulence:
		s.write(st.dst, func(_ inputImages, target kernelTarget) {
			turbulence(target, &st.turbulence)
		})
	case stepColorMatrix:
		s.write(st.dst, func(inputs inputImages, target kernelTarget) {
			colorMatrix(inputs.read(st.src), target, &st.matrix)
		})
	case stepComponentTransfer:
		s.write(st.dst, func(inputs inputImages, target kernelTarget) {
			componentTransfer(inputs.read(st.src), target, &st.functions)
		})
	case stepConvolveMatrix:
		s.write(st.dst, func(inputs inputImages, target kernelTarget) {
			convolveMatrix(inputs.read(st.src), target, &st.convolution)
		})
	case stepLighting:
		s.write(st.dst, func(inputs inputImages, target kernelTarget) {
			lighting(inputs.read(st.src), target, &st.lighting)
		})
	case stepGaussianBlur:
		s.write(st.dst, func(inputs inputImages, target kernelTarget) {
			gaussianBlur(inputs.read(st.src), target, st.stdDev)
		})
	}
}

// sized is sized in filtra src/cpu/executor.rs.
func sized(data *[]byte, rect IntRect) []byte {
	n := rectLen(rect)
	if len(*data) < n {
		*data = make([]byte, n)
	}

	return (*data)[:n]
}

// rectLen is len in filtra src/cpu/executor.rs. It takes the suffix Rect,
// because len is a builtin of Go (D10).
func rectLen(rect IntRect) int {
	return int(rect.Width()) * int(rect.Height()) * 4
}
