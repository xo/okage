// Copyright 2022 the Resvg Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package svg

import (
	"math"
	"slices"

	"github.com/xo/okage/filter"
	"github.com/xo/okage/internal/svgtypes"
	"github.com/xo/okage/path"
)

// This file ports usvg src/parser/filter.rs, a collection of SVG filters.
//
// Port: upstream builds the graphs of the crate filtra_types, and svg builds
// the graphs of the package filter, the port of filtra (D108). A Rust local
// variable or parameter named filter is flt in Go, because the name of the
// package is filter.

// fromValueColorInterpolationFilter is the impl FromValue for
// filtra_types::ColorInterpolation in usvg src/parser/filter.rs.
func fromValueColorInterpolationFilter(_ svgNode, _ AId, value string) (filter.ColorInterpolation, bool) {
	switch value {
	case "sRGB":
		return filter.ColorInterpolationSRGB, true
	case "linearRGB": //nolint:goconst // an SVG keyword, as upstream writes it
		return filter.ColorInterpolationLinearRGB, true
	}
	return 0, false
}

// convertFilter is convert in usvg src/parser/filter.rs.
//
// Port: upstream returns Result<Vec<Arc<Filter>>, ()>. Go returns false for
// the error, which carries no data. A nil objectBBox is None.
func convertFilter(
	node svgNode,
	state *converterState,
	objectBBox *NonZeroRect,
	cache *converterCache,
) ([]*Filter, bool) {
	value, ok := node.attributeStr(AIdFilter)
	if !ok {
		return nil, true
	}

	hasInvalidUrls := false
	var filters []*Filter

	for fn, err := range svgtypes.NewFilterValueListParser(value).All() {
		if err != nil {
			// Skip the whole attribute list on error.
			state.opt.warnf("Failed to parse a filter value cause %s. Skipping.", err)
			return nil, true
		}

		var function filter.FilterFunction
		switch fn.Kind {
		case svgtypes.FilterValueBlur:
			function = filter.BlurFunction(convertUserLength(fn.Length, node, AIdDx, state))
		case svgtypes.FilterValueDropShadow:
			color := fn.Color
			if !fn.HasColor {
				if c, ok := nodeFindAttribute(node, AIdColor, fromValueColor); ok {
					color = c
				} else {
					color = svgtypes.ColorBlack()
				}
			}
			function = filter.DropShadowFunction{
				Dx:     convertUserLength(fn.Dx, node, AIdDx, state),
				Dy:     convertUserLength(fn.Dy, node, AIdDy, state),
				StdDev: convertUserLength(fn.StdDev, node, AIdDx, state),
				Color:  convertColorFilter(color),
			}
		case svgtypes.FilterValueBrightness:
			function = filter.BrightnessFunction(float32(fn.Number))
		case svgtypes.FilterValueContrast:
			function = filter.ContrastFunction(float32(fn.Number))
		case svgtypes.FilterValueGrayscale:
			function = filter.GrayscaleFunction(float32(fn.Number))
		case svgtypes.FilterValueHueRotate:
			function = filter.HueRotateFunction(float32(fn.Angle.ToDegrees()))
		case svgtypes.FilterValueInvert:
			function = filter.InvertFunction(float32(fn.Number))
		case svgtypes.FilterValueOpacity:
			function = filter.OpacityFunction(float32(fn.Number))
		case svgtypes.FilterValueSepia:
			function = filter.SepiaFunction(float32(fn.Number))
		case svgtypes.FilterValueSaturate:
			function = filter.SaturateFunction(float32(fn.Number))
		case svgtypes.FilterValueURL:
			if link, ok := node.document().elementByID(fn.URL); ok {
				if f, ok := convertURL(link, state, objectBBox, cache); ok {
					if f != nil {
						filters = append(filters, f)
					}
				} else {
					hasInvalidUrls = true
				}
			} else {
				hasInvalidUrls = true
			}

			continue
		}

		if objectBBox == nil {
			state.opt.warnf(
				"Filter '%s' has an invalid region. Skipped.",
				node.elementID(),
			)
			continue
		}

		// Filter functions, unlike `filter` elements, do not have a filter region.
		// Instead of the one `from_functions` derives from the content, we currently use a fairly
		// large one. This is far from ideal, but good for now.
		// TODO: Should be fixed eventually.
		var region NonZeroRect
		switch function.(type) {
		case filter.DropShadowFunction, filter.BlurFunction:
			region = mustNonZeroRect(path.NonZeroRectFromXYWH(-0.5, -0.5, 2.0, 2.0))
		default:
			region = mustNonZeroRect(path.NonZeroRectFromXYWH(-0.1, -0.1, 1.2, 1.2))
		}
		rect := convertRectFilter(region.BBoxTransform(*objectBBox))

		flt := filter.FilterFromFunctions[*Group]([]filter.FilterFunction{function}, rect)
		flt.Region = rect

		filters = append(filters, &Filter{
			id:     cache.genFilterID(),
			Filter: flt,
		})
	}

	// If a `filter` attribute had urls pointing to a missing elements
	// and there are no valid filters at all - this is an error.
	//
	// Note that an invalid url is not an error in general.
	if len(filters) == 0 && hasInvalidUrls {
		return nil, false
	}

	return filters, true
}

