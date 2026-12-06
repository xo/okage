// Copyright 2026 the filtra Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package filter

// This file ports filtra_kernels src/lighting.rs.

// lighting is lighting in filtra_kernels src/lighting.rs:
// feDiffuseLighting and feSpecularLighting.
func lighting(src kernelSource, dst kernelTarget, l *lightingCore) {
	lightingInner(src, dst, l)
}

// lightingInner is lighting_inner in filtra_kernels src/lighting.rs.
func lightingInner(src kernelSource, dst kernelTarget, l *lightingCore) {
	rect := dst.rect()

	if rect.IsEmpty() {
		return
	}

	width, height := int(rect.Width()), int(rect.Height())
	// The rows above, at and below the current one, with a pixel of padding on each side and room
	// for reading a full chunk past the end.
	rows := [3][]float32{make([]float32, width+10), make([]float32, width+10), make([]float32, width+10)}
	slopes := [2][]float32{make([]float32, width+8), make([]float32, width+8)}
	pixels := make([]byte, width*4)

	alphaRow(src, rect, 0, pixels, rows[1])

	if height > 1 {
		alphaRow(src, rect, 1, pixels, rows[2])
	}

	for y := range dst.rowCount() {
		_, output := dst.rowMut(y)
		if y > 0 {
			rows[0], rows[1], rows[2] = rows[1], rows[2], rows[0]

			if y+1 < height {
				alphaRow(src, rect, y+1, pixels, rows[2])
			}
		}

		var above, below []float32
		if y > 0 {
			above = rows[0]
		}
		if y+1 < height {
			below = rows[2]
		}
		gradient(above, rows[1], below, width, &slopes)
		shade(l, rect, y, rows[1], &slopes, output)
	}
}

// gradient is gradient in filtra_kernels src/lighting.rs. A missing row is
// nil.
//
// The horizontal and vertical slopes of the alpha, with the Sobel kernels of §9.10. At the edges,
// the padding extrapolates each row linearly, which turns the central differences into the
// one-sided ones of the spec, and missing rows drop out of the weights.
func gradient(above, center, below []float32, width int, slopes *[2][]float32) {
	slopeX, slopeY := slopes[0], slopes[1]
	weight := func(row []float32) float32 {
		if row != nil {
			return 1
		}
		return 0
	}
	aboveWeight, belowWeight := weight(above), weight(below)
	rowsScale := 1 / (aboveWeight + 2 + belowWeight)
	// A difference over one row instead of two counts twice.
	spanWeight := aboveWeight + belowWeight
	var differenceScale float32
	if spanWeight > 0 {
		differenceScale = 2 / spanWeight
	}
	if above == nil {
		above = center
	}
	if below == nil {
		below = center
	}
	columnDifference := func(x int) float32 {
		return float32(differenceScale * (below[x+1] - above[x+1]))
	}

	for x := range width {
		horizontal := func(row []float32) float32 {
			return row[x+2] - row[x]
		}
		vertical := func(offset int) float32 {
			return float32((below[x+offset] - above[x+offset]) * differenceScale)
		}

		xSum := float32(horizontal(above)*aboveWeight) + float32(horizontal(center)*2)
		xSum += float32(horizontal(below) * belowWeight)
		slopeX[x] = xSum * rowsScale

		ySum := vertical(0) + float32(vertical(1)*2)
		ySum += vertical(2)
		slopeY[x] = ySum * 0.25
	}

	// The columns at the edges have a neighbor on one side only, which the vertical slopes weigh
	// by 2 and 1.
	if width == 1 {
		slopeY[0] = columnDifference(0)
	} else {
		slopeY[0] = (float32(2*columnDifference(0)) + columnDifference(1)) / 3
		slopeY[width-1] = (float32(2*columnDifference(width-1)) + columnDifference(width-2)) / 3
	}
}

