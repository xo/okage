// Copyright 2026 the filtra Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package filter

import (
	"math"
	"slices"

	"github.com/xo/okage/internal/crmath"
	"github.com/xo/okage/internal/wide"
)

// This file ports filtra src/plan/planner.rs.

// plan is plan in filtra src/plan/planner.rs. It plans f for a source image
// that covers bounds.
func plan[I any](f *Filter[I], transform Transform, bounds IntRect) planSteps {
	p := newPlanner(f, transform, bounds)
	output := p.planOutput()

	return planSteps{steps: p.steps, rects: p.rects, output: output}
}

// planner is Planner in filtra src/plan/planner.rs.
type planner[I any] struct {
	nodes     []Node[I]
	transform Transform
	// region is the filter region, clipped to the source.
	region     IntRect
	subregions []Rect
	// outputs holds the outputs of the nodes, followed by SourceGraphic and
	// SourceAlpha.
	outputs []Optional[planOutput]
	steps   []step
	rects   []IntRect
}

// planOutput is Output in filtra src/plan/planner.rs. It takes the prefix
// plan, because the name output is the name of many variables (D10).
type planOutput struct {
	// image is the result in space.
	image imageID
	space colorSpace
	// converted is the result in the other color space, if a step needs it.
	converted Optional[imageID]
	// subregion is the subregion, not clipped to the filter region.
	subregion IntRect
}

// newPlanner is Planner::new in filtra src/plan/planner.rs.
func newPlanner[I any](f *Filter[I], transform Transform, bounds IntRect) *planner[I] {
	nodes := f.Nodes()
	return &planner[I]{
		nodes:      nodes,
		transform:  transform,
		region:     transform.coveredPixels(f.Region).Intersect(bounds),
		subregions: f.Subregions(),
		outputs:    make([]Optional[planOutput], len(nodes)+2),
	}
}

// planOutput is Planner::plan_output in filtra src/plan/planner.rs.
func (p *planner[I]) planOutput() imageID {
	if len(p.nodes) == 0 {
		// A filter without primitives makes the element transparent.
		dst := p.image(IntRect{})
		p.steps = append(p.steps, stepFlood{dst: dst})

		return dst
	}
	last := len(p.nodes) - 1

	needed := make([]bool, len(p.nodes))
	needed[last] = true

	for index, node := range slices.Backward(p.nodes) {
		if needed[index] {
			for _, input := range node.Inputs {
				if input.Kind == InputResult {
					needed[input.Index] = true
				}
			}
		}
	}

	for index := range p.nodes {
		if needed[index] {
			p.planNode(index)
		}
	}

	return p.convert(last, colorSpaceSRGB)
}

