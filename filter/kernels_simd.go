// Copyright 2026 the filtra Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package filter

import (
	"math"

	"github.com/xo/okage/internal/wide"
)

// This file ports filtra_kernels src/simd.rs at the level Fallback of
// fearless_simd, which computes each lane of a vector alone with the
// arithmetic of Rust (D108). A function of a vector of pixels here works on
// one pixel, or on one lane, because each lane of these functions is
// computed alone. mul_add of Fallback multiplies and then adds, so the port
// writes float32(a*b) + c (D16).
//
// The struct Wide of filtra holds the channels R and B of 8 pixels in its
// even half and G and A in its odd half, as 16-bit lanes. A pixel of it here
// is [4]uint16, in the order R, G, B, A.

// zeroPixel is a transparent pixel, which a missing input reads.
var zeroPixel = [4]byte{}

// loadWide is Wide::load in filtra_kernels src/simd.rs, for one pixel.
func loadWide(p []byte) [4]uint16 {
	return [4]uint16{uint16(p[0]), uint16(p[1]), uint16(p[2]), uint16(p[3])}
}

// storeWide is Wide::store in filtra_kernels src/simd.rs, for one pixel. A
// lane of the even half and the lane of the odd half above it make one
// 16-bit value, so a value above 255 in the even half reaches the byte of
// the odd half, as in filtra.
func storeWide(out []byte, c [4]uint16) {
	low := c[0] | c[1]<<8
	high := c[2] | c[3]<<8
	out[0], out[1], out[2], out[3] = byte(low), byte(low>>8), byte(high), byte(high>>8)
}

// combine is combine in filtra_kernels src/simd.rs, for one pixel.
func combine(source, backdrop [4]uint16, f func(cs, sa, cb, ba uint16) uint16) [4]uint16 {
	sa, ba := source[3], backdrop[3]
	return [4]uint16{
		f(source[0], sa, backdrop[0], ba),
		f(source[1], sa, backdrop[1], ba),
		f(source[2], sa, backdrop[2], ba),
		f(source[3], sa, backdrop[3], ba),
	}
}

// div255 is div255 in filtra_kernels src/simd.rs, for one lane. It is exact
// for x up to 255².
func div255(x uint16) uint16 {
	x += 128
	return (x + (x >> 8)) >> 8
}

// sourceOver is source_over in filtra_kernels src/simd.rs, for one lane.
func sourceOver(cs, sa, cb, _ uint16) uint16 {
	return cs + div255(cb*(255-sa))
}

// forEachChunk is for_each_chunk in filtra_kernels src/simd.rs with one
// input, for each pixel. A missing input, which is nil, reads transparent
// pixels.
func forEachChunk(input, output []byte, f func(input, output []byte)) {
	for i := 0; i+4 <= len(output); i += 4 {
		in := zeroPixel[:]
		if input != nil {
			in = input[i : i+4 : i+4]
		}
		f(in, output[i:i+4:i+4])
	}
}

// forEachChunk2 is for_each_chunk in filtra_kernels src/simd.rs with two
// inputs, for each pixel.
func forEachChunk2(a, b, output []byte, f func(a, b, output []byte)) {
	for i := 0; i+4 <= len(output); i += 4 {
		pa, pb := zeroPixel[:], zeroPixel[:]
		if a != nil {
			pa = a[i : i+4 : i+4]
		}
		if b != nil {
			pb = b[i : i+4 : i+4]
		}
		f(pa, pb, output[i:i+4:i+4])
	}
}

// forEachPixelChunk is for_each_pixel_chunk in filtra_kernels src/simd.rs
// with one input, for each pixel.
func forEachPixelChunk(input kernelSource, dst kernelTarget, f func(input, output []byte)) {
	forEachSegment(dst, []IntRect{input.rect()}, func(y, x0, x1 int32, output []byte) {
		forEachChunk(input.row(y, x0, x1), output, f)
	})
}

// forEachPixelChunk2 is for_each_pixel_chunk in filtra_kernels src/simd.rs
// with two inputs, for each pixel.
func forEachPixelChunk2(a, b kernelSource, dst kernelTarget, f func(a, b, output []byte)) {
	forEachSegment(dst, []IntRect{a.rect(), b.rect()}, func(y, x0, x1 int32, output []byte) {
		forEachChunk2(a.row(y, x0, x1), b.row(y, x0, x1), output, f)
	})
}

