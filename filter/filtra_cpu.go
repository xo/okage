// Copyright 2026 the filtra Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package filter

import (
	"cmp"
	"slices"
)

// This file ports filtra src/cpu/mod.rs, the CPU backend.

// BufferPool is BufferPool in filtra src/cpu/mod.rs: memory for the
// intermediate images of Apply, which a later call can use again. A
// BufferPool is not safe for use by more than one goroutine at a time.
type BufferPool struct {
	buffers    [][]byte
	maxBuffers int
}

// NewBufferPool is BufferPool::new in filtra src/cpu/mod.rs. It creates an
// empty pool that keeps up to maxBuffers buffers between calls.
func NewBufferPool(maxBuffers int) *BufferPool {
	return &BufferPool{maxBuffers: maxBuffers}
}

// Memory is BufferPool::memory in filtra src/cpu/mod.rs. It returns the
// number of bytes that the pool holds.
func (p *BufferPool) Memory() int {
	n := 0
	for _, b := range p.buffers {
		n += cap(b)
	}
	return n
}

// ShrinkTo is BufferPool::shrink_to in filtra src/cpu/mod.rs. It frees
// buffers, the largest first, until the pool holds at most bytes.
func (p *BufferPool) ShrinkTo(bytes int) {
	for p.Memory() > bytes {
		p.buffers = p.buffers[1:]
	}
}

// take is BufferPool::take in filtra src/cpu/mod.rs.
func (p *BufferPool) take(count int) [][]byte {
	n := min(count, len(p.buffers))
	buffers := make([][]byte, count)
	copy(buffers, p.buffers[:n])
	p.buffers = p.buffers[n:]

	return buffers
}

// keep is BufferPool::keep in filtra src/cpu/mod.rs.
func (p *BufferPool) keep(buffers [][]byte) {
	p.buffers = append(p.buffers, buffers...)
	kept := p.buffers[:0]
	for _, b := range p.buffers {
		if cap(b) > 0 {
			kept = append(kept, b)
		}
	}
	slices.SortStableFunc(kept, func(a, b []byte) int {
		return cmp.Compare(cap(b), cap(a))
	})
	p.buffers = kept[:min(len(kept), max(p.maxBuffers, 0))]
}
