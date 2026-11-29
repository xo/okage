// Copyright 2018 the Resvg Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package svg

import (
	"github.com/xo/okage/filter"
	"github.com/xo/okage/path"
)

// This file ports usvg src/tree/filter.rs, the module filter of usvg, which
// holds the SVG filter types.
//
// Port: the module filter becomes a part of the package svg (D29). Upstream
// takes the filter graph from the crate filtra_types, and svg takes it from
// the package filter, the port of filtra (D108).

// Filter is filter::Filter in usvg src/tree/filter.rs. It is a filter
// element.
//
// `filter` element in the SVG. It dereferences to its region and primitives in user space.
//
// Port: the impl Deref<Target = filtra_types::Filter<Group>> becomes an
// embedded filter.Filter. The content of a node of feImage is a *Group,
// where upstream holds a Group, so that the nodes share the group with the
// renderer.
type Filter struct {
	filter.Filter[*Group]

	id nonEmptyString
}

// ID is filter::Filter::id in usvg src/tree/filter.rs. It returns the
// element's ID.
//
// Taken from the SVG itself.
// Used only during SVG writing. `resvg` doesn't rely on this property.
func (f *Filter) ID() string {
	return f.id.get()
}

// Rect is filter::Filter::rect in usvg src/tree/filter.rs. It returns the
// filter region.
//
// `x`, `y`, `width` and `height` in the SVG.
func (f *Filter) Rect() NonZeroRect {
	region := f.Region
	return mustNonZeroRect(path.NonZeroRectFromXYWH(region.X, region.Y, region.Width, region.Height))
}
