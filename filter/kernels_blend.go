// Copyright 2026 the filtra Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package filter

// This file ports filtra_kernels src/blend.rs.

// blend is blend in filtra_kernels src/blend.rs: feBlend and
// mix-blend-mode.
func blend(src, backdrop kernelSource, dst kernelTarget, mode BlendMode, composite bool) {
	inputs := [2]kernelSource{src, backdrop}

	switch mode {
	case BlendModeColorDodge, BlendModeColorBurn, BlendModeSoftLight, BlendModeHue,
		BlendModeSaturation, BlendModeColor, BlendModeLuminosity:
		floatBlend(inputs, composite, dst, func(s, b [4]float32) [3]float32 {
			return floatMixed(mode, s, b)
		})
	default:
		integerBlend(inputs, composite, dst, func(cs, sa, cb, ba uint16) uint16 {
			return integerMixed(mode, cs, sa, cb, ba)
		})
	}
}

// integerMixed is integer_mixed in filtra_kernels src/blend.rs, for one
// lane.
func integerMixed(mode BlendMode, cs, sa, cb, ba uint16) uint16 {
	switch mode {
	case BlendModeMultiply:
		return cs * cb
	case BlendModeScreen:
		return cs*ba + cb*sa - cs*cb
	case BlendModeOverlay:
		return mixedHardLight(cb, ba, cs, sa)
	case BlendModeDarken:
		return min(cs*ba, cb*sa)
	case BlendModeLighten:
		return max(cs*ba, cb*sa)
	case BlendModeHardLight:
		return mixedHardLight(cs, sa, cb, ba)
	case BlendModeDifference:
		s, b := cs*ba, cb*sa
		return max(s, b) - min(s, b)
	case BlendModeExclusion:
		return cs*ba + cb*sa - ((cs * cb) << 1)
	}
	return cs * ba
}

// floatMixed is float_mixed in filtra_kernels src/blend.rs, for one pixel.
func floatMixed(mode BlendMode, s, b [4]float32) [3]float32 {
	switch mode {
	case BlendModeColorDodge:
		return [3]float32{
			dodge(s[0], s[3], b[0], b[3]),
			dodge(s[1], s[3], b[1], b[3]),
			dodge(s[2], s[3], b[2], b[3]),
		}
	case BlendModeColorBurn:
		return [3]float32{
			burn(s[0], s[3], b[0], b[3]),
			burn(s[1], s[3], b[1], b[3]),
			burn(s[2], s[3], b[2], b[3]),
		}
	case BlendModeSoftLight:
		both := s[3] * b[3]
		us, ub := unpremultiply(s), unpremultiply(b)
		return [3]float32{
			soft(us[0], ub[0]) * both,
			soft(us[1], ub[1]) * both,
			soft(us[2], ub[2]) * both,
		}
	case BlendModeHue:
		ss, sb, bound := scaled(s, b)
		return setLum(setSat(ss, sat(sb)), lum(sb), bound)
	case BlendModeSaturation:
		ss, sb, bound := scaled(s, b)
		return setLum(setSat(sb, sat(ss)), lum(sb), bound)
	case BlendModeColor:
		ss, sb, bound := scaled(s, b)
		return setLum(ss, lum(sb), bound)
	}
	ss, sb, bound := scaled(s, b)
	return setLum(sb, lum(ss), bound)
}

// integerBlend is integer in filtra_kernels src/blend.rs. It takes the
// suffix of its module, because the name integer is too general for the
// package (D10).
func integerBlend(inputs [2]kernelSource, composite bool, dst kernelTarget, mixed func(cs, sa, cb, ba uint16) uint16) {
	var backdrop uint16
	if composite {
		backdrop = 0xffff
	}
	blended := func(cs, sa, cb, ba, mixed uint16) uint16 {
		// The result is at most 255²·αo, so wrapping arithmetic gives it exactly even where a
		// term overflows.
		return div255(cs*(255-ba) + mixed + ((cb * (255 - sa)) & backdrop))
	}

	forEachPixelChunk2(inputs[0], inputs[1], dst, func(sp, bp, output []byte) {
		s, b := loadWide(sp), loadWide(bp)
		sa, ba := s[3], b[3]
		// With `αs·αb` as its mixed value, the alpha channel follows the same formula as the
		// colors.
		storeWide(output, [4]uint16{
			blended(s[0], sa, b[0], ba, mixed(s[0], sa, b[0], ba)),
			blended(s[1], sa, b[1], ba, mixed(s[1], sa, b[1], ba)),
			blended(s[2], sa, b[2], ba, mixed(s[2], sa, b[2], ba)),
			blended(s[3], sa, b[3], ba, sa*ba),
		})
	})
}

