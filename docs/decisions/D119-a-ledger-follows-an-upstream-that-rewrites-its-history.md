# D119. A ledger follows an upstream that rewrites its history

Status: Decided, amends D12 and D109.

## Context

D12 gives each upstream a ledger that lists every commit after its base
commit, oldest first. A test in `test/repo` makes sure that the ledger holds
exactly the commits of `git rev-list --reverse <base>..origin/HEAD`.

On 2026-12-14 the fork of xmp-writer that krilla takes (D109) rebased its
branch `pretty` on 3 new commits of typst/xmp-writer main. The commit
`a7be4a59`, which okage ported as `99d20d0`, left the history of the
branch. The commit `0cf5bae` of the new branch has the same patch. D109
says that the ledger lists `a7be4a59`, and no decision covered a rewritten
history. On 2026-12-18 the maintainers chose a rule for each upstream.

## The decision

1. A ledger follows the history of its upstream as it is now. When an
   upstream rewrites its history, for example with a rebase or a forced
   push, the rows of the commits that left the history are deleted.
2. Each new commit gets a row of its own, as in any other sync.
3. A new commit with the same patch as a deleted `ported` commit is
   `ported`, with the okage commit of the deleted row. Its note names the
   old hash. `git range-diff` or `git patch-id` shows that the patches are
   the same.
4. A new commit with the same patch as a deleted `not-applicable` commit is
   `not-applicable`, with the same reason.
5. A new commit whose patch differs is ported, or recorded, as a new
   commit.
6. If the base commit of the ledger left the history, the maintainers
   choose a new base. This decision does not choose it.
7. The column `matched` follows the rules of D12 on the new history. The
   commit that records the rewrite names the old and the new hashes in its
   message, and the ledger paragraph of `docs/UPSTREAM.md` says what
   happened.
8. okage code keeps its comments. A comment that names an old hash can stay,
   because the okage commit and the ledger note lead to the new one.

For xmp-writer, the row of `a7be4a59` is deleted. `0cf5bae` is `ported`
with `99d20d0`, and the ledger lists the 7 commits of the new branch. This
replaces the sentence of D109, item 1, that says the ledger lists
`a7be4a59`.

## Why

The ledger test compares the ledger with the history of the upstream, so a
row of a commit that left the history makes it fail. A row of a commit
that exists nowhere also points a reader at nothing. The okage commit of a
ported patch stays true when the patch only moves, so it keeps its place
on the new commit.
