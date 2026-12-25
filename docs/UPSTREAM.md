# Following upstream

This document holds the rules for porting each upstream repository to okage,
and for porting each change that an upstream makes after that.

The rules were written on 2026-11-09, before any code existed (D3). Each rule
names the decision that it comes from.

## The upstreams

`docs/upstream/upstreams.tsv` lists each upstream repository that okage ports
from (D12). It has these columns, separated by a tab:

| Column | What it holds |
| --- | --- |
| `repository` | the short name, which is also the name of its ledger and of its checkout |
| `url` | the URL to clone |
| `checkout` | the folder of the checkout (D11) |
| `crates` | the crates or the Python packages that okage ports from it, with their versions |
| `okage` | the okage package of each crate |
| `policy` | `port` or `subset` (D7) |
| `base` | the full hash of the base commit |
| `matched` | the full hash of the last commit that okage matches, or empty before the base port is done |

On 2026-11-09 it lists tiny-skia, strict-num, resvg, svgtypes, roxmltree,
simplecss, kurbo and xmlwriter. okage ports no crate for images, text or
fonts, so those crates are not in the list (D7, D9). velato came on
2026-11-12 (D41). tinyhtml5, tinycss2 and cssselect2 came on 2026-11-16 (D49,
D50). These three are Python packages, not crates. For each one, the base
commit is the commit that okage ports, and the column `matched` holds the
same commit. go-text came on 2026-11-17, as the upstream `typesetting`, with
the policy `copy` (D52). Its base commit is `v0.3.5`. Its column `matched`
stayed empty until okage applied its pending commits, on 2026-11-20. krilla,
pdf-writer and subsetter came on 2026-11-18, for the PDF writer (D62). The
row of krilla covers the crates `krilla` and `krilla-svg`, which are folders
of one repository. Their column `matched` stayed empty until the base port of
phases 11 to 18 of [`PLAN.md`](PLAN.md) was done, on 2026-11-19. Since
then it holds the last commit of the ledger of krilla that okage matches.
siphasher came on 2026-11-18, in phase 12. Its
base commit is `1.0.2`, the version in the `Cargo.lock` of krilla. The port
of `sip128` at the base commit is done, but the column `matched` stays empty
until okage ports the pending commit of its ledger. write-fonts came on
2026-11-18, in phase 13. Its checkout is a clone of the repository
fontations, which holds write-fonts, read-fonts, skrifa and other crates.
Its base commit is the tag `write-fonts-v0.48.0`, which is `9af3f318`, the
version in the `Cargo.lock` of krilla. The column `matched` stays empty
until okage ports the pending commits of its ledger. go-tex/math came on
2026-11-20, as the upstream `go-tex-math`, for the math layout of `texmath`
(D78). It is a Go module, but its policy is `port`, because the port splits
its parser from its layout and reads fonts with `typesetting`. Its base
commit is `6a6d2729`, the head of main on 2026-11-18. Its column `matched`
stayed empty until the base port was done. Since then it holds the last
commit of the ledger of go-tex/math that okage matches. xmp-writer came on
2026-11-25, for the XMP metadata of `pdf` (D99). Its base commit is
`9498ae2b`, the commit that krilla `7b15610d` takes from git, and its
column `matched` held the same commit. On 2026-11-29 krilla `70a0aa80` took
xmp-writer from a fork, so the row follows that fork, and its
column `matched` is `a7be4a59` (D109). filtra came on 2026-11-29, for the
filters of `filter` (D108). Its row covers the four crates of its
workspace. Its base commit is `3ed2551c`, the head of main on 2026-11-29.
The base port was done on 2026-11-29, so its column `matched` holds the
same commit.
parley came on 2026-12-25, for the shaping of text of `svg` (D123). Its base
commit is `030e8f77`, the tag `v0.14.0`, which is the version that resvg
takes. The base port is done, and the column `matched` holds the last commit
before the first `pending` one.

## The checkouts

Each upstream has a checkout in `upstream/<repository>/`, in the root of this
repository, and git ignores the folder `upstream/` (D11). A checkout is a
reference. Do not edit a file in it, and do not commit it.

If a checkout is missing, make it in the root of the repository with the URL
of the list:

```bash
git clone https://github.com/linebender/tiny-skia.git upstream/tiny-skia
```

Before you port anything, make sure that the checkout is clean. This command
must print nothing:

```bash
git -C upstream/tiny-skia status --short
```

Only `upstream/typesetting` and `upstream/go-tex-math` hold Go files,
because go-text and go-tex/math are Go modules (D52, D78). The `go.mod` of
each one makes it a module of its own, so `go build ./...` in okage skips it.
If another upstream adds a Go file, `go build ./...` finds it. After each
fetch, run this command. It must print nothing:

```bash
find upstream \( -path upstream/typesetting -o -path upstream/go-tex-math \) -prune -o -name '*.go' -print
```

## The base commits

The base commit of each upstream is the commit of the version that the file
`Cargo.lock` of resvg `v0.49.0` names (D12). resvg `v0.49.0` is commit
`66ee0dc7d787d7e0b0ab3085b7849f78838cf2ba`, and it names tiny-skia 0.12.0,
commit `e48b9027762d33731e60e40eb17eaa4f583b0185`. The list holds the full
hash of each base commit.

The base port of each upstream is made from its base commit. The column
`matched` stays empty until the base port of that upstream is done.

## Where each upstream path goes

Each upstream path has one rule. A commit takes the strongest rule of the
paths that it changes: Port, then Review, then Not applicable.

### tiny-skia

| Upstream path | okage path | Rule |
| --- | --- | --- |
| `path/src/<name>.rs` | `path/<name>.go` | Port |
| `path/src/lib.rs` | `path/lib.go`, and the package comment in `path/doc.go`. `path/path.go` is the port of `path/src/path.rs` | Port |
| `path/src/f32x2_t.rs`, `path/src/f32x4_t.rs` | `path/f32x2.go`, `path/f32x4.go` | Port |
| `src/<name>.rs` | `<name>.go` in the root | Port |
| `src/lib.rs` | `doc.go` in the root, and the type aliases of `path` in `okage.go` | Port |
| `src/<folder>/<name>.rs` | `<folder>_<name>.go` in the root, such as `scan_path_aa.go` (D5) | Port |
| `src/<folder>/mod.rs` | `<folder>.go` in the root, such as `pipeline.go` | Port |
| `src/wide/<name>_t.rs` | `internal/wide/<name>.go`, `<name>_scalar.go` and `<name>_simd.go` (D15) | Port |
| `src/wide/mod.rs` | `internal/wide/wide.go` | Port |
| `tests/integration/<name>.rs` | `<name>_integration_test.go` in the root, or in `path/` for a test of a path only | Port |
| `tests/images/**` | `testdata/images/**`, copied byte for byte | Port |
| `benches/src/<name>.rs` | `bench_<name>_test.go` in the root | Port |
| `examples/<name>.rs` | an `Example` function in `example_test.go` | Port |
| `CHANGELOG.md`, `Cargo.toml`, `path/Cargo.toml` | none | Review. A new dependency or a new feature can change what okage ports |
| `LICENSE`, `path/LICENSE` | `LICENSE` | Review |
| `testing-tools/**` | none | Not applicable |
| `.github/**`, `.cargo/**`, `.typos.toml`, `.gitignore`, `README.md`, `path/README.md`, `tests/README.md` | none | Not applicable |