// convertURL is convert_url in usvg src/parser/filter.rs.
//
// Port: upstream returns Result<Option<Arc<Filter>>, ()>. Go returns false
// for the error, and a nil filter for None.
func convertURL(
	node svgNode,
	state *converterState,
	objectBBox *NonZeroRect,
	cache *converterCache,
) (*Filter, bool) {
	units := convertUnits(node, AIdFilterUnits, unitsObjectBoundingBox)
	primitiveUnits := convertUnits(node, AIdPrimitiveUnits, unitsUserSpaceOnUse)

	// Check if this element was already converted.
	//
	// Only `userSpaceOnUse` clipPaths can be shared,
	// because `objectBoundingBox` one will be converted into user one
	// and will become node-specific.
	cacheable := units == unitsUserSpaceOnUse && primitiveUnits == unitsUserSpaceOnUse
	if cacheable {
		if flt, ok := cache.filters[node.elementID()]; ok {
			return flt, true
		}
	}

	rect, ok := path.NonZeroRectFromXYWH(
		resolveNumber(
			node,
			AIdX,
			units,
			state,
			svgtypes.NewLength(-10.0, svgtypes.LengthUnitPercent),
		),
		resolveNumber(
			node,
			AIdY,
			units,
			state,
			svgtypes.NewLength(-10.0, svgtypes.LengthUnitPercent),
		),
		resolveNumber(
			node,
			AIdWidth,
			units,
			state,
			svgtypes.NewLength(120.0, svgtypes.LengthUnitPercent),
		),
		resolveNumber(
			node,
			AIdHeight,
			units,
			state,
			svgtypes.NewLength(120.0, svgtypes.LengthUnitPercent),
		),
	)

	rect, ok = logNone(rect, ok, func() {
		state.opt.warnf(
			"Filter '%s' has an invalid region. Skipped.",
			node.elementID(),
		)
	})
	if !ok {
		return nil, false
	}

	if units == unitsObjectBoundingBox {
		if objectBBox != nil {
			rect = rect.BBoxTransform(*objectBBox)
		} else {
			state.opt.warnf("Filters on zero-sized shapes are not allowed.")
			return nil, false
		}
	}

	nodeWithPrimitives, ok := findFilterWithPrimitives(node)
	if !ok {
		return nil, false
	}
	flt := collectChildren(
		nodeWithPrimitives,
		primitiveUnits,
		state,
		objectBBox,
		rect,
		cache,
	)
	if len(flt.Nodes()) == 0 {
		return nil, false
	}

	id, ok := newNonEmptyString(node.elementID())
	if !ok {
		return nil, false
	}
	// Generate ID only when we're parsing `objectBoundingBox` filter for the second time.
	if _, ok := cache.filters[id.get()]; !cacheable && ok {
		id = cache.genFilterID()
	}
	idCopy := id.get()

	f := &Filter{id: id, Filter: flt}

	cache.filters[idCopy] = f

	return f, true
}

// findFilterWithPrimitives is find_filter_with_primitives in usvg
// src/parser/filter.rs.
func findFilterWithPrimitives(node svgNode) (svgNode, bool) {
	for link := range node.hrefIter() {
		if !link.hasTagName(EIdFilter) {
			tagName, ok := link.tagName()
			if !ok {
				panic("svg: called Option::unwrap() on a None value")
			}
			node.doc.opt.warnf(
				"Filter '%s' cannot reference '%s' via 'xlink:href'.",
				node.elementID(),
				tagName,
			)
			return svgNode{}, false
		}

		if link.hasChildren() {
			return link, true
		}
	}

	return svgNode{}, false
}

// resultFilter is the Option<&str> of the attribute result of a filter
// primitive, which collect_children in usvg src/parser/filter.rs keeps for
// each primitive. It ports no upstream type.
type resultFilter struct {
	name string
	ok   bool
}

