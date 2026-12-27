// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

// Package clean makes extracted strings follow the text conventions of
// the go-fast model, through go-fast-core's clean, which every library
// shares: no control characters other than tab and newline, a code point
// from U+0080 to U+009F read as the windows-1252 character of its value
// (U+FFFD for the five that have none; U+0085 is the ellipsis, not a
// line break), line breaks (CR LF, CR, vertical tab, form feed, the line
// and paragraph separators) as "\n", and the presentation-form ligatures
// written as their letters where the string is text. Line and Cut are
// mail's own.
//
// What cleaning does is counted (Counts) for the warnings
// text.control_characters_removed and text.c1_read_as_windows_1252. Only
// text that is given is to be counted: TextStart and LinePart give the
// counts of a part, where a bound or the limit on text leaves out the
// rest.
package clean

import (
	"strings"
	"unicode"
	"unicode/utf8"

	core "github.com/go-fast-docs/go-fast-core/clean"
)

// Counts is core's: the control characters removed, and the code points
// from U+0080 to U+009F read as windows-1252 characters or replaced by
// U+FFFD. Tabs and line breaks, which are kept, are not counted.
type Counts = core.Counts

// Text returns s with line breaks as "\n", every other control character
// removed, and ligatures expanded.
func Text(s string) string {
	t, _ := TextN(s)
	return t
}

// TextN is Text, and what it counted. Text that needs nothing done is s
// itself, not a copy, so that a text body of 100 MiB is not held twice;
// other text is cleaned as core's String cleans it, without looking again
// at what Plain has looked at. (The conversion to []byte copies nothing:
// core's cleaning only reads it, and the compiler sees it.)
func TextN(s string) (string, Counts) {
	b := []byte(s)
	if core.Plain(b) {
		return s, Counts{}
	}
	out, n := core.AppendCounts(make([]byte, 0, len(b)), b, core.Ligatures)
	return string(out), n
}

// TextMapN is TextN, and a map from offsets in the text back to offsets in
// s.
func TextMapN(s string) (string, Counts, *core.Map) {
	return core.StringMapCounts([]byte(s), core.Ligatures)
}

// TextStart is what TextN counts in the part of s that gave the first n
// bytes of its text.
func TextStart(s string, n int) Counts {
	if n <= 0 {
		return Counts{}
	}
	t, all, m := TextMapN(s)
	if n >= len(t) {
		return all
	}
	_, c := TextN(s[:after(s, m, n-1)])
	return c
}

// LineN is Line, and what it counted.
func LineN(s string) (string, Counts) {
	t, n := core.StringCounts([]byte(s), core.Verbatim)
	return line(t), n
}

// LinePart is what LineN counts in the part of s that gave the bytes from
// from to to of its line, both between characters: where from is 0, from
// the start of s, and where to is the line's length, to the end of s. For
// a value whose line a bound cuts; it costs a second cleaning.
func LinePart(s string, from, to int) Counts {
	if to <= from {
		return Counts{}
	}
	t, all, m := core.StringMapCounts([]byte(s), core.Verbatim)
	start, end := 0, len(s)
	if from > 0 {
		start = m.Source(lineAt(t, from))
	}
	if to < len(line(t)) {
		end = after(s, m, lineAt(t, to-1))
	}
	if start == 0 && end == len(s) {
		return all
	}
	_, c := core.StringCounts([]byte(s[start:end]), core.Verbatim)
	return c
}

// lineAt returns where in t the byte at k of line(t) stands: past the white
// space trimmed, and where line makes each run of white space one space,
// the start of the run for that space.
func lineAt(t string, k int) int {
	i := len(t) - len(strings.TrimLeftFunc(t, unicode.IsSpace))
	if !strings.ContainsAny(t, "\n\t") {
		return i + k
	}
	for out := 0; i < len(t); {
		r, size := utf8.DecodeRuneInString(t[i:])
		if unicode.IsSpace(r) {
			if out == k {
				return i
			}
			i += len(t[i:]) - len(strings.TrimLeftFunc(t[i:], unicode.IsSpace))
			out++
			continue
		}
		if k < out+size {
			return i + k - out
		}
		i, out = i+size, out+size
	}
	return len(t)
}

// after returns where the character of s ends that gave the byte at k of
// the string m is the map of.
func after(s string, m *core.Map, k int) int {
	i := m.Source(k)
	_, size := utf8.DecodeRuneInString(s[i:])
	return i + size
}

// Raw is Text without the expansion of ligatures, for strings that
// identify something: an address, a message id, a file name.
func Raw(s string) string {
	t, _ := RawN(s)
	return t
}

// RawN is Raw, and what it counted.
func RawN(s string) (string, Counts) { return core.StringCounts([]byte(s), core.Verbatim) }

// Line returns s as one line: line breaks and tabs as spaces, runs of
// spaces as one, trimmed. For a header value, a part name or a file name.
func Line(s string) string {
	return line(Raw(s))
}

// line is Line for text already cleaned, which holds no U+0085: the
// standard functions find its white space.
func line(s string) string {
	if strings.ContainsAny(s, "\n\t") {
		s = strings.Join(strings.Fields(s), " ")
	}
	return strings.TrimSpace(s)
}

// Cut returns s cut to at most n bytes, at a character boundary.
func Cut(s string, n int) string {
	if len(s) <= n {
		return s
	}
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return s[:n]
}
