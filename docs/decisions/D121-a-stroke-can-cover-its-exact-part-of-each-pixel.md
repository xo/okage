# D121. A stroke can cover its exact part of each pixel

Status: Decided, amends D54.

ivy asks for one rule for thin strokes in the device of okage (ivy D118 of
2026-12-23). No stroke is widened to a pixel, and the ink of a stroke, the
sum of the coverage of its pixels, is its width times its length. ivy saw
1.1 to 1.5 pixels of ink for a border of 0.72 points at 96 dots for each
inch, which is 0.96 pixels.

## What okage does today

These are the parts of the exact ink of a line of 60 pixels. Each cell is
the range over three positions in the pixel. The three modes of okage are
`StrokePath` with the default `Paint`, `StrokePath` with
`Paint.StrokeAdjust`, and `FillPath` of the outline of the stroke with
`Coverage8x8`. The last column is `mutool draw` of MuPDF 1.25.1 at 72 dots
for each inch.

| Angle | Width | Default | `StrokeAdjust` | Outline, 8x8 | MuPDF |
| --- | --- | --- | --- | --- | --- |
| 0 | 0.25 | 0.99 to 1.00 | 4.00 | 0.99 to 1.00 | 1.07 to 1.34 |
| 0 | 0.5 | 1.00 | 2.00 | 1.00 | 1.07 to 1.21 |
| 0 | 0.72 | 1.00 | 1.39 | 1.04 to 1.05 | 1.03 to 1.12 |
| 0 | 0.96 | 1.00 | 1.04 | 1.04 | 1.04 to 1.12 |
| 0 | 1.5 | 1.00 | 1.33 | 1.00 | 1.02 to 1.07 |
| 30 | 0.25 to 0.96 | 0.86 to 0.87 | 1.04 to 4.00 | 1.00 | 0.93 to 1.16 |
| 45 | 0.25 to 0.96 | 0.70 to 0.71 | 0.92 to 3.55 | 0.89 to 1.11 | 0.97 to 1.07 |

1. The default does not widen a stroke. `treatAsHairline` of `painter.go`
   sends a stroke of 1 pixel or less to the hairline code, with its width as
   its coverage. The ink of a horizontal or vertical stroke is exact.
2. A hairline at an angle is too light. The hairline code of tiny-skia gives
   a column, or a row when the line is steep, the coverage of the width. At
   45 degrees, that is 0.71 of the ink. D16 keeps this, because the bytes
   are those of tiny-skia.
3. `Paint.StrokeAdjust` widens a stroke. Step 3 of D54 rounds the width to a
   whole number of pixels, at least 1. This is the one minimum width in
   okage. ivy asked for it, because a thin line across the border of two
   pixels was light.
4. A fill of a thin rectangle rounds its edges to the grid of the samples,
   a quarter of a pixel or an eighth of a pixel.

`StrokeAdjust` alone gives 1.04 times the ink for a border of 0.96 pixels.
So it does not explain 1.1 to 1.5 pixels. The cause of the rest is not
known, because the code of ivy was not available for this work.

## The decision

1. `Coverage` gets a third value, `CoverageExact`. `StrokePath` with it does
   not use a hairline, unless the width is 0. It fills the outline of the
   stroke, and the coverage of a pixel is the area of the outline in it.
2. A new rasterizer computes the areas, because the grid of 8 by 8 samples
   has errors of up to 11 percent for a thin stroke. `FillPath` with
   `CoverageExact` uses it too. `FillRect`, a hairline and a `Mask` do not
   change.
3. `StrokeAdjust` keeps its rule. A program that wants the exact ink does not
   set it.
4. The default does not change, so the renderer still gives the bytes of
   tiny-skia (D16).

On 2026-12-23 the maintainers answered question 45 with answer 1, this
decision. The other answers were to change nothing in okage, and to remove
the rounding from `StrokeAdjust`.

## The rasterizer

`scan_path_exact.go` holds the rasterizer. It ports no upstream code.

1. The path becomes lines. A curve is at most 1/128 of a pixel from its
   lines.
2. Each row of pixels is cut into bands. No line starts, ends or crosses
   another line inside a band. The winding rule gives the filled parts of a
   band, and each one is a trapezoid with an area that has a closed form. So
   a part that the outline of a stroke covers twice, such as at a join,
   counts once.
3. The bands end on a grid of 1024 steps in a pixel. After 64 crossings in a
   row, a crossing ends a band on a grid of 64 steps only. This puts a bound
   on the time of a path with many crossings. A path of 2000 random lines on
   100 by 100 pixels takes about 0.2 seconds.
4. The filler clips a path itself when each coordinate is within 65536
   pixels. A larger path goes through the edge clipper of upstream, and a
   curve that enters the clip there can be off by a few percent in a pixel at
   the side.
5. The arithmetic is in float64, with an explicit conversion of each product.
   The bytes are the same in each build (D16).

With `CoverageExact`, the ink of the strokes of the table is 0.998 to 1.005
times the exact ink at 0, 17, 30 and 45 degrees. The rest is the rounding of
each pixel to a step of 1/255. A thinner stroke has a larger part of it.

These are times of the benchmarks of `bench_coverage_test.go` on one machine,
in the scalar build:

| Benchmark | Before | `CoverageExact` |
| --- | --- | --- |
| A large path, against `Coverage8x8` | 1.28 ms | 1.45 ms |
| 800 small glyphs, against `Coverage8x8` | 13.2 ms | 20.4 ms |
| 200 thin lines, against hairlines | 37.0 ms | 33.8 ms |

## Tests

`TestStrokeInk` in `stroke_ink_test.go` holds the ink of the default, with
the light hairlines at an angle. `TestStrokeInkExact` holds the exact ink at
24 angles. `coverage_exact_test.go` compares 300 random polygons that cross
themselves with a grid of 64 by 64 samples, for both winding rules. It also
tests curves, the clip, the tiles, hostile paths and the bytes.