// collectChildren is collect_children in usvg src/parser/filter.rs.
func collectChildren(
	flt svgNode,
	units units,
	state *converterState,
	objectBBox *NonZeroRect,
	filterRegion NonZeroRect,
	cache *converterCache,
) filter.Filter[*Group] {
	converted := filter.NewFilter[*Group](convertRectFilter(filterRegion))
	var results []resultFilter

	var bbox *NonZeroRect
	if units == unitsObjectBoundingBox {
		if objectBBox == nil {
			// No need to warn. Already checked.
			return converted
		}
		bbox = objectBBox
	}
	scale := mustSize(path.SizeFromWH(1.0, 1.0))
	if bbox != nil {
		scale = bbox.Size()
	}

	for child := range flt.children() {
		tagName, ok := child.tagName()
		if !ok {
			continue
		}

		subregion := convertSubregion(child, units, state, bbox)
		var node filter.Node[*Group]
		switch tagName {
		case EIdFeDropShadow:
			node = convertDropShadow(child, scale, results)
		case EIdFeGaussianBlur:
			node = convertGaussianBlur(child, scale, results)
		case EIdFeOffset:
			node = convertOffset(child, scale, results)
		case EIdFeBlend:
			node = convertBlend(child, results)
		case EIdFeFlood:
			node = filter.NewNode[*Group](convertFlood(child))
		case EIdFeComposite:
			node = convertComposite(child, results)
		case EIdFeMerge:
			node = convertMerge(child, results)
		case EIdFeTile:
			node = convertTile(child, results)
		case EIdFeImage:
			node = convertImageFilter(child, subregion, filterRegion, state, cache)
		case EIdFeComponentTransfer:
			node = convertComponentTransfer(child, results)
		case EIdFeColorMatrix:
			node = convertColorMatrix(child, results)
		case EIdFeConvolveMatrix:
			node = convertConvolveMatrix(child, results)
		case EIdFeMorphology:
			node = convertMorphology(child, scale, results)
		case EIdFeDisplacementMap:
			node = convertDisplacementMap(child, scale, results)
		case EIdFeTurbulence:
			node = convertTurbulence(child)
		case EIdFeDiffuseLighting:
			if node, ok = convertDiffuseLighting(child, results); !ok {
				node = transparentBlack(child, results)
			}
		case EIdFeSpecularLighting:
			if node, ok = convertSpecularLighting(child, results); !ok {
				node = transparentBlack(child, results)
			}
		default:
			state.opt.warnf("'%s' is not a valid filter primitive. Skipped.", tagName)
			continue
		}

		node.Subregion = subregion
		colorInterpolation, ok := nodeFindAttribute(child, AIdColorInterpolationFilters, fromValueColorInterpolationFilter)
		if !ok {
			colorInterpolation = filter.ColorInterpolationLinearRGB
		}
		node.ColorInterpolation = colorInterpolation

		converted.Push(node)
		result, ok := child.attributeStr(AIdResult)
		results = append(results, resultFilter{name: result, ok: ok})
	}

	return converted
}

// convertRectFilter is convert_rect in usvg src/parser/filter.rs. It takes
// the name of its module, because other modules have a function of the same
// name (D10).
func convertRectFilter(rect NonZeroRect) filter.Rect {
	return filter.RectFromLTRB(rect.Left(), rect.Top(), rect.Right(), rect.Bottom())
}

// convertSubregion is convert_subregion in usvg src/parser/filter.rs.
func convertSubregion(
	fe svgNode,
	units units,
	state *converterState,
	bbox *NonZeroRect,
) filter.Subregion {
	length := func(aid AId) filter.Optional[float32] {
		v, ok := fe.tryConvertLength(aid, units, state)
		return filter.Optional[float32]{Value: v, Valid: ok}
	}
	subregion := filter.Subregion{
		X:      length(AIdX),
		Y:      length(AIdY),
		Width:  length(AIdWidth),
		Height: length(AIdHeight),
	}

	if bbox != nil {
		if subregion.X.Valid {
			subregion.X.Value = bbox.X() + float32(subregion.X.Value*bbox.Width())
		}
		if subregion.Y.Valid {
			subregion.Y.Value = bbox.Y() + float32(subregion.Y.Value*bbox.Height())
		}
		if subregion.Width.Valid {
			subregion.Width.Value *= bbox.Width()
		}
		if subregion.Height.Valid {
			subregion.Height.Value *= bbox.Height()
		}
	}

	return subregion
}

// transparentBlack is transparent_black in usvg src/parser/filter.rs.
//
// A malformed filter primitive produces transparent black. Unlike a transparent `feFlood`, a zero
// color matrix keeps the input that the default subregion is derived from.
func transparentBlack(fe svgNode, results []resultFilter) filter.Node[*Group] {
	input := resolveInput(fe, AIdIn, results)
	return filter.NewNode[*Group](
		filter.NewColorMatrix([20]float32{}),
		input,
	)
}

// resolveInput is resolve_input in usvg src/parser/filter.rs.
func resolveInput(node svgNode, aid AId, results []resultFilter) filter.Input {
	// Without `in`, or with an `in` that references an unknown `result`, the input is the result
	// of the previous primitive, or `SourceGraphic` for the first one.
	previous := func() filter.Input {
		if len(results) == 0 {
			return filter.SourceGraphic
		}
		return filter.ResultInput(len(results) - 1)
	}

	name, ok := node.attributeStr(aid)
	if !ok {
		return previous()
	}
	switch name {
	case "SourceGraphic":
		return filter.SourceGraphic
	case "SourceAlpha":
		return filter.SourceAlpha
	case "BackgroundImage", "BackgroundAlpha", "FillPaint", "StrokePaint":
		node.doc.opt.warnf("%s filter input isn't supported and not planed.", name)
		return filter.SourceGraphic
	}
	for i, result := range slices.Backward(results) {
		if result.ok && result.name == name {
			return filter.ResultInput(i)
		}
	}
	return previous()
}