// planNode is Planner::plan_node in filtra src/plan/planner.rs.
func (p *planner[I]) planNode(index int) {
	node := &p.nodes[index]
	subregion := p.transform.coveredPixels(p.subregions[index])
	slots := make([]int, len(node.Inputs))
	for i, input := range node.Inputs {
		slots[i] = p.planInput(input)
	}
	var first Optional[planOutput]
	if len(slots) > 0 {
		first = Some(p.outputs[slots[0]].Value)
	}

	interpolation := colorSpaceSRGB
	if node.ColorInterpolation == ColorInterpolationLinearRGB {
		interpolation = colorSpaceLinearRGB
	}
	// `feOffset`, `feTile` and `feDisplacementMap` move pixels without changing them, so their
	// result stays in the color space of their input (§10). Only the displacement map is read
	// in the primitive's color space (§9.11).
	space := interpolation
	mapIndex := -1
	alphaOnly := false
	switch node.Primitive.(type) {
	case Image[I], Flood:
		space = colorSpaceSRGB
	case Offset, Tile:
		if first.Valid {
			space = first.Value.space
		}
	case DisplacementMap:
		if first.Valid {
			space = first.Value.space
		}
		mapIndex = 1
	case DiffuseLighting, SpecularLighting:
		// Lighting only reads alpha (§9.10, §9.19), which no color space changes.
		alphaOnly = true
	}

	inputs := make([]imageID, len(slots))
	for i, slot := range slots {
		if alphaOnly {
			inputs[i] = p.outputs[slot].Value.image
		} else {
			s := space
			if i == mapIndex {
				s = interpolation
			}
			inputs[i] = p.convert(slot, s)
		}
	}
	dst := p.image(subregion.Intersect(p.region))
	var st step
	switch prim := node.Primitive.(type) {
	case Flood:
		if len(inputs) == 0 {
			st = stepFlood{dst: dst, color: premultipliedRGBA8(prim.Color.WithOpacity(prim.Opacity))}
		}
	case Image[I]:
		if len(inputs) == 0 {
			st = stepImage{dst: dst, node: index}
		}
	case Offset:
		if len(inputs) == 1 {
			o := p.offset(prim.Dx, prim.Dy)
			st = stepOffset{src: inputs[0], dst: dst, dx: o[0], dy: o[1]}
		}
	case Tile:
		if len(inputs) == 1 {
			st = stepTile{src: inputs[0], cell: first.Value.subregion, dst: dst}
		}
	case Merge:
		st = stepMerge{srcs: append([]imageID(nil), inputs...), dst: dst}
	case Composite:
		if len(inputs) == 2 {
			st = stepComposite{src: inputs[0], backdrop: inputs[1], operator: prim.Operator, dst: dst}
		}
	case Blend:
		if len(inputs) == 2 {
			st = stepBlend{src: inputs[0], backdrop: inputs[1], mode: prim.Mode, composite: !prim.NoComposite, dst: dst}
		}
	case Morphology:
		if len(inputs) == 1 {
			// A radius that isn't positive disables the primitive, which passes its input on
			// (§9.17). This includes a zero in only one of the two radii, which browsers instead
			// treat as a window of one pixel along that axis.
			if !(prim.RadiusX > 0 && prim.RadiusY > 0) {
				st = stepOffset{src: inputs[0], dst: dst}
			} else {
				st = stepMorphology{
					src:      inputs[0],
					dst:      dst,
					operator: prim.Operator,
					rx:       wide.TruncU32(round32(prim.RadiusX * abs32(p.transform.Sx))),
					ry:       wide.TruncU32(round32(prim.RadiusY * abs32(p.transform.Sy))),
				}
			}
		}
	case Turbulence:
		if len(inputs) == 0 {
			// Negative values are unsupported (§9.21), and an unsupported value invalidates the
			// whole attribute ("Partial implementations"), which then takes its initial value.
			var frequency [2]float32
			if x, y := prim.BaseFrequencyX, prim.BaseFrequencyY; x >= 0 && y >= 0 {
				frequency = [2]float32{x / p.transform.Sx, y / p.transform.Sy}
			}
			octaves := uint32(1)
			if prim.NumOctaves >= 0 {
				octaves = uint32(prim.NumOctaves)
			}
			var tile Optional[IntRect]
			if prim.StitchTiles {
				tile = Some(subregion)
			}
			st = stepTurbulence{dst: dst, turbulence: turbulenceCore{
				baseFrequency: frequency,
				octaves:       octaves,
				seed:          wide.TruncI64(prim.Seed),
				stitchTile:    tile,
				fractalNoise:  prim.Kind == TurbulenceTypeFractalNoise,
				origin:        [2]float32{p.transform.Tx, p.transform.Ty},
			}}
		}
	case DisplacementMap:
		if len(inputs) == 2 {
			st = stepDisplacementMap{
				src:      inputs[0],
				mapImage: inputs[1],
				dst:      dst,
				scale:    [2]float32{prim.Scale * p.transform.Sx, prim.Scale * p.transform.Sy},
				channels: [2]ColorChannel{prim.XChannel, prim.YChannel},
			}
		}
	case ColorMatrix:
		if len(inputs) == 1 {
			st = stepColorMatrix{src: inputs[0], dst: dst, matrix: matrix(prim)}
		}
	case ComponentTransfer:
		if len(inputs) == 1 {
			st = stepComponentTransfer{src: inputs[0], dst: dst, functions: [4][][2]float32{
				regions(&prim.Red),
				regions(&prim.Green),
				regions(&prim.Blue),
				regions(&prim.Alpha),
			}}
		}
	case GaussianBlur:
		if len(inputs) == 1 {
			st = stepGaussianBlur{src: inputs[0], dst: dst, stdDev: stdDev([2]float32{prim.StdDevX, prim.StdDevY}, p.transform)}
		}
	case DiffuseLighting:
		// TODO: `kernelUnitLength`, which is deprecated (§9.10, §9.19).
		if len(inputs) == 1 {
			st = stepLighting{src: inputs[0], dst: dst, lighting: lightingCore{
				reflection:   reflection{constant: prim.DiffuseConstant},
				surfaceScale: prim.SurfaceScale,
				light:        light(prim.LightSource),
				color:        colorIn(prim.LightingColor, space),
				scale:        [2]float32{p.transform.Sx, p.transform.Sy},
				origin:       [2]float32{p.transform.Tx, p.transform.Ty},
			}}
		}
	case SpecularLighting:
		if len(inputs) == 1 {
			st = stepLighting{src: inputs[0], dst: dst, lighting: lightingCore{
				reflection:   reflection{specular: true, constant: prim.SpecularConstant, exponent: prim.SpecularExponent},
				surfaceScale: prim.SurfaceScale,
				light:        light(prim.LightSource),
				color:        colorIn(prim.LightingColor, space),
				scale:        [2]float32{p.transform.Sx, p.transform.Sy},
				origin:       [2]float32{p.transform.Tx, p.transform.Ty},
			}}
		}
	case ConvolveMatrix:
		if len(inputs) == 1 {
			if c, ok := convolveMatrixFor(&prim, p.transform); ok {
				st = stepConvolveMatrix{src: inputs[0], dst: dst, convolution: c}
			} else {
				st = stepOffset{src: inputs[0], dst: dst}
			}
		}
	case DropShadow:
		if len(inputs) == 1 {
			src := inputs[0]
			o := p.offset(prim.Dx, prim.Dy)
			dx, dy := o[0], o[1]
			sourceRect := offsetSource(p.rects[dst], dx, dy).Intersect(p.region)
			blurred := p.image(sourceRect)
			colored := p.image(sourceRect)
			shifted := p.image(p.rects[dst])
			color := prim.Color.WithOpacity(prim.Opacity)
			rgb := colorIn(color, space)
			m := [20]float32{
				0, 0, 0, 0, rgb[0],
				0, 0, 0, 0, rgb[1],
				0, 0, 0, 0, rgb[2],
				0, 0, 0, color.A, 0,
			}

			p.steps = append(p.steps,
				stepGaussianBlur{src: src, dst: blurred, stdDev: stdDev([2]float32{prim.StdDevX, prim.StdDevY}, p.transform)},
				stepColorMatrix{src: blurred, dst: colored, matrix: m},
				stepOffset{src: colored, dst: shifted, dx: dx, dy: dy},
			)

			st = stepMerge{srcs: []imageID{shifted, src}, dst: dst}
		}
	}
	if st == nil {
		// A node with the wrong number of inputs for its primitive, or with a primitive whose
		// feature is disabled, is transparent.
		st = stepFlood{dst: dst}
	}

	p.steps = append(p.steps, st)
	p.outputs[index] = Some(planOutput{image: dst, space: space, subregion: subregion})
}

