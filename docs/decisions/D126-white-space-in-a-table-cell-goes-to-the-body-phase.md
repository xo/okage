# D126. White space in a table cell goes to the body phase

Status: Decided, amends D49.

On 2026-12-25 the maintainers asked for item 5 of "Work for okage" in the
backlog of ivy.

The HTML standard processes a character in a cell or in a caption with the
rules of the body. tinyhtml5 does so for the other characters, but its
phases `InCellPhase` and `InCaptionPhase` have no method for white space. The
parser then inserted the white space itself. So the newline right after
`<pre>` in a cell stayed in the tree, and white space in a cell did not open
the formatting elements again.

`inCellPhase` and `inCaptionPhase` now give white space to `inBodyPhase`. The
newline after `<pre>`, `<listing>` and `<textarea>` goes away in a cell and
in a caption, as it does in the body. ivy asked for the cell only. The
caption has the same fault and the same rule in the standard.

Chromium gives the same trees for the cases that were compared. Each test of
html5lib-tests that passed before passes now. `html/okage_cell_space_test.go`
tests the cell and the caption, because html5lib-tests did not show the
fault.

One case is left. In `<table><pre>`, the parser moves `<pre>` before the
table, and it keeps the newline. The backlog holds it.
