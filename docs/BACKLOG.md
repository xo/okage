# Backlog

This document holds the work that is known and not done, with where each item
came from. When an item is done, delete it, and record anything that was
decided in [`decisions/`](decisions/README.md).

Work on the port goes in units: one upstream file with its tests. Claim a unit
under "Units in progress" before you start, with the name of your session.
When the change is committed, delete the claim.

## Units in progress

## Known faults

1. On a 32-bit system, `parseMap` in
   `typesetting/font/opentype/tables/xvar_src.go` can panic on a malformed
   font. It computes `entrySize*mapCount` in `int`. A `DeltaSetIndexMap` of
   format 1 with a count of 0x40000001 passes the length test, and `make`
   then stops with "makeslice: len out of range". On a 64-bit system the
   function returns an error. A test with `GOARCH=386` showed this on
   2026-12-25. The generated parsers that multiply a count, such as
   `ParseLayerList`, can have the same fault, and no test ran them. The fix
   of read-fonts for the same fault is `d23c143c` of fontations.
2. `ParseAvar` in `typesetting` accepts an `avar` table with an unknown major
   version, such as 3. FreeType, HarfBuzz and read-fonts ignore such a table.
   The fix of read-fonts is `6a780665` of fontations. Found on 2026-12-25.
3. `html` keeps the newline right after `<pre>` when the parser moves `<pre>`
   out of a table, as in `<table><pre>`. The HTML standard and Chromium drop
   it. tinyhtml5 has the same fault: its phase of the table gives all white
   space to the phase of the text of a table. Found on 2026-12-25 with D126.
