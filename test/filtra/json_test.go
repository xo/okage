package filtra

import (
	"fmt"
	"math"

	"github.com/xo/okage/filter"
)

// filterJ is a filter as the oracle reads and writes it. A float is the 32
// bits of an f32, and an input is -1 for SourceGraphic, -2 for SourceAlpha
// and the index of a node otherwise.
type filterJ struct {
	Region [4]uint32 `json:"region"`
	Nodes  []nodeJ   `json:"nodes,omitempty"`
}

// nodeJ is a node of a filterJ. The fields F, I, V, T and Light hold the
// parameters of the primitive K, as the function filter_from_json of the
// oracle reads them.
type nodeJ struct {
	K      string     `json:"k"`
	F      []uint32   `json:"f,omitempty"`
	I      []int64    `json:"i,omitempty"`
	V      []uint32   `json:"v,omitempty"`
	T      []funcJ    `json:"t,omitempty"`
	Light  *lightJ    `json:"light"`
	Inputs []int64    `json:"inputs,omitempty"`
	Sub    [4]*uint32 `json:"sub"`
	CI     uint8      `json:"ci"`
}

// funcJ is a transfer function of a nodeJ.
type funcJ struct {
	K uint8    `json:"k"`
	F []uint32 `json:"f,omitempty"`
}

// lightJ is a light source of a nodeJ.
type lightJ struct {
	K    uint8    `json:"k"`
	F    []uint32 `json:"f,omitempty"`
	Cone *uint32  `json:"cone"`
}

// b returns the bits of v.
func b(v float32) uint32 { return math.Float32bits(v) }

// fb returns the float32 of bits v[i], or 0.
func fb(v []uint32, i int) float32 {
	if i >= len(v) {
		return 0
	}
	return math.Float32frombits(v[i])
}

// ib returns v[i], or 0.
func ib(v []int64, i int) int64 {
	if i >= len(v) {
		return 0
	}
	return v[i]
}

func bitsOf(v []float32) []uint32 {
	out := make([]uint32, len(v))
	for i, x := range v {
		out[i] = b(x)
	}
	return out
}

func floatsOf(v []uint32) []float32 {
	out := make([]float32, len(v))
	for i, x := range v {
		out[i] = math.Float32frombits(x)
	}
	return out
}

func colorBits(c filter.Color) []uint32 {
	return []uint32{b(c.R), b(c.G), b(c.B), b(c.A)}
}

func colorOf(f []uint32, at int) filter.Color {
	return filter.NewColor(fb(f, at), fb(f, at+1), fb(f, at+2), fb(f, at+3))
}

func optBits(o filter.Optional[float32]) *uint32 {
	if !o.Valid {
		return nil
	}
	v := b(o.Value)
	return &v
}

func optOf(p *uint32) filter.Optional[float32] {
	if p == nil {
		return filter.Optional[float32]{}
	}
	return filter.Some(math.Float32frombits(*p))
}

func boolInt(v bool) int64 {
	if v {
		return 1
	}
	return 0
}

