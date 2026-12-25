# D125. :has() follows each combinator from its element

Status: Decided, amends D50 and D58.

On 2026-12-25 the maintainers asked for item 6 of "Work for okage" in the
backlog of ivy.

## The fault

cssselect2 walks the elements that the first combinator of a relative
selector reaches, and tests the whole selector on each one. For
`:has(> a > b)`, it tests `a > b` on each child. The child must then be `b`,
and its parent must be `a`, so the selector never matches as it must. For
`:has(a b)`, it also finds an `a` outside the element of `:has()`. The port
had the same results.

Selectors Level 4 reads `:has(> a > b)` as `:scope > a > b`. The first
combinator goes from the element to `a`, and the second one from `a` to
`b`.

## The decision

1. The port compiles a relative selector as a chain with one part for each
   compound selector. `:has(> a > b)` gives the result of
   `:has(> a:has(> b))`. The two are the same for each combinator, because
   both ask for a series of elements that starts at the element of `:has()`.
2. Each part has its own results in the cache of D58. So the time stays
   about linear in the number of elements, also for `:has(a b)`, which D58
   left out.
3. A relative selector takes `MaxDepth` as before.
4. A selector inside `:is()` in `:has()`, such as `:has(:is(a b))`, can
   still have its `a` outside the element, as Selectors Level 4 says.

This is a deliberate difference from cssselect2.

## Tests

`cssselect2/testdata/has.txt` holds the documents and 50 cases of the files
`has-basic.html` and `has-relative-argument.html` of the Web Platform Tests.
`cssselect2/relational_chain_test.go` runs them, and tests `>`, `+`, `~` and
the descendant combinator with two and three compound selectors.
`TestHasIsLinear` holds three such selectors. One case of upstream,
`:has(> * > *)`, has another result now, and the test holds it.
