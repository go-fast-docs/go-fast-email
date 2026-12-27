// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastemail_test

import (
	"strings"
	"testing"

	"github.com/go-fast-docs/go-fast-core"
)

// TestTextBudgetCountsTextAsWritten: the limit on text is charged with
// the text of the blocks as it is given, not with the bytes it was read
// from, which are fewer for a code point from U+0080 to U+009F: under
// every limit, the blocks cost no more than it, and limit.exceeded is
// raised when something is left out.
func TestTextBudgetCountsTextAsWritten(t *testing.T) {
	x := strings.Repeat("\u0080", 60)
	cost := func(doc *gofastcore.Document) (n int) {
		doc.Walk(func(d *gofastcore.Document, _ int) bool {
			for _, b := range d.AllBlocks() {
				n += gofastcore.BlockCost + len(b.Text)
			}
			return true
		})
		return n
	}
	for name, src := range map[string]string{
		"eml": "Subject: " + x + "\r\nFrom: " + x + "\r\nContent-Type: multipart/mixed; boundary=b\r\n\r\n" + x + "\r\n--b\r\n\r\n" + x + "\r\n\r\n> " + x +
			"\r\n--b\r\nContent-Type: image/png; name=\"" + x + "\"\r\nContent-Description: " + x + "\r\n\r\nPNG\r\n--b\r\nContent-Type: application/pdf; name=\"" + x + "\"\r\n\r\n%PDF\r\n" +
			"--b\r\nContent-Type: message/delivery-status\r\n\r\nA: " + x + "\r\n\r\n" + x + "\r\n--b--\r\n" + x + "\r\n",
		"mbox": "From x\r\nX-A: " + x + "\r\nTo: " + x + "\r\n\r\n" + x + "\r\n",
		"ics":  "BEGIN:VEVENT\r\nSUMMARY:" + x + "\r\nLOCATION:" + x + "\r\nDESCRIPTION:" + x + "\\n\\n" + x + "\r\nEND:VEVENT\r\n",
		"vcf":  "BEGIN:VCARD\r\nFN:" + x + "\r\nTEL:" + x + "\r\nNOTE:" + x + "\\n\\n" + x + "\r\nEND:VCARD\r\n",
	} {
		whole := extract(t, src, nil)
		all := cost(whole)
		if all < 3*(gofastcore.BlockCost+180) {
			t.Fatalf("%s: %d bytes in all", name, all)
		}
		for limit := 1; limit <= all+1000; limit += 7 {
			doc := extract(t, src, &gofastcore.Options{Limits: gofastcore.Limits{MaxTextBytes: int64(limit)}})
			n := cost(doc)
			if n > limit {
				t.Errorf("%s: blocks that cost %d under a limit of %d", name, n, limit)
			}
			if n < all && !hasWarning(doc, gofastcore.WarnLimitExceeded) {
				t.Errorf("%s: %d of %d given under a limit of %d, with no warning", name, n, all, limit)
			}
		}
		if n := cost(extract(t, src, &gofastcore.Options{Limits: gofastcore.Limits{MaxTextBytes: int64(all + 1000)}})); n != all {
			t.Errorf("%s: %d of %d given under a limit of %d", name, n, all, all+1000)
		}
	}
}