// convertBlend is convert_blend in usvg src/parser/filter.rs.
func convertBlend(fe svgNode, results []resultFilter) filter.Node[*Group] {
	svgMode, _ := nodeAttribute(fe, AIdMode, fromValueBlendMode)
	var mode filter.BlendMode
	switch svgMode {
	case BlendModeNormal, BlendModePlusLighter:
		mode = filter.BlendModeNormal
	case BlendModeMultiply:
		mode = filter.BlendModeMultiply
	case BlendModeScreen:
		mode = filter.BlendModeScreen
	case BlendModeOverlay:
		mode = filter.BlendModeOverlay
	case BlendModeDarken:
		mode = filter.BlendModeDarken
	case BlendModeLighten:
		mode = filter.BlendModeLighten
	case BlendModeColorDodge:
		mode = filter.BlendModeColorDodge
	case BlendModeColorBurn:
		mode = filter.BlendModeColorBurn
	case BlendModeHardLight:
		mode = filter.BlendModeHardLight
	case BlendModeSoftLight:
		mode = filter.BlendModeSoftLight
	case BlendModeDifference:
		mode = filter.BlendModeDifference
	case BlendModeExclusion:
		mode = filter.BlendModeExclusion
	case BlendModeHue:
		mode = filter.BlendModeHue
	case BlendModeSaturation:
		mode = filter.BlendModeSaturation
	case BlendModeColor:
		mode = filter.BlendModeColor
	case BlendModeLuminosity:
		mode = filter.BlendModeLuminosity
	}
	input1 := resolveInput(fe, AIdIn, results)
	input2 := resolveInput(fe, AIdIn2, results)
	blend := filter.Blend{
		Mode:        mode,
		NoComposite: false,
	}
	return filter.NewNode[*Group](blend, input1, input2)
}

// convertColorMatrix is convert_color_matrix in usvg src/parser/filter.rs.
func convertColorMatrix(fe svgNode, results []resultFilter) filter.Node[*Group] {
	matrix, _ := convertColorMatrixKind(fe)
	input := resolveInput(fe, AIdIn, results)
	return filter.NewNode[*Group](matrix, input)
}

// convertColorMatrixKind is convert_color_matrix_kind in usvg
// src/parser/filter.rs.
//
// Port: the zero value of filter.ColorMatrix, which Go returns with false,
// is the Default of upstream, the identity matrix.
func convertColorMatrixKind(fe svgNode) (filter.ColorMatrix, bool) {
	typ, hasType := fe.attributeStr(AIdType)
	switch {
	case hasType && typ == "saturate":
		if list, ok := nodeAttribute(fe, AIdValues, fromValueNumberList); ok {
			if len(list) != 0 {
				return filter.SaturateMatrix(list[0]), true
			}
			return filter.SaturateMatrix(1.0), true
		}
	case hasType && typ == "hueRotate":
		if list, ok := nodeAttribute(fe, AIdValues, fromValueNumberList); ok {
			if len(list) != 0 {
				return filter.HueRotateMatrix(list[0]), true
			}
			return filter.HueRotateMatrix(0.0), true
		}
	case hasType && typ == "luminanceToAlpha":
		return filter.LuminanceToAlphaMatrix(), true
	default:
		// Fallback to `matrix`.
		if list, ok := nodeAttribute(fe, AIdValues, fromValueNumberList); ok {
			if len(list) == 20 {
				return filter.NewColorMatrix([20]float32(list)), true
			}
		}
	}

	return filter.ColorMatrix{}, false
}

// convertComponentTransfer is convert_component_transfer in usvg
// src/parser/filter.rs.
func convertComponentTransfer(fe svgNode, results []resultFilter) filter.Node[*Group] {
	var transfer filter.ComponentTransfer

	for child := range fe.children() {
		if !child.isElement() {
			continue
		}
		if fn, ok := convertTransferFunction(child); ok {
			tagName, ok := child.tagName()
			if !ok {
				panic("svg: called Option::unwrap() on a None value")
			}
			switch tagName {
			case EIdFeFuncR:
				transfer.Red = fn
			case EIdFeFuncG:
				transfer.Green = fn
			case EIdFeFuncB:
				transfer.Blue = fn
			case EIdFeFuncA:
				transfer.Alpha = fn
			}
		}
	}

	input := resolveInput(fe, AIdIn, results)
	return filter.NewNode[*Group](transfer, input)
}