// shade is shade in filtra_kernels src/lighting.rs.
func shade(l *lightingCore, rect IntRect, y int, alpha []float32, slopes *[2][]float32, output []byte) {
	slopeX, slopeY := slopes[0], slopes[1]
	scaleX, scaleY := l.scale[0], l.scale[1]
	surfaceScale := l.surfaceScale
	// One pixel is `1 / scale` user units, which `dx` and `dy` of §9.10 are measured in.
	normalX := -surfaceScale * scaleX
	normalY := -surfaceScale * scaleY
	// Each pixel is lit at its corner with the smallest user-space coordinates, which is the
	// right or bottom one where the scale is negative.
	var origin [2]float32
	for axis := range 2 {
		origin[axis] = l.origin[axis]
		if l.scale[axis] < 0 {
			origin[axis] -= 1
		}
	}
	originX, originY := origin[0], origin[1]
	userY := (float32(rect.Y0) + float32(y) - originY) / scaleY
	red, green, blue := l.color[0], l.color[1], l.color[2]

	for p := 0; p+4 <= len(output); p += 4 {
		px := p / 4
		x, lane := px/8*8, px%8
		nx := slopeX[px] * normalX
		ny := slopeY[px] * normalY
		length := 1 / sqrt32(float32(nx*nx)+(float32(ny*ny)+1))
		normal := [3]float32{nx * length, ny * length, length}
		userX := (float32(lane) + (float32(rect.X0) + float32(x) - originX)) / scaleX
		point := [3]float32{userX, userY, alpha[px+1] * surfaceScale}

		var toLight [3]float32
		var intensity float32
		switch l.light.kind {
		case lightDistant:
			toLight, intensity = l.light.direction, 1
		case lightPoint:
			toLight, _ = towards(l.light.position, point)
			intensity = 1
		default:
			var inverseDistance float32
			toLight, inverseDistance = towards(l.light.position, point)
			sx, sy, sz := l.light.direction[0], l.light.direction[1], l.light.direction[2]
			lx, ly, lz := toLight[0], toLight[1], toLight[2]
			// The cosine of the angle between the light's axis and the surface point.
			cosine := -(float32(float32(lx*sx)+float32(ly*sy)) + float32(lz*sz))
			var lit float32
			if cosine > 0 {
				lit = powSIMD(cosine, l.light.exponent)
			}
			if l.light.cone.Valid {
				// Anti-aliases the edge of the cone over one pixel, with the change of the
				// cosine across a pixel from its derivatives along x and y, which are
				// `(S + cosine · L) / distance`.
				limit := l.light.cone.Value
				invX, invY := 1/scaleX, 1/scaleY
				dx := (float32(cosine*lx) + sx) * inverseDistance * invX
				dy := (float32(cosine*ly) + sy) * inverseDistance * invY
				change := sqrt32(float32(dx*dx) + float32(dy*dy))
				coverage := fmin32(fmax32((cosine-limit)/change+0.5, 0), 1)
				intensity = lit * coverage
			} else {
				intensity = lit
			}
		}

		lx, ly, lz := toLight[0], toLight[1], toLight[2]
		nx, ny, nz := normal[0], normal[1], normal[2]
		var pixel [4]float32
		if !l.reflection.specular {
			factor := (float32(nx*lx) + (float32(ny*ly) + float32(nz*lz))) * intensity * l.reflection.constant
			channel := func(color float32) float32 {
				return fmin32(fmax32(factor*color, 0), 1) * 255
			}
			pixel = [4]float32{channel(red), channel(green), channel(blue), 255}
		} else {
			// The halfway vector between the light and the eye, which is at (0, 0, 1).
			hz := lz + 1
			length := 1 / sqrt32(float32(lx*lx)+(float32(ly*ly)+float32(hz*hz)))
			cosine := (float32(nx*lx) + (float32(ny*ly) + float32(nz*hz))) * length
			factor := powSIMD(fmax32(cosine, 0), l.reflection.exponent) * intensity * l.reflection.constant
			channel := func(color float32) float32 {
				return fmin32(fmax32(factor*color, 0), 1)
			}
			r, g, b := channel(red), channel(green), channel(blue)
			a := fmax32(fmax32(r, g), b)
			pixel = [4]float32{r * 255, g * 255, b * 255, a * 255}
		}

		pack(pixel, output[p:p+4])
	}
}

// towards is towards in filtra_kernels src/lighting.rs, for one lane.
func towards(position, point [3]float32) ([3]float32, float32) {
	dx, dy, dz := position[0]-point[0], position[1]-point[1], position[2]-point[2]
	distance := sqrt32(float32(dx*dx) + (float32(dy*dy) + float32(dz*dz)))
	inverse := 1 / distance

	return [3]float32{dx * inverse, dy * inverse, dz * inverse}, inverse
}

// alphaRow is alpha_row in filtra_kernels src/lighting.rs.
func alphaRow(src kernelSource, rect IntRect, y int, pixels []byte, row []float32) {
	src.copyRow(int64(rect.Y0)+int64(y), int64(rect.X0), pixels)

	for i := 0; i+4 <= len(pixels); i += 4 {
		row[1+i/4] = float32(pixels[i+3]) * (1.0 / 255.0)
	}

	width := int(rect.Width())

	if width > 1 {
		row[0] = float32(2*row[1]) - row[2]
		row[width+1] = float32(2*row[width]) - row[width-1]
	} else {
		row[0] = row[1]
		row[2] = row[1]
	}
}
