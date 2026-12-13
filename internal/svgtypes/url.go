// Copyright 2026 the SVG Types Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package svgtypes

// This file ports svgtypes src/url.rs.

import (
	"strings"
	"unicode/utf8"

	"github.com/xo/okage"
)

// PercentDecode is percent_decode in svgtypes src/url.rs.
//
// [Percent-decodes] a URL string.
//
// A `%` that is not followed by two hex digits is kept as is.
//
// Returns [`Error::InvalidValue`] when the decoded bytes are not valid UTF-8.
//
// Port: upstream returns a Cow that borrows text when it holds no `%`. Go
// returns text itself in that case.
//
// [Percent-decodes]: https://url.spec.whatwg.org/#percent-decode
func PercentDecode(text string) (string, error) {
	if !strings.Contains(text, "%") {
		return text, nil
	}

	hex := func(b byte) (byte, bool) {
		switch {
		case b >= '0' && b <= '9':
			return b - '0', true
		case b >= 'a' && b <= 'f':
			return b - 'a' + 10, true
		case b >= 'A' && b <= 'F':
			return b - 'A' + 10, true
		}
		return 0, false
	}

	bytes := []byte(text)
	decoded := make([]byte, 0, len(bytes))
	i := 0
	for i < len(bytes) {
		if bytes[i] == '%' && i+2 < len(bytes) {
			hi, hiOK := hex(bytes[i+1])
			lo, loOK := hex(bytes[i+2])
			if hiOK && loOK {
				decoded = append(decoded, hi<<4|lo)
				i += 3
				continue
			}
		}

		decoded = append(decoded, bytes[i])
		i++
	}

	if !utf8.Valid(decoded) {
		return "", okage.ErrSVGTypesInvalidValue
	}
	return string(decoded), nil
}
