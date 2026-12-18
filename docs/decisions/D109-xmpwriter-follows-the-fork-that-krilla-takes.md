# D109. `internal/xmpwriter` follows the fork that krilla takes

Status: Decided, amends D99, amended by D119.

## Context

D99 ported the crate xmp-writer at the commit `9498ae2b` of
`https://github.com/typst/xmp-writer`, which krilla took from git. The
commit `70a0aa80` of krilla, of 2026-11-28, pretty-prints the XMP metadata
when the setting `pretty` is on. It takes xmp-writer from the fork
`https://github.com/LaurenzV/xmp-writer`, at the commit `a7be4a59`. That
commit adds `Settings` with a field `pretty`, and `XmpWriter::with_settings`.
It is one commit after `9498ae2b`, and it is the open pull request
typst/xmp-writer#12.

On 2026-11-29 the maintainers decided to follow the fork, as krilla does.

## The decision

1. The row of xmp-writer in `docs/upstream/upstreams.tsv` keeps its name,
   its checkout and its base commit `9498ae2b`. Its URL becomes the URL of
   the fork, which krilla takes. The remote `origin` of the checkout is the
   fork, and `origin/HEAD` points at its branch `pretty`, which holds
   `a7be4a59`. The remote `typst` keeps the repository of typst. The ledger
   of xmp-writer lists `a7be4a59`, and okage ports it.
2. `pdf` ports `70a0aa80` of krilla with the new settings. The default of
   `pretty` is false, so a document without `WithPretty(true)` keeps its
   bytes.
3. When typst/xmp-writer merges the pull request, or krilla moves back to
   typst, the row follows krilla again, and the ledger records the commits
   of that repository.

## Why

okage follows krilla, and krilla takes the fork. Without the fork, a port
of `70a0aa80` needs a pretty mode that xmp-writer does not have.