// unpack is unpack in filtra_kernels src/simd.rs, for one pixel.
func unpack(p []byte) [4]float32 {
	return [4]float32{float32(p[0]), float32(p[1]), float32(p[2]), float32(p[3])}
}

// pack is pack in filtra_kernels src/simd.rs, for one pixel. Each channel
// turns into an int32 that is shifted into its byte, so a value out of the
// range of a byte reaches the other bytes, as in filtra.
func pack(channels [4]float32, out []byte) {
	channel := func(value float32, shift uint) uint32 {
		return uint32(wide.TruncI32(value+0.5)) << shift
	}
	v := channel(channels[0], 0) | channel(channels[1], 8) | channel(channels[2], 16) | channel(channels[3], 24)
	out[0], out[1], out[2], out[3] = byte(v), byte(v>>8), byte(v>>16), byte(v>>24)
}

// unpremultiply is unpremultiply in filtra_kernels src/simd.rs, for one
// pixel.
func unpremultiply(channels [4]float32) [4]float32 {
	r, g, b, a := channels[0], channels[1], channels[2], channels[3]
	scale := 1 / fmax32(a, 1)

	return [4]float32{r * scale, g * scale, b * scale, a * (1.0 / 255.0)}
}

// premultiply is premultiply in filtra_kernels src/simd.rs, for one pixel.
func premultiply(channels [4]float32) [4]float32 {
	r, g, b, a := channels[0], channels[1], channels[2], channels[3]
	alpha := fmin32(fmax32(a, 0), 1) * 255
	color := func(value float32) float32 {
		return fmin32(fmax32(value, 0), 1) * alpha
	}

	return [4]float32{color(r), color(g), color(b), alpha}
}

// powSIMD is pow in filtra_kernels src/simd.rs, for one lane. It takes the
// suffix SIMD, because the name pow is too general for the package (D10).
func powSIMD(base, exponent float32) float32 {
	// `0⁰` is 1, while `0 × log2(0)` would be NaN.
	if exponent == 0 {
		return 1
	}

	return exp2SIMD(log2SIMD(base) * exponent)
}

// ln2F32 is core::f32::consts::LN_2.
const ln2F32 float32 = math.Ln2

// log2SIMD is log2 in filtra_kernels src/simd.rs, for one lane.
//
// Writes `x = m · 2^k` with `m` in [√½, √2), where `t = (m − 1) / (m + 1)` stays within ±0.172, so
// that the series `log2(m) = 2 / ln 2 · (t + t³/3 + t⁵/5 + …)` is exact to about 1e-9 after `t⁹`.
func log2SIMD(x float32) float32 {
	bits := int32(math.Float32bits(x))
	k := (bits - 0x3f3504f3) >> 23
	m := math.Float32frombits(uint32(bits - (k << 23)))
	t := (m - 1) / (m + 1)
	t2 := t * t
	c := func(n float32) float32 {
		ln2 := ln2F32
		return 2 / (n * ln2)
	}
	series := float32(t2*c(9)) + c(7)
	series = float32(t2*series) + c(5)
	series = float32(t2*series) + c(3)
	series = float32(t2*series) + c(1)
	log := float32(t*series) + float32(k)

	if x > 0 {
		return log
	}
	return float32(math.Inf(-1))
}

// exp2SIMD is exp2 in filtra_kernels src/simd.rs, for one lane.
//
// Writes `x = n + f` with a whole `n` and `|f| ≤ ½`, and takes `2^f = e^(f ln 2)` from its Taylor
// series, which is exact to about 1e-8 after the seventh power.
func exp2SIMD(x float32) float32 {
	x = fmin32(fmax32(x, -126), 126)
	n := round32(x)
	f := (x - n) * ln2F32
	series := float32(1)

	for k := 7; k >= 1; k-- {
		inv := 1 / float32(k)
		series = float32(float32(f*inv)*series) + 1
	}

	scale := math.Float32frombits(uint32((wide.TruncI32(n) + 127) << 23))

	return series * scale
}