// toJSON writes f as the oracle reads it. The content of an image is the
// index of its node.
func toJSON(f *filter.Filter[int]) filterJ {
	r := f.Region
	j := filterJ{Region: [4]uint32{b(r.X), b(r.Y), b(r.Width), b(r.Height)}}
	for index, node := range f.Nodes() {
		var n nodeJ
		switch p := node.Primitive.(type) {
		case filter.Blend:
			n.K, n.I = "blend", []int64{int64(p.Mode), boolInt(p.NoComposite)}
		case filter.ColorMatrix:
			n.K = "color_matrix"
			switch p.Kind() {
			case filter.ColorMatrixMatrix:
				v := p.Values()
				n.I, n.F = []int64{0}, bitsOf(v[:])
			case filter.ColorMatrixSaturate:
				n.I, n.F = []int64{1}, []uint32{b(p.Value())}
			case filter.ColorMatrixHueRotate:
				n.I, n.F = []int64{2}, []uint32{b(p.Value())}
			default:
				n.I = []int64{3}
			}
		case filter.ComponentTransfer:
			n.K = "component_transfer"
			for _, t := range []filter.TransferFunction{p.Red, p.Green, p.Blue, p.Alpha} {
				var fj funcJ
				switch t.Kind() {
				case filter.TransferTableKind:
					fj = funcJ{K: 1, F: bitsOf(t.Values())}
				case filter.TransferDiscreteKind:
					fj = funcJ{K: 2, F: bitsOf(t.Values())}
				case filter.TransferLinearKind:
					s, i := t.Linear()
					fj = funcJ{K: 3, F: []uint32{b(s), b(i)}}
				case filter.TransferGammaKind:
					a, e, o := t.Gamma()
					fj = funcJ{K: 4, F: []uint32{b(a), b(e), b(o)}}
				}
				n.T = append(n.T, fj)
			}
		case filter.Composite:
			o := p.Operator
			n.K, n.I = "composite", []int64{int64(o.Kind)}
			n.F = []uint32{b(o.K1), b(o.K2), b(o.K3), b(o.K4)}
		case filter.ConvolveMatrix:
			n.K = "convolve_matrix"
			n.I = []int64{
				int64(p.OrderX), int64(p.OrderY),
				boolInt(p.Divisor.Valid),
				boolInt(p.TargetX.Valid), int64(p.TargetX.Value),
				boolInt(p.TargetY.Valid), int64(p.TargetY.Value),
				int64(p.EdgeMode), boolInt(p.PreserveAlpha),
			}
			n.F = []uint32{b(p.Divisor.Value), b(p.Bias)}
			n.V = bitsOf(p.Kernel)
		case filter.DiffuseLighting:
			n.K = "diffuse_lighting"
			n.F = append([]uint32{b(p.SurfaceScale), b(p.DiffuseConstant)}, colorBits(p.LightingColor)...)
			n.Light = lightToJSON(p.LightSource)
		case filter.SpecularLighting:
			n.K = "specular_lighting"
			n.F = append([]uint32{b(p.SurfaceScale), b(p.SpecularConstant), b(p.SpecularExponent)}, colorBits(p.LightingColor)...)
			n.Light = lightToJSON(p.LightSource)
		case filter.DisplacementMap:
			n.K, n.F, n.I = "displacement_map", []uint32{b(p.Scale)}, []int64{int64(p.XChannel), int64(p.YChannel)}
		case filter.DropShadow:
			n.K = "drop_shadow"
			n.F = append([]uint32{b(p.Dx), b(p.Dy), b(p.StdDevX), b(p.StdDevY)}, colorBits(p.Color)...)
			n.F = append(n.F, b(p.Opacity))
		case filter.Flood:
			n.K = "flood"
			n.F = append(colorBits(p.Color), b(p.Opacity))
		case filter.GaussianBlur:
			n.K, n.F, n.I = "gaussian_blur", []uint32{b(p.StdDevX), b(p.StdDevY)}, []int64{int64(p.EdgeMode)}
		case filter.Image[int]:
			n.K, n.I = "image", []int64{int64(index)}
		case filter.Merge:
			n.K = "merge"
		case filter.Morphology:
			n.K, n.I, n.F = "morphology", []int64{int64(p.Operator)}, []uint32{b(p.RadiusX), b(p.RadiusY)}
		case filter.Offset:
			n.K, n.F = "offset", []uint32{b(p.Dx), b(p.Dy)}
		case filter.Tile:
			n.K = "tile"
		case filter.Turbulence:
			n.K = "turbulence"
			n.F = []uint32{b(p.BaseFrequencyX), b(p.BaseFrequencyY), b(p.Seed)}
			n.I = []int64{int64(p.NumOctaves), boolInt(p.StitchTiles), int64(p.Kind)}
		default:
			panic(fmt.Sprintf("unknown primitive %T", p))
		}
		for _, in := range node.Inputs {
			switch in.Kind {
			case filter.InputSourceGraphic:
				n.Inputs = append(n.Inputs, -1)
			case filter.InputSourceAlpha:
				n.Inputs = append(n.Inputs, -2)
			default:
				n.Inputs = append(n.Inputs, int64(in.Index))
			}
		}
		s := node.Subregion
		n.Sub = [4]*uint32{optBits(s.X), optBits(s.Y), optBits(s.Width), optBits(s.Height)}
		n.CI = uint8(node.ColorInterpolation)
		j.Nodes = append(j.Nodes, n)
	}
	return j
}

