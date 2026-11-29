// Copyright 2026 the filtra Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package filter

import (
	"slices"
	"testing"
)

// This file ports the tests of filtra src/plan/planner.rs.

var (
	testBounds   = NewIntRect(0, 0, 100, 100)
	testIdentity = NewTransform(1, 1, 0, 0)
)

// TestConnectsInputs is connects_inputs.
func TestConnectsInputs(t *testing.T) {
	f := testFilter()
	shifted := f.Push(srgbNode(testOffset(), SourceGraphic))
	flooded := f.Push(srgbNode(DefaultFlood()))
	composited := f.Push(srgbNode(Composite{}, shifted, flooded))
	f.Push(srgbNode(Merge{}, SourceAlpha, SourceAlpha, composited))

	p := plan(&f, testIdentity, testBounds)
	sourceAlpha := single[stepAlpha](t, &p)
	flood := single[stepFlood](t, &p)
	offset := single[stepOffset](t, &p)
	if !slices.Equal(sourceAlpha.reads(nil), []imageID{offset.src}) {
		t.Errorf("the offset reads %v", offset.src)
	}

	comp := single[stepComposite](t, &p)
	if comp.src != offset.dst || comp.backdrop != flood.writes() {
		t.Errorf("the composite reads %v and %v", comp.src, comp.backdrop)
	}

	merge := single[stepMerge](t, &p)
	a := sourceAlpha.writes()
	if !slices.Equal(merge.srcs, []imageID{a, a, comp.dst}) {
		t.Errorf("the merge reads %v", merge.srcs)
	}
	if p.output != merge.dst {
		t.Errorf("the output is %v, want %v", p.output, merge.dst)
	}
}

// TestSkipsUnusedNodesAndInputs is skips_unused_nodes_and_inputs.
func TestSkipsUnusedNodesAndInputs(t *testing.T) {
	f := testFilter()
	f.Push(srgbNode(DefaultFlood()))
	f.Push(srgbNode(testOffset(), SourceGraphic))

	p := plan(&f, testIdentity, testBounds)
	for _, s := range p.steps {
		switch s.(type) {
		case stepFlood, stepAlpha:
			t.Errorf("the plan has %T", s)
		}
	}
}

// TestConvertsEachValueOnceBetweenSpaces is
// converts_each_value_once_between_spaces.
func TestConvertsEachValueOnceBetweenSpaces(t *testing.T) {
	f := testFilter()
	node := NewNode[struct{}](Merge{}, SourceGraphic, SourceGraphic)
	node.ColorInterpolation = ColorInterpolationLinearRGB
	merged := f.Push(node)
	f.Push(srgbNode(Merge{}, merged, SourceGraphic))

	// `SourceGraphic` is converted once for both reads and read as it is in sRGB, and the
	// sRGB result needs no final conversion.
	p := plan(&f, testIdentity, testBounds)
	var conversions [][2]colorSpace
	for _, s := range p.steps {
		if c, ok := s.(stepConvert); ok {
			conversions = append(conversions, [2]colorSpace{c.from, c.to})
		}
	}

	want := [][2]colorSpace{{colorSpaceSRGB, colorSpaceLinearRGB}, {colorSpaceLinearRGB, colorSpaceSRGB}}
	if !slices.Equal(conversions, want) {
		t.Errorf("conversions %v, want %v", conversions, want)
	}
}

// TestOffsetTileAndFloodKeepTheirSpace is
// offset_tile_and_flood_keep_their_space.
func TestOffsetTileAndFloodKeepTheirSpace(t *testing.T) {
	inputs := [][]Input{{SourceGraphic}, {SourceGraphic}, {}}
	primitives := []Primitive{testOffset(), Tile{}, DefaultFlood()}

	for i, primitive := range primitives {
		f := testFilter()
		f.Push(NewNode[struct{}](primitive, inputs[i]...))

		p := plan(&f, testIdentity, testBounds)
		for _, s := range p.steps {
			if _, ok := s.(stepConvert); ok {
				t.Errorf("%T converts", primitive)
			}
		}
	}
}

// TestTransparentResultsAreEmpty is transparent_results_are_empty.
func TestTransparentResultsAreEmpty(t *testing.T) {
	emptyRegion := NewFilter[struct{}](NewRect(0, 0, 0, 100))
	emptyRegion.Push(srgbNode(testOffset(), SourceGraphic))

	chain := testFilter()
	chain.Push(srgbNode(testOffset(), SourceGraphic))

	empty := testFilter()
	for i, c := range []struct {
		filter    *Filter[struct{}]
		transform Transform
	}{
		{&empty, testIdentity},
		{&emptyRegion, testIdentity},
		{&chain, NewTransform(0, 1, 0, 0)},
	} {
		p := plan(c.filter, c.transform, testBounds)
		if !p.rects[p.output].IsEmpty() {
			t.Errorf("case %d: the output is %v", i, p.rects[p.output])
		}
	}
}

func testFilter() Filter[struct{}] {
	return NewFilter[struct{}](NewRect(0, 0, 100, 100))
}

func testOffset() Primitive {
	return Offset{Dx: 1, Dy: 1}
}

func srgbNode(primitive Primitive, inputs ...Input) Node[struct{}] {
	node := NewNode[struct{}](primitive, inputs...)
	node.ColorInterpolation = ColorInterpolationSRGB
	return node
}

// single returns the one step of the type S of p.
func single[S step](t *testing.T, p *planSteps) S {
	t.Helper()
	var found []S
	for _, s := range p.steps {
		if v, ok := s.(S); ok {
			found = append(found, v)
		}
	}
	if len(found) != 1 {
		t.Fatalf("the plan has %d steps of the type %T", len(found), *new(S))
	}
	return found[0]
}
