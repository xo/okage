// Copyright 2026 the SVG Types Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package svgtypes

import (
	"errors"
	"testing"

	"github.com/xo/okage"
)

// The tests of svgtypes src/url.rs.

func TestPercentDecode(t *testing.T) {
	tests := []struct {
		name, text, want string
		err              error
	}{
		{"no_escapes", "image.png", "image.png", nil},
		{"space", "my%20image.png", "my image.png", nil},
		{"utf8", "%E7%BB%86%E8%8A%82.png", "\u7ec6\u8282.png", nil},
		{"lowercase_hex", "%c3%a9.png", "é.png", nil},
		{"lone_percent", "100%.png", "100%.png", nil},
		{"invalid_hex", "%zz%2", "%zz%2", nil},
		{"trailing_percent", "a%", "a%", nil},
		{"invalid_utf8", "%FF.png", "", okage.ErrSVGTypesInvalidValue},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := PercentDecode(tt.text)
			if !errors.Is(err, tt.err) || (tt.err == nil && err != nil) {
				t.Fatalf("PercentDecode(%q) error = %v, want %v", tt.text, err, tt.err)
			}
			if got != tt.want {
				t.Errorf("PercentDecode(%q) = %q, want %q", tt.text, got, tt.want)
			}
		})
	}
}