func lightToJSON(l filter.LightSource) *lightJ {
	switch l := l.(type) {
	case filter.DistantLight:
		return &lightJ{K: 0, F: []uint32{b(l.Azimuth), b(l.Elevation)}}
	case filter.PointLight:
		return &lightJ{K: 1, F: []uint32{b(l.X), b(l.Y), b(l.Z)}}
	case filter.SpotLight:
		return &lightJ{
			K:    2,
			F:    []uint32{b(l.X), b(l.Y), b(l.Z), b(l.PointsAtX), b(l.PointsAtY), b(l.PointsAtZ), b(l.SpecularExponent)},
			Cone: optBits(l.LimitingConeAngle),
		}
	}
	panic("no light source")
}

func lightFromJSON(l *lightJ) filter.LightSource {
	f := l.F
	switch l.K {
	case 0:
		return filter.DistantLight{Azimuth: fb(f, 0), Elevation: fb(f, 1)}
	case 1:
		return filter.PointLight{X: fb(f, 0), Y: fb(f, 1), Z: fb(f, 2)}
	}
	return filter.SpotLight{
		X: fb(f, 0), Y: fb(f, 1), Z: fb(f, 2),
		PointsAtX: fb(f, 3), PointsAtY: fb(f, 4), PointsAtZ: fb(f, 5),
		SpecularExponent:  fb(f, 6),
		LimitingConeAngle: optOf(l.Cone),
	}
}

func funcFromJSON(t funcJ) filter.TransferFunction {
	switch t.K {
	case 1:
		return filter.TransferTable(floatsOf(t.F))
	case 2:
		return filter.TransferDiscrete(floatsOf(t.F))
	case 3:
		return filter.TransferLinear(fb(t.F, 0), fb(t.F, 1))
	case 4:
		return filter.TransferGamma(fb(t.F, 0), fb(t.F, 1), fb(t.F, 2))
	}
	return filter.TransferFunction{}
}