// planInput is Planner::plan_input in filtra src/plan/planner.rs.
func (p *planner[I]) planInput(input Input) int {
	var slot int
	switch input.Kind {
	case InputResult:
		return input.Index
	case InputSourceGraphic:
		slot = len(p.nodes)
	default:
		slot = len(p.nodes) + 1
	}

	if !p.outputs[slot].Valid {
		dst := p.image(p.region)

		if input.Kind == InputSourceAlpha {
			source := p.planInput(SourceGraphic)
			src := p.outputs[source].Value.image
			p.steps = append(p.steps, stepAlpha{src: src, dst: dst})
		}

		p.outputs[slot] = Some(planOutput{image: dst, space: colorSpaceSRGB, subregion: p.region})
	}

	return slot
}

// convert is Planner::convert in filtra src/plan/planner.rs.
func (p *planner[I]) convert(slot int, space colorSpace) imageID {
	output := p.outputs[slot].Value

	if output.space == space {
		return output.image
	}

	if output.converted.Valid {
		return output.converted.Value
	}

	dst := p.image(p.rects[output.image])
	p.steps = append(p.steps, stepConvert{src: output.image, dst: dst, from: output.space, to: space})
	p.outputs[slot].Value.converted = Some(dst)

	return dst
}

// offset is Planner::offset in filtra src/plan/planner.rs.
func (p *planner[I]) offset(dx, dy float32) [2]int64 {
	return [2]int64{
		wide.TruncI64(round32(dx * p.transform.Sx)),
		wide.TruncI64(round32(dy * p.transform.Sy)),
	}
}

