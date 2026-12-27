// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastemail_test

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"testing"
	"time"

	"github.com/go-fast-docs/go-fast-core"
)

// The Date header reads the same whatever the machine's time zone: a zone
// by name is read where RFC 5322 defines the name, at the offset the RFC
// gives it, and no other. A date that cannot be read is kept as written
// and flagged.
//
// It sets time.Local, which a timer of a test before it may still read,
// as far as the race detector knows: go-fast-core's limittest samples the
// heap with a ticker, and a tick that nothing received reads time.Local
// with no order to what follows. So it runs in a process of its own.
func TestDateHeader(t *testing.T) {
	const alone = "GOFASTEMAIL_TEST_ALONE"
	if os.Getenv(alone) == "" {
		exe, err := os.Executable()
		if err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command(exe, "-test.run=^TestDateHeader$", "-test.v")
		cmd.Env = append(os.Environ(), alone+"=1")
		out, err := cmd.CombinedOutput()
		if err != nil || !bytes.Contains(out, []byte("--- PASS: TestDateHeader ")) {
			t.Errorf("%v\n%s", err, out)
		}
		return
	}
	const unread = "the Date header is not a date that can be read; it is kept as written in Metadata.Extra[\"date\"]"
	cases := []struct {
		date string
		want string // Metadata.Created in RFC 3339, "" when the date cannot be read
	}{
		{"Mon, 14 Dec 2026 10:00:00 +0100", "2026-12-14T10:00:00+01:00"},
		{"Mon, 14 Dec 2026 10:00:00 +0100 (CET)", "2026-12-14T10:00:00+01:00"},
		{"14 Dec 26 10:00 -0500", "2026-12-14T10:00:00-05:00"},
		{"Mon, 14 Dec 2026 10:00:00 +0000", "2026-12-14T10:00:00Z"},
		{"Mon, 14 Dec 2026 10:00:00 -0000", "2026-12-14T10:00:00Z"},
		// The names of RFC 5322, section 4.3.
		{"Mon, 14 Dec 2026 10:00:00 UT", "2026-12-14T10:00:00Z"},
		{"Mon, 14 Dec 2026 10:00:00 GMT", "2026-12-14T10:00:00Z"},
		{"Mon, 14 Dec 2026 10:00:00 gmt", "2026-12-14T10:00:00Z"},
		{"Mon, 14 Dec 2026 10:00:00 GMT (a-comment)", "2026-12-14T10:00:00Z"},
		// UTC is not in the RFC's list; it has one meaning.
		{"Mon, 14 Dec 2026 10:00:00 UTC", "2026-12-14T10:00:00Z"},
		{"Mon, 14 Jun 2026 10:00:00 utc", "2026-06-14T10:00:00Z"},
		{"Mon, 14 Dec 2026 10:00:00 UTC (UTC)", "2026-12-14T10:00:00Z"},
		{"Mon, 14 Dec 2026 10:00:00 EST", "2026-12-14T10:00:00-05:00"},
		{"Mon, 14 Jun 2026 10:00:00 EDT", "2026-06-14T10:00:00-04:00"},
		{"Mon, 14 Dec 2026 10:00:00 CST", "2026-12-14T10:00:00-06:00"},
		{"Mon, 14 Jun 2026 10:00:00 CDT", "2026-06-14T10:00:00-05:00"},
		{"Mon, 14 Dec 2026 10:00:00 MST", "2026-12-14T10:00:00-07:00"},
		{"Mon, 14 Jun 2026 10:00:00 MDT (MDT)", "2026-06-14T10:00:00-06:00"},
		{"Mon, 14 Dec 2026 10:00:00 PST", "2026-12-14T10:00:00-08:00"},
		{"Mon, 14 Jun 2026 10:00:00 PDT", "2026-06-14T10:00:00-07:00"},
		// A summer name in winter is still the offset the RFC gives it.
		{"Mon, 14 Dec 2026 10:00:00 EDT", "2026-12-14T10:00:00-04:00"},
		// The military zones are read as +0000, as the RFC says; J is
		// not one.
		{"Mon, 14 Dec 2026 10:00:00 Z", "2026-12-14T10:00:00Z"},
		{"Mon, 14 Dec 2026 10:00:00 A", "2026-12-14T10:00:00Z"},
		{"Mon, 14 Dec 2026 10:00:00 n", "2026-12-14T10:00:00Z"},
		{"Mon, 14 Dec 2026 10:00:00 J", ""},
		// Any other name.
		{"Mon, 14 Jun 2026 10:00:00 CEST", ""},
		{"Mon, 14 Dec 2026 10:00:00 CET", ""},
		{"Mon, 14 Dec 2026 10:00:00 JST", ""},
		{"Mon, 14 Dec 2026 10:00:00 BST", ""},
		{"Mon, 14 Dec 2026 10:00:00 IST", ""},
		{"Mon, 14 Dec 2026 10:00:00 WAT", ""},
		{"Mon, 14 Dec 2026 10:00:00 GMT+1", ""},
		{"Mon, 14 Dec 2026 10:00:00 GMT-5", ""},
		{"Mon, 14 Dec 2026 10:00:00 UTC+1", ""},
		// No zone, and what is not a date of RFC 5322.
		{"Mon, 14 Dec 2026 10:00:00", ""},
		{"14/12/2026 10:00", ""},
		{"2026-12-14T10:00:00Z", ""},
		{"Mon, 14 Dec 2026 24:00:00 +0100", ""},
		{"yesterday", ""},
	}
	zones := []*time.Location{time.UTC,
		time.FixedZone("EST", -5*3600), time.FixedZone("CEST", 2*3600), time.FixedZone("JST", 9*3600),
		time.FixedZone("UTC", 3600), time.FixedZone("GMT", 3600)}
	for _, name := range []string{"America/New_York", "Europe/Paris", "America/Denver", "Australia/Sydney", "Europe/London", "Asia/Kolkata"} {
		if l, err := time.LoadLocation(name); err == nil {
			zones = append(zones, l)
		}
	}
	local := time.Local
	defer func() { time.Local = local }()
	for _, c := range cases {
		msg := "From: a@example.com\nDate: " + c.date + "\nSubject: s\n\nBody.\n"
		var first string
		for i, zone := range zones {
			time.Local = zone
			doc := extract(t, msg, nil)
			time.Local = local
			out, err := doc.AppendJSON(nil, nil)
			if err != nil {
				t.Fatal(err)
			}
			if i == 0 {
				first = string(out)
			} else if string(out) != first {
				t.Errorf("%q: the document differs with the machine in %v:\n%s\n%s", c.date, zone, first, out)
			}
			created := ""
			if !doc.Metadata.Created.IsZero() {
				created = doc.Metadata.Created.Format(time.RFC3339)
			}
			if created != c.want {
				t.Errorf("%q in %v: created %q, want %q", c.date, zone, created, c.want)
			}
			if doc.Metadata.Extra["date"] != c.date {
				t.Errorf("%q: Metadata.Extra[\"date\"] is %q", c.date, doc.Metadata.Extra["date"])
			}
			var flagged []string
			for _, w := range doc.Parts[0].Warnings {
				if w.Code == gofastcore.WarnInputRepaired {
					flagged = append(flagged, fmt.Sprintf("%v: %s", w.Severity, w.Message))
				}
			}
			switch {
			case c.want != "" && len(flagged) != 0:
				t.Errorf("%q in %v: flagged %q", c.date, zone, flagged)
			case c.want == "" && (len(flagged) != 1 || flagged[0] != "info: "+unread):
				t.Errorf("%q in %v: flagged %q, want %q at info", c.date, zone, flagged, unread)
			}
		}
	}
	// No Date header: nothing to flag.
	if doc := extract(t, "From: a@example.com\nSubject: s\n\nBody.\n", nil); len(doc.Parts[0].Warnings) != 0 || !doc.Metadata.Created.IsZero() {
		t.Errorf("no Date: %+v", doc.Parts[0].Warnings)
	}
}
