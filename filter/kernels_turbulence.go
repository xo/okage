// Copyright 2026 the filtra Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package filter

import (
	"math"

	"github.com/xo/okage/internal/wide"
)

// This file ports filtra_kernels src/turbulence.rs.

// turbulence is turbulence in filtra_kernels src/turbulence.rs:
// feTurbulence, sampled at the corner of each pixel with the smallest noise
// coordinates.
func turbulence(dst kernelTarget, t *turbulenceCore) {
	lattice := newLattice(t.seed)
	noise := newNoise(t)

	turbulenceInner(lattice, &noise, dst)
}

// The spec allows clamping the number of octaves (§9.21); later octaves change the result by
// less than 2⁻²⁴.
const maxOctaves = 24

// The constants of filtra_kernels src/turbulence.rs.
const (
	bSize   = 0x100
	perlinN = 4096.0

	randM int64 = 2147483647
	randA int64 = 16807
	randQ int64 = 127773
	randR int64 = 2836
)

// turbulenceInner is turbulence_inner in filtra_kernels
// src/turbulence.rs.
func turbulenceInner(lattice *lattice, noise *noise, dst kernelTarget) {
	rect := dst.rect()
	selectLattice := func(b uint8) uint8 {
		return lattice.selector[b]
	}
	points := make([]float64, 0, max(int(rect.X1)-int(rect.X0), 0))
	for x := rect.X0; x < rect.X1; x++ {
		points = append(points, (float64(x)-noise.origin[0])*noise.frequency[0])
	}
	sums := make([]float32, len(points)*4)

	for row := range dst.rowCount() {
		y, out := dst.rowMut(row)
		clear(sums)

		pointY := (float64(y) - noise.origin[1]) * noise.frequency[1]
		factor := 1.0

		for _, stitch := range noise.stitches {
			by0, ry0 := latticeCell(float64(pointY*factor) + perlinN)
			by1 := by0 + 1

			if stitch.Valid {
				by0 = wrapTurbulence(by0, stitch.Value.wrapY, stitch.Value.height)
				by1 = wrapTurbulence(by1, stitch.Value.wrapY, stitch.Value.height)
			}

			b0, b1 := uint8(by0), uint8(by1)
			sy := sCurve(ry0)
			ry1 := ry0 - 1
			weight := float32(1 / factor)

			for p, pointX := range points {
				sum := sums[p*4 : p*4+4 : p*4+4]
				bx0, rx0 := latticeCell(float64(pointX*factor) + perlinN)
				bx1 := bx0 + 1

				if stitch.Valid {
					bx0 = wrapTurbulence(bx0, stitch.Value.wrapX, stitch.Value.width)
					bx1 = wrapTurbulence(bx1, stitch.Value.wrapX, stitch.Value.width)
				}

				i, j := selectLattice(uint8(bx0)), selectLattice(uint8(bx1))
				corner := func(i, b uint8) *[8]float32 {
					return &lattice.gradients[selectLattice(i+b)]
				}
				sx := sCurve(rx0)
				rx1 := rx0 - 1
				g00, g10, g01, g11 := corner(i, b0), corner(j, b0), corner(i, b1), corner(j, b1)

				var halves [8]float32
				for lane := range 8 {
					m00, m10, m01, m11 := rx0, rx1, rx0, rx1
					if lane >= 4 {
						m00, m10, m01, m11 = ry0, ry0, ry1, ry1
					}
					d00 := float32(g00[lane] * m00)
					d10 := float32(g10[lane] * m10)
					d01 := float32(g01[lane] * m01)
					d11 := float32(g11[lane] * m11)
					a := d00 + float32((d10-d00)*sx)
					b := d01 + float32((d11-d01)*sx)
					halves[lane] = a + float32((b-a)*sy)
				}

				for c := range 4 {
					value := halves[c] + halves[c+4]
					if !noise.fractal {
						value = abs32(value)
					}
					sum[c] = float32(value*weight) + sum[c]
				}
			}

			factor *= 2
		}

		for p := 0; p+4 <= len(out); p += 4 {
			s := sums[p : p+4]
			var channels [4]float32
			for c := range 4 {
				if noise.fractal {
					channels[c] = (s[c] + 1) * 0.5
				} else {
					channels[c] = s[c]
				}
			}

			pack(premultiply(channels), out[p:p+4])
		}
	}
}

// lattice is Lattice in filtra_kernels src/turbulence.rs.
type lattice struct {
	selector [bSize]uint8
	// Each entry holds the x-components of the four channels' gradients, then the y-components,
	// so one load serves all channels and the two halves add up to the dot products.
	gradients [bSize][8]float32
}

