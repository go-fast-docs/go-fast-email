// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastemail

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"
)

// The "cid:" addresses of a root's HTML are collected once into a set:
// looking up a thousand parts reads each byte of the HTML once, where
// every part with a Content-ID searched the whole HTML again.
func TestRelatedRefsReadOnce(t *testing.T) {
	work := func(parts int) int {
		rel := &related{html: [][]byte{
			[]byte(strings.Repeat("<p>text</p>", 1000) + `<img src="cid:in@x">`),
			[]byte(strings.Repeat("<p>more</p>", 1000)),
		}}
		size := len(rel.html[0]) + len(rel.html[1])
		for i := range parts {
			if rel.refers(fmt.Sprintf("part%d@x", i)) {
				t.Fatalf("part %d is referred to", i)
			}
		}
		if !rel.refers("in@x") {
			t.Fatal("in@x is not referred to")
		}
		if rel.scanned != size {
			t.Errorf("%d parts: %d bytes of HTML read, want %d (once)", parts, rel.scanned, size)
		}
		return rel.scanned
	}
	if a, b := work(10), work(1000); a != b {
		t.Errorf("10 parts read %d bytes of HTML, 1000 parts %d", a, b)
	}
	// HTML that comes after a lookup (a root named by start, after other
	// parts) is read too, once.
	rel := &related{}
	if rel.refers("a") {
		t.Error("referred to by no HTML")
	}
	rel.html = append(rel.html, []byte(`<img src=cid:a>`))
	first := rel.refers("a")
	again := rel.refers("a")
	if !first || !again || rel.scanned != len(rel.html[0]) {
		t.Errorf("HTML after a lookup: referred to %v, then %v; %d bytes read", first, again, rel.scanned)
	}
}

// Where an address ends, and what its identifier is.
func TestCIDRefs(t *testing.T) {
	for html, want := range map[string][]string{
		`<img src="cid:a@x">`:                       {"a@x"},
		`<img src='CID:a@x' alt="">`:                {"a@x"},
		`<img src=cid:a@x>`:                         {"a@x"},
		`<img src=cid:a@x alt=b>`:                   {"a@x"},
		`<img src=" cid:a@x ">`:                     {"a@x"},
		`<td background="cid:a b">`:                 {"a b"},
		`<p style="background:url(cid:a@x)">`:       {"a@x"},
		`<style>p{background:url( cid:a@x )}`:       {"a@x"},
		`<style>p{background:url('cid:a@x')}`:       {"a@x"},
		`<img src="cid:a%40x"><img src="cid:b%zz">`: {"a@x", "b%zz"},
		`<img src="cid:%3Ca@x%3E">`:                 {"a@x"},
		`<img src="cid:a@x`:                         {"a@x"},
		`<img src="cid:"><img src="acid :x">cid`:    nil,
		`cid:a cid:b` + "\n" + `cid:c`:              {"a", "b", "c"},
	} {
		ids := map[string]struct{}{}
		cidRefs([]byte(html), ids)
		if got := slices.Sorted(maps.Keys(ids)); !slices.Equal(got, want) {
			t.Errorf("%s: %q, want %q", html, got, want)
		}
	}
}
