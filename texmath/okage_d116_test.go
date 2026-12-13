package texmath

import (
	"math"
	"testing"
)

// This file ports no test of go-tex/math. It tests WithDisplayOperatorHeight
// of D116.

// TestDisplayOperatorHeight checks that a display operator that is shorter
// than the least height grows to it by the same length above and below, that
// a taller operator and an operator in text style do not change, and that
// the limits move out with the box.
func TestDisplayOperatorHeight(t *testing.T) {
	face := testFace(t)
	const size = 10
	unit := float64(size) / float64(face.Upem())
	const least = 2000
	near := func(a, b float64) bool { return math.Abs(a-b) < 1e-9 }
	for _, tex := range []string{`\sum`, `\prod`, `\bigcup`, `\bigoplus`} {
		plain := mustLayout(t, tex, size, Display)
		grown, err := LayoutTeX(tex, face, size, Display, WithDisplayOperatorHeight(least))
		if err != nil {
			t.Fatal(err)
		}
		if got, want := grown.Height+grown.Depth, least*unit; !near(got, want) {
			t.Errorf("%s: the height and the depth are %.4f, want %.4f", tex, got, want)
		}
		if !near(grown.Height-plain.Height, grown.Depth-plain.Depth) {
			t.Errorf("%s: the box grew by %.4f above and %.4f below, want the same", tex, grown.Height-plain.Height, grown.Depth-plain.Depth)
		}
		text, err := LayoutTeX(tex, face, size, Text, WithDisplayOperatorHeight(least))
		if err != nil {
			t.Fatal(err)
		}
		if plainText := mustLayout(t, tex, size, Text); !near(text.Height, plainText.Height) || !near(text.Depth, plainText.Depth) {
			t.Errorf("%s: the option changed the operator in text style", tex)
		}
	}
	// An operator that is taller than the least height does not change.
	plain := mustLayout(t, `\int`, size, Display)
	if plain.Height+plain.Depth <= 1000*unit {
		t.Fatalf(`\int is %.4f tall, want more than 1000 units`, plain.Height+plain.Depth)
	}
	tall, err := LayoutTeX(`\int`, face, size, Display, WithDisplayOperatorHeight(1000))
	if err != nil {
		t.Fatal(err)
	}
	if !near(tall.Height, plain.Height) || !near(tall.Depth, plain.Depth) {
		t.Errorf(`\int changed: %.4f and %.4f, want %.4f and %.4f`, tall.Height, tall.Depth, plain.Height, plain.Depth)
	}
	// The limits move out with the box.
	plain = mustLayout(t, `\sum_{i}^{n}`, size, Display)
	grown, err := LayoutTeX(`\sum_{i}^{n}`, face, size, Display, WithDisplayOperatorHeight(least))
	if err != nil {
		t.Fatal(err)
	}
	op := mustLayout(t, `\sum`, size, Display)
	pad := (least*unit - op.Height - op.Depth) / 2
	if !near(grown.Height-plain.Height, pad) || !near(grown.Depth-plain.Depth, pad) {
		t.Errorf("the limits moved by %.4f and %.4f, want %.4f", grown.Height-plain.Height, grown.Depth-plain.Depth, pad)
	}
}
