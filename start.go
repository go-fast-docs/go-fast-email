// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastemail

import (
	"bytes"
	"strings"

	"github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-core/rfc822"
	"github.com/go-fast-docs/go-fast-email/internal/clean"
)

// maxLead is how many lines of text before a message are looked through
// for its header.
const maxLead = 32

// messageStart returns where the message of a file that does not begin
// with a header field or a "From " line begins: after blank lines, or
// after up to maxLead lines of text that are no part of it (a note of the
// archive the message was saved from). It returns -1 where there is none.
//
// After nothing but blank lines a header field is enough, as it is at the
// start of a file. After text it is not, since a line of text may read as
// one ("Note: ..."): there the lines must be a message's header
// (mailHeader). A first line ">From", as some archives write the From
// field or a mailbox's "From " line, is taken without its ">".
func messageStart(b []byte) int {
	b = b[:min(len(b), lookLimit)]
	lines := 0
	for pos := 0; pos < len(b); {
		end := pos + bytes.IndexByte(b[pos:], '\n') + 1
		if end == pos {
			end = len(b)
		}
		if line := b[pos:end]; !blank(bytes.TrimRight(line, "\r\n")) {
			at := pos
			if bytes.HasPrefix(line, []byte(">From ")) || bytes.HasPrefix(line, []byte(">From:")) {
				at++
			}
			if lines == 0 && beginsMessage(b[at:]) || mailHeader(b[at:]) {
				return at
			}
			if lines++; lines > maxLead {
				return -1
			}
		}
		pos = end
	}
	return -1
}

// beginsMessage reports whether b begins with a "From " line or, in its
// first line, with a header field.
func beginsMessage(b []byte) bool {
	if bytes.HasPrefix(b, []byte("From ")) {
		return true
	}
	s := getScratch()
	defer putScratch(s)
	h, _, _ := s.ParseHeader(b, lookLimit)
	return len(h) > 0 && s.First() == 0
}

// mailHeader reports whether b begins with the header of a message, after
// a "From " line or without one: with at least two fields that messages
// have, one of them a field that only mail and news carry.
func mailHeader(b []byte) bool {
	from := bytes.HasPrefix(b, []byte("From "))
	s := getScratch()
	defer putScratch(s)
	h, _, _ := s.ParseHeader(b, lookLimit)
	if len(h) == 0 || !from && s.First() != 0 {
		return false
	}
	known, strong := 0, 0
	for _, f := range h {
		switch strings.ToLower(string(f.Name)) {
		case "received", "return-path", "from", "message-id", "mime-version", "delivered-to", "newsgroups":
			known++
			strong++
		case "to", "subject", "date", "cc", "reply-to", "content-type", "sender", "x-mailer", "in-reply-to", "references":
			known++
		}
	}
	return known >= 2 && strong >= 1
}

// lead is what stands before the message in a file that does not begin
// with it (messageStart): its bytes, and where they begin in the file.
type lead struct {
	raw []byte
	at  int64
}

// leadText gives what stands before the message as paragraphs, one for
// each run of lines without a blank line, at the start of the message's
// part, and says that the file does not begin with a message.
func (r *reader) leadText(m *message) {
	l := r.lead
	if l.raw == nil {
		return
	}
	r.lead = lead{}
	for pos := 0; pos < len(l.raw); {
		n := groupEnd(l.raw[pos:])
		raw := l.raw[pos : pos+n]
		at := pos + len(raw) - len(bytes.TrimLeft(raw, " \t\r\n"))
		pos += n
		raw = bytes.TrimSpace(raw)
		if len(raw) == 0 {
			continue
		}
		d, _ := rfc822.DecodeCharsetDefault("", m.def, raw)
		text, c := clean.TextN(d)
		t := gofastcore.ExpandLigatures(strings.TrimSpace(text))
		if t == "" || !r.take(m, gofastcore.BlockCost+len(t)) {
			continue
		}
		m.cleaned.Add(c)
		b := gofastcore.Block{Kind: gofastcore.KindParagraph, Text: t}
		b.Loc.Offset, b.Loc.Length = l.at+int64(at), int64(len(raw))
		m.part.Blocks = append(m.part.Blocks, b)
	}
	m.warn(gofastcore.SeverityInfo, gofastcore.WarnInputRepaired, "the file does not begin with the header of its message: blank lines or a \">\" before it are passed over, and text before it is kept as paragraphs")
}