// fromJSON reads a filter that the oracle wrote. The content of an image is
// the index of its node.
func fromJSON(j *filterJ) (filter.Filter[int], error) {
	f := filter.NewFilter[int](filter.NewRect(fb(j.Region[:], 0), fb(j.Region[:], 1), fb(j.Region[:], 2), fb(j.Region[:], 3)))
	for index, n := range j.Nodes {
		fl, in := n.F, n.I
		var p filter.Primitive
		switch n.K {
		case "blend":
			p = filter.Blend{Mode: filter.BlendMode(ib(in, 0)), NoComposite: ib(in, 1) != 0}
		case "color_matrix":
			switch ib(in, 0) {
			case 0:
				var m [20]float32
				for i := range m {
					m[i] = fb(fl, i)
				}
				p = filter.NewColorMatrix(m)
			case 1:
				p = filter.SaturateMatrix(fb(fl, 0))
			case 2:
				p = filter.HueRotateMatrix(fb(fl, 0))
			default:
				p = filter.LuminanceToAlphaMatrix()
			}
		case "component_transfer":
			var t [4]filter.TransferFunction
			for i := range t {
				if i < len(n.T) {
					t[i] = funcFromJSON(n.T[i])
				}
			}
			p = filter.ComponentTransfer{Red: t[0], Green: t[1], Blue: t[2], Alpha: t[3]}
		case "composite":
			p = filter.Composite{Operator: filter.CompositeOperator{
				Kind: filter.CompositeOperatorKind(ib(in, 0)),
				K1:   fb(fl, 0), K2: fb(fl, 1), K3: fb(fl, 2), K4: fb(fl, 3),
			}}
		case "convolve_matrix":
			c := filter.ConvolveMatrix{
				OrderX:        uint32(ib(in, 0)),
				OrderY:        uint32(ib(in, 1)),
				Kernel:        floatsOf(n.V),
				Bias:          fb(fl, 1),
				EdgeMode:      filter.EdgeMode(ib(in, 7)),
				PreserveAlpha: ib(in, 8) != 0,
			}
			if ib(in, 2) != 0 {
				c.Divisor = filter.Some(fb(fl, 0))
			}
			if ib(in, 3) != 0 {
				c.TargetX = filter.Some(int32(ib(in, 4)))
			}
			if ib(in, 5) != 0 {
				c.TargetY = filter.Some(int32(ib(in, 6)))
			}
			p = c
		case "diffuse_lighting":
			d := filter.NewDiffuseLighting(lightFromJSON(n.Light))
			d.SurfaceScale, d.DiffuseConstant, d.LightingColor = fb(fl, 0), fb(fl, 1), colorOf(fl, 2)
			p = d
		case "specular_lighting":
			s := filter.NewSpecularLighting(lightFromJSON(n.Light))
			s.SurfaceScale, s.SpecularConstant, s.SpecularExponent = fb(fl, 0), fb(fl, 1), fb(fl, 2)
			s.LightingColor = colorOf(fl, 3)
			p = s
		case "displacement_map":
			p = filter.DisplacementMap{Scale: fb(fl, 0), XChannel: filter.ColorChannel(ib(in, 0)), YChannel: filter.ColorChannel(ib(in, 1))}
		case "drop_shadow":
			p = filter.DropShadow{Dx: fb(fl, 0), Dy: fb(fl, 1), StdDevX: fb(fl, 2), StdDevY: fb(fl, 3), Color: colorOf(fl, 4), Opacity: fb(fl, 8)}
		case "flood":
			p = filter.Flood{Color: colorOf(fl, 0), Opacity: fb(fl, 4)}
		case "gaussian_blur":
			p = filter.GaussianBlur{StdDevX: fb(fl, 0), StdDevY: fb(fl, 1), EdgeMode: filter.EdgeMode(ib(in, 0))}
		case "image":
			p = filter.Image[int]{Content: index}
		case "merge":
			p = filter.Merge{}
		case "morphology":
			p = filter.Morphology{Operator: filter.MorphologyOperator(ib(in, 0)), RadiusX: fb(fl, 0), RadiusY: fb(fl, 1)}
		case "offset":
			p = filter.Offset{Dx: fb(fl, 0), Dy: fb(fl, 1)}
		case "tile":
			p = filter.Tile{}
		case "turbulence":
			p = filter.Turbulence{
				BaseFrequencyX: fb(fl, 0), BaseFrequencyY: fb(fl, 1), Seed: fb(fl, 2),
				NumOctaves: int32(ib(in, 0)), StitchTiles: ib(in, 1) != 0, Kind: filter.TurbulenceType(ib(in, 2)),
			}
		default:
			return f, fmt.Errorf("unknown primitive %q", n.K)
		}
		var inputs []filter.Input
		for _, v := range n.Inputs {
			switch v {
			case -1:
				inputs = append(inputs, filter.SourceGraphic)
			case -2:
				inputs = append(inputs, filter.SourceAlpha)
			default:
				inputs = append(inputs, filter.ResultInput(int(v)))
			}
		}
		node := filter.NewNode[int](p, inputs...)
		node.Subregion = filter.Subregion{X: optOf(n.Sub[0]), Y: optOf(n.Sub[1]), Width: optOf(n.Sub[2]), Height: optOf(n.Sub[3])}
		node.ColorInterpolation = filter.ColorInterpolation(n.CI)
		f.Push(node)
	}
	return f, nil
}
