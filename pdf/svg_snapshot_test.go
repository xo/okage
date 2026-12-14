// Copyright 2024 The krilla Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package pdf_test

import (
	"fmt"
	"testing"

	"github.com/xo/okage/path"
	"github.com/xo/okage/pdf"
	"github.com/xo/okage/pdfsvg"
	"github.com/xo/okage/svg"
)

// The tests of this file are snapshot tests of krilla tests/src/svg.rs. They
// draw with pdfsvg, so they are in the package pdf_test, which can import
// pdfsvg.

// clipPathSVG is clip_path_svg of krilla tests/src/svg.rs.
func clipPathSVG(t *testing.T, name, defs string) {
	t.Helper()
	data := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="200" height="200">
            <defs>%s</defs>
            <rect width="200" height="200" clip-path="url(#c)"/>
        </svg>`, defs)
	tree, err := svg.FromStr(data)
	if err != nil {
		t.Fatal(err)
	}
	d, s := pdf.TextSnapshotPage(t)
	size, _ := path.SizeFromWH(200, 200)
	pdfsvg.Draw(s, tree, size)
	pdf.CheckSnapshotDecoded(t, name, d)
}

// TestSVGClipPath is the snapshot tests svg_clip_path_single_path,
// svg_clip_path_evenodd, svg_clip_path_multiple_paths and
// svg_clip_path_on_clip_path of krilla tests/src/svg.rs.
func TestSVGClipPath(t *testing.T) {
	for _, c := range []struct{ name, defs string }{
		{"svg_clip_path_single_path", `<clipPath id="c"><rect x="20" y="20" width="100" height="100"/></clipPath>`},
		{"svg_clip_path_evenodd", `<clipPath id="c"><path clip-rule="evenodd" d="M20 20H180V180H20Z M60 60H140V140H60Z"/></clipPath>`},
		{"svg_clip_path_multiple_paths", `<clipPath id="c">
            <rect x="20" y="20" width="100" height="100"/>
            <rect x="80" y="80" width="100" height="100"/>
        </clipPath>`},
		{"svg_clip_path_on_clip_path", `<clipPath id="d"><rect x="60" y="60" width="120" height="120"/></clipPath>
        <clipPath id="c" clip-path="url(#d)"><rect x="20" y="20" width="100" height="100"/></clipPath>`},
	} {
		t.Run(c.name, func(t *testing.T) {
			clipPathSVG(t, c.name, c.defs)
		})
	}
}