// convertTransferFunction is convert_transfer_function in usvg
// src/parser/filter.rs.
func convertTransferFunction(node svgNode) (filter.TransferFunction, bool) {
	typ, ok := node.attributeStr(AIdType)
	if !ok {
		return filter.TransferFunction{}, false
	}
	switch typ {
	case "identity":
		return filter.TransferFunction{}, true
	case "table":
		values, _ := nodeAttribute(node, AIdTableValues, fromValueNumberList)
		return filter.TransferTable(values), true
	case "discrete":
		values, _ := nodeAttribute(node, AIdTableValues, fromValueNumberList)
		return filter.TransferDiscrete(values), true
	case "linear":
		return filter.TransferLinear(
			attrF32Or(node, AIdSlope, 1.0),
			attrF32Or(node, AIdIntercept, 0.0),
		), true
	case "gamma":
		return filter.TransferGamma(
			attrF32Or(node, AIdAmplitude, 1.0),
			attrF32Or(node, AIdExponent, 1.0),
			attrF32Or(node, AIdOffset, 0.0),
		), true
	}
	return filter.TransferFunction{}, false
}

// attrF32Or is the Rust expression `node.attribute::<f32>(aid).unwrap_or(def)`.
func attrF32Or(node svgNode, aid AId, def float32) float32 {
	if v, ok := node.attributeF32(aid); ok {
		return v
	}
	return def
}

// convertComposite is convert_composite in usvg src/parser/filter.rs.
func convertComposite(fe svgNode, results []resultFilter) filter.Node[*Group] {
	op, ok := fe.attributeStr(AIdOperator)
	if !ok {
		op = "over"
	}
	var operator filter.CompositeOperator
	switch op {
	case "in":
		operator = filter.CompositeOperator{Kind: filter.CompositeIn}
	case "out":
		operator = filter.CompositeOperator{Kind: filter.CompositeOut}
	case "atop":
		operator = filter.CompositeOperator{Kind: filter.CompositeAtop}
	case "xor":
		operator = filter.CompositeOperator{Kind: filter.CompositeXor}
	case "lighter":
		operator = filter.CompositeOperator{Kind: filter.CompositeLighter}
	case "arithmetic":
		operator = filter.CompositeOperator{
			Kind: filter.CompositeArithmetic,
			K1:   attrF32Or(fe, AIdK1, 0.0),
			K2:   attrF32Or(fe, AIdK2, 0.0),
			K3:   attrF32Or(fe, AIdK3, 0.0),
			K4:   attrF32Or(fe, AIdK4, 0.0),
		}
	default:
		operator = filter.CompositeOperator{Kind: filter.CompositeOver}
	}

	input1 := resolveInput(fe, AIdIn, results)
	input2 := resolveInput(fe, AIdIn2, results)
	return filter.NewNode[*Group](
		filter.Composite{Operator: operator},
		input1, input2,
	)
}

// asI32 is the Rust cast `x as i32` of an f32: it rounds toward zero,
// saturates, and gives 0 for NaN.
func asI32(x float32) int32 {
	switch {
	case x != x:
		return 0
	case x >= 2147483648.0:
		return math.MaxInt32
	case x <= -2147483648.0:
		return math.MinInt32
	}
	return int32(x)
}

// asU32 is the Rust cast `x as u32` of an f32: it rounds toward zero,
// saturates, and gives 0 for NaN.
func asU32(x float32) uint32 {
	switch {
	case x != x || x <= 0:
		return 0
	case x >= 4294967296.0:
		return math.MaxUint32
	}
	return uint32(x)
}

// convertConvolveMatrix is convert_convolve_matrix in usvg
// src/parser/filter.rs.
func convertConvolveMatrix(fe svgNode, results []resultFilter) filter.Node[*Group] {
	var orderX, orderY uint32 = 3, 3
	if x, y, ok := convertNumberOptionalNumber(fe, AIdOrder); ok && x >= 1.0 && y >= 1.0 {
		orderX, orderY = asU32(x), asU32(y)
	}

	em, ok := fe.attributeStr(AIdEdgeMode)
	if !ok {
		em = "duplicate"
	}
	var edgeMode filter.EdgeMode
	switch em {
	case "none": //nolint:goconst // an SVG keyword, as upstream writes it
		edgeMode = filter.EdgeModeNone
	case "wrap":
		edgeMode = filter.EdgeModeWrap
	case "mirror":
		edgeMode = filter.EdgeModeMirror
	default:
		edgeMode = filter.EdgeModeDuplicate
	}

	kernel, _ := nodeAttribute(fe, AIdKernelMatrix, fromValueNumberList)
	var divisor filter.Optional[float32]
	divisor.Value, divisor.Valid = fe.attributeF32(AIdDivisor)
	var targetX, targetY filter.Optional[int32]
	if target, ok := fe.attributeF32(AIdTargetX); ok {
		targetX = filter.Some(asI32(target))
	}
	if target, ok := fe.attributeF32(AIdTargetY); ok {
		targetY = filter.Some(asI32(target))
	}
	pa, ok := fe.attributeStr(AIdPreserveAlpha)
	convolve := filter.ConvolveMatrix{
		OrderX:        orderX,
		OrderY:        orderY,
		Kernel:        kernel,
		Divisor:       divisor,
		Bias:          attrF32Or(fe, AIdBias, 0.0),
		TargetX:       targetX,
		TargetY:       targetY,
		EdgeMode:      edgeMode,
		PreserveAlpha: ok && pa == "true", //nolint:goconst // an SVG keyword, as upstream writes it
	}
	input := resolveInput(fe, AIdIn, results)
	return filter.NewNode[*Group](convolve, input)
}

