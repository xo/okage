// Copyright 2026 the filtra Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package filter

// This file ports filtra_types src/primitive/merge.rs.

// Merge is Merge in filtra_types src/primitive/merge.rs. It stacks its
// inputs with source over, the first input at the bottom, as feMerge does.
type Merge struct{}