### strict-num

| Upstream path | okage path | Rule |
| --- | --- | --- |
| `src/lib.rs` | `path/strict_num.go` | Port |
| everything else | none | Review |

### resvg

| Upstream path | okage path | Rule |
| --- | --- | --- |
| `crates/usvg/src/<name>.rs` | `svg/usvg_<name>.go` | Port |
| `crates/usvg/src/<folder>/<name>.rs` | `svg/usvg_<folder>_<name>.go`, such as `usvg_parser_svgtree_names.go` for `parser/svgtree/names.rs` | Port |
| `crates/usvg/src/<folder>/mod.rs` | `svg/usvg_<folder>.go` | Port |
| `crates/usvg/src/main.rs` | none | Not applicable. It is the command line tool |
| `crates/resvg/src/<name>.rs` | `svg/resvg_<name>.go` | Port |
| `crates/resvg/src/filter/**`, which `d950e16b` removes | none | Not applicable. `filter` ports filtra in its place, and `svg/resvg_filter.go` ports `crates/resvg/src/filter.rs`, which calls it (D108) |
| `crates/resvg/src/<folder>/<name>.rs` | `svg/resvg_<folder>_<name>.go` | Port |
| `crates/resvg/src/main.rs` | none | Not applicable. It is the command line tool |
| `crates/resvg/tests/tests/**` | `svg/testdata/tests/**`, copied byte for byte | Port |
| `crates/resvg/tests/fonts/**`, `crates/resvg/tests/resources/**` | `svg/testdata/fonts/**`, `svg/testdata/resources/**` | Port |
| `crates/resvg/tests/integration/**` | `svg/integration_test.go` | Port |
| `crates/usvg/tests/<name>.rs` | `svg/usvg_<name>_test.go` | Port |
| `crates/usvg/tests/files/**` | `svg/testdata/usvg/**`, copied byte for byte | Port |
| `crates/usvg/codegen/**` | none | Review. It writes `parser/svgtree/names.rs`, which okage ports as a Go `map` (D7) |
| `crates/svgtypes/src/<name>.rs` | `internal/svgtypes/<name>.go` | Port |
| `crates/svgtypes/tests/**` | `internal/svgtypes/<name>_test.go` | Port |
| `crates/svgtypes/Cargo.toml`, `crates/svgtypes/CHANGELOG.md`, `crates/svgtypes/LICENSE*` | none | Review |
| `crates/c-api/**` | none | Not applicable |
| `Cargo.toml`, `Cargo.lock`, `crates/*/Cargo.toml` | none | Review. A new version of a crate of D7 starts the steps of "A new version of a dependency" |
| `CHANGELOG.md`, `LICENSE-*`, `docs/**` | none | Review |
| `tools/**`, `.github/**`, `README.md` and the other files of the root | none | Not applicable |

### The crates under `internal/`

For `svgtypes`, `roxmltree`, `simplecss` and `xmlwriter`, the rule is the same
for each one. Since resvg `7479da34`, svgtypes 0.16.2 is in `crates/svgtypes`
of resvg, and a change to svgtypes comes as a commit of resvg, with the rows
of `crates/svgtypes` in the table of resvg. The ledger of svgtypes ends at
0.16.2.

| Upstream path | okage path | Rule |
| --- | --- | --- |
| `src/<name>.rs` | `internal/<crate>/<name>.go` | Port |
| `src/<folder>/<name>.rs` | `internal/<crate>/<folder>_<name>.go` | Port |
| `tests/**` | `internal/<crate>/<name>_test.go` and `internal/<crate>/testdata/**` | Port |
| `Cargo.toml`, `CHANGELOG.md`, `LICENSE*` | none | Review |
| everything else | none | Not applicable |

For `kurbo`, the policy is `subset` (D7). A Rust file that holds a type or a
function of the subset is Port, and the rest of `src/` is Not applicable.
`kurbo/SUBSET.md` lists the types and functions of the subset, from
phase 6 on.

### tinyhtml5

The port is in the package `html` (D49).

| Upstream path | okage path | Rule |
| --- | --- | --- |
| `tinyhtml5/<module>.py` | `html/tinyhtml5_<module>.go`, such as `html/tinyhtml5_tokenizer.go` | Port |
| `tinyhtml5/__init__.py` | `ParseDocument` in `html/document.go`, which takes the place of `parse` | Review |
| `tests/test_<name>.py` | `html/tinyhtml5_<name>_test.go`, and `html/tinyhtml5_test.go` for the helpers of `tests/__init__.py` | Port |
| `tests/<folder>/**` | `html/testdata/tinyhtml5/<folder>/**`, copied byte for byte | Port |
| `LICENSE`, `pyproject.toml`, `docs/changelog.rst` | none | Review. A new dependency can change what okage ports |
| everything else | none | Not applicable |

A change to the table of `webencodings` or of the codecs of Python changes
`html/document_encoding.go`. A change to `html.entities.html5` of Python
changes `html/tinyhtml5_entities.go` (D49).

### tinycss2

| Upstream path | okage path | Rule |
| --- | --- | --- |
| `tinycss2/<name>.py` | `tinycss2/<name>.go` | Port |
| `tinycss2/__init__.py` | `tinycss2/doc.go` | Port |
| `tests/**` | `tinycss2/tinycss2_test.go` and `tinycss2/testdata/**` | Port |
| `LICENSE`, `pyproject.toml` | none | Review |
| everything else | none | Not applicable |

The test files of `tests/css-parsing-tests` are a git submodule. The results
in `tinycss2/testdata/` come from `tinycss2/testdata/make.py`, which runs
tinycss2 (D50). If a commit changes `tests/**`, run the script again.

### cssselect2

| Upstream path | okage path | Rule |
| --- | --- | --- |
| `cssselect2/<name>.py` | `cssselect2/<name>.go` | Port |
| `cssselect2/__init__.py` | `cssselect2/matcher.go` and `cssselect2/doc.go` | Port |
| `tests/**` | `cssselect2/cssselect2_test.go` and `cssselect2/testdata/**` | Port |
| `LICENSE`, `pyproject.toml` | none | Review |
| everything else | none | Not applicable |

The results in `cssselect2/testdata/` come from
`cssselect2/testdata/make.py`, which runs cssselect2 (D50). If a commit
changes `tests/**`, run the script again.

### typesetting

`typesetting` is a copy of go-text, not a port (D52). Its Go files are the
files of go-text, with the import paths of okage. A commit of go-text is
applied as a diff of Go code, in the order of the ledger.

| Upstream path | okage path | Rule |
| --- | --- | --- |
| `<package>/<name>.go`, for each package that D52 copies | `typesetting/<package>/<name>.go` | Port. Apply the diff, with the import paths of okage |
| `internal/unicodedata/**` | `typesetting/internal/unicodedata/**` | Port |
| `testutils/**` | `typesetting/testutils/**` | Port |
| `<package>/<name>_test.go` | `typesetting/<package>/<name>_test.go` | Port. A test that reads `github.com/go-text/typesetting-utils` imports `typesetting/internal/testfonts` in its place (D63) |
| `bidi/test/**`, `segmenter/test/**`, `font/testdata/**` | the same path under `typesetting/` | Port, byte for byte |
| `LICENSE`, `harfbuzz/LICENSE` | `typesetting/LICENSE`, `typesetting/harfbuzz/LICENSE` | Review |
| `go.mod`, `go.sum` | none | Review. A new requirement is a new dependency of okage (D6). A new version of `typesetting-utils` needs the steps of `typesetting/testdata/readme.md` |
| `fontscan/**` | none | Not applicable. okage does not copy `fontscan` (D52) |
| `.github/**`, `README.md`, `CODEOWNERS` and the other files of the root | none | Not applicable |

