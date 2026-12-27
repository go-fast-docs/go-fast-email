// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastemail_test

import (
	"bytes"
	"context"
	"encoding/binary"
	"strings"
	"testing"
	"unicode/utf16"

	"github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-core/cfb"
	"github.com/go-fast-docs/go-fast-email"
	"github.com/go-fast-docs/go-fast-email/internal/msgtest"
)

// TestPathControl: a storage of a .msg file whose name holds a control
// character, C1 among them, is named in the place of what it holds with
// the character escaped (go-fast-core's PathEscape), and PathUnescape
// gives the names the compound file opens it by. A name with none is
// given as it is, percent signs included.
func TestPathControl(t *testing.T) {
	str := func(s string) []byte {
		var b []byte
		for _, u := range utf16.Encode([]rune(s)) {
			b = binary.LittleEndian.AppendUint16(b, u)
		}
		return b
	}
	for _, c := range []struct{ storage, want string }{
		{"__attach_version1.0_#00000000", "__attach_version1.0_#00000000"},
		{"__attach_version1.0_50%25", "__attach_version1.0_50%25"},
		{"__attach_version1.0_\x01", "__attach_version1.0_%01"},
		{"__attach_version1.0_%\u0080", "__attach_version1.0_%25%C2%80"},
		{"__attach_version1.0_\x7f", "__attach_version1.0_%7F"},
	} {
		// An attached message, its method (5) a property of fixed length.
		method := make([]byte, 8+16)
		binary.LittleEndian.PutUint32(method[8:], 0x37050003)
		method[16] = 5
		inner := c.storage + "/__substg1.0_3701000D"
		data := msgtest.Compound(map[string][]byte{
			"__properties_version1.0":              make([]byte, 32),
			c.storage + "/__properties_version1.0": method,
			inner + "/__properties_version1.0":     make([]byte, 24),
			inner + "/__substg1.0_1000001F":        str("First.\r\n\r\nSecond."),
			c.storage + "/__substg1.0_3707001F":    str("inner.msg"),
			"__substg1.0_0037001F":                 str("Subject"),
		})
		doc, err := gofastemail.Extract(context.Background(), bytes.NewReader(data), int64(len(data)), nil)
		if err != nil {
			t.Fatal(err)
		}
		if err := doc.Validate(); err != nil {
			t.Errorf("%q: %v", c.storage, err)
		}
		if len(doc.Children) != 1 || len(doc.Children[0].Parts) != 1 || len(doc.Children[0].Parts[0].Blocks) != 2 {
			t.Fatalf("%q: %+v", c.storage, doc.Children)
		}
		child := doc.Children[0]
		if got := child.Source.Origin.Loc.Path; got != c.want {
			t.Errorf("%q: the attachment at %q, want %q", c.storage, got, c.want)
		}
		f, err := cfb.Open(bytes.NewReader(data), int64(len(data)))
		if err != nil {
			t.Fatal(err)
		}
		for i, text := range []string{"First.", "Second."} {
			l := child.Parts[0].Blocks[i].Loc
			if want := c.want + "/__substg1.0_3701000D/__substg1.0_1000001F"; l.Path != want {
				t.Errorf("%q: block at %q, want %q", c.storage, l.Path, want)
				continue
			}
			s, err := f.Open(strings.Split(gofastcore.PathUnescape(l.Path), "/")...)
			if err != nil {
				t.Errorf("%q: %v", l.Path, err)
				continue
			}
			got := make([]byte, l.Length)
			if _, err := s.ReadAt(got, l.Offset); err != nil || !bytes.Equal(got, str(text)) {
				t.Errorf("%q: %q at %+v (%v), want %q", c.storage, got, l, err, text)
			}
		}
	}
}
