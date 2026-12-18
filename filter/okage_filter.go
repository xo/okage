// Copyright 2026 Kenneth Shaw
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Package filter is the port of filtra, which applies the filter effects of
// SVG and CSS to pixmaps (D108). Apply runs a graph of filter primitives,
// a Filter, on the premultiplied RGBA8 pixels of a PixmapMut. NewPlan plans
// a filter without applying it. The methods BufferCount and BufferSize of
// the Plan tell how many buffers for intermediate images its steps need,
// and how large the largest one is.
//
// The package also holds the functions of D88, which apply one primitive
// alone on an okage.Mask, an okage.Pixmap or an image.NRGBA: the Gaussian
// blur of feGaussianBlur, the four kinds of feColorMatrix and the five
// transfer functions of feComponentTransfer. Each one calls the kernel of
// filtra for its primitive. svg and lottie call them for their blurs and
// their colors.
//
// The kernels of filtra are generic over a SIMD level of fearless_simd. The
// port follows its scalar level Fallback, with the integer arithmetic and
// the order of the operations of filtra, so it gives the same bytes as
// filtra at that level, and the same bytes in every build of okage (D16).
//
// No function of D88 returns an error. A value out of range is clamped, as
// in filtra.
package filter

import (
	"image"

	"github.com/xo/okage"
)

// This file ports no file of filtra. It holds the API of D88 on the kernels
// of filtra.

// Option configures one call of a function of this package (D20).
type Option func(*options)

// options holds the configuration of one call.
type options struct {
	linearRGB bool
}

// newOptions applies opts to the default configuration.
func newOptions(opts []Option) options {
	var o options
	for _, opt := range opts {
		if opt != nil {
			opt(&o)
		}
	}
	return o
}

// WithLinearRGB makes Blur and the color functions work in linearRGB, as
// the property color-interpolation-filters="linearRGB" does in filtra. The
// function converts the colors from sRGB to linearRGB, applies its filter,
// and converts the colors back to sRGB. Without it, the functions work in
// sRGB.
func WithLinearRGB() Option {
	return func(o *options) {
		o.linearRGB = true
	}
}

// Blur blurs the premultiplied pixels of p in place, as feGaussianBlur of
// filtra does with edgeMode="none". sigmaX and sigmaY are the standard
// deviations in pixels, and the function rounds them to float32, as filtra
// holds them.
//
// A sigma of 0, a negative sigma or a NaN does not blur on its axis. Any
// positive sigma blurs. The blur reads transparent pixels outside the
// pixmap.
//
// The blur reads only the smallest box that holds each pixel that is not 0.
// This gives the same bytes as a blur of the whole pixmap.
//
// With WithLinearRGB, Blur converts the colors to linearRGB before the blur
// and back to sRGB after it, as filtra does.
func Blur(p *okage.Pixmap, sigmaX, sigmaY float64, opts ...Option) {
	if p == nil {
		return
	}
	o := newOptions(opts)
	data := p.DataMut()
	width, height := p.Width(), p.Height()
	if o.linearRGB {
		convertInPlace(data, width, height, colorSpaceSRGB, colorSpaceLinearRGB)
	}
	blurRegion(data, width, height, 4, sigmaX, sigmaY)
	if o.linearRGB {
		convertInPlace(data, width, height, colorSpaceLinearRGB, colorSpaceSRGB)
	}
}

// BlurMask blurs the values of m in place, as Blur blurs the alpha of a
// pixmap. Each value of the result is the alpha of the same pixel after
// Blur on a pixmap whose alpha is m and whose colors are 0, with the same
// sigmas. WithLinearRGB changes no alpha, so BlurMask ignores it.
//
// BlurMask takes the bytes of the mask with DataMut, so the mask holds all
// its pixels after the blur. A mask of okage.NewRectMask turns into pixels
// in the same way.
func BlurMask(m *okage.Mask, sigmaX, sigmaY float64, _ ...Option) {
	if m == nil {
		return
	}
	blurRegion(m.DataMut(), m.Width(), m.Height(), 1, sigmaX, sigmaY)
}

