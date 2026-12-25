# D127. A mask fills a rectangle without the scan converter

Status: Decided, amends D86.

On 2026-12-25 the maintainers asked for items 1 and 2 of "Work for okage" in
the backlog of ivy. Each change gives the same bytes as before.

1. `MaskFromLuminance` takes a byte divided by 255 from a table of 256
   floats. For an opaque pixel, it leaves out the three divisions by the
   alpha, because a division by 1.0 is exact. `MaskFromPixmap` with
   `MaskTypeLuminance` runs the same loop.
2. The pipelines of the blitter of a mask are the same for each mask. A
   `sync.Pool` keeps the blitters, so a fill does not compile them again. A
   pipeline holds the state of its run, so two goroutines cannot share one.
   A blitter in the pool holds no pixels.
3. `FillPath` and `IntersectPath` fill a rectangle along the axes without
   the scan converter. The path must have the form that `PathFromRect` makes,
   and the transform must keep its sides along the axes. The code computes
   the coverage that the grid of 4 by 4 samples gives each pixel. A mask
   that is wider or taller than 8191 pixels takes the scan converter.
4. `IntersectPath` on a mask of `NewRectMask` makes only the pixels that the
   path can cover inside the rectangle. Item 7 of D86 made the pixels of the
   whole rectangle first.

## Times

These are the means of two runs on an x86-64 machine in the scalar build, for a mask of
1200 by 800 pixels, a rectangle of 60 by 20 pixels and a circle with a
radius of 10 pixels. The pixmap of the luminance has 1000 by 1000 pixels.

| Benchmark | Before | After |
| --- | --- | --- |
| `MaskFromLuminance/Opaque` | 19.4 ms | 10.0 ms |
| `MaskFromLuminance/Mixed` | 19.1 ms | 14.9 ms |
| `MaskFillPath/Rect` | 31.4 µs | 1.3 µs |
| `MaskFillPath/Circle` | 37.9 µs | 24.4 µs |
| `MaskIntersectPath/Pixels/Rect` | 43.9 µs | 13.8 µs |
| `MaskIntersectPath/Pixels/Circle` | 43.0 µs | 30.9 µs |
| `MaskIntersectPath/RectMask/Rect` | 1.08 ms | 4.4 µs |
| `MaskIntersectPath/RectMask/Circle` | 1.11 ms | 32.5 µs |

A fill of the circle allocated 5.3 KB and now allocates 0.4 KB. A fill of
the rectangle allocates nothing when the mask already holds its pixels.

## Tests

`mask_fill_rect_test.go` compares each change with the code that it replaces:
20,000 random rectangles with the scan converter, each value of a pixel and
each coverage with the pipeline, 5,000 intersections with a mask of
`NewRectMask`, and the luminance with the divisions of upstream. A SHA-256 of
60,000 random masks was the same before and after the change, in the scalar
build and in the SIMD build.
