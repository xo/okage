package filtra

import (
	"fmt"
	"math"
	"math/rand/v2"
	"testing"

	"github.com/xo/okage/filter"
)

// TestRandom compares okage with filtra on random filters, random pixels
// and random transforms.
func TestRandom(t *testing.T) {
	if skipReason != "" {
		t.Skip(skipReason)
	}
	r := rand.New(rand.NewPCG(*flagSeed, *flagSeed^0x6669_6c74_7261))
	questions := make([]applyQuestion, 0, *flagN)
	results := make([]result, 0, *flagN)
	for range *flagN {
		width, height := uint32(1+r.IntN(40)), uint32(1+r.IntN(40))
		pixels := randomPixels(r, width, height)
		ts := randomTransform(r)
		f := randomFilter(r, width, height, ts)
		q, res := applyOkage(&f, pixels, width, height, ts, randomDraw)
		questions = append(questions, q)
		results = append(results, res)
	}
	c := compare(t, questions, results, func(i int) string {
		return fmt.Sprintf("random filter %d (seed %d)", i, *flagSeed)
	})
	t.Logf("%d random filters: %v", len(questions), c)
}

// randomDraw draws pixels for a node of feImage that depend only on the
// node and the rectangle, so that okage and filtra get the same image.
func randomDraw(node int, _ filter.Rect, rect filter.IntRect, data []byte) {
	r := rand.New(rand.NewPCG(uint64(node), uint64(uint32(rect.X0))<<32|uint64(uint32(rect.Y0))))
	for i := 0; i+4 <= len(data); i += 4 {
		a := byte(r.IntN(256))
		data[i], data[i+1], data[i+2], data[i+3] = byte(r.IntN(int(a)+1)), byte(r.IntN(int(a)+1)), byte(r.IntN(int(a)+1)), a
	}
}

// randomPixels returns random premultiplied pixels. A few images hold
// pixels whose colors are larger than their alpha, which filtra also takes.
func randomPixels(r *rand.Rand, width, height uint32) []byte {
	data := make([]byte, width*height*4)
	invalid := r.IntN(10) == 0
	// Most images have a transparent border and a shape in the middle.
	x0, y0 := r.IntN(int(width)), r.IntN(int(height))
	x1, y1 := x0+1+r.IntN(int(width)-x0), y0+1+r.IntN(int(height)-y0)
	if r.IntN(4) == 0 {
		x0, y0, x1, y1 = 0, 0, int(width), int(height)
	}
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			i := (y*int(width) + x) * 4
			a := byte(r.IntN(256))
			if r.IntN(3) == 0 {
				a = 255
			}
			for c := range 3 {
				if invalid {
					data[i+c] = byte(r.IntN(256))
				} else {
					data[i+c] = byte(r.IntN(int(a) + 1))
				}
			}
			data[i+3] = a
		}
	}
	return data
}

// randomTransform returns a scale and a translation, with a flipped axis
// now and then.
func randomTransform(r *rand.Rand) filter.Transform {
	scale := func() float32 {
		switch r.IntN(6) {
		case 0, 1:
			return 1
		case 2:
			return 2
		case 3:
			return -1
		case 4:
			return 0.5 + r.Float32()*2
		}
		return -(0.5 + r.Float32()*2)
	}
	sx, sy := scale(), scale()
	var tx, ty float32
	if sx < 0 {
		tx = 40
	}
	if sy < 0 {
		ty = 40
	}
	if r.IntN(2) == 0 {
		tx += float32(r.IntN(9) - 4)
		ty += float32(r.IntN(9) - 4)
	}
	return filter.NewTransform(sx, sy, tx, ty)
}