The tests read the files of `typesetting-utils` from copies in
`typesetting/testdata`, through the package `typesetting/internal/testfonts`
(D63). okage copies each file that the tests and the benchmarks read, also a
font that has no license (D76). `typesetting/testdata` is a module of its
own, so the module `github.com/xo/okage` does not hold the copies. When the
folder is not there, as in the module cache, a test that reads it skips.
`typesetting/testdata/readme.md` lists the files and their licenses.

To apply a commit, make a diff of the commit in the checkout, change the
import paths in the diff, and apply it in `typesetting/`. Run these commands
in the root of the repository, with the hash of the commit in `c`:

```bash
git -C upstream/typesetting show "$c" -- ':!fontscan' |
  sed -e 's#github.com/go-text/typesetting-utils/#github.com/xo/okage/typesetting/internal/testfonts/#g' \
    -e 's#github.com/go-text/typesetting/#github.com/xo/okage/typesetting/#g' |
  git apply --directory=typesetting --reject
```

If a test of the commit reads a file of `typesetting-utils` that is not in
`typesetting/testdata`, copy the file as `typesetting/testdata/readme.md`
says.

A hunk that does not apply touches a change of okage, which has a comment
that starts with `okage:`. Apply the hunk by hand, and keep the change of
okage. Then run `gofmt` on `typesetting/`. The files keep the import groups
of go-text, so the formatters of `golangci-lint` do not run on them.

The code of go-text for the tables kern, kerx and morx follows HarfBuzz
at its commit 873dbc1e. D73 made `harfbuzz` follow HarfBuzz 15.1.0 at the
places that it lists, and D97 makes it follow HarfBuzz 15.2.0. The
oracle in `test/harfbuzz` uses the HarfBuzz 15.2.0 of the system. On 2026-11-21 okage audited the seven
commits of HarfBuzz after 873dbc1e that change this code: 5a1c0c4660,
88e5077a80, a763a612d1, ec4a38c4ab, 77be62a733, cd570b6f54 and
370a0da5a1. okage applied each one, as fixes 20 to 26 of D73. The ledger
`typesetting.tsv` holds only the commits of go-text, so these commits of
HarfBuzz are not in it.

The table of the USE shaper, `typesetting/harfbuzz/ot_shape_use_table.go`,
is generated. The command `usegen` in `typesetting/harfbuzz/internal`
ports `gen-use-table.py` of HarfBuzz 15.2.0 and writes the table (D101).
It reads the files of the Unicode Character Database in
`upstream/unicode-ucd`, a folder that git ignores (D11). The header of
`src/hb-ot-shaper-use-table.hh` of HarfBuzz gives the version of each file.
For HarfBuzz 15.2.0, `DerivedCoreProperties.txt` has the version 17.0.0,
and the other files the version 18.0.0. Run these commands in the root of
the repository to fetch the files. The folder must be new and empty:

```bash
mkdir -p upstream/unicode-ucd/ms-use
cd upstream/unicode-ucd
for f in IndicSyllabicCategory IndicPositionalCategory ArabicShaping \
  UnicodeData Blocks Scripts; do
  curl -sSfL -o "$f.txt" "https://www.unicode.org/Public/18.0.0/ucd/$f.txt"
done
curl -sSfL -o DerivedCoreProperties.txt \
  https://www.unicode.org/Public/17.0.0/ucd/DerivedCoreProperties.txt
for f in IndicSyllabicCategory-Additional.txt \
  IndicPositionalCategory-Additional.txt COPYING; do
  gh api "repos/harfbuzz/harfbuzz/contents/src/ms-use/$f?ref=15.2.0" \
    -H 'Accept: application/vnd.github.raw' > "ms-use/$f"
done
```

Make sure that the first two lines of each file are the same as the
header of `hb-ot-shaper-use-table.hh` at the same tag. Then run
`go generate ./typesetting/harfbuzz`. `TestUSETableGenerator` compares the
table with the files, and skips when the folder is not there. When okage
follows a new version of HarfBuzz, fetch the files of the versions that
its header lists, and port the changes of `gen-use-table.py` to
`typesetting/harfbuzz/internal/usetable`.

### krilla

The port is in the packages `pdf` and `pdfsvg` (D62).

| Upstream path | okage path | Rule |
| --- | --- | --- |
| `crates/krilla/src/<name>.rs` | `pdf/<name>.go` | Port |
| `crates/krilla/src/<folder>/<name>.rs` | `pdf/<folder>_<name>.go`, such as `pdf/graphics_paint.go` and `pdf/text_cid.go` | Port |
| `crates/krilla/src/<folder>/mod.rs` | `pdf/<folder>.go` | Port |
| `crates/krilla/src/interchange/metadata/<name>.rs` | `pdf/metadata_<name>.go`, and `pdf/metadata.go` for `mod.rs` (D99) | Port |
| `crates/krilla/src/interchange/tagging/**`, `crates/krilla/src/interactive/form.rs`, `crates/krilla/src/graphics/separation.rs`, `crates/krilla/src/pdf.rs` | none | Review. The base port of D62 leaves them out. A commit that changes only these files is `not-applicable` until a decision adds them. The validator of PDF/UA in `crates/krilla/src/configure/validate.rs` is left out too, because it needs the tags (D99) |
| `crates/krilla-svg/src/<name>.rs` | `pdfsvg/<name>.go` | Port. A change that the tree of `svg` needs has a comment that starts with `okage:` (D62) |
| `refs/snapshots/**` | `pdf/testdata/snapshots/**`, copied byte for byte | Port |
| `assets/fonts/**` | `pdf/testdata/fonts/**`, copied byte for byte with their licenses, for the fonts that the ported tests read (D63). The section "The copies of okage" at the end of `pdf/testdata/fonts/README.md` names the license of each font, and the two licenses that okage wrote | Port |
| `Cargo.toml`, `Cargo.lock`, `crates/*/Cargo.toml` | none | Review. A new version of pdf-writer or subsetter starts the steps of "A new version of a dependency" |
| everything else | none | Review. "Testing" under "The PDF writer" in [`PLAN.md`](PLAN.md) says which tests okage ports and which ones the test module compares |

### pdf-writer

The port is in `internal/pdfwriter`, and it holds only the part that krilla
calls (D62).

| Upstream path | okage path | Rule |
| --- | --- | --- |
| `src/<name>.rs` | `internal/pdfwriter/<name>.go` | Port, for the part that krilla calls. A change to another part is Not applicable |
| `src/lib.rs` | `internal/pdfwriter/lib.go`, and the package comment in `internal/pdfwriter/doc.go` | Port |
| `src/macros.rs` | the helpers of `internal/pdfwriter/macros_test.go`. The macros `writer!` and `deref!` become the rules for typed writers in `internal/pdfwriter/doc.go` | Port |
| `Cargo.toml`, `LICENSE-*` | none | Review |
| everything else | none | Not applicable |

