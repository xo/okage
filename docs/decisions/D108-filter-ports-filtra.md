# D108. `filter` ports filtra

Status: Decided, amends D5, D29, D79 and D88.

## Context

The commit `d950e16b` of resvg, of 2026-11-25, replaces the filters of
resvg with the crate filtra, from `https://github.com/LaurenzV/filtra`. It
removes `crates/resvg/src/filter/`, which `svg` and `filter` port today. It
also replaces the filter tree of usvg with the types of the crate
`filtra_types`. The commit changes 199 reference images of the tests of
resvg, and the changelog of resvg says that the new filters fix many panics
and run several times faster.

filtra is a workspace of four crates under MIT or Apache-2.0, at version
0.1.0:

1. `filtra_types` describes a filter graph: the filter, its nodes, its
   primitives and the filter functions of CSS.
2. `filtra_core` holds the types and the algorithms that the other crates
   share, such as the parameters of a blur and the integer rectangles.
3. `filtra_kernels` holds a kernel for each primitive. Each kernel is
   generic over the SIMD level of the crate `fearless_simd`, which has a
   scalar level, `Fallback`.
4. `filtra` plans a graph into a list of steps, and runs the steps on the
   CPU with a pool of buffers.

On 2026-11-29 the maintainers decided to port filtra, and to move the
changes that okage made to the filters of resvg onto the port.

## The decision

1. filtra is a new upstream with the policy `port`. Its row in
   `docs/upstream/upstreams.tsv` has the base commit `3ed2551c`, the head of
   main on 2026-11-29, which prepares the release 0.1.0 that resvg takes.
   Its ledger is `docs/upstream/filtra.tsv` (D12). The checkout is
   `upstream/filtra` (D11).
2. The four crates go into the public package `filter`, which already holds
   the blur, the color matrix and the transfer functions of D88. The port of
   `crates/resvg/src/filter/` leaves the package, because resvg no longer has
   it. A file of the port starts with the short name of its crate, `types_`,
   `core_`, `kernels_` or `filtra_`, and then the path of its file in `src`,
   such as `kernels_blur.go` and `filtra_plan_planner.go`. A file that ports
   nothing starts with `okage_`.
3. The port follows the scalar level `Fallback` of `fearless_simd`, with the
   integer arithmetic and the order of the operations of the kernels. Each
   build gives the same bytes (D16). A kernel can use the vector types of
   `internal/wide` later, as D14 and D15 say, if it keeps those bytes.
4. The oracle of the port is filtra itself, in the test module, at the base
   commit, at the level `Fallback`. A test gives okage and filtra the same
   source pixels and the same graph, and compares each byte of the result.
   The tests of filtra in its crate `tests` draw their content with
   vello_cpu, so their reference images are not a gate for okage. Their
   graphs are ported as scenes of the oracle.
5. The API of D88 stays: `filter.Blur`, `filter.BlurMask`,
   `filter.ApplyColorMatrix`, `filter.ApplyComponentTransfer`, their
   variants for an `image.NRGBA`, and the option `WithLinearRGB`. Each one
   calls the kernel of filtra for its primitive. The bytes change, because
   filtra blurs and rounds in another way than the box blur and the IIR
   blur of resvg. The option `WithBoxBlur` goes away, because filtra has
   one blur for each standard deviation. A caller that passes it, such as
   `internal/drawingml` of ivy, drops it. The blur of a `Mask` keeps the rows and
   the columns of D35 and D60, and the shortcut of the bounds of D88 where
   the blur of filtra allows it.
6. `svg` ports `d950e16b`. The filter tree of `svg` takes the types of
   `filter` where usvg takes the types of `filtra_types`, and the renderer
   calls `filter.Apply`. The rules of D29 for the names stay for the types
   that `svg` keeps. `svg.Filter` embeds a `filter.Filter[*Group]`, where
   usvg dereferences to a `filtra_types::Filter<Group>`, so that the nodes
   of feImage share their group with the renderer.
7. `pdfsvg` is the port of krilla-svg 0.8.1, which reads the filter tree of
   usvg 0.47. It reads the new tree of `svg`, with the same output, until
   krilla-svg follows usvg. This is a difference from krilla-svg.
8. `lottie` blurs its layers and its drop shadows with `filter.Blur`, so
   their bytes change too (D79). The comparison of `lottie` with velato and
   ThorVG keeps its tolerances.
9. The Rust oracle of `test/oracle` moves its usvg and its resvg to the
   matched commit of resvg after the port, so that it renders the filters
   with filtra. As it does for tiny-skia, the oracle patches the kernels
   of filtra to the level `Fallback`, which the port follows. With the
   level that filtra detects, AVX2 on most machines, one byte of one test
   file of resvg differs.

## Why

resvg is the upstream of `svg`, and it no longer has the code that `filter`
and `svg` port. A port that stays on the old filters differs from each new
reference image of the filters of resvg. filtra is written from the
specifications, and its tests and its kernels are in one place. ivy, `svg`
and `lottie` then share one implementation of the filters.
