// Copyright 2026 the filtra Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package filter

// This file ports filtra_types src/filter.rs, without the parts for serde.

// Filter is Filter<I> in filtra_types src/filter.rs. It is a filter element:
// its region and its primitives, with I the content of the nodes of
// feImage. A Filter made with NewFilter or a literal with a region is ready
// to use, and Push adds its nodes.
type Filter[I any] struct {
	// Region is the filter region in user space.
	Region Rect

	nodes []Node[I]
}

// NewFilter is Filter::new in filtra_types src/filter.rs. It creates a
// filter with the given region and no primitives.
func NewFilter[I any](region Rect) Filter[I] {
	return Filter[I]{Region: region}
}

// Push is Filter::push in filtra_types src/filter.rs. It appends a node and
// returns the input that refers to its result.
func (f *Filter[I]) Push(node Node[I]) Input {
	count := len(f.nodes)
	inputs := make([]Input, len(node.Inputs))
	copy(inputs, node.Inputs)
	for i, input := range inputs {
		// A reference to a node that doesn't exist yet acts like a missing `in` (§9.2).
		if input.Kind == InputResult && input.Index >= count {
			if count == 0 {
				inputs[i] = SourceGraphic
			} else {
				inputs[i] = ResultInput(count - 1)
			}
		}
	}
	node.Inputs = inputs
	f.nodes = append(f.nodes, node)
	return ResultInput(count)
}

// Nodes is Filter::nodes in filtra_types src/filter.rs. It returns the
// nodes in document order. The caller must not change the slice.
func (f *Filter[I]) Nodes() []Node[I] {
	return f.nodes
}

// FilterAsRef is Filter::as_ref in filtra_types src/filter.rs. It converts
// from a Filter[I] to a Filter[*I].
func FilterAsRef[I any](f *Filter[I]) Filter[*I] {
	nodes := make([]Node[*I], len(f.nodes))
	for i := range f.nodes {
		node := &f.nodes[i]
		nodes[i] = Node[*I]{
			Primitive:          PrimitiveAsRef[I](node.Primitive),
			Inputs:             append([]Input(nil), node.Inputs...),
			Subregion:          node.Subregion,
			ColorInterpolation: node.ColorInterpolation,
		}
	}
	return Filter[*I]{Region: f.Region, nodes: nodes}
}

// FilterTryMapImages is Filter::try_map_images in filtra_types
// src/filter.rs. It returns the filter with the content of each feImage
// mapped by fn. It stops at the first error of fn and returns it.
func FilterTryMapImages[I, J any](f Filter[I], fn func(I) (J, error)) (Filter[J], error) {
	nodes := make([]Node[J], 0, len(f.nodes))
	for _, node := range f.nodes {
		primitive, err := PrimitiveTryMapImage(node.Primitive, fn)
		if err != nil {
			return Filter[J]{}, err
		}
		nodes = append(nodes, Node[J]{
			Primitive:          primitive,
			Inputs:             node.Inputs,
			Subregion:          node.Subregion,
			ColorInterpolation: node.ColorInterpolation,
		})
	}
	return Filter[J]{Region: f.Region, nodes: nodes}, nil
}

// Subregions is Filter::subregions in filtra_types src/filter.rs. It
// returns the filter primitive subregion of each node, with the missing
// attributes filled in (§9.4).
func (f *Filter[I]) Subregions() []Rect {
	subregions := make([]Rect, 0, len(f.nodes))

	for _, node := range f.nodes {
		// Missing attributes default to the union of the input subregions, or to the filter
		// region for nodes without inputs, with a standard input, and for `feTile`.
		_, usesRegion := node.Primitive.(Tile)
		for _, input := range node.Inputs {
			if input.Kind == InputSourceGraphic || input.Kind == InputSourceAlpha {
				usesRegion = true
			}
		}

		def, found := Rect{}, false
		for _, input := range node.Inputs {
			if input.Kind != InputResult {
				continue
			}
			if found {
				def = def.union(subregions[input.Index])
			} else {
				def, found = subregions[input.Index], true
			}
		}
		if !found || usesRegion {
			def = f.Region
		}

		subregions = append(subregions, node.Subregion.resolve(def))
	}

	return subregions
}

// FilterFromFunctions is Filter::from_functions in filtra_types
// src/filter.rs. It returns the filter that is the same as a list of filter
// functions applied to content within bounds.
func FilterFromFunctions[I any](functions []FilterFunction, bounds Rect) Filter[I] {
	filter := NewFilter[I](bounds)
	input := SourceGraphic
	for _, function := range functions {
		filter.Region = function.extend(filter.Region)
		node := NewNode[I](function.toPrimitive(), input)
		node.ColorInterpolation = ColorInterpolationSRGB
		input = filter.Push(node)
	}
	return filter
}

