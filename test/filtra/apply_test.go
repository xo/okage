package filtra

import (
	"bytes"
	"fmt"
	"slices"
	"testing"

	"github.com/xo/okage/filter"
)

// applyQuestion is a question of the kind "apply".
type applyQuestion struct {
	Kind      string    `json:"kind"`
	Width     uint32    `json:"width"`
	Height    uint32    `json:"height"`
	Transform [4]uint32 `json:"transform"`
	Pixels    []byte    `json:"pixels"`
	Filter    *filterJ  `json:"filter"`
	Images    []imageJ  `json:"images,omitempty"`
}

// imageJ holds the pixels that okage drew for the node of feImage Node, in
// the rectangle Rect of the pixels of the target.
type imageJ struct {
	Node int      `json:"node"`
	Rect [4]int32 `json:"rect"`
	Data []byte   `json:"data"`
}

// drawFunc draws the content of the node of feImage node into data.
type drawFunc func(node int, subregion filter.Rect, rect filter.IntRect, data []byte)

// result is the result of okage for one question.
type result struct {
	pixels []byte
	panic  any
}

// applyOkage applies f to a copy of pixels with okage. It returns the
// question for the oracle, with the images that okage drew, and the result
// of okage.
func applyOkage(f *filter.Filter[int], pixels []byte, width, height uint32, t filter.Transform, draw drawFunc) (applyQuestion, result) {
	q := applyQuestion{
		Kind:      "apply",
		Width:     width,
		Height:    height,
		Transform: [4]uint32{b(t.Sx), b(t.Sy), b(t.Tx), b(t.Ty)},
		Pixels:    pixels,
	}
	j := toJSON(f)
	q.Filter = &j
	out := append([]byte(nil), pixels...)
	r := result{}
	func() {
		defer func() { r.panic = recover() }()
		filter.Apply(f, filter.NewPixmapMut(out, width, height), filter.NewBufferPool(4), t,
			func(node int, subregion filter.Rect, rect filter.IntRect, data []byte) {
				draw(node, subregion, rect, data)
				q.Images = append(q.Images, imageJ{
					Node: node,
					Rect: [4]int32{rect.X0, rect.Y0, rect.X1, rect.Y1},
					Data: append([]byte(nil), data...),
				})
			})
	}()
	r.pixels = out
	return q, r
}

// tally counts the results of a comparison.
type tally struct {
	same, differ, bothPanic, rustPanic, goPanic, errors int
	// blank counts the results with the same bytes that are all transparent.
	blank int
}

// compare asks the oracle each question and compares its answer with the
// result of okage. name gives the name of a question for a message.
func compare(t *testing.T, questions []applyQuestion, results []result, name func(i int) string) tally {
	t.Helper()
	var c tally
	answers := ask(t, questions)
	for i, a := range answers {
		r := results[i]
		switch {
		case a.status == statusError:
			c.errors++
			t.Errorf("%s: the oracle gives an error: %s", name(i), a.data)
		case a.status == statusPanic && r.panic != nil:
			c.bothPanic++
			t.Logf("%s: filtra and okage panic: %s; %v", name(i), a.data, r.panic)
		case a.status == statusPanic:
			c.rustPanic++
			t.Errorf("%s: filtra panics and okage does not: %s", name(i), a.data)
		case r.panic != nil:
			c.goPanic++
			t.Errorf("%s: okage panics and filtra does not: %v", name(i), r.panic)
		case !bytes.Equal(r.pixels, a.data):
			c.differ++
			t.Errorf("%s: %s", name(i), firstDiff(r.pixels, a.data, questions[i].Width))
		default:
			c.same++
			if !slices.ContainsFunc(r.pixels, func(v byte) bool { return v != 0 }) {
				c.blank++
			}
		}
	}
	return c
}

// String returns the counts of c.
func (c tally) String() string {
	return fmt.Sprintf("%d with the same bytes (%d of them transparent), %d differ, %d where both panic, %d where only filtra panics, %d where only okage panics, %d errors",
		c.same, c.blank, c.differ, c.bothPanic, c.rustPanic, c.goPanic, c.errors)
}
