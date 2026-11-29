// Copyright 2018 the Resvg Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package svg

import (
	"github.com/xo/okage"
	"github.com/xo/okage/filter"
	"github.com/xo/okage/path"
)

// This file ports resvg src/filter.rs.
//
// Port: upstream calls filtra::apply of the crate filtra, and svg calls
// filter.Apply, the port of filtra (D108). The function apply of upstream
// collides with the function apply of other modules, so it takes the name of
// its module, applyFilter (D10). The functions take the options of Render,
// for the logger of D20.

// applyFilter is apply in resvg src/filter.rs.
func applyFilter(
	flt *Filter,
	ts Transform,
	source *okage.Pixmap,
	opt *options,
) {
	sx, sy := ts.GetScale()
	transform := filter.NewTransform(sx, sy, ts.TX, ts.TY)

	width, height := source.Width(), source.Height()
	pixmap := filter.NewPixmapMut(source.DataMut(), width, height)
	pool := filter.NewBufferPool(0)
	filter.Apply(
		&flt.Filter,
		pixmap,
		pool,
		transform,
		func(root *Group, subregion filter.Rect, rect filter.IntRect, data []byte) {
			renderImageFilter(root, subregion, transform, rect, data, opt)
		},
	)
}

// renderImageFilter is render_image in resvg src/filter.rs. It takes the
// name of its module, because resvg src/image.rs has a function of the
// same name (D10).
func renderImageFilter(
	root *Group,
	subregion filter.Rect,
	transform filter.Transform,
	rect filter.IntRect,
	data []byte,
	opt *options,
) {
	width, height := rect.Width(), rect.Height()
	target, ok := okage.PixmapMutFromBytes(data, width, height, okage.WithLogger(opt.logger))
	if !ok {
		return
	}

	// usvg places the content relative to the top-left corner of the subregion.
	ts := path.TransformFromRow(
		transform.Sx,
		0.0,
		0.0,
		transform.Sy,
		float32(subregion.X*transform.Sx)+transform.Tx-float32(rect.X0),
		float32(subregion.Y*transform.Sy)+transform.Ty-float32(rect.Y0),
	)
	bbox, ok := path.IntRectFromXYWH(0, 0, width, height)
	if !ok {
		panic("svg: called Option::unwrap() on a None value")
	}
	ctx := &context{
		maxBBox:    bbox,
		neededBBox: bbox,
		opt:        opt,
	}

	renderNodes(root, ctx, ts, &target)
}