// floatBlend is float in filtra_kernels src/blend.rs. It takes the suffix of
// its module, because the name float is too general for the package (D10).
func floatBlend(inputs [2]kernelSource, composite bool, dst kernelTarget, mixed func(s, b [4]float32) [3]float32) {
	var backdropFactor float32
	if composite {
		backdropFactor = 1
	}

	forEachPixelChunk2(inputs[0], inputs[1], dst, func(sp, bp, output []byte) {
		s, b := unpack(sp), unpack(bp)
		m := mixed(s, b)
		both := s[3] * b[3]
		source := 255 - b[3]
		backdrop := (255 - s[3]) * backdropFactor
		channel := func(i int) float32 {
			mi := fmin32(fmax32(m[i], 0), both)
			inner := float32(b[i]*backdrop) + mi
			return (float32(s[i]*source) + inner) * (1.0 / 255.0)
		}

		pack([4]float32{
			channel(0),
			channel(1),
			channel(2),
			float32(float32(b[3]*backdrop)*(1.0/255.0)) + s[3],
		}, output)
	})
}

// mixedHardLight is mixed_hard_light in filtra_kernels src/blend.rs, for one
// lane: αs·αb·HardLight(Cb, Cs) in units of 255².
func mixedHardLight(cs, sa, cb, ba uint16) uint16 {
	multiply := (cs * cb) << 1
	screen := sa*ba - (((ba - cb) * (sa - cs)) << 1)

	if cs<<1 <= sa {
		return multiply
	}
	return screen
}

// scaled is scaled in filtra_kernels src/blend.rs, for one pixel.
func scaled(s, b [4]float32) ([3]float32, [3]float32, float32) {
	// The non-separable functions scale with their input when the range of colors scales with it,
	// so they can run on `Cs` and `Cb` scaled by `αs·αb`, which needs no division by the alphas.
	return [3]float32{s[0] * b[3], s[1] * b[3], s[2] * b[3]},
		[3]float32{b[0] * s[3], b[1] * s[3], b[2] * s[3]},
		s[3] * b[3]
}

// dodge is dodge in filtra_kernels src/blend.rs, for one lane.
func dodge(cs, sa, cb, ba float32) float32 {
	both := sa * ba
	mixed := both
	if !(cs >= sa) {
		mixed = fmin32(cb*sa*sa/(sa-cs), both)
	}

	if cb <= 0 {
		return 0
	}
	return mixed
}

// burn is burn in filtra_kernels src/blend.rs, for one lane.
func burn(cs, sa, cb, ba float32) float32 {
	both := float32(sa * ba)
	mixed := both - fmin32((ba-cb)*sa*sa/cs, both)
	if cs <= 0 {
		mixed = 0
	}

	if cb >= ba {
		return both
	}
	return mixed
}

// soft is soft in filtra_kernels src/blend.rs, for one lane.
func soft(s, b float32) float32 {
	var d float32
	if b <= 0.25 {
		t := float32(b*16) + -12
		d = (float32(t*b) + 4) * b
	} else {
		d = sqrt32(b)
	}
	darken := b - float32(float32((1-2*s)*b)*(1-b))
	lighten := float32((2*s-1)*(d-b)) + b

	if s <= 0.5 {
		return darken
	}
	return lighten
}

// lum is lum in filtra_kernels src/blend.rs, for one pixel.
func lum(c [3]float32) float32 {
	inner := float32(c[1]*0.59) + float32(c[2]*0.11)
	return float32(c[0]*0.3) + inner
}

// sat is sat in filtra_kernels src/blend.rs, for one pixel.
func sat(c [3]float32) float32 {
	return fmax32(fmax32(c[0], c[1]), c[2]) - fmin32(fmin32(c[0], c[1]), c[2])
}

// setLum is set_lum in filtra_kernels src/blend.rs, for one pixel.
func setLum(color [3]float32, l, bound float32) [3]float32 {
	d := l - lum(color)
	r, g, b := color[0]+d, color[1]+d, color[2]+d
	n, x := fmin32(fmin32(r, g), b), fmax32(fmax32(r, g), b)
	// Both steps of `ClipColor` scale the color around `l` by a factor that is the same for every
	// component, so they combine into one scale per pixel.
	low, high := float32(1), float32(1)
	if n < 0 {
		low = l / (l - n)
	}
	if x > bound {
		high = (bound - l) / (x - l)
	}
	scale := low * high

	return [3]float32{
		float32((r-l)*scale) + l,
		float32((g-l)*scale) + l,
		float32((b-l)*scale) + l,
	}
}

// setSat is set_sat in filtra_kernels src/blend.rs, for one pixel.
func setSat(color [3]float32, s float32) [3]float32 {
	r, g, b := color[0], color[1], color[2]
	n, x := fmin32(fmin32(r, g), b), fmax32(fmax32(r, g), b)
	// Moving the minimum to 0 and scaling by `s / (max − min)` sets the maximum to `s` and the
	// middle component as `SetSat` does, without sorting the components.
	scale := s / (x - n)

	if !(x > n) {
		return [3]float32{}
	}
	return [3]float32{(r - n) * scale, (g - n) * scale, (b - n) * scale}
}