// randomFilter returns a random filter of up to 6 nodes.
func randomFilter(r *rand.Rand, width, height uint32, ts filter.Transform) filter.Filter[int] {
	region := filter.NewRect(-5+r.Float32()*10, -5+r.Float32()*10, float32(width)+r.Float32()*20-10, float32(height)+r.Float32()*20-10)
	if r.IntN(3) == 0 {
		region = filter.NewRect(-10, -10, float32(width)+20, float32(height)+20)
	}
	if ts.Sx != 1 || ts.Sy != 1 {
		region = filter.NewRect(-50, -50, 150, 150)
	}
	f := filter.NewFilter[int](region)
	count := 1 + r.IntN(6)
	for i := range count {
		p, inputs := randomPrimitive(r, i)
		if _, ok := p.(filter.Merge); ok {
			inputs = r.IntN(4)
		}
		ins := make([]filter.Input, 0, inputs+1)
		for range inputs {
			ins = append(ins, randomInput(r, i))
		}
		if r.IntN(15) == 0 {
			// A wrong number of inputs makes the node transparent.
			ins = append(ins, randomInput(r, i))
		}
		node := filter.NewNode[int](p, ins...)
		node.ColorInterpolation = filter.ColorInterpolation(r.IntN(3))
		if r.IntN(6) == 0 {
			sub := func(lo, n int) filter.Optional[float32] {
				if r.IntN(2) == 0 {
					return filter.Optional[float32]{}
				}
				return filter.Some(float32(lo+r.IntN(n)) + float32(r.IntN(2))*0.5)
			}
			node.Subregion = filter.Subregion{X: sub(-5, 25), Y: sub(-5, 25), Width: sub(-2, 40), Height: sub(-2, 40)}
		}
		f.Push(node)
	}
	return f
}

// randomInput returns a random input of the node at index.
func randomInput(r *rand.Rand, index int) filter.Input {
	switch n := r.IntN(10); {
	case n < 2:
		return filter.SourceGraphic
	case n < 3:
		return filter.SourceAlpha
	case n < 4:
		// A reference to a later node, which Push redirects.
		return filter.ResultInput(index + r.IntN(3))
	}
	if index == 0 {
		return filter.SourceGraphic
	}
	return filter.ResultInput(r.IntN(index))
}

// randomColor returns a random color, at times out of the range of 0 to 1.
func randomColor(r *rand.Rand) filter.Color {
	c := func() float32 {
		if r.IntN(10) == 0 {
			return r.Float32()*3 - 1
		}
		return r.Float32()
	}
	return filter.NewColor(c(), c(), c(), c())
}

// odd returns v, or now and then a value that filtra must handle: 0, a
// negative value, a large value, an infinity or NaN.
func odd(r *rand.Rand, v float32) float32 {
	if r.IntN(25) != 0 {
		return v
	}
	return []float32{0, -v, -1, 1e6, float32(math.Inf(1)), float32(math.NaN())}[r.IntN(6)]
}

// randomTransfer returns a random transfer function.
func randomTransfer(r *rand.Rand) filter.TransferFunction {
	values := func() []float32 {
		v := make([]float32, r.IntN(6))
		for i := range v {
			v[i] = r.Float32()*1.4 - 0.2
		}
		return v
	}
	switch r.IntN(5) {
	case 1:
		return filter.TransferTable(values())
	case 2:
		return filter.TransferDiscrete(values())
	case 3:
		return filter.TransferLinear(r.Float32()*3-1, r.Float32()-0.5)
	case 4:
		return filter.TransferGamma(r.Float32()*2, odd(r, r.Float32()*4), r.Float32()-0.5)
	}
	return filter.TransferFunction{}
}

// randomLight returns a random light source.
func randomLight(r *rand.Rand) filter.LightSource {
	switch r.IntN(3) {
	case 0:
		return filter.DistantLight{Azimuth: r.Float32() * 360, Elevation: r.Float32()*180 - 90}
	case 1:
		return filter.PointLight{X: r.Float32()*60 - 10, Y: r.Float32()*60 - 10, Z: r.Float32()*40 - 5}
	}
	s := filter.DefaultSpotLight()
	s.X, s.Y, s.Z = r.Float32()*60-10, r.Float32()*60-10, r.Float32()*40
	s.PointsAtX, s.PointsAtY, s.PointsAtZ = r.Float32()*40, r.Float32()*40, r.Float32()*5
	s.SpecularExponent = odd(r, r.Float32()*20)
	if r.IntN(2) == 0 {
		s.LimitingConeAngle = filter.Some(r.Float32() * 90)
	}
	return s
}