// image is Planner::image in filtra src/plan/planner.rs.
func (p *planner[I]) image(rect IntRect) imageID {
	p.rects = append(p.rects, rect)

	return imageID(len(p.rects) - 1)
}

// coveredPixels is Transform::covered_pixels in filtra src/plan/planner.rs.
func (t Transform) coveredPixels(rect Rect) IntRect {
	sx, sy, tx, ty := t.Sx, t.Sy, t.Tx, t.Ty

	if !(rect.Width > 0 && rect.Height > 0 && abs32(sx) > 0 && abs32(sy) > 0) {
		return IntRect{}
	}

	x0, x1 := float32(rect.X*sx)+tx, float32((rect.X+rect.Width)*sx)+tx
	y0, y1 := float32(rect.Y*sy)+ty, float32((rect.Y+rect.Height)*sy)+ty

	return NewIntRect(
		wide.TruncI32(floor32(fmin32(x0, x1))),
		wide.TruncI32(floor32(fmin32(y0, y1))),
		wide.TruncI32(ceil32(fmax32(x0, x1))),
		wide.TruncI32(ceil32(fmax32(y0, y1))),
	)
}

// matrix is matrix in filtra src/plan/planner.rs.
func matrix(m ColorMatrix) [20]float32 {
	switch m.Kind() {
	case ColorMatrixSaturate:
		s := m.Value()
		return [20]float32{
			0.213 + float32(0.787*s), 0.715 - float32(0.715*s), 0.072 - float32(0.072*s), 0, 0,
			0.213 - float32(0.213*s), 0.715 + float32(0.285*s), 0.072 - float32(0.072*s), 0, 0,
			0.213 - float32(0.213*s), 0.715 - float32(0.715*s), 0.072 + float32(0.928*s), 0, 0,
			0, 0, 0, 1, 0,
		}
	case ColorMatrixHueRotate:
		radians := toRadians32(m.Value())
		sin, cos := crmath.Sin32(radians), crmath.Cos32(radians)
		a := func(constant, cosFactor, sinFactor float32) float32 {
			return constant + float32(cos*cosFactor) + float32(sin*sinFactor)
		}

		return [20]float32{
			a(0.213, 0.787, -0.213), a(0.715, -0.715, -0.715), a(0.072, -0.072, 0.928), 0, 0,
			a(0.213, -0.213, 0.143), a(0.715, 0.285, 0.140), a(0.072, -0.072, -0.283), 0, 0,
			a(0.213, -0.213, -0.787), a(0.715, -0.715, 0.715), a(0.072, 0.928, 0.072), 0, 0,
			0, 0, 0, 1, 0,
		}
	case ColorMatrixLuminanceToAlpha:
		return [20]float32{
			0, 0, 0, 0, 0,
			0, 0, 0, 0, 0,
			0, 0, 0, 0, 0,
			0.2126, 0.7152, 0.0722, 0, 0,
		}
	}
	return m.Values()
}