### subsetter

The port is in `internal/subsetter` (D62).

| Upstream path | okage path | Rule |
| --- | --- | --- |
| `src/<name>.rs` | `internal/subsetter/<name>.go` | Port |
| `src/cff/<name>.rs` | `internal/subsetter/cff_<name>.go` | Port |
| `src/cff/mod.rs` | `internal/subsetter/cff.go` | Port |
| `tests/**`, `fonts/**` | the tests of `internal/subsetter`, and the comparison with the oracle in `test/krilla` | Port |
| `Cargo.toml`, `LICENSE-*`, `NOTICE` | none | Review |
| everything else | none | Not applicable |

### siphasher

The port is in `internal/siphasher`, and it holds only the module `sip128`
(D62).

The port reads integers in little-endian order on every machine, where
upstream uses the byte order of the machine. So a big-endian machine gives
the same subset tags as any other. The maintainers accepted this difference
on 2026-11-18.

| Upstream path | okage path | Rule |
| --- | --- | --- |
| `src/sip128.rs` | `internal/siphasher/sip128.go` | Port |
| `src/common.rs` | `internal/siphasher/common.go` | Port |
| `src/tests128.rs` | `internal/siphasher/sip128_test.go` | Port |
| `src/lib.rs` | `internal/siphasher/doc.go` | Review |
| `src/sip.rs`, `src/tests.rs` | none | Not applicable. krilla does not call the 64-bit mode |
| `Cargo.toml`, `COPYING`, `LICENSE-*` | none | Review |
| everything else | none | Not applicable |

### parley

The port is in `internal/parley`, and it holds only the part of parley_engine
that usvg calls (D123). `typesetting` takes the place of the crates under
parley_engine and of its module `bidi`. The repository also holds the crates
parley and fontique, which usvg does not call.

| Upstream path | okage path | Rule |
| --- | --- | --- |
| `parley_engine/src/analysis.rs`, `parley_engine/src/analyzer.rs` | `internal/parley/analysis.go` | Port, for the properties that the shaper reads |
| `parley_engine/src/itemize.rs` | `internal/parley/itemize.go` | Port |
| `parley_engine/src/shape/cluster.rs` | `internal/parley/cluster.go` | Port, without the kinds of whitespace |
| `parley_engine/src/shape/shaper.rs` | `internal/parley/shaper.go` | Port |
| `parley_engine/src/glyph.rs`, `parley_engine/src/shape/shaped_text.rs`, `parley_engine/src/shape/data.rs`, `parley_engine/src/shape/atom.rs` | `internal/parley/shaped_text.go` | Port, for the parts that usvg reads |
| the tests in these files | `internal/parley/parley_test.go` | Port, for the code that the package holds |
| `parley_engine/src/lib.rs`, `parley_engine/README.md` | `internal/parley/doc.go` | Review |
| `parley_engine/src/bidi.rs` | none | Not applicable. `typesetting/bidi` does the work |
| `parley_engine/src/shape/reshape.rs` | none | Not applicable. usvg does not break lines |
| `parley_data/**`, `parley_emoji/**`, `parlance/**` | none | Not applicable. `typesetting` holds the data of Unicode |
| everything else | none | Not applicable |

A commit that changes a file with the rule Port stays `pending` until resvg
raises its version of parley_engine.

### xmp-writer

The port is in `internal/xmpwriter`, and it holds the whole crate, with
the module of its feature `pdfa` (D99). krilla takes the crate from git.
From `70a0aa80` of krilla on, it takes the commit `a7be4a59` of the fork
`https://github.com/LaurenzV/xmp-writer`, on its branch `pretty` (D109).
The remote `origin` of the checkout `upstream/xmp-writer` is the fork, and
`git remote set-head origin pretty` points `origin/HEAD` at that branch.
The remote `typst` keeps `https://github.com/typst/xmp-writer`. The
crate has no tests, so `internal/xmpwriter/testdata/reference.rs` writes
the packets of `internal/xmpwriter/testdata/reference.txt`. If a commit
changes the output, run the program with cargo against that commit, and
copy its output into the file.

| Upstream path | okage path | Rule |
| --- | --- | --- |
| `src/lib.rs`, `src/types.rs`, `src/pdfa.rs` | `internal/xmpwriter/lib.go`, `types.go` and `pdfa.go`. The documentation of `lib.rs` is in `doc.go` | Port |
| `Cargo.toml`, `LICENSE-*` | none | Review. A change of `Cargo.toml` of krilla that moves to another commit of xmp-writer starts the steps of "A new version of a dependency" |
| everything else | none | Not applicable |

### write-fonts

The port is in `internal/subsetter`, and it holds only the code of
write-fonts that writes a simple glyph, which subsetter calls (D62).
subsetter reads fonts with skrifa and read-fonts, and the port reads them
with typesetting (D52). `internal/subsetter/interjector_skrifa.go` gives the
outlines of typesetting to the pen as skrifa does. skrifa and read-fonts are
not ported, and subsetter requires their versions, so a change to them
reaches okage only with a new version of subsetter.

| Upstream path | okage path | Rule |
| --- | --- | --- |
| `write-fonts/src/tables/glyf/simple.rs` | `internal/subsetter/writefonts_simple.go` and its tests | Port, for `SimpleGlyph::from_bezpath` with one path, and the writing of a simple glyph. A change to another part is Not applicable |
| `write-fonts/src/tables/glyf.rs`, `write-fonts/src/round.rs`, `write-fonts/src/util.rs`, `write-fonts/src/write.rs` | `internal/subsetter/writefonts_simple.go` | Port, for `Bbox`, `OtRound`, `isclose`, `WrappingGet` and `dump_table`. A change to another part is Not applicable |
| `LICENSE-MIT`, `LICENSE-APACHE`, `write-fonts/Cargo.toml` | `internal/subsetter/LICENSE` | Review |
| everything else | none | Not applicable |

### go-tex/math

The port is in the package `texmath`, and the font that the source embeds is
in `texmath/stixtwomath` (D78). `texmath` is a fork. okage fixes the faults
of the source in it, and does not try to give the bytes or the rounded
metrics of the source. The reader of the table MATH that the port needs is
an addition to `typesetting/font`, marked as D52 says.

| Upstream path | okage path | Rule |
| --- | --- | --- |
| `<name>.go` | `texmath/<name>.go`. A file keeps its name. The parse half of a command stays in the file of the source, and its layout half goes in the same file, in a function whose doc comment names the source function | Port |
| `<name>_test.go` | `texmath/<name>_test.go` | Port. A test of SVG text becomes a test of items |
| `stixtwomath.otf`, `STIXTwoMath-OFL.txt`, `font_embed.go` | `texmath/stixtwomath/` | Port, byte for byte for the font and the license |
| `testdata/nomath.otf` | none | Not applicable. A font of okage replaces it |
| `go.mod`, `go.sum` | none | Not applicable. okage reads fonts with `typesetting`, not go-opentype |
| `cmd/**`, `sheet.*`, `README.md`, `.github/**`, `renovate.json` | none | Not applicable |

