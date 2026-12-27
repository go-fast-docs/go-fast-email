// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package clean

import (
	"strings"
	"testing"
	"unicode/utf8"
	"unsafe"
)

// TestTextNotCopied: text that needs nothing done is returned as it is,
// not copied (a text body of 100 MiB is not held twice), and text that
// does is cleaned as before, by core's cleaning, which only reads it.
func TestTextNotCopied(t *testing.T) {
	plain := strings.Repeat("A line of text.\n\tAnd another.\n", 1000)
	got, n := TextN(plain)
	if got != plain || n != (Counts{}) || unsafe.StringData(got) != unsafe.StringData(plain) {
		t.Errorf("plain text: copied, or changed (%+v)", n)
	}
	for _, c := range []struct{ in, want string }{
		{"a\x00b\r\nc\rd", "ab\nc\nd"},
		{"e\u0301t\u00e9 \ufb01n", "e\u0301t\u00e9 fin"},
		{"", ""},
	} {
		in := strings.Clone(c.in)
		got, _ := TextN(in)
		if got != c.want || in != c.in {
			t.Errorf("TextN(%q) = %q, want %q (input now %q)", c.in, got, c.want, in)
		}
		mapped, _, m := TextMapN(in)
		if mapped != c.want || m.Source(len(mapped)) != len(in) {
			t.Errorf("TextMapN(%q) = %q, end at %d", c.in, mapped, m.Source(len(mapped)))
		}
	}
}

// TestPartCounts: TextStart and LinePart count what cleaning did to the
// part of a string that is given, checked against the counts of every
// start of the string and every end of it.
func TestPartCounts(t *testing.T) {
	for _, s := range []string{
		"a\u0080b\x01c\u0081\x02d",
		"\x01\u0085 \u0080\t\n\x02 \u0092x\u0090  y\x7f",
		" \u2003a\u0080  b\x01  ",
		"\ufb01\u0080\ufb03\x01\xff\u0081\r\n\u009d\r\x03z",
		"plain text",
		"",
	} {
		text, all := TextN(s)
		for n := 0; n <= len(text); n++ {
			if n < len(text) && !utf8.RuneStart(text[n]) {
				continue
			}
			got, want := TextStart(s, n), Counts{}
			// The shortest start of s whose text begins with text[:n].
			for i := 0; i <= len(s); i++ {
				if i < len(s) && !utf8.RuneStart(s[i]) || i > 0 && i < len(s) && s[i-1] == '\r' && s[i] == '\n' {
					continue
				}
				if u, c := TextN(s[:i]); len(u) >= n {
					want = c
					break
				}
			}
			if n == len(text) {
				want = all
			}
			if n == 0 {
				want = Counts{}
			}
			if got != want {
				t.Errorf("TextStart(%q, %d) = %+v, want %+v", s, n, got, want)
			}
		}
		l, all := LineN(s)
		if got := LinePart(s, 0, len(l)); l != "" && got != all {
			t.Errorf("LinePart(%q, 0, %d) = %+v, want %+v", s, len(l), got, all)
		}
		if strings.Contains(s, "\xff") {
			continue // U+FFFD for a byte that is no character is not counted
		}
		// Cut anywhere, no character is counted twice, and none but a
		// removed control character between the two is missed.
		for n := 1; n < len(l); n++ {
			if !utf8.RuneStart(l[n]) {
				continue
			}
			a, b := LinePart(s, 0, n), LinePart(s, n, len(l))
			// What is written is counted where it is written.
			count := func(l string) (mapped, replaced int) {
				for _, r := range l {
					switch r {
					case '€', '’', '…':
						mapped++
					case '�':
						replaced++
					}
				}
				return
			}
			am, ar := count(l[:n])
			bm, br := count(l[n:])
			ar -= strings.Count(l[:n], "��") // the byte 0xFF, which is no C1
			if strings.Contains(s, "\xff") {
				continue
			}
			if a.Mapped != am || a.Replaced != ar || b.Mapped != bm || b.Replaced != br || a.Removed+b.Removed > all.Removed {
				t.Errorf("LinePart(%q) at %d of %q: %+v and %+v", s, n, l, a, b)
			}
		}
	}
}
