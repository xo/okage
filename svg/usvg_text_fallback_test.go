package svg

import (
	"testing"

	"github.com/xo/okage/internal/parley"
)

// TestIsEmojiSequence checks the test for an emoji sequence of D40.
func TestIsEmojiSequence(t *testing.T) {
	for _, c := range []struct {
		text string
		want bool
	}{
		{"\u00A9\uFE0F", true},
		{"1\uFE0F\u20E3", true},
		{"\U0001F1EF\U0001F1F5", true},
		{"\U0001F44D\U0001F3FD", true},
		{"\U0001F468\u200D\U0001F469\u200D\U0001F467", true},
		{"\U0001F3F4\U000E0067\U000E0062\U000E007F", true},
		{"\U0001F600", false},
		{"\u00A9", false},
		{"e\u0301", false},
		{"\u0915\u094D\u200D\u0937", false},
	} {
		var chars []parley.Char
		for _, r := range c.text {
			chars = append(chars, parley.Char{Ch: r})
		}
		if got := isEmojiSequence(chars); got != c.want {
			t.Errorf("isEmojiSequence(%+q) = %v, want %v", c.text, got, c.want)
		}
	}
}