// stdDev is std_dev in filtra src/plan/planner.rs.
//
// TODO: `edgeMode` other than `none`.
func stdDev(v [2]float32, transform Transform) [2]float32 {
	// A negative value disables the blur like zero does (§9.14), which browsers apply per axis.
	return [2]float32{
		fmax32(v[0], 0) * abs32(transform.Sx),
		fmax32(v[1], 0) * abs32(transform.Sy),
	}
}

// offsetSource is offset_source in filtra src/plan/planner.rs.
func offsetSource(rect IntRect, dx, dy int64) IntRect {
	back := func(edge int32, delta int64) int32 {
		return int32(clampI64(saturatingSub64(int64(edge), delta), math.MinInt32, math.MaxInt32))
	}

	return NewIntRect(back(rect.X0, dx), back(rect.Y0, dy), back(rect.X1, dx), back(rect.Y1, dy))
}

// light is light in filtra src/plan/planner.rs.
func light(source LightSource) lightCore {
	switch l := source.(type) {
	case DistantLight:
		azimuth, elevation := toRadians32(l.Azimuth), toRadians32(l.Elevation)

		return lightCore{kind: lightDistant, direction: [3]float32{
			crmath.Cos32(azimuth) * crmath.Cos32(elevation),
			crmath.Sin32(azimuth) * crmath.Cos32(elevation),
			crmath.Sin32(elevation),
		}}
	case PointLight:
		return lightCore{kind: lightPoint, position: [3]float32{l.X, l.Y, l.Z}}
	case SpotLight:
		axis := [3]float32{l.PointsAtX - l.X, l.PointsAtY - l.Y, l.PointsAtZ - l.Z}
		sum := float32(math.Copysign(0, -1))
		for _, v := range axis {
			sum += float32(v * v)
		}
		length := sqrt32(sum)

		// A light pointing at itself has no direction and lights nothing.
		var direction [3]float32
		if length != 0 {
			direction = [3]float32{axis[0] / length, axis[1] / length, axis[2] / length}
		}
		var cone Optional[float32]
		if l.LimitingConeAngle.Valid {
			cone = Some(crmath.Cos32(toRadians32(l.LimitingConeAngle.Value)))
		}

		return lightCore{
			kind:      lightSpot,
			position:  [3]float32{l.X, l.Y, l.Z},
			direction: direction,
			exponent:  l.SpecularExponent,
			cone:      cone,
		}
	}
	// A nil light source lights nothing.
	return lightCore{kind: lightSpot}
}

// colorIn is color_in in filtra src/plan/planner.rs.
func colorIn(color Color, space colorSpace) [3]float32 {
	c := [3]float32{color.R, color.G, color.B}
	for i, v := range c {
		v = clamp32(v, 0, 1)
		if space == colorSpaceLinearRGB {
			v = srgbToLinearPlanner(v)
		}
		c[i] = v
	}
	return c
}

// premultipliedRGBA8 is premultiplied_rgba8 in filtra src/plan/planner.rs.
func premultipliedRGBA8(color Color) [4]byte {
	alpha := clamp32(color.A, 0, 1)
	toU8 := func(value float32) byte {
		return wide.TruncU8(float32(value*255) + 0.5)
	}

	return [4]byte{
		toU8(clamp32(color.R, 0, 1) * alpha),
		toU8(clamp32(color.G, 0, 1) * alpha),
		toU8(clamp32(color.B, 0, 1) * alpha),
		toU8(alpha),
	}
}

// srgbToLinearPlanner is srgb_to_linear in filtra src/plan/planner.rs. It
// takes the suffix of its module, because the kernel of color spaces has an
// srgb_to_linear too (D10).
func srgbToLinearPlanner(c float32) float32 {
	if c <= 0.04045 {
		return c / 12.92
	}
	return crmath.Pow32((c+0.055)/1.055, 2.4)
}

