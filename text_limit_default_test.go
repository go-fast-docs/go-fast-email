// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastemail_test

import (
	"bytes"
	"context"
	"encoding/binary"
	"io"
	"testing"

	"github.com/go-fast-docs/go-fast-core"
	gofastemail "github.com/go-fast-docs/go-fast-email"
	"github.com/go-fast-docs/go-fast-email/internal/msgtest"
)

// The default limit on text (Limits.MaxTextBytes) grows with the size of
// the file: 256 MiB and 8 times its bytes (go-fast-core's
// Limits.TextLimit). What a document has left of it is what the context
// of a file embedded in it carries; with a limit that is set, the same
// says what the document itself took.
func TestTextLimitGrowsWithTheFile(t *testing.T) {
	checkTextLimit(t, []byte("From: a@example.com\r\nSubject: s\r\nMIME-Version: 1.0\r\n"+
		"Content-Type: multipart/mixed; boundary=B\r\n\r\n"+
		"--B\r\nContent-Type: text/plain\r\n\r\nBody.\r\n"+
		"--B\r\nContent-Type: application/pdf; name=a.pdf\r\nContent-Disposition: attachment; filename=a.pdf\r\nContent-Transfer-Encoding: base64\r\n\r\nJVBERi0xLjcgYQ==\r\n"+
		"--B--\r\n"))
}

// A message attached to an Outlook message is a storage of the same file:
// its limit is by the size of that file.
func TestTextLimitOfAnAttachedMessage(t *testing.T) {
	// An attachment's method is a property of fixed length: 1 for a file,
	// 5 for a message.
	method := func(n byte) []byte {
		b := make([]byte, 8+16)
		binary.LittleEndian.PutUint32(b[8:], 0x37050003)
		b[16] = n
		return b
	}
	const attached = "__attach_version1.0_#00000000"
	const inner = attached + "/__substg1.0_3701000D"
	checkTextLimit(t, msgtest.Compound(map[string][]byte{
		"__properties_version1.0":                           make([]byte, 32),
		"__substg1.0_0037001F":                              utf16Name("Subject"),
		attached + "/__properties_version1.0":               method(5),
		attached + "/__substg1.0_3707001F":                  utf16Name("inner.msg"),
		inner + "/__properties_version1.0":                  make([]byte, 24),
		inner + "/__substg1.0_1000001F":                     utf16Name("First."),
		inner + "/" + attached + "/__properties_version1.0": method(1),
		inner + "/" + attached + "/__substg1.0_3707001F":    utf16Name("a.pdf"),
		inner + "/" + attached + "/__substg1.0_37010102":    []byte("%PDF-1.7 an embedded file"),
	}))
}

// checkTextLimit reads data, a message with one file embedded in it, and
// checks what is left of the default limit when that is handed on.
func checkTextLimit(t *testing.T, data []byte) {
	t.Helper()
	left := func(limits gofastcore.Limits) int64 {
		t.Helper()
		left := int64(-1)
		opts := &gofastcore.Options{Limits: limits, Child: func(ctx context.Context, _, _ string, _ io.ReaderAt, _ int64, _ *gofastcore.Options) (*gofastcore.Document, error) {
			if left < 0 {
				left = gofastcore.TextBudgetFrom(ctx).Left()
			}
			return nil, gofastcore.ErrUnsupported
		}}
		if _, err := gofastemail.Extract(context.Background(), bytes.NewReader(data), int64(len(data)), opts); err != nil {
			t.Fatal(err)
		}
		if left < 0 {
			t.Fatal("no embedded file was handed on")
		}
		return left
	}
	const set = 1 << 40
	took := set - left(gofastcore.Limits{MaxTextBytes: set})
	if got, want := left(gofastcore.Limits{}), 256<<20+8*int64(len(data))-took; got != want {
		t.Errorf("a file of %d bytes that took %d: %d bytes of text left, want %d", len(data), took, got, want)
	}
}
