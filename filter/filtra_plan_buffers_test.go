// Copyright 2026 the filtra Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package filter

import (
	"slices"
	"testing"
)

// This file ports the tests of filtra src/plan/buffers.rs.

var testRect = NewIntRect(0, 0, 10, 10)

// TestReusesBuffersAlongAChain is reuses_buffers_along_a_chain.
func TestReusesBuffersAlongAChain(t *testing.T) {
	var steps []step
	for index := 1; index <= 10; index++ {
		steps = append(steps, testOffsetStep(index-1, index))
	}

	b := checkedAssign(t, steps, rects(11), 10)
	if !slices.Equal(b.sizes, []uint64{100, 100}) {
		t.Errorf("sizes %v, want [100 100]", b.sizes)
	}
	if b.images[0].Valid {
		t.Errorf("image 0 has buffer %d", b.images[0].Value)
	}
}

// TestFreesImagesReadTwiceByAStepOnce is
// frees_images_read_twice_by_a_step_once.
func TestFreesImagesReadTwiceByAStepOnce(t *testing.T) {
	// Images 2 and 3 are needed at the same time, so they can't share the buffer of image 0.
	steps := []step{
		stepFlood{dst: 0},
		stepMerge{srcs: []imageID{0, 0}, dst: 1},
		stepFlood{dst: 2},
		stepFlood{dst: 3},
		stepMerge{srcs: []imageID{1, 2, 3}, dst: 4},
	}

	checkedAssign(t, steps, rects(5), 4)
}

// TestRejectsReadingImagesWrittenLater is
// rejects_reading_images_written_later.
func TestRejectsReadingImagesWrittenLater(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("no panic")
		}
	}()
	assignBuffers([]step{testOffsetStep(1, 0), stepFlood{dst: 1}}, rects(2), 0)
}

func testOffsetStep(src, dst int) step {
	return stepOffset{src: imageID(src), dst: imageID(dst), dx: 1, dy: 1}
}

func rects(n int) []IntRect {
	r := make([]IntRect, n)
	for i := range r {
		r[i] = testRect
	}
	return r
}

func checkedAssign(t *testing.T, steps []step, rects []IntRect, output imageID) buffers {
	t.Helper()
	b := assignBuffers(steps, rects, output)
	held := make([]Optional[imageID], len(b.sizes))

	for _, s := range steps {
		dst := b.images[s.writes()].Value

		for _, read := range s.reads(nil) {
			if buffer := b.images[read]; buffer.Valid {
				if h := held[buffer.Value]; !h.Valid || h.Value != read {
					t.Errorf("%#v: buffer %d holds %v, want %v", s, buffer.Value, h, read)
				}
				if buffer.Value == dst {
					t.Errorf("%#v: reads and writes buffer %d", s, dst)
				}
			}
		}

		held[dst] = Some(s.writes())
	}

	if h := held[b.images[output].Value]; !h.Valid || h.Value != output {
		t.Errorf("the output is not held")
	}

	return b
}
