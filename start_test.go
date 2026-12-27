// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastemail_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	gofastcore "github.com/go-fast-docs/go-fast-core"
	gofastemail "github.com/go-fast-docs/go-fast-email"
)

// A file with something before the header of its message is read from
// there: every text before it is kept, every block's place is that of its
// bytes in the file, and input.repaired says so.
func TestMessageNotAtTheStart(t *testing.T) {
	const message = "From: Ada <ada@example.org>\nSubject: Engine\nDate: Mon, 1 Jan 2024 10:00:00 +0000\n\nThe body.\n"
	const read = "Engine|From: Ada <ada@example.org>\nDate: Mon, 1 Jan 2024 10:00:00 +0000|The body."
	for _, c := range []struct{ name, file, format, want string }{
		{"blank line", "\n" + message, "eml", read},
		{"blank lines and spaces", " \r\n\r\n" + message, "eml", read},
		{"byte order mark", "\xEF\xBB\xBF\n" + message, "eml", read},
		{"quoted From field", ">" + message, "eml", read},
		{"blank line, one field", "\nSubject: Engine\n\nThe body.\n", "eml", "Engine|The body."},
		{"text", "(Message inbox:23)\n" + message, "eml", "(Message inbox:23)|" + read},
		{"indented line, one field", "  a line\nSubject: Engine\n\nThe body.\n", "eml", "a line|Engine|The body."},
		{"two paragraphs", "<pre>\n\nNote: saved\nfrom the list\n\n" + message, "eml", "<pre>|Note: saved\nfrom the list|" + read},
		{"mailbox after a blank line", "\nFrom ada Mon Jan  1 10:00:00 2024\n" + message + "\nFrom bob Mon Jan  1 11:00:00 2024\n" + message, "mbox",
			read + "|From ada Mon Jan  1 10:00:00 2024|" + read + "|From bob Mon Jan  1 11:00:00 2024"},
		{"mailbox after text", "# saved\nFrom ada Mon Jan  1 10:00:00 2024\n" + message, "mbox",
			"# saved|" + read + "|From ada Mon Jan  1 10:00:00 2024"},
	} {
		t.Run(c.name, func(t *testing.T) {
			doc := extract(t, c.file, nil)
			if doc.Source.Format != c.format {
				t.Errorf("format %q, want %q", doc.Source.Format, c.format)
			}
			var got []string
			for _, p := range doc.Parts {
				for _, b := range p.Blocks {
					got = append(got, b.Text)
					place := c.file[b.Loc.Offset : b.Loc.Offset+b.Loc.Length]
					if first := strings.Fields(b.Text)[0]; !strings.Contains(place, first) || strings.HasPrefix(place, "\n") {
						t.Errorf("block %q has the place of %q", b.Text, place)
					}
				}
			}
			if want := strings.Split(c.want, "|"); !sameLines(got, want) {
				t.Errorf("got  %q\nwant %q", got, want)
			}
			n := 0
			for _, p := range doc.Parts {
				for _, w := range p.Warnings {
					if w.Code == gofastcore.WarnInputRepaired {
						n++
					}
				}
			}
			if n != 1 {
				t.Errorf("%d warnings input.repaired, want 1", n)
			}
		})
	}
}

// sameLines compares blocks without regard to the order in which a
// mailbox's note of headers and the body come.
func sameLines(got, want []string) bool {
	got, want = slices.Clone(got), slices.Clone(want)
	slices.Sort(got)
	slices.Sort(want)
	return slices.Equal(got, want)
}

// Text with no header of a message is refused, as before: also where a
// line of it reads as a header field.
func TestNoMessage(t *testing.T) {
	for _, file := range []string{
		"", "\n\n", "just text\nand more\n",
		"A song.\n\nNote: play it slowly\n\nDate: 1992\n",
		"some text\n\nFrom: me\n\nmore\n",
		strings.Repeat("a line\n", 33) + "From: a@example.org\nSubject: too far\n\nBody\n",
	} {
		_, err := gofastemail.Extract(context.Background(), strings.NewReader(file), int64(len(file)), nil)
		if !errors.Is(err, gofastcore.ErrMalformed) {
			t.Errorf("%.40q: error %v, want ErrMalformed", file, err)
		}
	}
}
