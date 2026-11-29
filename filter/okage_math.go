// Copyright 2026 Kenneth Shaw
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package filter

import "math"

// This file ports no file of filtra. It holds the methods of the floats of
// Rust that filtra calls, with the same results, and the type Optional for
// an Option of Rust.

// Optional is an Option of Rust: a value and whether it is set.
type Optional[T any] struct {
	// Value is the value. It means nothing when Valid is false.
	Value T
	// Valid reports whether the value is set.
	Valid bool
}

// Some returns an Optional that holds v.
func Some[T any](v T) Optional[T] {
	return Optional[T]{Value: v, Valid: true}
}

// Or returns the value of o, or v when o holds no value. It is the method
// unwrap_or of an Option of Rust.
func (o Optional[T]) Or(v T) T {
	if o.Valid {
		return o.Value
	}
	return v
}

// fmax32 is f32::max of Rust. If one value is NaN, it returns the other.
func fmax32(a, b float32) float32 {
	switch {
	case a != a:
		return b
	case b != b:
		return a
	case a > b:
		return a
	}
	return b
}

// fmin32 is f32::min of Rust. If one value is NaN, it returns the other.
func fmin32(a, b float32) float32 {
	switch {
	case a != a:
		return b
	case b != b:
		return a
	case a < b:
		return a
	}
	return b
}

// fmin64 is f64::min of Rust. If one value is NaN, it returns the other.
func fmin64(a, b float64) float64 {
	switch {
	case a != a:
		return b
	case b != b:
		return a
	case a < b:
		return a
	}
	return b
}

// clamp32 is f32::clamp of Rust. A NaN stays NaN.
func clamp32(v, lo, hi float32) float32 {
	if v < lo {
		v = lo
	}
	if v > hi {
		v = hi
	}
	return v
}

// round32 is f32::round of Rust, which rounds half away from 0.
func round32(v float32) float32 {
	return float32(math.Round(float64(v)))
}

// floor32 is f32::floor of Rust.
func floor32(v float32) float32 {
	return float32(math.Floor(float64(v)))
}

// ceil32 is f32::ceil of Rust.
func ceil32(v float32) float32 {
	return float32(math.Ceil(float64(v)))
}

// sqrt32 is f32::sqrt of Rust. The square root of a float64 rounds to the
// correct float32.
func sqrt32(v float32) float32 {
	return float32(math.Sqrt(float64(v)))
}

// abs32 is f32::abs of Rust.
func abs32(v float32) float32 {
	return float32(math.Abs(float64(v)))
}

// toRadians32 is f32::to_radians of Rust.
func toRadians32(v float32) float32 {
	const radsPerDeg = float32(math.Pi) / 180
	return v * radsPerDeg
}

// clampI64 is i64::clamp of Rust.
func clampI64(v, lo, hi int64) int64 {
	return min(max(v, lo), hi)
}

// divEuclid2 is i64::div_euclid of Rust by 2, the one divisor that filtra
// takes.
func divEuclid2(a int64) int64 {
	return a >> 1
}

// remEuclid64 is i64::rem_euclid of Rust.
func remEuclid64(a, b int64) int64 {
	r := a % b
	if r < 0 {
		if b < 0 {
			r -= b
		} else {
			r += b
		}
	}
	return r
}

// saturatingSub64 is i64::saturating_sub of Rust.
func saturatingSub64(a, b int64) int64 {
	r := a - b
	if (b > 0 && r > a) || (b < 0 && r < a) {
		if b > 0 {
			return math.MinInt64
		}
		return math.MaxInt64
	}
	return r
}

// saturatingAdd64 is i64::saturating_add of Rust.
func saturatingAdd64(a, b int64) int64 {
	r := a + b
	if (b > 0 && r < a) || (b < 0 && r > a) {
		if b > 0 {
			return math.MaxInt64
		}
		return math.MinInt64
	}
	return r
}
