// Copyright 2026 the filtra Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package filter

import "math"

// This file ports filtra src/plan/buffers.rs.

// assignBuffers is assign_buffers in filtra src/plan/buffers.rs. It assigns
// the images of steps, which cover rects, to as few buffers as possible.
func assignBuffers(steps []step, rects []IntRect, output imageID) buffers {
	// The reads of all steps, each step's ending at its entry in `ends`.
	var reads []imageID
	ends := make([]int, 0, len(steps))
	lastReads := make([]Optional[int], len(rects))
	written := make([]bool, len(rects))

	for index, s := range steps {
		start := len(reads)
		reads = s.reads(reads)
		ends = append(ends, len(reads))

		for _, read := range reads[start:] {
			lastReads[read] = Some(index)
		}

		dst := s.writes()
		if written[dst] {
			panic("filter: an image is written twice")
		}
		written[dst] = true
	}

	lastReads[output] = Some(math.MaxInt)

	var pool bufferAllocator
	assigned := make([]Optional[int], len(rects))
	start := 0

	for index, s := range steps {
		end := ends[index]
		dst, stepReads := s.writes(), reads[start:end]
		start = end

		for _, read := range stepReads {
			if !assigned[read].Valid && written[read] {
				panic("filter: an image is read before it is written")
			}
		}

		assigned[dst] = Some(pool.allocate(rects[dst]))

		// A step may read an image more than once, so clearing its last read keeps its buffer from
		// being freed twice.
		for _, read := range stepReads {
			if lastReads[read].Valid && lastReads[read].Value == index {
				if assigned[read].Valid {
					pool.free = append(pool.free, assigned[read].Value)
				}
				lastReads[read] = Optional[int]{}
			}
		}

		if !lastReads[dst].Valid {
			pool.free = append(pool.free, assigned[dst].Value)
		}
	}

	return buffers{sizes: pool.sizes, images: assigned}
}

// buffers is Buffers in filtra src/plan/buffers.rs: the buffers that hold
// the images of a list of steps.
type buffers struct {
	// sizes holds the largest number of pixels that each buffer holds.
	sizes []uint64
	// images holds the buffer of each image that a step writes, indexed by
	// imageID.
	images []Optional[int]
}

// bufferAllocator is Pool in filtra src/plan/buffers.rs. It takes another
// name, because a pool of the CPU backend is a BufferPool (D10).
type bufferAllocator struct {
	// sizes holds the largest number of pixels that each buffer holds.
	sizes []uint64
	free  []int
}

// allocate is Pool::allocate in filtra src/plan/buffers.rs. It returns a
// free buffer for rect, and prefers the smallest one that is large enough.
func (p *bufferAllocator) allocate(rect IntRect) int {
	size := uint64(rect.Width()) * uint64(rect.Height())
	fitting := -1
	for i, buffer := range p.free {
		if p.sizes[buffer] >= size && (fitting < 0 || p.sizes[buffer] < p.sizes[p.free[fitting]]) {
			fitting = i
		}
	}
	if fitting < 0 && len(p.free) > 0 {
		fitting = 0
	}

	var buffer int
	if fitting >= 0 {
		buffer = p.free[fitting]
		last := len(p.free) - 1
		p.free[fitting] = p.free[last]
		p.free = p.free[:last]
	} else {
		p.sizes = append(p.sizes, 0)
		buffer = len(p.sizes) - 1
	}

	p.sizes[buffer] = max(p.sizes[buffer], size)

	return buffer
}