The files of okage that have no source file are `texmath/node.go` for the
tree, `texmath/layout.go` for the walk of the tree, and `texmath/item.go`
for `Box`, `Item`, `Draw` and `Path`. The section "When upstream changes"
of D78 says how a commit that changes a command, the rounding or a fault
that okage fixed is ported.

### filtra

The port is in the package `filter`, and it holds the four crates of the
workspace of filtra (D108). A file of the port starts with the short name of
its crate, `types_`, `core_`, `kernels_` or `filtra_`, then the path of its
file in `src`, with `_` in place of `/`. A file that ports nothing starts
with `okage_`. The kernels follow the scalar level `Fallback` of the crate
`fearless_simd`, which computes each lane of a vector alone. A kernel of
the port computes one pixel or one lane at a time, with the integer
arithmetic and the order of the operations of `Fallback`. A private name
that two files define takes the name of its module or its crate as a
suffix, as D10 says, such as `horizontalBlur` and `horizontalMorphology`.
The Rust oracle in `test/filtra` links filtra at the last commit that
changes code, which is the matched commit or a commit before it, at the
level `Fallback`, and compares each byte, as `test/filtra/doc.go` says.

| Upstream path | okage path | Rule |
| --- | --- | --- |
| `filtra_types/src/<name>.rs` | `filter/types_<name>.go`, such as `filter/types_filter.go` | Port |
| `filtra_types/src/primitive/<name>.rs` | `filter/types_primitive_<name>.go`, and `filter/types_primitive.go` for `mod.rs` | Port |
| `filtra_core/src/<name>.rs` | `filter/core_<name>.go`, such as `filter/core_blur.go` | Port |
| `filtra_kernels/src/<name>.rs` | `filter/kernels_<name>.go`, such as `filter/kernels_blur.go` | Port, at the level `Fallback` |
| `filtra_kernels/src/dispatch.rs` | none | Review. The port has one level, so it has no dispatch. A change that adds a level, or that changes the code of `Fallback` in another file, is Port |
| `filtra/src/<name>.rs` | `filter/filtra_<name>.go`, such as `filter/filtra_lib.go` | Port |
| `filtra/src/<folder>/<name>.rs` | `filter/filtra_<folder>_<name>.go`, such as `filter/filtra_plan_planner.go`, and `filter/filtra_<folder>.go` for `mod.rs` | Port |
| `*/src/lib.rs` of `filtra_types`, `filtra_core` and `filtra_kernels` | none | Review. They only name the modules and the features |
| the tests of `#[cfg(test)]` in a file of `src` | `filter/<file>_test.go` of the same file | Port |
| `tests/svg/**` | the scenes of `test/filtra` | Port. The test reads them from the copy of the matched commit |
| `tests/src/svg.rs` | the oracle in `test/filtra/rust` | Review. The oracle builds this file of the copy of the matched commit |
| `tests/src/*.rs`, `tests/references/**` | none | Not applicable. The references are drawn with vello_cpu, so they are not a gate for okage |
| `Cargo.toml`, `Cargo.lock`, `*/Cargo.toml`, `LICENSE-*`, `CHANGELOG.md` | `filter/LICENSE` for the licenses | Review. A new version of `fearless_simd` can change the arithmetic of `Fallback` |
| everything else | none | Not applicable |

### File names

The name of a Go file uses the base name of the Rust file without the suffix
`_t`. Go reads a name that ends in `_test.go` as a test, and a name that
ends in a name of an operating system or an architecture, such as `_wasm.go`
or `_linux.go`, as a build constraint. If a Rust file name ends in such a
word, the table of its upstream gets a row for it.

## How Go code follows Rust code

The Go is idiomatic Go, and it still follows the Rust closely enough that a
port of a later upstream change is a small edit. These rules do both.

The link to the Rust:

1. One Rust file becomes one Go file, as the tables above say.
2. The functions in the Go file are in the same order as in the Rust file.
3. A Go name is the Rust name in MixedCaps. A public Rust function or method
   becomes an exported Go one, and a private one becomes an unexported one.
   `fill_path` becomes `FillPath`. A method of a Rust trait becomes a method
   of the Go type that implements it.
4. A private name that two modules of one Go package define goes apart as D10
   says. A stage of `lowp` or `highp` is a method of `lowpPipeline` or
   `highpPipeline`. Any other name that collides takes the name of its module
   as a suffix in MixedCaps: `convert` in `parser/clippath.rs` becomes
   `convertClipPath`.
5. The doc comment of each ported function names the Rust function, with its
   crate and path: `FillPath is Pixmap::fill_path in tiny-skia
   src/painter.rs.` Search the Go code for a Rust name to find its port.
6. A Rust local variable keeps its name, in Go form. `last_y` becomes
   `lastY`.
7. A comment in the Rust code is ported with the code that it describes.
8. The behavior is the same, including the faults of upstream (D1).

The idiomatic Go:

9. A Rust integer keeps its width and its sign, so that overflow and
   conversion behave as in Rust. A `u32` becomes a `uint32`. Rust panics on
   an overflow in a debug build and wraps in a release build. okage wraps, as
   the release build does.
10. An `f32` stays a `float32`, and an `f64` stays a `float64`. Do not compute
    in another width and convert, unless the Rust code converts.
    `math.Sqrt` and `math.Floor` take a `float64`, and they give the same
    `float32` result after the conversion, so they can be used for an `f32`.
11. Where Rust multiplies and adds, write `float32(x*y) + z`, or
    `float64(x*y) + z` for an `f64`, so that the Go compiler cannot fuse the
    two operations (D16).
12. A Rust `Option<T>` that a function returns becomes `(T, bool)`. A
    `Result<T, E>` becomes `(T, error)`. A Rust `panic!` or `unwrap` that
    upstream relies on becomes a Go `panic` with the same condition.
13. A Rust enum without data becomes a typed constant with a `String` method.
    A Rust enum with data becomes a struct with a kind field, or an interface
    with one type for each case, as D27 says.
14. A checked type, such as `NormalizedF32`, becomes a defined type with a
    constructor that checks the value and returns `(T, bool)`.
15. A Rust slice stays a Go slice. A fixed Rust array, such as `[f32; 8]`,
    stays a Go array, unless it is a large buffer, which becomes a slice that
    is allocated once (D25).
16. A Rust iterator that the API returns becomes an `iter.Seq` or an
    `iter.Seq2`.
17. `#[inline]` and `#[inline(always)]` have no port. If a benchmark shows
    that the Go compiler does not inline a small function that upstream
    inlines, write the idea in [`BACKLOG.md`](BACKLOG.md).
18. A port does not use `reflect`, `encoding/json`, `encoding/xml` or
    `runtime/debug`, so that TinyGo can build it (D25).
19. A port commit translates the Rust into idiomatic Go and keeps the
    behavior. It does not restructure the code more than idiomatic Go needs,
    because a change that does more makes the next port harder. If the Go code
    can be better in another way, write the idea in `BACKLOG.md`.

### The vector types

The pipeline calls the methods of the types of `internal/wide`, and never an
array index of a vector, so that the code does not change with the build.
[`SIMD.md`](SIMD.md) holds the rules of the two implementations.