// Node is Node<I> in filtra_types src/filter.rs. It is a filter primitive
// with its inputs and the attributes that all primitives have.
type Node[I any] struct {
	// Primitive is the primitive.
	Primitive Primitive
	// Inputs are the inputs in the order that the primitive takes them (in,
	// in2 or the merge nodes).
	Inputs []Input
	// Subregion is the filter primitive subregion.
	Subregion Subregion
	// ColorInterpolation is the property color-interpolation-filters.
	ColorInterpolation ColorInterpolation
}

// NewNode is Node::new in filtra_types src/filter.rs. It creates a node
// without the attributes of a subregion and with the initial color
// interpolation, ColorInterpolationLinearRGB.
func NewNode[I any](primitive Primitive, inputs ...Input) Node[I] {
	return Node[I]{
		Primitive:          primitive,
		Inputs:             append([]Input(nil), inputs...),
		ColorInterpolation: ColorInterpolationLinearRGB,
	}
}

// Input is Input in filtra_types src/filter.rs: an input of a filter
// primitive. The zero value is SourceGraphic.
type Input struct {
	// Kind is the kind of the input.
	Kind InputKind
	// Index is the index of the node of an input of the kind InputResult.
	Index int
}

// InputKind is the kind of an Input.
type InputKind uint8

// The kinds of an Input.
const (
	// InputSourceGraphic is the filtered element.
	InputSourceGraphic InputKind = iota
	// InputSourceAlpha is the alpha channel of the filtered element, with
	// black color.
	InputSourceAlpha
	// InputResult is the result of an earlier node of the same filter, by
	// index.
	InputResult
)

// The inputs that hold no index.
var (
	// SourceGraphic is Input::SourceGraphic, the filtered element.
	SourceGraphic = Input{Kind: InputSourceGraphic}
	// SourceAlpha is Input::SourceAlpha, the alpha channel of the filtered
	// element, with black color.
	SourceAlpha = Input{Kind: InputSourceAlpha}
)

// ResultInput is Input::Result in filtra_types src/filter.rs: the result of
// the node at index.
func ResultInput(index int) Input {
	return Input{Kind: InputResult, Index: index}
}

// Subregion is Subregion in filtra_types src/filter.rs: the attributes x, y,
// width and height of a filter primitive in user space. An attribute that
// is not set takes its default.
type Subregion struct {
	// X is the attribute x.
	X Optional[float32]
	// Y is the attribute y.
	Y Optional[float32]
	// Width is the attribute width.
	Width Optional[float32]
	// Height is the attribute height.
	Height Optional[float32]
}

// resolve is Subregion::resolve in filtra_types src/filter.rs.
func (s Subregion) resolve(def Rect) Rect {
	return NewRect(s.X.Or(def.X), s.Y.Or(def.Y), s.Width.Or(def.Width), s.Height.Or(def.Height))
}

// SubregionFromRect is impl From<Rect> for Subregion in filtra_types
// src/filter.rs. It sets each attribute.
func SubregionFromRect(rect Rect) Subregion {
	return Subregion{X: Some(rect.X), Y: Some(rect.Y), Width: Some(rect.Width), Height: Some(rect.Height)}
}

// Rect is Rect in filtra_types src/filter.rs: a rectangle in user space.
type Rect struct {
	// X is the left edge.
	X float32
	// Y is the top edge.
	Y float32
	// Width is the width.
	Width float32
	// Height is the height.
	Height float32
}

// NewRect is Rect::new in filtra_types src/filter.rs. It creates a
// rectangle from its position and size.
func NewRect(x, y, width, height float32) Rect {
	return Rect{X: x, Y: y, Width: width, Height: height}
}

// RectFromLTRB is Rect::from_ltrb in filtra_types src/filter.rs. It creates
// a rectangle from its left, top, right and bottom edges.
func RectFromLTRB(left, top, right, bottom float32) Rect {
	return NewRect(left, top, right-left, bottom-top)
}

// outset is Rect::outset in filtra_types src/filter.rs.
func (r Rect) outset(amount float32) Rect {
	return NewRect(r.X-amount, r.Y-amount, r.Width+2*amount, r.Height+2*amount)
}

// union is Rect::union in filtra_types src/filter.rs.
func (r Rect) union(other Rect) Rect {
	x0 := fmin32(r.X, other.X)
	y0 := fmin32(r.Y, other.Y)
	x1 := fmax32(r.X+r.Width, other.X+other.Width)
	y1 := fmax32(r.Y+r.Height, other.Y+other.Height)
	return RectFromLTRB(x0, y0, x1, y1)
}
