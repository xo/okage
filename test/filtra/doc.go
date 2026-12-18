// Package filtra compares the package filter with filtra, the Rust oracle in
// the folder rust (D108).
//
// The oracle links filtra at c9b9bfaf, the last commit of the ledger
// docs/upstream/filtra.tsv that okage ports. The tests unpack that commit
// from the checkout upstream/filtra into .cache/filtra/upstream in the root
// of the repository with git archive, so the checkout must be there. Before
// the build, they change two files of the copy, so that each kernel runs at
// the scalar level Fallback of fearless_simd, which the port follows:
//
//  1. filtra_kernels/src/dispatch.rs: the macro dispatch takes the token of
//     Fallback, in place of the level that Level::new detects.
//  2. filtra_kernels/src/mul_q15.rs: the implementation of MulQ15 for
//     Fallback no longer depends on the target, because on x86 and aarch64
//     filtra only builds it without SIMD.
//
// The feature force_support_fallback of fearless_simd, which the oracle
// turns on, gives the type Fallback on each target. The kernels themselves
// do not change.
//
// The tests give okage and filtra the same source pixels, the same transform
// and the same filter, and compare each byte of the result:
//
//  1. TestScenes parses each SVG file of the tests of filtra,
//     tests/svg/**/*.svg, with the parser of those tests in the oracle, and
//     draws its shapes with okage. The reference images of filtra are drawn
//     with vello_cpu, so they are not a gate for okage.
//  2. TestRandom makes random filters with random parameters, on random
//     pixels and with random transforms.
//
// okage draws the content of each node of feImage, and the oracle takes the
// same pixels. The tests skip when cargo or the checkout is missing. The
// package has no code of its own.
//
// The flags of the tests:
//
//	-filtra.n     the number of random filters (default 2000)
//	-filtra.seed  the seed of the random filters (default 1)
package filtra
