// Copyright 2022 The subsetter Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package subsetter

import (
	"encoding/binary"
	"testing"
)

// TestFontRefExtendedTTCDirectoryList is the part of
// extended_ttc_directory_list_takes_precedence in read-fonts 0.47 src/lib.rs
// that FontRef::from_index covers. read-fonts 0.47 came with subsetter
// e7db1a2. A collection of version 1.1 or 2.1 takes the extended array of the
// offsets of its fonts, and not the original array.
func TestFontRefExtendedTTCDirectoryList(t *testing.T) {
	be32 := func(b []byte, v uint32) []byte { return binary.BigEndian.AppendUint32(b, v) }
	for _, major := range []uint16{1, 2} {
		for _, legacyCount := range []uint32{0, 1} {
			extendedStart := 12 + int(legacyCount)*4
			if major == 2 {
				extendedStart += 12
			}
			firstDirectory := extendedStart + 12
			secondDirectory := firstDirectory + 12
			bytes := []byte("ttcf")
			bytes = binary.BigEndian.AppendUint16(bytes, major)
			bytes = binary.BigEndian.AppendUint16(bytes, 1)
			bytes = be32(bytes, legacyCount)
			if legacyCount != 0 {
				bytes = be32(bytes, uint32(firstDirectory))
			}
			if major == 2 {
				// Nonzero DSIG fields must not be confused with numFonts2.
				bytes = be32(bytes, 0x44534947)
				bytes = be32(bytes, 8)
				bytes = be32(bytes, uint32(secondDirectory+12))
			}
			bytes = be32(bytes, 2)
			bytes = be32(bytes, uint32(secondDirectory))
			bytes = be32(bytes, uint32(firstDirectory))
			bytes = be32(bytes, 0x00010000)
			bytes = append(bytes, make([]byte, 8)...)
			bytes = be32(bytes, 0x4F54544F)
			bytes = append(bytes, make([]byte, 16)...)

			for index, want := range []uint32{0x4F54544F, 0x00010000} {
				ref, ok := fontRefFromIndex(bytes, uint32(index))
				if !ok {
					t.Fatalf("version %d.1, %d legacy fonts: the font %d cannot be read", major, legacyCount, index)
				}
				dir := secondDirectory
				if index == 1 {
					dir = firstDirectory
				}
				if got := binary.BigEndian.Uint32(ref.data[dir:]); got != want {
					t.Errorf("version %d.1, %d legacy fonts: the font %d has the version %#x, want %#x",
						major, legacyCount, index, got, want)
				}
			}
			if _, ok := fontRefFromIndex(bytes, 2); ok {
				t.Errorf("version %d.1, %d legacy fonts: the font 2 can be read", major, legacyCount)
			}
			// A missing extended list is malformed, not a legacy fallback.
			for n := extendedStart; n < firstDirectory; n++ {
				if _, ok := fontRefFromIndex(bytes[:n], 0); ok {
					t.Errorf("version %d.1, %d legacy fonts: %d bytes can be read", major, legacyCount, n)
				}
			}
			empty := append([]byte(nil), bytes...)
			binary.BigEndian.PutUint32(empty[extendedStart:], 0)
			if _, ok := fontRefFromIndex(empty, 0); ok {
				t.Errorf("version %d.1, %d legacy fonts: an empty collection gives a font", major, legacyCount)
			}
			huge := append([]byte(nil), bytes...)
			binary.BigEndian.PutUint32(huge[extendedStart:], 0xFFFFFFFF)
			if _, ok := fontRefFromIndex(huge, 0); ok {
				t.Errorf("version %d.1, %d legacy fonts: a huge collection gives a font", major, legacyCount)
			}
		}
	}
}
