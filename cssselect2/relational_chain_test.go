package cssselect2

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/xo/okage"
)

// This file ports no upstream test. It tests the relative selectors of
// :has() with more than one compound selector (D125).

// matchedIDs returns the IDs of the elements of the subtree of root that
// match selector, in the order of the document. An element without an ID
// gives "".
func matchedIDs(t *testing.T, root *testElement, selector string) []string {
	t.Helper()
	selectors, err := CompileSelectorList(selector, nil)
	if err != nil {
		t.Fatalf("%s: %v", selector, err)
	}
	var got []string
	for el := range FromHTMLRoot(root, "").QueryAll(selectors...) {
		id, _ := el.Element.Attr("", "id")
		got = append(got, id)
	}
	return got
}

// TestHasWebPlatformTests runs the cases of the Web Platform Tests for
// :has() in testdata/has.txt.
func TestHasWebPlatformTests(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("testdata", "has.txt"))
	if err != nil {
		t.Fatal(err)
	}
	var root *testElement
	cases := 0
	for line := range strings.Lines(string(data)) {
		if strings.HasPrefix(line, "#") {
			continue
		}
		selector, value, ok := strings.Cut(strings.TrimSuffix(line, "\n"), "\t")
		if !ok {
			t.Fatalf("a line without a tab: %q", line)
		}
		if selector == "document" {
			root = parseString(t, value)
			continue
		}
		cases++
		// querySelectorAll of the tests does not give main, the root.
		got := slices.DeleteFunc(matchedIDs(t, root, selector), func(id string) bool { return id == "main" })
		want := strings.Fields(value)
		if value == "-" {
			want = nil
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s matches %q, want %q", selector, got, want)
		}
	}
	if cases != 50 {
		t.Errorf("the file has %d cases, want 50", cases)
	}
}

// TestHasCombinators tests each combinator, first and between the compound
// selectors, with two and three compound selectors.
func TestHasCombinators(t *testing.T) {
	root := parseString(t, `<r id="r">
		<s id="child"><a><b><c/></b></a></s>
		<s id="deep"><x><a><x><b><x><c/></x></b></x></a></x></s>
		<s id="next"/><a/><b/><c/>
		<s id="later"/><x/><a/><x/><b/><x/><c/>
	</r>`)
	for _, tt := range []struct {
		selector string
		want     string
	}{
		{"s:has(> a > b)", "child"},
		{"s:has(> a > b > c)", "child"},
		{"s:has(> b > c)", ""},
		{"s:has(> a > c)", ""},
		{"s:has(a b)", "child deep"},
		{"s:has(a b c)", "child deep"},
		{"s:has(b a)", ""},
		{"s:has(x b > x > c)", "deep"},
		{"s:has(+ a + b)", "next"},
		{"s:has(+ a + b + c)", "next"},
		{"s:has(+ a + c)", ""},
		{"s:has(~ a ~ b)", "child deep next later"},
		{"s:has(~ a ~ b ~ c)", "child deep next later"},
		{"s:has(~ x ~ a ~ x ~ b)", "child deep next later"},
		{"s:has(~ c ~ s ~ b)", "child deep next"},
		{"s:has(~ c ~ s ~ b ~ s)", ""},
		{"s:has(+ x ~ b)", "later"},
		{"s:has(+ s > a > b)", ""},
		{"s:has(+ s a > x)", "child"},
		// The first compound selector is inside the element, so an
		// ancestor of the element does not match it.
		{"s:has(r a)", ""},
		{"a:has(s b)", ""},
		{":is(a, b):has(> b > c, > c)", " "},
		{"s:not(:has(> a > b))", "deep next later"},
		{"r:has(> s:has(> a > b) + s x)", "r"},
	} {
		want := strings.Fields(tt.want)
		if tt.want == " " {
			want = []string{"", ""}
		}
		if got := matchedIDs(t, root, tt.selector); !slices.Equal(got, want) {
			t.Errorf("%s matches %q, want %q", tt.selector, got, want)
		}
	}
}

// TestHasDepth tests that a relative selector takes MaxDepth in the same way
// as a selector outside :has().
func TestHasDepth(t *testing.T) {
	if _, err := CompileSelectorList(":has("+strings.Repeat("a > ", MaxDepth+1)+"a)", nil); !errors.Is(err, okage.ErrCSSSelector) {
		t.Errorf("a long relative selector gives %v, want ErrCSSSelector", err)
	}
	if _, err := CompileSelectorList(":has("+strings.Repeat("a > ", MaxDepth/2)+"a)", nil); err != nil {
		t.Errorf("a relative selector of %d compound selectors: %v", MaxDepth/2+1, err)
	}
}
