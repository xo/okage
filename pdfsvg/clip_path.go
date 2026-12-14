// Copyright 2024 The krilla Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package pdfsvg

import (
	"github.com/xo/okage/path"
	"github.com/xo/okage/pdf"
	"github.com/xo/okage/svg"
)

// This file ports krilla-svg src/clip_path.rs.

// renderClipPath is render in krilla-svg src/clip_path.rs. It takes the
// suffix of its module, because other modules have a function of the same
// name (D10). It returns the number of pushes onto the surface, which the
// caller pops.
func renderClipPath(clipPath *svg.ClipPath, surface *pdf.Surface, pc *processContext) int {
	popCount := 0
	if inner, ok := clipPath.ClipPath(); ok {
		popCount = renderClipPath(inner, surface, pc)
	}

	if p, rule, ok := asSinglePath(clipPath); ok {
		surface.PushClipPath(p, rule)
	} else {
		mask := renderClipPathMask(clipPath, surface, pc)
		surface.PushMask(mask)
	}

	return popCount + 1
}

// shapeKind is the variant of the enum Shape in krilla-svg
// src/clip_path.rs.
type shapeKind int

// The variants of the enum Shape.
const (
	shapeEmpty shapeKind = iota
	shapeSingle
	shapeComplex
)

// shape is Shape in krilla-svg src/clip_path.rs. path and transform are the
// fields of Shape::Single.
type shape struct {
	kind      shapeKind
	path      *svg.Path
	transform path.Transform
}

// union is Shape::union in krilla-svg src/clip_path.rs.
func (s shape) union(other shape) shape {
	switch {
	case s.kind == shapeEmpty:
		return other
	case other.kind == shapeEmpty:
		return s
	}
	return shape{kind: shapeComplex}
}

// asSinglePath is as_single_path in krilla-svg src/clip_path.rs. It returns
// false where upstream returns None.
func asSinglePath(clipPath *svg.ClipPath) (*path.Path, pdf.FillRule, bool) {
	s := findShape(clipPath.Root(), clipPath.Transform())
	switch s.kind {
	case shapeEmpty:
		return emptyPath(), pdf.FillRuleNonZero, true
	case shapeSingle:
		fill, ok := s.path.Fill()
		if !ok {
			return nil, 0, false
		}
		rule := convertFillRule(fill.Rule())
		p := pathToKrilla(s.path)
		if p == nil {
			return emptyPath(), rule, true
		}
		p, ok = p.Transform(s.transform)
		if !ok {
			p = emptyPath()
		}
		return p, rule, true
	}
	return nil, 0, false
}

// findShape is find_shape in krilla-svg src/clip_path.rs.
func findShape(group *svg.Group, transform path.Transform) shape {
	s := shape{kind: shapeEmpty}

	for _, child := range group.Children() {
		var childShape shape
		switch n := child.(type) {
		case *svg.Path:
			if _, hasFill := n.Fill(); n.IsVisible() && hasFill {
				childShape = shape{kind: shapeSingle, path: n, transform: transform}
			} else {
				childShape = shape{kind: shapeEmpty}
			}
		case *svg.Group:
			_, hasClipPath := n.ClipPath()
			_, hasMask := n.Mask()
			if hasClipPath || hasMask || len(n.Filters()) != 0 {
				childShape = shape{kind: shapeComplex}
			} else {
				childShape = findShape(n, transform.PreConcat(n.Transform()))
			}
		case *svg.Text:
			// Flattened is nil only for a Text that is not part of a tree.
			if flattened := n.Flattened(); flattened != nil {
				childShape = findShape(flattened, transform.PreConcat(flattened.Transform()))
			} else {
				childShape = shape{kind: shapeEmpty}
			}
		default:
			// An image.
			childShape = shape{kind: shapeEmpty}
		}

		s = s.union(childShape)
	}

	return s
}

// emptyPath is empty_path in krilla-svg src/clip_path.rs.
func emptyPath() *path.Path {
	builder := path.NewPathBuilder()
	builder.MoveTo(0.0, 0.0)
	builder.LineTo(0.0, 0.0)
	p, _ := builder.Finish()
	return p
}

// renderClipPathMask is render_mask in krilla-svg src/clip_path.rs. It takes
// the suffix of its module, because mask.go has a function of the same name
// (D10).
//
// okage: the root of the clip path is drawn with renderRoot, where upstream
// calls render of group.rs, because it is the root of its blending (D62).
func renderClipPathMask(clipPath *svg.ClipPath, surface *pdf.Surface, pc *processContext) *pdf.Mask {
	streamBuilder := surface.StreamBuilder()
	subSurface := streamBuilder.Surface()

	subSurface.PushTransform(clipPath.Transform())
	renderRoot(clipPath.Root(), subSurface, pc)
	subSurface.Pop()

	subSurface.Finish()
	return pdf.NewMask(streamBuilder.Finish(), pdf.MaskTypeAlpha)
}