// convertDisplacementMap is convert_displacement_map in usvg
// src/parser/filter.rs.
func convertDisplacementMap(fe svgNode, scale Size, results []resultFilter) filter.Node[*Group] {
	parseChannel := func(aid AId) filter.ColorChannel {
		v, ok := fe.attributeStr(aid)
		if !ok {
			v = "A"
		}
		switch v {
		case "R":
			return filter.ColorChannelR
		case "G":
			return filter.ColorChannelG
		case "B":
			return filter.ColorChannelB
		}
		return filter.ColorChannelA
	}

	// TODO: should probably split scale to scale_x and scale_y
	//       to handle `primitiveUnits=objectBoundingBox` with a non-square bbox.
	s := (scale.Width() + scale.Height()) / 2.0

	m := filter.DisplacementMap{
		Scale:    attrF32Or(fe, AIdScale, 0.0) * s,
		XChannel: parseChannel(AIdXChannelSelector),
		YChannel: parseChannel(AIdYChannelSelector),
	}
	input1 := resolveInput(fe, AIdIn, results)
	input2 := resolveInput(fe, AIdIn2, results)
	return filter.NewNode[*Group](m, input1, input2)
}

// convertDropShadow is convert_drop_shadow in usvg src/parser/filter.rs.
func convertDropShadow(fe svgNode, scale Size, results []resultFilter) filter.Node[*Group] {
	stdDevX, stdDevY := convertStdDevAttr(fe, scale, 2.0)
	flood := convertFlood(fe)
	shadow := filter.DropShadow{
		Dx:      attrF32Or(fe, AIdDx, 2.0) * scale.Width(),
		Dy:      attrF32Or(fe, AIdDy, 2.0) * scale.Height(),
		StdDevX: stdDevX,
		StdDevY: stdDevY,
		Color:   flood.Color,
		Opacity: flood.Opacity,
	}
	input := resolveInput(fe, AIdIn, results)
	return filter.NewNode[*Group](shadow, input)
}

// convertFlood is convert_flood in usvg src/parser/filter.rs.
func convertFlood(fe svgNode) filter.Flood {
	color, ok := nodeAttribute(fe, AIdFloodColor, fromValueColor)
	if !ok {
		color = svgtypes.ColorBlack()
	}
	opacity, ok := fe.attributeOpacity(AIdFloodOpacity)
	if !ok {
		opacity = path.NormalizedF32One
	}

	return filter.Flood{
		Color:   convertColorFilter(color),
		Opacity: opacity.Get(),
	}
}

// convertGaussianBlur is convert_gaussian_blur in usvg src/parser/filter.rs.
func convertGaussianBlur(fe svgNode, scale Size, results []resultFilter) filter.Node[*Group] {
	stdDevX, stdDevY := convertStdDevAttr(fe, scale, 0.0)
	blur := filter.GaussianBlur{
		StdDevX:  stdDevX,
		StdDevY:  stdDevY,
		EdgeMode: filter.EdgeModeNone,
	}
	input := resolveInput(fe, AIdIn, results)
	return filter.NewNode[*Group](blur, input)
}

// convertStdDevAttr is convert_std_dev_attr in usvg src/parser/filter.rs.
func convertStdDevAttr(fe svgNode, scale Size, def float32) (float32, float32) {
	x, y, ok := convertNumberOptionalNumber(fe, AIdStdDeviation)
	if !ok {
		x, y = def, def
	}
	return x * scale.Width(), y * scale.Height()
}

// convertNumberOptionalNumber is convert_number_optional_number in usvg
// src/parser/filter.rs.
func convertNumberOptionalNumber(fe svgNode, aid AId) (float32, float32, bool) {
	list, ok := nodeAttribute(fe, aid, fromValueNumberList)
	if !ok {
		return 0, 0, false
	}
	switch len(list) {
	case 1:
		return list[0], list[0], true
	case 2:
		return list[0], list[1], true
	}
	return 0, 0, false
}

// convertImageFilter is convert_image in usvg src/parser/filter.rs.
func convertImageFilter(
	fe svgNode,
	subregion filter.Subregion,
	filterRegion NonZeroRect,
	state *converterState,
	cache *converterCache,
) filter.Node[*Group] {
	if root, ok := convertImageInner(fe, subregion, filterRegion, state, cache); ok {
		return filter.NewNode[*Group](filter.Image[*Group]{Content: root})
	}
	flood := filter.DefaultFlood()
	flood.Color = filter.ColorTransparent
	return filter.NewNode[*Group](flood)
}