A Rust method of a vector type that has a `cfg_if!` block with one branch for
each backend becomes one Go method in each implementation: the scalar branch
of upstream in `<name>_scalar.go`, and the code of `simd/archsimd` in
`<name>_simd.go`. The scalar branch of upstream is the reference for both.

## Porting an upstream change

These steps start for an upstream when its base port is done, in phase 5 for
tiny-skia and in phase 10 for the others. Until then, its ledger records each
new commit as it arrives, as "The ledger" below says.

1. Fetch the changes of the upstream:

   ```bash
   git -C upstream/<repository> fetch origin
   ```

2. Run the command from "The checkouts" that finds Go files. It must print
   nothing.

3. List the commits that okage has not ported, oldest first. Take the
   matched commit from `docs/upstream/upstreams.tsv`:

   ```bash
   git -C upstream/<repository> log --reverse --format='%H %cs %s' <matched>..origin/main
   ```

4. Take the oldest commit. List the paths that it changes:

   ```bash
   git -C upstream/<repository> show --stat --format='%H %s' <commit>
   ```

5. Find the rule of each path in the table of the upstream. The commit takes
   the strongest rule.

6. If the rule is Not applicable, set the status of the commit in the ledger
   to `not-applicable`, with the reason. Go to step 11.

7. If the rule is Review, read the diff:

   ```bash
   git -C upstream/<repository> show <commit>
   ```

   If the diff changes nothing that okage ports, set the status to
   `not-applicable`, with the reason. Go to step 11. If the diff raises the
   version of a crate of D7, follow "A new version of a dependency" first.
   Otherwise, continue at step 8.

8. Port the diff. Find each changed Rust function by its name in the Go code,
   and change the same lines. Port each test, each reference image and each
   test font that the commit adds or changes.

   A deliberate difference from upstream replaces some Rust code, and its
   Go code has a comment that starts with "Port:" and names its decision. If
   the diff changes such code, read the section "When upstream changes" of
   that decision, and follow it. For example, D123 says when okage removes
   its rule for the font of an emoji sequence.

9. Run every test, as "Before you stage" in [`AGENTS.md`](../AGENTS.md) says,
   in the scalar build and in the SIMD build. Every test must pass.

10. Set the status of the commit in the ledger to `ported`, with the okage
    commit. For resvg, also set the `rev` of usvg and resvg in
    `test/oracle/rust/Cargo.toml` to the commit, so that the Rust oracle
    answers as upstream does at that commit.

11. Write the full hash of the commit in the column `matched` of
    `docs/upstream/upstreams.tsv`.

12. Stage the change, and give a maintainer a commit message in the form
    below. Do not commit. A maintainer commits (D2).

13. Go back to step 4 for the next commit.

Port one upstream commit in one okage commit. You can put a run of
`not-applicable` commits of one upstream in one okage commit, because each
one changes only its ledger and the list of upstreams.

### A new version of a dependency

When a commit of one upstream raises the version of another upstream that
okage ports, the dependency comes first (D12):

1. Find the commit of the new version in the checkout of the dependency.
2. Port the commits of the dependency up to that commit, with the steps
   above.
3. Change the column `crates` of the dependency in the list of upstreams to
   the new version.
4. Port the commit that raised the version.

If the new version is in a new repository, add the repository to the list of
upstreams and make its ledger first. A decision records the new upstream and
its policy (D7).

### The commit message

An okage commit that ports an upstream commit has this form:

```text
<area>: <the subject of the upstream commit>

<what changed in okage, in plain English, and why, if the upstream subject
does not say it>

Upstream: <owner>/<repository>@<full hash>
```

`<area>` is the okage package that the commit changes most, such as `path`,
`raster`, `pipeline`, `shaders`, `wide`, `svg`, `svgtypes`, `roxmltree`,
`simplecss`, `kurbo`, `xmlwriter`, `html`, `tinycss2`, `cssselect2`,
`typesetting`, `test` or `bench`. The `Upstream:` line is
the last line before the trailers that the agent adds, such as
`Upstream: linebender/resvg@66ee0dc7d787d7e0b0ab3085b7849f78838cf2ba`. A tool
can read the ledgers again from these lines.

A commit that records only `not-applicable` commits has this form:

```text
upstream: record <n> commits of <repository> that change nothing okage ports

Upstream: <owner>/<repository>@<first full hash>..<last full hash>
```

## The ledger

Each upstream has its ledger in `docs/upstream/<repository>.tsv` (D12). A
ledger lists every commit of its upstream after the base commit, oldest
first, and what okage did with it. It has these columns, separated by a tab:

| Column | What it holds |
| --- | --- |
| `upstream` | the full hash of the upstream commit |
| `date` | the commit date, as `YYYY-MM-DD` |
| `status` | `ported`, `not-applicable` or `pending` |
| `okage` | the okage commit that ported it, or empty |
| `note` | the subject of the upstream commit, and the reason for `not-applicable` |

A test of phase 1 makes sure that each ledger has one line for each commit
from its base commit on, with no gap, when the checkout exists. The test
skips an upstream whose checkout is missing.

The column `matched` of an upstream never moves past a commit that is still
`pending` (D12).

If an upstream rewrites its history, the ledger follows the new history.
The rows of the commits that left it are deleted. A new commit with the
same patch as a deleted row keeps the status and the okage commit of that
row, and its note names the old hash (D119).

On 2026-12-25 twenty-one ledgers exist:

1. `tiny-skia.tsv` holds the three commits after `v0.12.0`. `88c65f6e`
   renames a function in `examples/pattern.rs`, and it is `ported`, because
   okage ports the examples. `ed266088` drops the crate `arrayref`. It is
   `not-applicable`, because the Go code already has the form that it gives
   to `path/src/dash.rs` and `src/pipeline/mod.rs`. `5d475477` changes the CI
   of upstream only, and it is `not-applicable`. On 2026-12-14
   the ledger holds `3f723f61` too. It makes the arithmetic of `u16x16` wrap, which Go already does, and okage
   ports its test, so it is `ported`. The column `matched` is `3f723f61`.
2. `resvg.tsv` holds the 42 commits after `v0.49.0`, up to `1938e970` on
   2026-11-23. Each one up to `500d8605` is `ported`, with its okage commit.
   `5bdbae64` prepares the release v0.50.0 and changes only versions and the
   changelog, so it is `not-applicable`. Of the 12 commits after it, 9 are
   `ported`. `46de08c8` changes only the READMEs, `433d0213` changes only
   the CI, and `1938e970` raises only the versions of harfrust and skrifa.
   So these three are `not-applicable`. The column `matched` is
   `1938e970`, and the Rust oracle links usvg and resvg at `deda5edb`, the
   last commit that changes code. `7479da34` moves svgtypes 0.16.2 into
   resvg. `e1a4c92d` raises harfrust to 0.15 and skrifa to 0.49. okage ports
   its change to `usvg/src/text`, with go-text in place of the crates, and
   not the new versions of the crates (D9). On 2026-11-29 the ledger holds
   6 more commits, up to `664c8dc1` of 2026-11-27, and each one is
   `ported`. `d950e16b` replaces the filters of resvg with the new crate
   filtra, which `filter` ports (D108). The other 5 take numeric values of
   font-weight, the paint order of text decorations and pathLength for
   dashes and for the start offset of a text path. They also skip images
   too thin to place. The column `matched` is `664c8dc1`, and the Rust
   oracle links usvg and resvg at `664c8dc1`. The oracle runs the kernels
   of filtra at the level `Fallback`, which `filter` ports. On 2026-12-14
   the ledger holds 22 more commits, up to `d08bae06` of 2026-12-13. 17
   are `ported`. They fix clip paths, masks, markers, filter references
   and the placement of text on a path, and they add `font-feature-settings`
   and `font-variant-numeric`. 3 change only versions, the CI or a build
   without text, so they are `not-applicable`. `f0a35db1` replaces fontdb
   with the trait `FontResolver`, and `65db651c` changes that trait. The
   maintainers chose to port both and to drop the old font API of `svg`, and
   okage ported them in one commit (D118). On 2026-12-25
   the ledger holds `41e156d1` of 2026-12-24 too, which shapes text with the
   crate parley_engine. It is `ported` (D123). The column `matched` is
   `41e156d1`, and the Rust oracle links resvg at `41e156d1`.
