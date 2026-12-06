// Copyright 2026 the filtra Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package filter

// This file ports filtra_types src/filter_function.rs.

// FilterFunction is FilterFunction in filtra_types src/filter_function.rs:
// a filter function of CSS, with the percentages converted so that 100% is
// 1. Its values are BlurFunction, BrightnessFunction, ContrastFunction,
// DropShadowFunction, GrayscaleFunction, HueRotateFunction, InvertFunction,
// OpacityFunction, SaturateFunction and SepiaFunction (D27).
type FilterFunction interface {
	// toPrimitive is FilterFunction::to_primitive.
	toPrimitive() Primitive
	// extend is FilterFunction::extend.
	extend(region Rect) Rect
}

// BlurFunction is FilterFunction::Blur: blur() with the standard deviation.
type BlurFunction float32

// BrightnessFunction is FilterFunction::Brightness: brightness() with the
// amount.
type BrightnessFunction float32

// ContrastFunction is FilterFunction::Contrast: contrast() with the amount.
type ContrastFunction float32

// DropShadowFunction is FilterFunction::DropShadow: drop-shadow().
type DropShadowFunction struct {
	// Dx is the offset of the shadow along the x-axis.
	Dx float32
	// Dy is the offset of the shadow along the y-axis.
	Dy float32
	// StdDev is the standard deviation of the blur of the shadow.
	StdDev float32
	// Color is the color of the shadow.
	Color Color
}

// GrayscaleFunction is FilterFunction::Grayscale: grayscale() with the
// amount, clamped to 1.
type GrayscaleFunction float32

// HueRotateFunction is FilterFunction::HueRotate: hue-rotate() with the
// angle in degrees.
type HueRotateFunction float32

// InvertFunction is FilterFunction::Invert: invert() with the amount,
// clamped to 1.
type InvertFunction float32

// OpacityFunction is FilterFunction::Opacity: opacity() with the amount,
// clamped to 1.
type OpacityFunction float32

// SaturateFunction is FilterFunction::Saturate: saturate() with the amount.
type SaturateFunction float32

// SepiaFunction is FilterFunction::Sepia: sepia() with the amount, clamped
// to 1.
type SepiaFunction float32

// toPrimitive is FilterFunction::to_primitive in filtra_types
// src/filter_function.rs, for Blur.
func (f BlurFunction) toPrimitive() Primitive {
	// The edge mode computes to `none` for the `filter` property (§13.1.9).
	return GaussianBlur{StdDevX: float32(f), StdDevY: float32(f), EdgeMode: EdgeModeNone}
}

// toPrimitive is FilterFunction::to_primitive, for Brightness.
func (f BrightnessFunction) toPrimitive() Primitive {
	return rgbTransfer(TransferLinear(float32(f), 0))
}

// toPrimitive is FilterFunction::to_primitive, for Contrast.
func (f ContrastFunction) toPrimitive() Primitive {
	amount := float32(f)
	return rgbTransfer(TransferLinear(amount, -float32(0.5*amount)+0.5))
}

// toPrimitive is FilterFunction::to_primitive, for DropShadow.
func (f DropShadowFunction) toPrimitive() Primitive {
	return DropShadow{Dx: f.Dx, Dy: f.Dy, StdDevX: f.StdDev, StdDevY: f.StdDev, Color: f.Color, Opacity: 1}
}

// toPrimitive is FilterFunction::to_primitive, for Grayscale.
func (f GrayscaleFunction) toPrimitive() Primitive {
	a := 1 - fmin32(float32(f), 1)
	return NewColorMatrix([20]float32{
		0.2126 + float32(0.7874*a),
		0.7152 - float32(0.7152*a),
		0.0722 - float32(0.0722*a),
		0,
		0,
		0.2126 - float32(0.2126*a),
		0.7152 + float32(0.2848*a),
		0.0722 - float32(0.0722*a),
		0,
		0,
		0.2126 - float32(0.2126*a),
		0.7152 - float32(0.7152*a),
		0.0722 + float32(0.9278*a),
		0,
		0,
		0,
		0,
		0,
		1,
		0,
	})
}

// toPrimitive is FilterFunction::to_primitive, for HueRotate.
func (f HueRotateFunction) toPrimitive() Primitive {
	return HueRotateMatrix(float32(f))
}

// toPrimitive is FilterFunction::to_primitive, for Invert.
func (f InvertFunction) toPrimitive() Primitive {
	amount := fmin32(float32(f), 1)
	return rgbTransfer(TransferTable([]float32{amount, 1 - amount}))
}

// toPrimitive is FilterFunction::to_primitive, for Opacity.
func (f OpacityFunction) toPrimitive() Primitive {
	return ComponentTransfer{Alpha: TransferTable([]float32{0, fmin32(float32(f), 1)})}
}

// toPrimitive is FilterFunction::to_primitive, for Saturate.
func (f SaturateFunction) toPrimitive() Primitive {
	return SaturateMatrix(float32(f))
}

// toPrimitive is FilterFunction::to_primitive, for Sepia.
func (f SepiaFunction) toPrimitive() Primitive {
	a := 1 - fmin32(float32(f), 1)
	return NewColorMatrix([20]float32{
		0.393 + float32(0.607*a),
		0.769 - float32(0.769*a),
		0.189 - float32(0.189*a),
		0,
		0,
		0.349 - float32(0.349*a),
		0.686 + float32(0.314*a),
		0.168 - float32(0.168*a),
		0,
		0,
		0.272 - float32(0.272*a),
		0.534 - float32(0.534*a),
		0.131 + float32(0.869*a),
		0,
		0,
		0,
		0,
		0,
		1,
		0,
	})
}

// extend is FilterFunction::extend in filtra_types src/filter_function.rs,
// for Blur. It returns region grown by what the function draws beyond it.
func (f BlurFunction) extend(region Rect) Rect {
	// A blur visibly extends the content by about 3 standard deviations on each side.
	return region.outset(float32(3 * fmax32(float32(f), 0)))
}

// extend is FilterFunction::extend, for DropShadow.
func (f DropShadowFunction) extend(region Rect) Rect {
	shadow := region.outset(float32(3 * fmax32(f.StdDev, 0)))
	shadow.X += f.Dx
	shadow.Y += f.Dy
	return region.union(shadow)
}

// extend is FilterFunction::extend, for Brightness.
func (f BrightnessFunction) extend(region Rect) Rect { return region }

// extend is FilterFunction::extend, for Contrast.
func (f ContrastFunction) extend(region Rect) Rect { return region }

// extend is FilterFunction::extend, for Invert.
func (f InvertFunction) extend(region Rect) Rect { return region }

// extend is FilterFunction::extend, for Opacity.
func (f OpacityFunction) extend(region Rect) Rect { return region }

// extend is FilterFunction::extend, for Grayscale.
func (f GrayscaleFunction) extend(region Rect) Rect { return region }

// extend is FilterFunction::extend, for HueRotate.
func (f HueRotateFunction) extend(region Rect) Rect { return region }

// extend is FilterFunction::extend, for Saturate.
func (f SaturateFunction) extend(region Rect) Rect { return region }

// extend is FilterFunction::extend, for Sepia.
func (f SepiaFunction) extend(region Rect) Rect { return region }

// rgbTransfer is rgb_transfer in filtra_types src/filter_function.rs.
func rgbTransfer(function TransferFunction) Primitive {
	return ComponentTransfer{Red: function, Green: function, Blue: function}
}
