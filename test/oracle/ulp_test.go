package oracle

import "testing"

// TestULPApart checks ulpApart on the angle of a marker that differed by
// 1 ulp of sinf between glibc and okage (D26), and on texts that differ in
// other ways.
func TestULPApart(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want bool
	}{
		{"transform=\"matrix(-0.2897838 1 0 1 0 0)\"", "transform=\"matrix(-0.28978378 1 0 1 0 0)\"", true},
		{"x=\"1\" y=\"2\"", "x=\"1\" y=\"2\"", false},
		{"x=\"0.5\"", "x=\"0.6\"", false},
		{"x=\"1\"", "y=\"1\"", false},
		{"x=\"-0\"", "x=\"0\"", false},
		{"x=\"1 2\"", "x=\"1\"", false},
		{"no numbers", "no number", false},
	} {
		if got := ulpApart([]byte(c.a), []byte(c.b)); got != c.want {
			t.Errorf("ulpApart(%q, %q) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}
