// Copyright 2019 the Resvg Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package svg

import (
	"github.com/xo/okage"
	"github.com/xo/okage/internal/wide"
	"github.com/xo/okage/path"
)

// This file ports resvg src/mask.rs.
//
// Port: the function apply of upstream collides with the function apply of
// other modules, so it takes the name of its module, applyMask (D10).
//
// Upstream views the bytes of the pixmap as a slice of RGBA8 of the crate
// rgb. Go cannot do that without the package unsafe (D25), so
// intoLinearRGB steps 4 bytes at a time.

// applyMask is apply in resvg src/mask.rs.
func applyMask(
	mask *Mask,
	ctx *context,
	transform Transform,
	pixmap *okage.Pixmap,
) {
	if len(mask.Root().Children()) == 0 {
		pixmap.Fill(okage.ColorTransparent)
		return
	}

	maskPixmap := mustPixmap(newPixmap(pixmap.Width(), pixmap.Height(), ctx.opt))

	{
		// TODO: only when needed
		// Mask has to be clipped by mask.region
		alphaMask, ok := okage.NewMask(pixmap.Width(), pixmap.Height(), okage.WithLogger(ctx.opt.logger))
		if !ok {
			panic("svg: called Option::unwrap() on a None value")
		}
		alphaMask.FillPath(
			path.PathFromRect(mask.Rect().ToRect()),
			okage.FillRuleWinding,
			true,
			transform,
		)

		m := maskPixmap.AsMut()
		renderNodes(mask.Root(), ctx, transform, &m)

		maskPixmap.ApplyMask(alphaMask)
	}

	if mask, ok := mask.Mask(); ok {
		applyMask(mask, ctx, transform, pixmap)
	}

	var maskType okage.MaskType
	switch mask.Kind() {
	case MaskTypeLuminance:
		maskType = okage.MaskTypeLuminance
	case MaskTypeAlpha:
		maskType = okage.MaskTypeAlpha
	}

	if mask.Kind() == MaskTypeLuminance &&
		mask.ColorInterpolation() == ColorInterpolationLinearRGB {
		intoLinearRGB(maskPixmap.DataMut())
	}

	m := okage.MaskFromPixmap(maskPixmap.AsRef(), maskType, okage.WithLogger(ctx.opt.logger))
	pixmap.ApplyMask(m)
}

// intoLinearRGB is into_linear_rgb in resvg src/mask.rs. data holds
// premultiplied RGBA bytes.
func intoLinearRGB(data []byte) {
	for i := 0; i+4 <= len(data); i += 4 {
		p := data[i : i+4 : i+4]
		a := float32(p[3]) / 255.0
		convert := func(c uint8) uint8 {
			c = srgbToLinearRGBTable[wide.TruncU8(float32(float32(c)/a)+0.5)]
			return wide.TruncU8(float32(float32(c)*a) + 0.5)
		}
		p[0] = convert(p[0])
		p[1] = convert(p[1])
		p[2] = convert(p[2])
	}
}

// srgbToLinearRGBTable is SRGB_TO_LINEAR_RGB_TABLE in resvg src/mask.rs.
// It is a precomputed sRGB to LinearRGB table.
//
//	if (C_srgb <= 0.04045)
//	    C_lin = C_srgb / 12.92;
//	 else
//	    C_lin = pow((C_srgb + 0.055) / 1.055, 2.4);
var srgbToLinearRGBTable = [256]uint8{ //nolint:dupl // a table of upstream
	0, 0, 0, 0, 0, 0, 0, 1, 1, 1, 1, 1, 1, 1, 1, 1,
	1, 1, 2, 2, 2, 2, 2, 2, 2, 2, 3, 3, 3, 3, 3, 3,
	4, 4, 4, 4, 4, 5, 5, 5, 5, 6, 6, 6, 6, 7, 7, 7,
	8, 8, 8, 8, 9, 9, 9, 10, 10, 10, 11, 11, 12, 12, 12, 13,
	13, 13, 14, 14, 15, 15, 16, 16, 17, 17, 17, 18, 18, 19, 19, 20,
	20, 21, 22, 22, 23, 23, 24, 24, 25, 25, 26, 27, 27, 28, 29, 29,
	30, 30, 31, 32, 32, 33, 34, 35, 35, 36, 37, 37, 38, 39, 40, 41,
	41, 42, 43, 44, 45, 45, 46, 47, 48, 49, 50, 51, 51, 52, 53, 54,
	55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70,
	71, 72, 73, 74, 76, 77, 78, 79, 80, 81, 82, 84, 85, 86, 87, 88,
	90, 91, 92, 93, 95, 96, 97, 99, 100, 101, 103, 104, 105, 107, 108, 109,
	111, 112, 114, 115, 116, 118, 119, 121, 122, 124, 125, 127, 128, 130, 131, 133,
	134, 136, 138, 139, 141, 142, 144, 146, 147, 149, 151, 152, 154, 156, 157, 159,
	161, 163, 164, 166, 168, 170, 171, 173, 175, 177, 179, 181, 183, 184, 186, 188,
	190, 192, 194, 196, 198, 200, 202, 204, 206, 208, 210, 212, 214, 216, 218, 220,
	222, 224, 226, 229, 231, 233, 235, 237, 239, 242, 244, 246, 248, 250, 253, 255,
}
