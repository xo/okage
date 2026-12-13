// Copyright 2018 the Kurbo Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package kurbo

import (
	"math"
	"testing"
)

// The tests of kurbo kurbo/src/common.rs. The tests test_solve_cubic,
// test_solve_quadratic and test_solve_quartic are not ported, because the
// subset has no polynomial solvers.

func TestSolveItp(t *testing.T) {
	f := func(x float64) float64 { return Powi(x, 3) - x - 2.0 }
	x := SolveItp(f, 1., 2., 1e-12, 0, 0.2, f(1.), f(2.))
	if !(math.Abs(f(x)) < 6e-12) {
		t.Errorf("f(%v) = %v", x, f(x))
	}
}

// TestSolveItpTinyEpsilon is test_solve_itp_tiny_epsilon.
//
// Regression test for #602: epsilon was unreasonably small.
func TestSolveItpTinyEpsilon(t *testing.T) {
	calls := 0
	f := func(x float64) float64 { return Powi(x, 3) - x - 2.0 }
	fCounted := func(x float64) float64 {
		calls++
		if calls >= 200 {
			panic("solve_itp did not converge")
		}
		return f(x)
	}
	for _, epsilon := range []float64{1e-24, 0.0, -1.0, math.NaN()} {
		calls = 0
		x := SolveItp(fCounted, 1., 2., epsilon, 1, 0.2, f(1.), f(2.))
		if !(math.Abs(f(x)) < 1e-14) {
			t.Errorf("epsilon %v: f(%v) = %v", epsilon, x, f(x))
		}
	}
}

// TestSolveItpSubnormal is test_solve_itp_subnormal.
//
// The epsilon floor must not exceed what is attainable with subnormals.
func TestSolveItpSubnormal(t *testing.T) {
	b := 1e-308
	epsilon := 1e-320
	f := func(x float64) float64 { return x/b - 0.25 }
	x := SolveItp(f, 0.0, b, epsilon, 1, 0.2/b, f(0.0), f(b))
	if !(math.Abs(x-0.25*b) <= epsilon) {
		t.Errorf("x = %v, want %v within %v", x, 0.25*b, epsilon)
	}
}

func TestInvArclen(t *testing.T) {
	c := NewCubicBez(
		NewPoint(0.0, 0.0),
		NewPoint(100.0/3.0, 0.0),
		NewPoint(200.0/3.0, 100.0/3.0),
		NewPoint(100.0, 100.0),
	)
	target := 100.0
	_ = SolveItp(
		func(tt float64) float64 { return c.Subsegment(0.0, tt).Arclen(1e-9) - target },
		0.,
		1.,
		1e-6,
		1,
		0.2,
		-target,
		c.Arclen(1e-9)-target,
	)
}

// TestPowi checks that Powi multiplies in the order of __powidf2.
func TestPowi(t *testing.T) {
	x := 1.1
	if got, want := Powi(x, 2), x*x; got != want {
		t.Errorf("Powi(x, 2) = %v, want %v", got, want)
	}
	if got, want := Powi(x, 3), float64(x*x)*x; got != want {
		t.Errorf("Powi(x, 3) = %v, want %v", got, want)
	}
	x2 := x * x
	x4 := x2 * x2
	if got, want := Powi(x, 6), x2*x4; got != want {
		t.Errorf("Powi(x, 6) = %v, want %v", got, want)
	}
	if got, want := Powi(x, -2), 1/(x*x); got != want {
		t.Errorf("Powi(x, -2) = %v, want %v", got, want)
	}
	if got := Powi(x, 0); got != 1 {
		t.Errorf("Powi(x, 0) = %v, want 1", got)
	}
}

// TestMinMaxF64 checks the rules of f64::min and f64::max for NaN.
func TestMinMaxF64(t *testing.T) {
	nan := math.NaN()
	if got := maxF64(nan, 1); got != 1 {
		t.Errorf("maxF64(NaN, 1) = %v", got)
	}
	if got := maxF64(1, nan); got != 1 {
		t.Errorf("maxF64(1, NaN) = %v", got)
	}
	if got := minF64(nan, 1); got != 1 {
		t.Errorf("minF64(NaN, 1) = %v", got)
	}
	if got := minF64(2, 1); got != 1 {
		t.Errorf("minF64(2, 1) = %v", got)
	}
}
