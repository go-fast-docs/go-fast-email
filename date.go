// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastemail

import (
	"net/mail"
	"strings"
	"time"
)

// zoneOffsets are the zone names RFC 5322, section 4.3, defines, each at
// the offset the RFC gives it, and UTC, which the RFC does not list: the
// name has one meaning, and net/mail reads it as +0000 on every machine.
var zoneOffsets = map[string]string{
	"UT": "+0000", "GMT": "+0000", "UTC": "+0000",
	"EST": "-0500", "EDT": "-0400",
	"CST": "-0600", "CDT": "-0500",
	"MST": "-0700", "MDT": "-0600",
	"PST": "-0800", "PDT": "-0700",
}

// parseDate reads the value of a Date header (RFC 5322, section 3.3, and
// the obsolete forms of section 4.3). The result is the same on every
// machine: its zone is the offset the header gives, never the machine's.
//
// A zone given as an offset is read by net/mail. A zone given by name is
// read only where RFC 5322 defines the name, or where it is UTC
// (zoneOffsets, in any case of letters), at that offset, and for the
// military zones of one letter (A to I, K to Z) as +0000: the RFC says
// that they were defined in a non-standard way and are to be taken as
// -0000, which is UTC. Any other name (CET, BST, IST) makes the date one
// that cannot be read: net/mail would give such a name the offset it has
// in the machine's own time zone, and no offset where the machine does
// not know it. "GMT+1" and the like are not read either: net/mail reads
// them the same on every machine but moves the clock by the offset (10:00
// GMT+1 as 11:00 at +01:00), and as the name of a zone GMT+1 is also an
// hour behind UTC (POSIX).
func parseDate(s string) (time.Time, bool) {
	fixed := func(t time.Time) (time.Time, bool) {
		_, offset := t.Zone()
		if offset == 0 {
			return t.UTC(), true
		}
		return t.In(time.FixedZone("", offset)), true
	}
	s = strings.ReplaceAll(s, "\r\n", "")
	// net/mail takes the zone for an offset where a sign has four
	// characters after it, and only then reads no zone by name.
	trimmed := strings.TrimLeft(s, " \t")
	if i := strings.IndexAny(trimmed, "+-"); i >= 0 && len(trimmed) >= i+5 {
		if t, err := mail.ParseDate(s); err == nil {
			return fixed(t)
		}
	}
	// A zone by name: the letters that end the date, before any comment.
	head := s
	if i := strings.IndexByte(head, '('); i >= 0 {
		head = head[:i]
	}
	head = strings.TrimRight(head, " \t")
	at := len(head)
	for at > 0 && (head[at-1]|0x20 >= 'a' && head[at-1]|0x20 <= 'z') {
		at--
	}
	name := strings.ToUpper(head[at:])
	if at == 0 || head[at-1] != ' ' && head[at-1] != '\t' {
		return time.Time{}, false
	}
	offset, ok := zoneOffsets[name]
	if !ok && len(name) == 1 && name != "J" {
		offset, ok = "+0000", true
	}
	if !ok {
		return time.Time{}, false
	}
	t, err := mail.ParseDate(head[:at] + offset + s[len(head):])
	if err != nil {
		return time.Time{}, false
	}
	return fixed(t)
}