// blurRegion applies the Gaussian blur of filtra to data, which holds the
// pixels of an image of width by height pixels with bpp bytes for each
// pixel: 4 for RGBA and 1 for one channel. It gives the source of the
// kernel only the smallest box that holds each pixel that is not 0.
//
// The kernel reads 0 outside its source, and each pass of the blur of a
// part that is 0 gives 0, so the result is the same as with the whole image
// as the source. The kernel then only computes the rows and the columns
// that the box can reach.
func blurRegion(data []byte, width, height uint32, bpp int, sigmaX, sigmaY float64) {
	std := stdDev([2]float32{float32(sigmaX), float32(sigmaY)}, NewTransform(1, 1, 0, 0))
	if !(std[0] > 0) && !(std[1] > 0) {
		return
	}
	x0, y0, x1, y1, ok := nonZeroBounds(data, bpp, int(width), int(height))
	if !ok {
		return
	}
	bw, bh := x1-x0, y1-y0
	stride := int(width) * bpp
	buf := make([]byte, bw*bh*bpp)
	for y := range bh {
		copy(buf[y*bw*bpp:(y+1)*bw*bpp], data[(y0+y)*stride+x0*bpp:])
	}
	src := newKernelSourceBPP(buf, uint32(bw), uint32(bh), int32(x0), int32(y0), bpp)
	dst := newKernelTargetBPP(data, width, height, 0, 0, bpp)
	gaussianBlur(src, dst, std)
}

// nonZeroBounds returns the smallest box that holds each pixel of data that
// is not 0, with x1 and y1 past its last column and row. data holds width
// by height pixels of bpp bytes. It returns false when each pixel is 0.
func nonZeroBounds(data []byte, bpp, width, height int) (x0, y0, x1, y1 int, ok bool) {
	stride := width * bpp
	x0, y0 = width, height
	for y := range height {
		row := data[y*stride : (y+1)*stride : (y+1)*stride]
		first := -1
		for i, v := range row {
			if v != 0 {
				first = i / bpp
				break
			}
		}
		if first < 0 {
			continue
		}
		last := first
		for i := len(row) - 1; i >= first*bpp; i-- {
			if row[i] != 0 {
				last = i / bpp
				break
			}
		}
		if y0 == height {
			y0 = y
		}
		y1 = y + 1
		x0 = min(x0, first)
		x1 = max(x1, last+1)
	}
	return x0, y0, x1, y1, y0 < height
}

// convertInPlace converts the premultiplied RGBA pixels of data with the
// kernel convert of filtra. The kernel computes each pixel alone, so it can
// write the pixels that it reads.
func convertInPlace(data []byte, width, height uint32, from, to colorSpace) {
	convert(newKernelSource(data, width, height, 0, 0), newKernelTarget(data, width, height, 0, 0), from, to)
}

// ApplyColorMatrix applies m to the premultiplied pixels of p in place, as
// feColorMatrix of filtra does. The kernel demultiplies each pixel, applies
// m, cuts each channel to 0 and 1, multiplies the pixel again, and rounds
// each channel to 8 bits.
func ApplyColorMatrix(p *okage.Pixmap, m ColorMatrix, opts ...Option) {
	if p == nil {
		return
	}
	o := newOptions(opts)
	data := p.DataMut()
	width, height := p.Width(), p.Height()
	if o.linearRGB {
		convertInPlace(data, width, height, colorSpaceSRGB, colorSpaceLinearRGB)
	}
	mat := matrix(m)
	colorMatrix(newKernelSource(data, width, height, 0, 0), newKernelTarget(data, width, height, 0, 0), &mat)
	if o.linearRGB {
		convertInPlace(data, width, height, colorSpaceLinearRGB, colorSpaceSRGB)
	}
}