3. `strict-num.tsv` holds the 7 commits after the base commit. None of them
   changes code that okage ports, so each one is `not-applicable`, and the
   column `matched` is `76d36feb`.
4. `svgtypes.tsv`, `roxmltree.tsv`, `simplecss.tsv`, `kurbo.tsv` and
   `xmlwriter.tsv` hold the commits after the base commits of phase 6. Each
   commit that changes ported code or tests is `pending`, and its note says
   which files it changes. The others are `not-applicable`, with the
   reason. okage ports the pending commits in phase 10, after usvg raises the
   version of the crate. On 2026-11-11 each commit of svgtypes up to 0.16.2
   is `ported` or `not-applicable`. Its last commit, `723dad9c` of
   2026-11-13, adds a notice that the repository moved to resvg, and it is
   `not-applicable`. The column `matched` of svgtypes is `723dad9c`.
   On 2026-12-14 resvg raised roxmltree to 0.21.3, and okage ported the
   10 pending commits of roxmltree and 2 more. `0aa28fcc` raises the
   version, so it is `not-applicable`. The column `matched` of roxmltree
   is `0aa28fcc`. On the same day each commit of kurbo is `ported` or
   `not-applicable`, and the column `matched` of kurbo is `cf49a7c2`. On
   2026-12-18 the ledger of kurbo holds 5 more commits, up to `da6747a9`,
   the release 0.13.2. Each one is `not-applicable`, because
   `MeasuredCurve` and the fix of the dashes in `stroke.rs` are outside
   the subset. The column `matched` is `da6747a9`, and `kurbo/SUBSET.md`
   names kurbo 0.13.2.
5. `velato.tsv` starts at `83336b65`, the head of main on 2026-11-12
   (D41). On 2026-12-14 it holds 3 commits. They raise Vello to 0.12, release
   0.13.0 and fix the web demo, and the code of `lottie` does not change. So
   each one is `not-applicable`, and the column `matched` is `6609863c`.
6. `tinyhtml5.tsv`, `tinycss2.tsv` and `cssselect2.tsv` hold no commit yet.
   The base commit of each one is the head of its main branch on
   2026-11-16: `2a933f5b` for tinyhtml5 (D49), `2cab2705` for tinycss2 and
   `fc22accd` for cssselect2 (D50). The column `matched` of each one is the
   same commit.
7. `typesetting.tsv` holds the 126 commits of go-text after `v0.3.5`, up to
   `bafa8730` of 2026-11-10 (D52). 109 are `pending`, and many of them fix a
   panic on a malformed font. 16 are `not-applicable`: merge commits, and
   commits that change only `fontscan`, the CI or other files that okage does
   not copy. One is `ported`: okage applied `e8da365e` out of order, for the
   kerning of Calibri (D59). The column `matched` is empty. Later, okage
   applied more commits out of order, for the limits of the loader (D61)
   and for the variable fonts of `internal/subsetter` (D65). On 2026-11-19,
   okage applied the 23 pending commits that fix a panic, a loop that does
   not end or a missing bound on malformed input (D67). 36 commits are
   `ported` and 74 are `pending`. D70 applied five more out of order. On
   2026-11-20, okage applied the other 69 pending commits in order. 100
   commits are `ported` and 26 are `not-applicable`, and the column
   `matched` is `bafa8730`. On the same day, okage put back the 35 test files
   that read `typesetting-utils`, at `bafa8730`, with copies of the files that
   they read (D63). The tests of 5 `not-applicable` commits are in these
   files. okage copies each file that they read, also a font that has no
   license, into `typesetting/testdata`, a module of its own (D76). No test
   skips for a missing font. On 2026-11-25 the ledger holds 127 commits, up
   to `79cc91be` of 2026-11-20, which fixes rule W5 of the bidi algorithm.
   okage ported it, so 101 commits are `ported`, and the column `matched`
   is `79cc91be`. On 2026-11-29 okage applied `89b8eb0a`, which reuses the
   buffers of the level runs and the isolating sequences of bidi, and the
   column `matched` is `89b8eb0a`. On 2026-12-14 the ledger holds 11 more
   commits, up to `135cb9ba` of 2026-12-13. okage ported 10 of them. They
   bound the table buffers and the parse of morx, parse the glyphs of glyf
   on demand, fix the direction of a line in the line wrapper, and fix two
   faults of the AAT shaper. The merge commit of #320 is `not-applicable`.
   The column `matched` is `135cb9ba`. On 2026-12-18 the ledger holds 24
   more commits, up to `8e486eb1` of 2026-12-16. okage ported 23 of them,
   and 1 changes only `fontscan`. They fix the baseline of sideways text,
   key the font cache of the shaper on the face, scale with the whole
   26.6 size, and fix letter spacing, trailing whitespace and vertical
   advances in the line wrapper. The column `matched` is `8e486eb1`.