// newLattice is Lattice::new in filtra_kernels src/turbulence.rs.
func newLattice(seedValue int64) *lattice {
	seed := setupSeed(seedValue)
	next := func() int64 {
		seed = random(seed)
		return seed
	}
	component := func() float64 {
		return float64((next()%(2*bSize))-bSize) / bSize
	}
	l := new(lattice)

	// The setup of SVG 1.1 (§15.24), which all implementations kept: Filter Effects 1 redraws
	// vectors that are zero or longer than 1, which gives a different pattern for a seed.
	for channel := range 4 {
		for g := range l.gradients {
			x := component()
			y := component()
			length := math.Sqrt(float64(x*x) + float64(y*y))

			// The reference code divides a zero vector by its zero length, which gives NaN; it
			// stays zero instead.
			if length > 0 {
				x, y = x/length, y/length
			}
			l.gradients[g][channel] = float32(x)
			l.gradients[g][channel+4] = float32(y)
		}
	}

	for i := range l.selector {
		l.selector[i] = uint8(i)
	}

	for i := bSize - 1; i >= 1; i-- {
		j := int(next() % bSize)
		l.selector[i], l.selector[j] = l.selector[j], l.selector[i]
	}

	return l
}

// setupSeed is setup_seed in filtra_kernels src/turbulence.rs.
func setupSeed(seed int64) int64 {
	if seed <= 0 {
		seed = -(seed % (randM - 1)) + 1
	}

	return min(seed, randM-1)
}

// random is random in filtra_kernels src/turbulence.rs.
func random(seed int64) int64 {
	result := randA*(seed%randQ) - randR*(seed/randQ)

	if result <= 0 {
		return result + randM
	}
	return result
}

// noise is Noise in filtra_kernels src/turbulence.rs.
type noise struct {
	frequency [2]float64
	stitches  []Optional[stitch]
	fractal   bool
	origin    [2]float64
}

// stitch is Stitch in filtra_kernels src/turbulence.rs.
type stitch struct {
	width  int64
	height int64
	wrapX  int64
	wrapY  int64
}

// newNoise is Noise::new in filtra_kernels src/turbulence.rs.
func newNoise(t *turbulenceCore) noise {
	origin := [2]float64{float64(t.origin[0]), float64(t.origin[1])}
	frequency := [2]float64{float64(t.baseFrequency[0]), float64(t.baseFrequency[1])}
	octaves := int(min(t.octaves, maxOctaves))
	stitches := make([]Optional[stitch], octaves)

	if t.stitchTile.Valid {
		tile := t.stitchTile.Value
		edges := [2][2]float64{
			{float64(tile.X0), float64(tile.X1)},
			{float64(tile.Y0), float64(tile.Y1)},
		}
		size := [2]float64{edges[0][1] - edges[0][0], edges[1][1] - edges[1][0]}
		for axis := range 2 {
			frequency[axis] = math.Copysign(stitchFrequency(math.Abs(frequency[axis]), size[axis]), frequency[axis])
		}

		// A negative frequency flips the noise, which then starts at the far edge of the tile.
		var start [2]float64
		var dims [2]int64
		for axis := range 2 {
			a := (edges[axis][0] - origin[axis]) * frequency[axis]
			b := (edges[axis][1] - origin[axis]) * frequency[axis]
			start[axis] = fmin64(a, b)
			dims[axis] = wide.Trunc64I64(float64(size[axis]*math.Abs(frequency[axis])) + 0.5)
		}

		s := stitch{
			width:  dims[0],
			height: dims[1],
			wrapX:  wide.Trunc64I64(start[0] + perlinN + float64(dims[0])),
			wrapY:  wide.Trunc64I64(start[1] + perlinN + float64(dims[1])),
		}

		// The reference code's integers overflow for huge frequencies; these wrap instead.
		for i := range stitches {
			stitches[i] = Some(s)
			s = stitch{
				width:  s.width * 2,
				height: s.height * 2,
				wrapX:  s.wrapX*2 - perlinN,
				wrapY:  s.wrapY*2 - perlinN,
			}
		}
	}

	// Where the frequency is negative, the corner with the smallest noise coordinates is the
	// right or bottom one.
	for axis := range 2 {
		if frequency[axis] < 0 {
			origin[axis]--
		}
	}

	return noise{
		frequency: frequency,
		stitches:  stitches,
		fractal:   t.fractalNoise,
		origin:    origin,
	}
}

// stitchFrequency is stitch_frequency in filtra_kernels src/turbulence.rs.
func stitchFrequency(frequency, size float64) float64 {
	if frequency == 0 {
		return frequency
	}

	low := math.Floor(size*frequency) / size
	high := math.Ceil(size*frequency) / size

	if frequency/low < high/frequency {
		return low
	}
	return high
}

// latticeCell is lattice_cell in filtra_kernels src/turbulence.rs.
func latticeCell(t float64) (int64, float32) {
	cell := math.Trunc(t)
	var off float64
	if !math.IsInf(t, 0) && t == t {
		off = t - cell
	}

	return wide.Trunc64I64(cell), float32(off)
}

// sCurve is s_curve in filtra_kernels src/turbulence.rs.
func sCurve(t float32) float32 {
	return t * t * (3 - 2*t)
}

// wrapTurbulence is wrap in filtra_kernels src/turbulence.rs. It takes the
// suffix of its module, because the kernel of tile has a wrap too (D10).
func wrapTurbulence(b, wrap, size int64) int64 {
	if b >= wrap {
		return b - size
	}
	return b
}