// convertImageInner is convert_image_inner in usvg src/parser/filter.rs.
func convertImageInner(
	fe svgNode,
	subregion filter.Subregion,
	filterRegion NonZeroRect,
	state *converterState,
	cache *converterCache,
) (*Group, bool) {
	renderingMode, ok := nodeFindAttribute(fe, AIdImageRendering, fromValueImageRendering)
	if !ok {
		renderingMode = state.opt.imageRendering
	}

	if node, ok := nodeTryAttribute(fe, AIdHref, fromValueSvgNode); ok {
		state := state.clone()
		state.feImageLink = true
		root := emptyGroup()
		convertElement(node, state, cache, root)
		if !root.HasChildren() {
			return nil, false
		}
		updatePaintServers(
			root,
			path.DefaultTransform(),
			nil,
			nil,
			cache,
		)
		// Transfer node id from group's child to the group itself if needed.
		if len(root.children) > 0 {
			if g, ok := root.children[0].(*Group); ok {
				if len(g.children) > 0 {
					child2 := g.children[0]
					g.id = child2.ID()
					switch c := child2.(type) {
					case *Group:
						c.id = ""
					case *Path:
						c.id = ""
					case *Image:
						c.id = ""
					case *Text:
						c.id = ""
					}
				}
			}
		}

		return root, true
	}

	href, ok := nodeTryAttribute(fe, AIdHref, fromValueStr)
	href, ok = logNone(href, ok, func() {
		state.opt.warnf("The 'feImage' element lacks the 'xlink:href' attribute. Skipped.")
	})
	if !ok {
		return nil, false
	}
	imgData, ok := getHrefData(href, state)
	if !ok {
		return nil, false
	}
	actualSize, ok := imageKindActualSize(imgData, state.opt)
	if !ok {
		return nil, false
	}

	aspect, ok := nodeAttribute(fe, AIdPreserveAspectRatio, fromValueAspectRatio)
	if !ok {
		aspect = svgtypes.DefaultAspectRatio()
	}
	// The default subregion of `feImage`, which has no inputs, is the filter region.
	size, ok := path.SizeFromWH(
		subregion.Width.Or(filterRegion.Width()),
		subregion.Height.Or(filterRegion.Height()),
	)
	if !ok {
		return nil, false
	}

	root := emptyGroup()
	convertInner(
		imgData,
		cache.genImageID().take(),
		true,
		renderingMode,
		aspect,
		actualSize,
		size.ToNonZeroRect(0.0, 0.0),
		cache,
		root,
	)

	return root, true
}

// convertDiffuseLighting is convert_diffuse_lighting in usvg
// src/parser/filter.rs.
func convertDiffuseLighting(fe svgNode, results []resultFilter) (filter.Node[*Group], bool) {
	lightSource, ok := convertLightSource(fe)
	if !ok {
		return filter.Node[*Group]{}, false
	}
	lighting := filter.DiffuseLighting{
		SurfaceScale:    attrF32Or(fe, AIdSurfaceScale, 1.0),
		DiffuseConstant: attrF32Or(fe, AIdDiffuseConstant, 1.0),
		LightingColor:   convertLightingColor(fe),
		LightSource:     lightSource,
	}
	input := resolveInput(fe, AIdIn, results)
	return filter.NewNode[*Group](lighting, input), true
}

// convertSpecularLighting is convert_specular_lighting in usvg
// src/parser/filter.rs.
func convertSpecularLighting(fe svgNode, results []resultFilter) (filter.Node[*Group], bool) {
	lightSource, ok := convertLightSource(fe)
	if !ok {
		return filter.Node[*Group]{}, false
	}

	lighting := filter.SpecularLighting{
		SurfaceScale:     attrF32Or(fe, AIdSurfaceScale, 1.0),
		SpecularConstant: attrF32Or(fe, AIdSpecularConstant, 1.0),
		SpecularExponent: attrF32Or(fe, AIdSpecularExponent, 1.0),
		LightingColor:    convertLightingColor(fe),
		LightSource:      lightSource,
	}
	input := resolveInput(fe, AIdIn, results)
	return filter.NewNode[*Group](lighting, input), true
}

// convertLightingColor is convert_lighting_color in usvg
// src/parser/filter.rs.
func convertLightingColor(node svgNode) filter.Color {
	c, ok := nodeAttribute(node, AIdLightingColor, fromValueColor)
	if !ok {
		c = svgtypes.ColorWhite()
	}
	return convertColorFilter(c)
}

// convertColorFilter is convert_color in usvg src/parser/filter.rs. It
// takes the name of its module, because other modules have a function of
// the same name (D10).
func convertColorFilter(color svgtypes.Color) filter.Color {
	return filter.NewColor(
		float32(color.Red)/255.0,
		float32(color.Green)/255.0,
		float32(color.Blue)/255.0,
		float32(color.Alpha)/255.0,
	)
}