// randomPrimitive returns a random primitive for the node at index, and the
// number of its inputs.
func randomPrimitive(r *rand.Rand, index int) (filter.Primitive, int) {
	switch r.IntN(18) {
	case 0:
		return filter.Blend{Mode: filter.BlendMode(r.IntN(16)), NoComposite: r.IntN(4) == 0}, 2
	case 1:
		switch r.IntN(4) {
		case 0:
			var m [20]float32
			for i := range m {
				m[i] = r.Float32()*2 - 0.5
			}
			return filter.NewColorMatrix(m), 1
		case 1:
			return filter.SaturateMatrix(odd(r, r.Float32()*2)), 1
		case 2:
			return filter.HueRotateMatrix(odd(r, r.Float32()*720-360)), 1
		}
		return filter.LuminanceToAlphaMatrix(), 1
	case 2:
		return filter.ComponentTransfer{Red: randomTransfer(r), Green: randomTransfer(r), Blue: randomTransfer(r), Alpha: randomTransfer(r)}, 1
	case 3:
		op := filter.CompositeOperator{Kind: filter.CompositeOperatorKind(r.IntN(7))}
		if op.Kind == filter.CompositeArithmetic {
			op.K1, op.K2, op.K3, op.K4 = r.Float32()*2-1, r.Float32()*2-1, r.Float32()*2-1, r.Float32()-0.5
		}
		return filter.Composite{Operator: op}, 2
	case 4:
		c := filter.DefaultConvolveMatrix()
		c.OrderX, c.OrderY = uint32(r.IntN(5)), uint32(r.IntN(5))
		n := int(c.OrderX * c.OrderY)
		if n == 0 {
			n = 9
		}
		if r.IntN(10) == 0 {
			n++
		}
		c.Kernel = make([]float32, n)
		for i := range c.Kernel {
			c.Kernel[i] = float32(r.IntN(7) - 2)
		}
		if r.IntN(3) == 0 {
			c.Divisor = filter.Some(odd(r, float32(r.IntN(9)-2)))
		}
		c.Bias = r.Float32()*0.4 - 0.2
		if r.IntN(3) == 0 {
			c.TargetX = filter.Some(int32(r.IntN(6) - 1))
		}
		if r.IntN(3) == 0 {
			c.TargetY = filter.Some(int32(r.IntN(6) - 1))
		}
		c.EdgeMode = filter.EdgeMode(r.IntN(4))
		c.PreserveAlpha = r.IntN(2) == 0
		return c, 1
	case 5:
		d := filter.NewDiffuseLighting(randomLight(r))
		d.SurfaceScale = odd(r, r.Float32()*10-2)
		d.DiffuseConstant = r.Float32() * 2
		d.LightingColor = randomColor(r)
		return d, 1
	case 6:
		s := filter.NewSpecularLighting(randomLight(r))
		s.SurfaceScale = odd(r, r.Float32()*10-2)
		s.SpecularConstant = r.Float32() * 2
		s.SpecularExponent = 1 + r.Float32()*30
		s.LightingColor = randomColor(r)
		return s, 1
	case 7:
		return filter.DisplacementMap{Scale: odd(r, r.Float32()*40-20), XChannel: filter.ColorChannel(r.IntN(4)), YChannel: filter.ColorChannel(r.IntN(4))}, 2
	case 8:
		return filter.DropShadow{
			Dx: r.Float32()*10 - 5, Dy: r.Float32()*10 - 5,
			StdDevX: odd(r, r.Float32()*6), StdDevY: odd(r, r.Float32()*6),
			Color: randomColor(r), Opacity: r.Float32()*1.2 - 0.1,
		}, 1
	case 9:
		return filter.Flood{Color: randomColor(r), Opacity: r.Float32()*1.2 - 0.1}, 0
	case 10, 11:
		return filter.GaussianBlur{StdDevX: odd(r, r.Float32()*12), StdDevY: odd(r, r.Float32()*12), EdgeMode: filter.EdgeMode(r.IntN(4))}, 1
	case 12:
		return filter.Image[int]{Content: index}, 0
	case 13:
		return filter.Merge{}, 2
	case 14:
		return filter.Morphology{Operator: filter.MorphologyOperator(r.IntN(2)), RadiusX: odd(r, r.Float32()*8), RadiusY: odd(r, r.Float32()*8)}, 1
	case 15:
		return filter.Offset{Dx: r.Float32()*20 - 10, Dy: r.Float32()*20 - 10}, 1
	case 16:
		return filter.Tile{}, 1
	}
	return filter.Turbulence{
		BaseFrequencyX: odd(r, r.Float32()*0.2),
		BaseFrequencyY: odd(r, r.Float32()*0.2),
		NumOctaves:     int32(r.IntN(5)) - 1,
		Seed:           r.Float32()*200 - 100,
		StitchTiles:    r.IntN(2) == 0,
		Kind:           filter.TurbulenceType(r.IntN(2)),
	}, 0
}