// convolveMatrixFor is convolve_matrix in filtra src/plan/planner.rs. It
// takes the suffix For, because the kernel convolve_matrix has its name
// (D10). The second result is false where Rust returns None.
//
// TODO: `kernelUnitLength`, which is deprecated (§9.9).
func convolveMatrixFor(c *ConvolveMatrix, transform Transform) (convolution, bool) {
	// An unsupported value invalidates its attribute ("Partial implementations"), which then
	// takes its initial value.
	size := [2]uint32{c.OrderX, c.OrderY}
	if size[0] == 0 || size[1] == 0 {
		size = [2]uint32{3, 3}
	}
	flipped := [2]bool{transform.Sx < 0, transform.Sy < 0}
	var target [2]uint32
	for axis, t := range [2]Optional[int32]{c.TargetX, c.TargetY} {
		n := size[axis]
		v := n / 2
		if t.Valid && t.Value >= 0 && uint32(t.Value) < n {
			v = uint32(t.Value)
		}
		if flipped[axis] {
			v = n - 1 - v
		}
		target[axis] = v
	}

	// A kernel matrix with the wrong number of entries makes the primitive a pass-through (§9.9).
	if uint64(len(c.Kernel)) != uint64(size[0])*uint64(size[1]) {
		return convolution{}, false
	}

	// `f64` keeps the sum of large weights finite.
	sum := math.Copysign(0, -1)
	for _, w := range c.Kernel {
		sum += float64(w)
	}
	var divisor float64
	switch d := c.Divisor; {
	case d.Valid && d.Value != 0 && !math.IsInf(float64(d.Value), 0) && d.Value == d.Value:
		divisor = float64(d.Value)
	case sum == 0:
		divisor = 1
	default:
		divisor = sum
	}
	// The kernel is rotated by 180° relative to the pixels it covers (§9.9), which a flip of the
	// pixels undoes along its axis.
	index := func(i, n int, flipped bool) int {
		if flipped {
			return i
		}
		return n - 1 - i
	}
	width, height := int(size[0]), int(size[1])
	weights := make([]float32, 0, width*height)
	for row := range height {
		r := index(row, height, flipped[1])
		for column := range width {
			col := index(column, width, flipped[0])
			weights = append(weights, float32(float64(c.Kernel[r*width+col])/divisor))
		}
	}

	return convolution{
		size:          size,
		weights:       weights,
		target:        target,
		bias:          c.Bias,
		edgeMode:      c.EdgeMode,
		preserveAlpha: c.PreserveAlpha,
	}, true
}

// regions is regions in filtra src/plan/planner.rs.
func regions(f *TransferFunction) [][2]float32 {
	switch f.kind {
	case TransferTableKind, TransferDiscreteKind:
		values := f.values
		switch {
		case len(values) == 0:
			return [][2]float32{{0, 1}}
		case f.kind == TransferTableKind && len(values) == 1:
			return [][2]float32{{values[0], values[0]}}
		case f.kind == TransferTableKind:
			out := make([][2]float32, len(values)-1)
			for i := range out {
				out[i] = [2]float32{values[i], values[i+1]}
			}
			return out
		}
		out := make([][2]float32, len(values))
		for i, v := range values {
			out[i] = [2]float32{v, v}
		}
		return out
	case TransferLinearKind:
		return [][2]float32{{f.intercept, f.slope + f.intercept}}
	case TransferGammaKind:
		gamma := func(i int) float32 {
			return float32(f.amplitude*crmath.Pow32(float32(i)/255, f.exponent)) + f.offset
		}
		out := make([][2]float32, 255)
		for i := range out {
			out[i] = [2]float32{gamma(i), gamma(i + 1)}
		}
		return out
	}
	return [][2]float32{{0, 1}}
}
