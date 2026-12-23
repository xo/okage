# Backlog

This document holds the work that is known and not done, with where each item
came from. When an item is done, delete it, and record anything that was
decided in [`decisions/`](decisions/README.md).

Work on the port goes in units: one upstream file with its tests. Claim a unit
under "Units in progress" before you start, with the name of your session.
When the change is committed, delete the claim.

## Units in progress

## Work that is decided and not started

1. `CoverageExact` of `Paint.Coverage`, which D121 decided on 2026-12-23 for
   ivy. `StrokePath` with it fills the outline of a stroke by its exact area
   in each pixel, and uses no hairline unless the width is 0. It needs a
   rasterizer that computes areas. `TestStrokeInk` then gets the exact ink at
   each angle for this mode.
