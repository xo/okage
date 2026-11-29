// Copyright 2026 the filtra Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package filter

import (
	"errors"
	"slices"
	"strconv"
	"testing"
)

// This file ports the tests of filtra_types src/filter.rs, without the
// tests of serde.

// TestMapsImagesAndKeepsTheRest is maps_images_and_keeps_the_rest.
func TestMapsImagesAndKeepsTheRest(t *testing.T) {
	f := NewFilter[int](NewRect(0, 0, 100, 100))
	image := f.Push(NewNode[int](Image[int]{Content: 1}))
	offset := Offset{Dx: 5, Dy: 5}
	f.Push(NewNode[int](offset, image))
	f.Push(NewNode[int](Image[int]{Content: 2}))

	mapped, err := FilterTryMapImages(f, func(id int) (string, error) {
		return strconv.Itoa(id), nil
	})
	if err != nil {
		t.Fatal(err)
	}

	nodes := mapped.Nodes()
	want := []Primitive{Image[string]{Content: "1"}, offset, Image[string]{Content: "2"}}
	for i, node := range nodes {
		if node.Primitive != want[i] {
			t.Errorf("node %d is %v, want %v", i, node.Primitive, want[i])
		}
	}
	if !slices.Equal(nodes[1].Inputs, []Input{ResultInput(0)}) {
		t.Errorf("inputs %v", nodes[1].Inputs)
	}
}

// TestMappingImagesStopsAtTheFirstError is
// mapping_images_stops_at_the_first_error.
func TestMappingImagesStopsAtTheFirstError(t *testing.T) {
	f := NewFilter[int](NewRect(0, 0, 100, 100))
	f.Push(NewNode[int](Image[int]{Content: 1}))
	f.Push(NewNode[int](Image[int]{Content: 2}))
	f.Push(NewNode[int](Image[int]{Content: 3}))
	var visited []int
	errTwo := errors.New("2")

	_, err := FilterTryMapImages(FilterAsRef(&f), func(id *int) (int, error) {
		visited = append(visited, *id)
		if *id == 2 {
			return 0, errTwo
		}
		return *id, nil
	})

	if !errors.Is(err, errTwo) {
		t.Errorf("error %v", err)
	}
	if !slices.Equal(visited, []int{1, 2}) {
		t.Errorf("visited %v", visited)
	}
}

// TestPushRedirectsReferencesToLaterNodes checks the redirection of Push,
// which the test deserializing_redirects_references_to_later_nodes of serde
// checks in filtra.
func TestPushRedirectsReferencesToLaterNodes(t *testing.T) {
	f := NewFilter[struct{}](NewRect(0, 0, 100, 100))
	f.Push(NewNode[struct{}](Offset{Dx: 5, Dy: 5}, ResultInput(2)))
	f.Push(NewNode[struct{}](Merge{}, ResultInput(7), SourceGraphic))

	if got := f.Nodes()[0].Inputs; !slices.Equal(got, []Input{SourceGraphic}) {
		t.Errorf("inputs of node 0 %v", got)
	}
	if got := f.Nodes()[1].Inputs; !slices.Equal(got, []Input{ResultInput(0), SourceGraphic}) {
		t.Errorf("inputs of node 1 %v", got)
	}
}
