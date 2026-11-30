package lottie

import (
	"testing"
)

// TestDecodeLenientAnimation checks that ParseAnimation reads the numbers,
// the booleans and the strings of a file that does not follow the schema
// exactly (D110).
func TestDecodeLenientAnimation(t *testing.T) {
	a, err := ParseAnimation([]byte(`{
		"v": 5, "fr": "30", "ip": false, "op": 60, "w": 200.0, "h": 1.5e2, "ver": 5.9, "ddd": true,
		"layers": [{
			"ty": 4.0, "ind": 1.0, "parent": "2", "hd": 0, "ip": 0, "op": 60, "bm": 99, "tt": 1.0, "ao": 2,
			"ks": {"p": {"a": false, "k": [1, 2]}},
			"shapes": [
				{"ty": "fl", "c": {"k": [1, 0, 0, 1]}, "o": {"k": 100}, "r": 7},
				{"ty": "zz"},
				{"nm": "no type"},
				{"ty": "st", "c": {"k": [1, 0, 0, 1]}, "o": {"k": 100}, "w": {"k": 2}, "lc": 0, "lj": 2.0}
			]
		}]
	}`))
	if err != nil {
		t.Fatal(err)
	}
	switch {
	case a.Version == nil || *a.Version != "5":
		t.Errorf("version is %v", a.Version)
	case a.FrameRate != 30 || a.InPoint != 0 || a.Width != 200 || a.Height != 150:
		t.Errorf("got fr %v, ip %v, w %v, h %v", a.FrameRate, a.InPoint, a.Width, a.Height)
	case a.Ver == nil || *a.Ver != 5:
		t.Errorf("ver is %v", a.Ver)
	case a.ThreeDimensional == nil || *a.ThreeDimensional != BoolIntTrue:
		t.Errorf("ddd is %v", a.ThreeDimensional)
	}
	if len(a.Layers) != 1 || a.Layers[0].Shape == nil {
		t.Fatalf("got layers %+v", a.Layers)
	}
	l := a.Layers[0].Shape
	switch {
	case l.Index == nil || *l.Index != 1 || l.ParentIndex == nil || *l.ParentIndex != 2:
		t.Errorf("ind is %v and parent is %v", l.Index, l.ParentIndex)
	case l.Hidden == nil || *l.Hidden:
		t.Errorf("hd is %v", l.Hidden)
	case l.BlendMode != nil:
		t.Errorf("an unknown blend mode is %v", *l.BlendMode)
	case l.MatteMode == nil || *l.MatteMode != MatteModeAlpha:
		t.Errorf("tt is %v", l.MatteMode)
	case l.RotateToMatchAnimPosPath == nil || *l.RotateToMatchAnimPosPath != BoolIntTrue:
		t.Errorf("ao is %v", l.RotateToMatchAnimPosPath)
	}
	if len(l.Shapes) != 4 {
		t.Fatalf("got %d shapes", len(l.Shapes))
	}
	if fill := l.Shapes[0].Fill; fill == nil || fill.FillRule != nil {
		t.Errorf("got fill %+v", fill)
	}
	if s := l.Shapes[1]; s.Type != "zz" || s.Fill != nil || s.Stroke != nil {
		t.Errorf("got shape %+v for an unknown type", s)
	}
	if s := l.Shapes[2]; s.Type != "" {
		t.Errorf("got shape %+v for no type", s)
	}
	if st := l.Shapes[3].Stroke; st == nil || st.LineCap != nil || st.LineJoin == nil || *st.LineJoin != LineJoinRound {
		t.Errorf("got stroke %+v", st)
	}
}

// TestDecodeUnknownLayerType checks that a layer of another type, such as a
// camera layer, is a null layer, so that its child keeps its parent (D110).
func TestDecodeUnknownLayerType(t *testing.T) {
	c, err := Parse([]byte(`{"fr": 30, "ip": 0, "op": 30, "w": 100, "h": 100, "layers": [
		{"ty": 13, "ind": 1, "ip": 0, "op": 30, "pe": {"k": 100}},
		{"ty": 4, "ind": 2, "parent": 1, "ip": 0, "op": 30, "ks": {"p": {"k": [0, 0]}}, "shapes": [
			{"ty": "rc", "p": {"k": [50, 50]}, "s": {"k": [10, 10]}, "r": {"k": 0}},
			{"ty": "fl", "c": {"k": [0, 0, 1, 1]}, "o": {"k": 100}}
		]}
	]}`))
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Layers) != 2 {
		t.Fatalf("got %d layers", len(c.Layers))
	}
	if k := c.Layers[0].Content.Kind; k != ContentNone {
		t.Errorf("the camera layer has content %v", k)
	}
	if p := c.Layers[1].Parent; p == nil || !p.Resolved || p.Index != 0 {
		t.Errorf("the parent of the shape layer is %+v", p)
	}
}

// TestDecodeStarType checks that a star of an unknown type is a star
// (D110).
func TestDecodeStarType(t *testing.T) {
	var s StarType
	if err := decode([]byte(`7`), &s); err != nil || s != StarTypeStar {
		t.Errorf("got %v, %v", s, err)
	}
	if err := decode([]byte(`2.0`), &s); err != nil || s != StarTypePolygon {
		t.Errorf("got %v, %v", s, err)
	}
}

// TestDecodeIntegerRange checks that an integer field cuts off a fraction,
// and takes the nearest end of its range for a value outside it (D110).
func TestDecodeIntegerRange(t *testing.T) {
	var v struct {
		A uint8 `json:"a"`
		B uint8 `json:"b"`
		C int8  `json:"c"`
		D int8  `json:"d"`
		E uint  `json:"e"`
	}
	if err := decode([]byte(`{"a": 300, "b": -4, "c": -2.9, "d": -1e9, "e": 1e30}`), &v); err != nil {
		t.Fatal(err)
	}
	if v.A != 255 || v.B != 0 || v.C != -2 || v.D != -128 || v.E != ^uint(0) {
		t.Errorf("got %+v", v)
	}
	if err := decode([]byte(`{"a": "NaN"}`), &v); err == nil {
		t.Error("NaN gave no error")
	}
	if err := decode([]byte(`{"a": [1]}`), &v); err == nil {
		t.Error("an array gave no error")
	}
}
