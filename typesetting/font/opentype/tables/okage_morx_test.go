// SPDX-License-Identifier: Unlicense OR BSD-3-Clause

package tables

// okage: this file is not in go-text. It tests the bounds of the offsets of
// a ligature subtable of morx (D73).

import "testing"

// TestMorxLigatureLargeOffsets checks that an offset of 2^31 or more is
// past the end of the table. With an int of 32 bits, int(offset) of such an
// offset is negative, and the bound check of go-text let the slice panic.
func TestMorxLigatureLargeOffsets(t *testing.T) {
	src := make([]byte, 16)
	for _, offset := range []Offset32{0x80000000, 0xFFFFFFFF} {
		lig := MorxSubtableLigature{
			ligActionOffset: offset,
			componentOffset: offset,
			ligatureOffset:  offset,
		}
		if err := lig.parseLigActions(src, 0); err != nil {
			t.Fatalf("offset %#x: parseLigActions: %v", offset, err)
		}
		if err := lig.parseComponents(src, 0); err != nil {
			t.Fatalf("offset %#x: parseComponents: %v", offset, err)
		}
		if err := lig.parseLigatures(src, 0); err != nil {
			t.Fatalf("offset %#x: parseLigatures: %v", offset, err)
		}
		if len(lig.LigActions) != 0 || len(lig.Components) != 0 || len(lig.Ligatures) != 0 {
			t.Errorf("offset %#x: got %d actions, %d components and %d ligatures, want none",
				offset, len(lig.LigActions), len(lig.Components), len(lig.Ligatures))
		}
	}
}
