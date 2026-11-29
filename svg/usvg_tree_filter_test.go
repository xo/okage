// Copyright 2018 the Resvg Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package svg

import (
	"testing"

	"github.com/xo/okage/filter"
)

// usvg src/tree/filter.rs has no tests.

func TestFilterRect(t *testing.T) {
	f := &Filter{id: "f", Filter: filter.NewFilter[*Group](filter.NewRect(1, 2, 3, 4))}
	if want, got := testNonZeroRect(t, 1, 2, 3, 4), f.Rect(); got != want {
		t.Errorf("Rect() = %v, want %v", got, want)
	}
	if f.ID() != "f" {
		t.Errorf("ID() = %q", f.ID())
	}
}

func TestDefaultColorInterpolation(t *testing.T) {
	if DefaultColorInterpolation() != ColorInterpolationLinearRGB {
		t.Error("DefaultColorInterpolation is wrong")
	}
}
