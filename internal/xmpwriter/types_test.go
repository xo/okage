// Copyright 2023 The xmp-writer Authors
//
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package xmpwriter

import (
	"strings"
	"testing"
)

// This file ports the tests of xmp-writer src/types.rs. The test
// test_qualified_without_value checks a debug_assert_ne! of
// Element::qualified, which the port does not have, so it has no port.

// qualifierNS is ns in the tests of xmp-writer src/types.rs.
func qualifierNS() Namespace {
	return NewCustom(NewCustomNamespace("q", "q", "http://example.com/q/"))
}

// TestQualified is test_qualified in xmp-writer src/types.rs.
func TestQualified(t *testing.T) {
	w := New()
	q := w.Element("format", NamespaceDublinCore).Qualified(func(e *Element) { e.Value(Text("application/pdf")) })
	q.Qualifier("note", qualifierNS()).Value(Text("hi"))
	q.Qualifier("list", qualifierNS()).UnorderedArray(Text("a"), Text("b"))
	q.Finish()

	creators := w.Element("creator", NamespaceDublinCore).Array(RdfCollectionSeq)
	q = creators.Element().Qualified(func(e *Element) { e.Value(Text("Alice")) })
	q.Qualifier("role", qualifierNS()).Value(Text("author"))
	q.Finish()
	creators.Finish()

	xmp := w.Finish("")
	for _, want := range []string{
		`xmlns:q="http://example.com/q/"`,
		"<dc:format><rdf:Description>" +
			"<rdf:value>application/pdf</rdf:value>" +
			"<q:note>hi</q:note>" +
			"<q:list><rdf:Bag><rdf:li>a</rdf:li><rdf:li>b</rdf:li></rdf:Bag></q:list>" +
			"</rdf:Description></dc:format>",
		"<dc:creator><rdf:Seq><rdf:li><rdf:Description>" +
			"<rdf:value>Alice</rdf:value>" +
			"<q:role>author</q:role>" +
			"</rdf:Description></rdf:li></rdf:Seq></dc:creator>",
	} {
		if !strings.Contains(xmp, want) {
			t.Errorf("the packet does not hold %s:\n%s", want, xmp)
		}
	}
}