8. `krilla.tsv`, `pdf-writer.tsv` and `subsetter.tsv` start at the base
   commits of D62. On 2026-11-18 krilla has no commit after `e3459d06`.
   On 2026-11-20 okage starts to port the commits of krilla after the base
   port, from `cc194f14` on. The column `matched` of krilla moves with each
   one, and the Rust oracle of `test/krilla` links krilla and krilla-svg at
   that commit. On 2026-11-25 the ledger holds 13 commits after
   `e3459d06`. 7 are `ported`, and 6 are `not-applicable`, each with its
   reason in its note. On 2026-11-29 the ledger holds `70a0aa80` too. It
   moves xmp-writer to a fork that adds a pretty mode, the open pull
   request typst/xmp-writer#12. okage follows the fork (D109) and ports the
   commit, so the column `matched` is `70a0aa80`. On 2026-12-14 the ledger
   holds 22 more commits, up to `f0c59ec0` of 2026-12-11. 19 are `ported`.
   2 change only forms (D62), and `9a605284` only makes the visual SVG
   tests of krilla again, so these 3 are `not-applicable`. krilla-svg uses
   the new font API of usvg 0.51 since `eaf38bbe`. `pdfsvg` takes the same API
   since okage ported resvg `f0a35db1`. The column `matched` is `f0c59ec0`.
   On 2026-12-25 the ledger holds 2 more commits, up to `8b288fdb` of
   2026-12-21. `3f7041ef` sets the resolution and the largest size of a
   filter in krilla-svg, and it is `ported`. `8b288fdb` changes only the
   tagging (D62), so it is `not-applicable`. The column `matched` is
   `8b288fdb`.
   pdf-writer has two commits after `fdf09012`. `a10fe0a3` changes only a
   comment of the forms, which the base port leaves out, so it is
   `not-applicable`. `12549ecf` reserves the capacity of a stream in
   `object.rs`. On 2026-12-14 it is `ported`, and the column `matched` of
   pdf-writer is `1aa52ae5`, the commit that krilla pins. On 2026-12-18
   the ledger holds 7 more commits, up to `7177ebad`, the version 0.16.0.
   They change the CI, the Cargo files and the examples, so each one is
   `not-applicable`, and the column `matched` is `7177ebad`. krilla still
   pins `1aa52ae5`. On 2026-11-25 subsetter has six commits after
   `v0.2.6`, and each
   one is `ported`. `b0adcc1c` sorts the tables of a font when it reads
   them. `8221117c` computes the bounds of the head table of an instance of
   a variable font. The other four change only `NOTICE`. The column
   `matched` of subsetter is `8221117c`. The Rust oracle of `test/krilla`
   links subsetter at that commit, with a patch of the version 0.2.6 that
   krilla requires. On 2026-12-14 `e7db1a2d` raises skrifa to 0.50 and
   write-fonts to 0.56. read-fonts 0.47 reads the extended list of the
   fonts of a collection, which `internal/subsetter` now reads too. The
   column `matched` of subsetter is `e7db1a2d`, and the Rust oracle links
   subsetter at that commit.
9. `siphasher.tsv` starts at `1.0.2`, which is `db817204`. On 2026-11-18
   it holds the 8 commits after it. `4b90c33a` makes `sip128.rs` faster and
   adds the method `write_u16` to `Hasher`, with the same hashes, and it is
   `pending`. The other 7 change the versions, the license files, the
   description or the links in comments, so they are `not-applicable`. The
   column `matched` is empty, because it cannot move past a pending commit.
   On 2026-11-29 the ledger holds `e8130b79` too, which changes only
   `Cargo.toml`, and it is `not-applicable`. On 2026-12-14 the ledger holds
   2 more commits, which change only `Cargo.toml`. `4b90c33a` stays
   `pending`, because krilla still takes 1.0.2. On 2026-12-25 the ledger
   holds `d03763fe` too, which changes only comments, and it is
   `not-applicable`.
10. `write-fonts.tsv` starts at `write-fonts-v0.48.0`, which is
    `9af3f318`. On 2026-11-25 it holds the 882 commits of fontations after
    it, up to 2026-11-23. 12 change a file that the port follows, and they
    are `pending`. The other 870 are merge commits, or change only other crates, or change
    other parts of write-fonts, so they are `not-applicable`. The column
    `matched` is empty. On 2026-12-14 the ledger holds 117 more commits,
    and none of them changes a file that the port follows. Of the 12
    commits that change such a file, `fc82097b` and `86f1652c` are
    `ported`. They add the flags OVERLAP_SIMPLE and CUBIC to the writer,
    and the glyphs of subsetter do not change. 9 are `not-applicable`.
    `35c20872` comes after `write-fonts-v0.56.0`, and it is `pending`.
    The port follows write-fonts 0.56.0, and the column `matched` is
    `2d0832d1`. On 2026-12-18 the ledger holds 53 more commits. None of
    them changes a file that the port follows, so each one is
    `not-applicable`, and the column `matched` stays `2d0832d1`. On
    2026-12-25 the ledger holds 27 more commits, up to 2026-12-24. The same
    is true for each of them.
11. `go-tex-math.tsv` starts at `6a6d2729`, the head of main of go-tex/math
    on 2026-11-18 (D78). On 2026-11-25 it holds the 2 commits after it.
    `6bf53a13` changes only the CI. `e33cf138` raises the version of
    go-opentype, and `texmath` reads fonts with `typesetting`. So both are
    `not-applicable`, and the column `matched` is `e33cf138`. On 2026-11-29
    the ledger holds 10 more commits, up to `55c5deec` of 2026-11-28.
    okage ported 4 of them. They size the delimiters of a fraction, set
    the alternates of `ssty` for scripts and for `\scriptstyle`, and treat a
    group of one character as that character before its scripts. The other
    6 fix faults that `texmath` already fixed. The column `matched` is
    `55c5deec`. On 2026-12-14 the ledger holds 8 more commits, up to
    `88d2a065` of 2026-12-10. okage ported 4 of them. They set the `\big`
    family at its nominal size, read `\\[length]` in an environment, add
    `WithScriptSizes` for the sizes of the scripts, and set the symbols in
    bold in `\boldsymbol`. Of the other 4, `\vcenter` is behavior that
    `texmath` already has, and 1 changes only the comments of tests. The
    fixed sub1 of a lone subscript and the fixed `\scriptspace` are
    `ported` behind the option `WithTeXScriptMetrics`, and the default keeps
    the values of the font (D117). The column `matched` is
    `88d2a065`.
12. `filtra.tsv` starts at `3ed2551c`, the head of main of filtra on
    2026-11-29 (D108). On 2026-11-29 it holds no commit, and the column
    `matched` is `3ed2551c`. On 2026-12-18 it holds 3 commits, up to
    `5329a3a2`, the release 0.1.1. okage ported 2 of them: the fix of the
    bias of feConvolveMatrix with preserveAlpha, and `Plan`, which tells
    the buffers of a filter before `Apply`. The release commit is
    `not-applicable`. The column `matched` is `5329a3a2`. The oracle of
    `test/filtra` links filtra at `c9b9bfaf`, the last commit that changes
    code, and `test/oracle` links filtra 0.1.1.
13. `xmp-writer.tsv` starts at `9498ae2b` (D99). On 2026-11-29 it held
    `a7be4a59`, the commit of the fork that krilla takes (D109). On
    2026-12-14 the fork rebased its branch `pretty` on 3 new commits of
    typst/xmp-writer main, so `a7be4a59` left the history. The ledger
    follows the new branch (D119) and lists its 7 commits. `0cf5bae7` has
    the patch of `a7be4a59`, so it is `ported` with `99d20d0`. 5 commits
    are `ported`, and they add the API for qualifiers of xmp-writer 0.3.4.
    `654e51af` changes only the CI. `dd701e9d` changes the compact output,
    and it is `pending` until krilla moves to the new branch. The column
    `matched` is `0cf5bae7`.
14. `parley.tsv` starts at the tag `v0.14.0`, which is `030e8f77` (D123).
    On 2026-12-25 it holds the 31 commits after it, up to `6cdc8da7` of
    2026-12-24. 6 change code that `internal/parley` holds, so they are
    `pending` until resvg raises its version of parley_engine. The other 25
    are `not-applicable`. The column `matched` is `3725ef3f`.

## A difference from upstream

okage differs from upstream only where a decision says so. Each difference
is in the list of [`DIFFERENCES.md`](DIFFERENCES.md), with its decision.
That list is the full list of differences, so this document does not repeat
it.

When upstream later implements the same thing, okage follows upstream. It
removes its own code and ports the commit of upstream, as step 8 of the
steps above says. A decision for a difference that upstream can fix has a
section "When upstream changes" with the steps, as D123 has.