// convertLightSource is convert_light_source in usvg src/parser/filter.rs.
func convertLightSource(parent svgNode) (filter.LightSource, bool) {
	var child svgNode
	found := false
	for n := range parent.children() {
		if t, ok := n.tagName(); ok && (t == EIdFeDistantLight || t == EIdFePointLight || t == EIdFeSpotLight) {
			child, found = n, true
			break
		}
	}
	if !found {
		return nil, false
	}

	tagName, _ := child.tagName()
	switch tagName {
	case EIdFeDistantLight:
		return filter.DistantLight{
			Azimuth:   attrF32Or(child, AIdAzimuth, 0.0),
			Elevation: attrF32Or(child, AIdElevation, 0.0),
		}, true
	case EIdFePointLight:
		return filter.PointLight{
			X: attrF32Or(child, AIdX, 0.0),
			Y: attrF32Or(child, AIdY, 0.0),
			Z: attrF32Or(child, AIdZ, 0.0),
		}, true
	case EIdFeSpotLight:
		var limitingConeAngle filter.Optional[float32]
		limitingConeAngle.Value, limitingConeAngle.Valid = child.attributeF32(AIdLimitingConeAngle)
		return filter.SpotLight{
			X:                 attrF32Or(child, AIdX, 0.0),
			Y:                 attrF32Or(child, AIdY, 0.0),
			Z:                 attrF32Or(child, AIdZ, 0.0),
			PointsAtX:         attrF32Or(child, AIdPointsAtX, 0.0),
			PointsAtY:         attrF32Or(child, AIdPointsAtY, 0.0),
			PointsAtZ:         attrF32Or(child, AIdPointsAtZ, 0.0),
			SpecularExponent:  attrF32Or(child, AIdSpecularExponent, 1.0),
			LimitingConeAngle: limitingConeAngle,
		}, true
	}
	return nil, false
}

// convertMerge is convert_merge in usvg src/parser/filter.rs.
func convertMerge(fe svgNode, results []resultFilter) filter.Node[*Group] {
	var inputs []filter.Input
	for child := range fe.children() {
		inputs = append(inputs, resolveInput(child, AIdIn, results))
	}
	return filter.NewNode[*Group](filter.Merge{}, inputs...)
}

// convertMorphology is convert_morphology in usvg src/parser/filter.rs.
func convertMorphology(fe svgNode, scale Size, results []resultFilter) filter.Node[*Group] {
	op, ok := fe.attributeStr(AIdOperator)
	if !ok {
		op = "erode"
	}
	operator := filter.MorphologyErode
	if op == "dilate" {
		operator = filter.MorphologyDilate
	}

	radiusX, radiusY, ok := convertNumberOptionalNumber(fe, AIdRadius)
	if !ok {
		radiusX, radiusY = 0.0, 0.0
	}

	morphology := filter.Morphology{
		Operator: operator,
		RadiusX:  radiusX * scale.Width(),
		RadiusY:  radiusY * scale.Height(),
	}
	input := resolveInput(fe, AIdIn, results)
	return filter.NewNode[*Group](morphology, input)
}

// convertOffset is convert_offset in usvg src/parser/filter.rs.
func convertOffset(fe svgNode, scale Size, results []resultFilter) filter.Node[*Group] {
	offset := filter.Offset{
		Dx: attrF32Or(fe, AIdDx, 0.0) * scale.Width(),
		Dy: attrF32Or(fe, AIdDy, 0.0) * scale.Height(),
	}
	input := resolveInput(fe, AIdIn, results)
	return filter.NewNode[*Group](offset, input)
}

// convertTile is convert_tile in usvg src/parser/filter.rs.
func convertTile(fe svgNode, results []resultFilter) filter.Node[*Group] {
	input := resolveInput(fe, AIdIn, results)
	return filter.NewNode[*Group](filter.Tile{}, input)
}

// convertTurbulence is convert_turbulence in usvg src/parser/filter.rs.
func convertTurbulence(fe svgNode) filter.Node[*Group] {
	t, ok := fe.attributeStr(AIdType)
	if !ok {
		t = "turbulence"
	}
	kind := filter.TurbulenceTypeTurbulence
	if t == "fractalNoise" {
		kind = filter.TurbulenceTypeFractalNoise
	}

	baseFrequencyX, baseFrequencyY, ok := convertNumberOptionalNumber(fe, AIdBaseFrequency)
	if !ok {
		baseFrequencyX, baseFrequencyY = 0.0, 0.0
	}

	st, hasSt := fe.attributeStr(AIdStitchTiles)
	turbulence := filter.Turbulence{
		BaseFrequencyX: baseFrequencyX,
		BaseFrequencyY: baseFrequencyY,
		NumOctaves:     asI32(round32(attrF32Or(fe, AIdNumOctaves, 1.0))),
		Seed:           attrF32Or(fe, AIdSeed, 0.0),
		StitchTiles:    hasSt && st == "stitch",
		Kind:           kind,
	}
	return filter.NewNode[*Group](turbulence)
}