// ApplyColorMatrixNRGBA applies m to the pixels of img, which are not
// premultiplied, in place. It does the arithmetic of the kernel of filtra
// as for an opaque pixel, without the round trip through premultiplied
// pixels, which loses precision where the alpha is low. For an opaque pixel
// whose alpha stays opaque, it gives the bytes of ApplyColorMatrix.
func ApplyColorMatrixNRGBA(img *image.NRGBA, m ColorMatrix, opts ...Option) {
	o := newOptions(opts)
	mat := matrix(m)
	forEachNRGBA(img, o, func(c [4]float32) [4]float32 {
		// The scale of unpremultiply for an opaque pixel.
		scale := 1 / fmax32(255, 1)
		c = [4]float32{c[0] * scale, c[1] * scale, c[2] * scale, c[3] * (1.0 / 255.0)}
		return colorMatrixTransform(&mat, c)
	})
}

// ApplyComponentTransfer applies the functions r, g, b and a to the
// channels of the premultiplied pixels of p in place, as
// feComponentTransfer of filtra does. The kernel demultiplies each pixel,
// applies the functions, cuts each channel to 0 and 1, multiplies the pixel
// again, and rounds each channel to 8 bits.
func ApplyComponentTransfer(p *okage.Pixmap, r, g, b, a TransferFunction, opts ...Option) {
	if p == nil {
		return
	}
	o := newOptions(opts)
	data := p.DataMut()
	width, height := p.Width(), p.Height()
	if o.linearRGB {
		convertInPlace(data, width, height, colorSpaceSRGB, colorSpaceLinearRGB)
	}
	functions := [4][][2]float32{regions(&r), regions(&g), regions(&b), regions(&a)}
	componentTransfer(newKernelSource(data, width, height, 0, 0), newKernelTarget(data, width, height, 0, 0), &functions)
	if o.linearRGB {
		convertInPlace(data, width, height, colorSpaceLinearRGB, colorSpaceSRGB)
	}
}

// ApplyComponentTransferNRGBA applies the functions r, g, b and a to the
// channels of the pixels of img, which are not premultiplied, in place. It
// does the arithmetic of the kernel of filtra as for an opaque pixel. For
// an opaque pixel whose alpha stays opaque, it gives the bytes of
// ApplyComponentTransfer.
func ApplyComponentTransferNRGBA(img *image.NRGBA, r, g, b, a TransferFunction, opts ...Option) {
	o := newOptions(opts)
	functions := [4][][2]float32{regions(&r), regions(&g), regions(&b), regions(&a)}
	forEachNRGBA(img, o, func(c [4]float32) [4]float32 {
		return [4]float32{
			remap(c[0], 255, functions[0]),
			remap(c[1], 255, functions[1]),
			remap(c[2], 255, functions[2]),
			remap(c[3], 255, functions[3]),
		}
	})
}

// forEachNRGBA applies fn to each pixel of img. fn takes the channels from
// 0 to 255 and returns them from 0 to 1. The channels are read and written as the kernels
// of filtra read and write an opaque pixel, with the conversion to
// linearRGB of an opaque pixel when o asks for it.
func forEachNRGBA(img *image.NRGBA, o options, fn func(c [4]float32) [4]float32) {
	if img == nil || img.Rect.Empty() {
		return
	}
	var toLinear, toSRGB *[256]byte
	if o.linearRGB {
		toLinear, toSRGB = &colorSpaceTable(true)[255], &colorSpaceTable(false)[255]
	}
	n := img.Rect.Dx() * 4
	for y := range img.Rect.Dy() {
		row := img.Pix[y*img.Stride : y*img.Stride+n : y*img.Stride+n]
		for i := 0; i+4 <= len(row); i += 4 {
			px := row[i : i+4 : i+4]
			if toLinear != nil {
				px[0], px[1], px[2] = toLinear[px[0]], toLinear[px[1]], toLinear[px[2]]
			}
			c := fn(unpack(px))
			for j := range c {
				c[j] = fmin32(fmax32(c[j], 0), 1) * 255
			}
			pack(c, px)
			if toSRGB != nil {
				px[0], px[1], px[2] = toSRGB[px[0]], toSRGB[px[1]], toSRGB[px[2]]
			}
		}
	}
}
