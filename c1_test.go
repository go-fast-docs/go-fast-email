// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastemail_test

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-email/internal/msgtest"
)

// c1Files are files of every format with a code point from U+0080 to
// U+009F in each place of them that gives text. Each is U+0080 after a k
// and a number of its own ("k12" and U+0080, which is given as "k12" and
// the euro sign), so that a document says which of them it holds.
func c1Files() map[string]string {
	n := 0
	k := func() string { n++; return fmt.Sprintf("k%d\u0080", n) }
	many := func(count int, sep string) string {
		var b strings.Builder
		for range count {
			b.WriteString(k() + sep)
		}
		return b.String()
	}
	body := func() string {
		return "A " + k() + " line\r\nanother " + k() + "\r\n\r\n> quoted " + k() + "\r\n\r\n-- \r\n" + k() + "\r\n"
	}
	esc := func() string { n++; return fmt.Sprintf("k%d%%C2%%80", n) }

	message := func(from string) string {
		return from + "From: " + k() + " <a@example.com>\r\nTo: " + k() + " <b@example.com>\r\nSubject: one " + k() + "\r\nSubject: " + k() + "\r\n" +
			"X-Note: " + k() + "\r\n folded " + k() + "\r\nMessage-ID: <" + k() + "@example.com>\r\nMIME-Version: 1.0\r\n" +
			"Content-Type: multipart/mixed; boundary=b; x=" + k() + "\r\n\r\n" +
			"Before " + k() + "\r\n--b\r\nContent-Type: text/plain; charset=utf-8; name=\"not given " + k() + ".txt\"\r\n\r\n" + body() +
			"--b\r\nContent-Type: image/png; name=\"" + k() + ".png\"\r\nContent-ID: <" + k() + "@x>\r\nContent-Description: a picture " + k() + "\r\n\r\nPNG\r\n" +
			"--b\r\nContent-Type: image/png\r\nContent-Description: " + many(900, " ") + "\r\n\r\nPNG, other\r\n" +
			"--b\r\nContent-Type: application/pdf\r\nContent-Disposition: attachment; filename*=utf-8''" + esc() + ".pdf\r\n\r\n%PDF\r\n" +
			"--b\r\nContent-Type: application/pdf\r\nContent-Disposition: attachment; filename=\"" + many(900, "-") + ".pdf\"\r\n\r\n%PDF\r\n" +
			"--b\r\nContent-Type: multipart/alternative; boundary=c\r\n\r\n--c\r\n\r\n" + body() + "--c\r\nContent-Type: text/plain\r\n\r\n" + body() + "--c--\r\n" +
			"--b\r\nContent-Type: text/rfc822-headers\r\n\r\nSubject: " + k() + "\r\nX-A: " + k() + "\r\n\r\n" +
			"--b\r\nContent-Type: message/delivery-status; name=" + k() + "\r\n\r\nAction: " + k() + "\r\nX-B: " + k() + "\r\n\r\nnot a field " + k() + "\r\n\r\n" +
			"--b--\r\nAfter " + k() + "\r\n"
	}

	calendar := "BEGIN:VCALENDAR\r\nPRODID:" + k() + "\r\nX-WR-CALNAME;X-P=" + k() + ":" + k() + "\r\nX-OTHER:" + k() + "\r\n" +
		"BEGIN:VTIMEZONE\r\nTZID:" + k() + "\r\nEND:VTIMEZONE\r\n" +
		"BEGIN:VEVENT\r\nUID:" + k() + "\r\nSUMMARY;X-Q=" + k() + ":" + k() + "\r\nDTSTART;TZID=" + k() + ":20261125T100000\r\n" +
		"DTEND;TZID=" + k() + ":20261125T110000Z\r\nDUE:" + k() + "\r\nRRULE:" + k() + "\r\nLOCATION:" + k() + "\\, " + k() + "\r\n" +
		"ORGANIZER;CN=" + k() + ":mailto:" + k() + "@example.com\r\nATTENDEE;CN=\"" + k() + "\";PARTSTAT=" + k() + ":mailto:a@example.com\r\n" +
		"CATEGORIES:" + k() + "," + k() + "\r\nDESCRIPTION:" + k() + "\\n\\n" + k() + "\r\nCOMMENT:" + k() + "\r\n" +
		"ATTACH;ENCODING=BASE64;VALUE=BINARY;X-FILENAME=" + k() + ".bin:QUJD\r\nX-Y;X-Z" + k() + "=" + k() + ":" + k() + "\r\n" +
		"BEGIN:VALARM\r\nTRIGGER:" + k() + "\r\nDESCRIPTION:" + k() + "\r\nSUMMARY:" + k() + "\r\nACTION:" + k() + "\r\nEND:VALARM\r\nEND:VEVENT\r\n" +
		"BEGIN:VEVENT\r\nUID:no text, not given " + k() + "\r\nEND:VEVENT\r\n" +
		"BEGIN:VTODO\r\nSUMMARY:" + k() + "\r\nEND:VTODO\r\nEND:VCALENDAR\r\n"

	cards := "BEGIN:VCARD\r\nUID:" + k() + "\r\nFN:" + k() + "\r\nN:" + k() + ";" + k() + ";;;;\r\nORG:" + k() + ";" + k() + "\r\n" +
		"item1.TEL;TYPE=" + k() + "," + k() + ";X-P=" + k() + ":" + k() + "\r\nitem1.EMAIL:" + k() + "@example.com\r\nitem1.X-ABLabel:" + k() + "\r\n" +
		"item2.X-ABLabel:" + k() + "\r\nNICKNAME:" + k() + "," + k() + "\r\nADR:;;" + k() + ";" + k() + ";;;\r\nNOTE:" + k() + "\\n\\n" + k() + "\r\nEND:VCARD\r\n" +
		"BEGIN:VCARD\r\nN:" + k() + ";" + k() + "," + k() + ";" + k() + ";" + k() + ";" + k() + ";not given " + k() + "\r\nEND:VCARD\r\n" +
		"BEGIN:VCARD\r\nORG:" + k() + ";" + k() + "\r\nEND:VCARD\r\n"

	inner := msgtest.Msg{Props: []msgtest.Prop{{ID: 0x0037, Value: "inner " + k()}, {ID: 0x1000, Value: body()}}}
	outlook := string(msgtest.Build(msgtest.Msg{
		Props: []msgtest.Prop{{ID: 0x0037, Value: "subject " + k()}, {ID: 0x0C1A, Value: k()}, {ID: 0x0C1F, Value: k() + "@example.com"},
			{ID: 0x001A, Value: "IPM." + k()}, {ID: 0x1035, Value: "<" + k() + "@example.com>"}, {ID: 0x1000, Value: body()},
			{ID: 0x007D, Value: "X-T: " + k() + "\r\nMessage-ID: <not given " + k() + ">\r\n"}},
		Recipients: [][]msgtest.Prop{
			{{ID: 0x3001, Value: k()}, {ID: 0x39FE, Value: k() + "@example.com"}},
			{{ID: 0x3001, Value: "k0\u0080"}, {ID: 0x39FE, Value: "k0\u0080"}}}, // one name given once
		Attachments: []msgtest.Attachment{
			{Props: []msgtest.Prop{{ID: 0x3707, Value: k() + ".msg"}}, Embedded: &inner},
			{Props: []msgtest.Prop{{ID: 0x3707, Value: k() + ".bin"}, {ID: 0x3701, Value: []byte("ABC")}}},
			{Props: []msgtest.Prop{{ID: 0x3707, Value: k() + ".png"}, {ID: 0x370E, Value: "image/png"}, {ID: 0x3712, Value: k() + "@x"}, {ID: 0x7FFE, Value: true}, {ID: 0x3701, Value: []byte("PNG")}}},
		}}))
	tnef := string(msgtest.TNEF(msgtest.TNEFAttr(1, 0x00069003, msgtest.TNEFProps(
		msgtest.TNEFProp{ID: 0x0037, Value: "winmail " + k()}, msgtest.TNEFProp{ID: 0x001A, Value: k()},
		msgtest.TNEFProp{ID: 0x1035, Value: k()}, msgtest.TNEFProp{ID: 0x1000, Value: body()}))))

	return map[string]string{
		"eml": message(""),
		"eml of one picture": "Subject: " + k() + "\r\nContent-Type: image/png; name=\"" + k() + ".png\"\r\nContent-ID: <" + k() + "@x>\r\n" +
			"Content-Description: " + k() + "\r\nContent-Disposition: inline; filename*=utf-8''" + esc() + "\r\n\r\nPNG\r\n",
		"mbox": message("From "+k()+" line\r\n") + "\r\n" + message("From "+many(300, " ")+"\r\n") + "\r\n" +
			"From x\r\nSubject: " + many(500, "") + "\r\nSubject: " + many(500, "") + "\r\n\r\nBody.\r\n",
		"mbox of one attachment": "From x\r\nX-A: " + k() + "\r\nContent-Type: application/pdf; name=\"" + k() + ".pdf\"\r\n\r\n%PDF\r\n",
		"ics":                    calendar,
		"vcf":                    cards,
		"msg":                    outlook,
		"tnef":                   tnef,
		"tnef in eml": "Content-Type: application/ms-tnef; name=\"winmail.dat\"\r\nContent-Transfer-Encoding: base64\r\n\r\n" +
			base64.StdEncoding.EncodeToString([]byte(tnef)) + "\r\n",
	}
}

var (
	c1Given   = regexp.MustCompile("[kK][0-9]+€")
	c1Message = regexp.MustCompile(`^([0-9]+) characters? in the range U\+0080 to U\+009F in the (\w+)`)
)

// c1Counts checks that doc counts the code points from U+0080 to U+009F
// it gives, each once, and those alone: in its blocks and metadata, and
// in the names of its embedded documents, which it gives them. It returns
// how many that is, over doc and the documents in it.
func c1Counts(t *testing.T, name string, doc *gofastcore.Document) int {
	t.Helper()
	d := *doc
	d.Children, d.Warnings, d.Source.Name = nil, nil, ""
	d.Parts = append([]gofastcore.Part(nil), doc.Parts...)
	counted := 0
	for i := range d.Parts {
		for _, w := range d.Parts[i].Warnings {
			if w.Code != gofastcore.WarnTextC1ReadAsWindows1252 {
				continue
			}
			m := c1Message.FindStringSubmatch(w.Message)
			if m == nil || w.Severity != gofastcore.SeverityWarning {
				t.Errorf("%s: %s: %q", name, w.Severity, w.Message)
				continue
			}
			var n int
			fmt.Sscan(m[1], &n)
			counted += n
		}
		d.Parts[i].Warnings = nil
	}
	js, err := json.Marshal(&d)
	if err != nil {
		t.Fatal(err)
	}
	given := string(js)
	for _, c := range doc.Children {
		given += "\n" + c.Source.Name
	}
	seen := map[string]bool{}
	for _, s := range c1Given.FindAllString(given, -1) {
		seen[strings.ToLower(s)] = true
	}
	if len(seen) != counted {
		t.Errorf("%s (%s): %d code points given, %d counted", name, doc.Source.Format, len(seen), counted)
	}
	for _, c := range doc.Children {
		if c.Source.Format != "" {
			counted += c1Counts(t, name, c)
		}
	}
	return counted
}

// TestC1CountedWhereGiven: what cleaning does is counted for the text
// given, each text once: not the part of a name a bound cuts, not a name
// given nowhere, not twice what the metadata and a block both give, and,
// under every limit on text, not what the limit leaves out.
func TestC1CountedWhereGiven(t *testing.T) {
	for name, data := range c1Files() {
		blocks := 0
		read := func(limit int64) int {
			doc := extract(t, data, &gofastcore.Options{Limits: gofastcore.Limits{MaxTextBytes: limit}})
			what := name
			if limit > 0 {
				what = fmt.Sprintf("%s, at most %d bytes of text", name, limit)
			}
			blocks = 0 // with the parts, as a mailbox's take BlockCost too
			doc.Walk(func(d *gofastcore.Document, _ int) bool {
				blocks += len(d.Parts)
				for range d.AllBlocks() {
					blocks++
				}
				return true
			})
			return c1Counts(t, what, doc)
		}
		all := read(0)
		// Limits from 1 byte to more than the document takes.
		most := int64(blocks*gofastcore.BlockCost + 2*len(data))
		cut := 0
		for limit := int64(1); limit < most && !t.Failed(); limit += most/40 + 1 {
			if read(limit) < all {
				cut++
			}
		}
		if n := read(most); n != all || all == 0 || cut == 0 && name != "eml of one picture" {
			t.Errorf("%s: %d counted with no limit, %d under a limit of %d bytes; %d limits cut some", name, all, n, most, cut)
		}
	}
}

// TestC1ReadAsWindows1252: each code point from U+0080 to U+009F is read
// as the windows-1252 character of its value, at the ends of a value as
// inside it, the five that have none are U+FFFD, and the document says
// how many of each; the control characters are removed as before.
func TestC1ReadAsWindows1252(t *testing.T) {
	const chars = "€�‚ƒ„…†‡ˆ‰Š‹Œ�Ž�" +
		"�‘’“”•–—˜™š›œ�žŸ"
	i := 0
	for _, want := range chars {
		c := string(rune(0x80 + i))
		i++
		in, w := c+"a"+c+"b"+c, string(want)
		out := w + "a" + w + "b" + w
		doc := extract(t, "Subject: "+in+"\r\nContent-Type: text/plain; charset=utf-8\r\n\r\n"+in+"\x01\r\n\r\n"+c+"\r\n", nil)
		p := &doc.Parts[0]
		if doc.Metadata.Title != out {
			t.Errorf("%q: title %q, want %q", c, doc.Metadata.Title, out)
		}
		equal(t, fmt.Sprintf("%q", c), texts(p), []string{"heading: " + out, "paragraph: " + out, "paragraph: " + w})
		msg := "7 characters in the range U+0080 to U+009F in the message were read as the windows-1252 characters they stand for (U+0080, for example, as the euro sign)"
		if want == '�' {
			msg = "7 characters in the range U+0080 to U+009F in the message have no windows-1252 character and were replaced by U+FFFD"
		}
		if w := one(t, p, gofastcore.WarnTextC1ReadAsWindows1252); w.Message != msg || w.Severity != gofastcore.SeverityWarning {
			t.Errorf("%q: %s %q", c, w.Severity, w.Message)
		}
		if w := one(t, p, gofastcore.WarnTextControlCharactersRemoved); w.Message != "1 control character with no meaning as text was removed from the message" {
			t.Errorf("%q: %q", c, w.Message)
		}
	}
	if i != 32 {
		t.Fatalf("%d code points", i)
	}
	// A calendar and a contact list say what they are.
	doc := extract(t, "BEGIN:VCARD\r\nFN:a\x01\u0080\r\nEND:VCARD\r\n", nil)
	one(t, &doc.Parts[0], gofastcore.WarnTextC1ReadAsWindows1252, "1 character in the range U+0080 to U+009F in the contact list was read")
	one(t, &doc.Parts[0], gofastcore.WarnTextControlCharactersRemoved, "removed from the contact list")
}

// TestC1Charsets: the bytes 0x80 to 0x9F of a set that has characters for
// them are those characters, and no warning; a byte that stands for a C1
// code point, and such a code point in a Unicode encoding, is read by the
// rule and counted. The same in a body, an encoded word and an Outlook
// string.
func TestC1Charsets(t *testing.T) {
	const euro, right = "€", "’"
	for _, c := range []struct {
		charset          string
		cp               int32
		in, want         string
		mapped, replaced int
	}{
		{"windows-1252", 1252, "5 \x80, l\x92an\x85", "5 " + euro + ", l" + right + "an…", 0, 0},
		{"windows-1252", 1252, "a\x81b\x9d", "a�b�", 0, 2},
		{"iso-8859-1", 28591, "5 \x80, l\x92an", "5 " + euro + ", l" + right + "an", 0, 0}, // read as windows-1252
		{"iso-8859-1", 28591, "a\x8db", "a�b", 0, 1},
		{"iso-8859-2", 28592, "5 \x80, l\x92an\x81", "5 " + euro + ", l" + right + "an�", 2, 1},
		{"utf-8", 65001, "5 \u0080, l\u0092an\u0085", "5 " + euro + ", l" + right + "an…", 3, 0},
		{"utf-8", 65001, "5 " + euro, "5 " + euro, 0, 0},
		{"windows-1251", 1251, "\x98", "˜", 1, 0},
	} {
		check := func(where string, p *gofastcore.Part, text string) {
			t.Helper()
			if text != c.want {
				t.Errorf("%s, %s %q: %q, want %q", where, c.charset, c.in, text, c.want)
			}
			got := ""
			for _, w := range p.Warnings {
				if w.Code == gofastcore.WarnTextC1ReadAsWindows1252 {
					got = w.Message
				}
			}
			if want := gofastcore.C1ReadAsWindows1252Message(c.mapped, c.replaced, "the message"); got != want {
				t.Errorf("%s, %s %q: warning %q, want %q", where, c.charset, c.in, got, want)
			}
		}
		doc := extract(t, "Content-Type: text/plain; charset="+c.charset+"\r\n\r\n"+c.in+"\r\n", nil)
		check("body", &doc.Parts[0], doc.Parts[0].Blocks[0].Text)
		doc = extract(t, "Subject: =?"+c.charset+"?B?"+base64.StdEncoding.EncodeToString([]byte(c.in))+"?=\r\n\r\n", nil)
		check("encoded word", &doc.Parts[0], doc.Metadata.Title)
		doc = extract(t, string(msgtest.Build(msgtest.Msg{Props: []msgtest.Prop{
			{ID: 0x3FFD, Value: c.cp}, {ID: 0x1000, Type: msgtest.TypeString8, Value: c.in}}})), nil)
		check("Outlook string", &doc.Parts[0], doc.Parts[0].Blocks[0].Text)
	}
}

// TestU0085IsText: U+0085 is the ellipsis, neither white space nor a line
// end, where text is looked at before it is cleaned as where it is
// given, and the block that has it is placed on its bytes.
func TestU0085IsText(t *testing.T) {
	src := "Content-Type: multipart/mixed; boundary=b\r\n\r\n\u0085\r\n--b\r\nContent-Type: text/plain; charset=utf-8\r\n\r\n" +
		"one\u0085\r\ntwo\r\n\u0085\r\nthree\r\n\r\nlast\r\n--b--\r\n"
	doc := extract(t, src, nil)
	p := &doc.Parts[0]
	equal(t, "blocks", texts(p), []string{"note: …", "paragraph: one…\ntwo\n…\nthree", "paragraph: last"})
	for i, want := range []string{"\u0085", "one\u0085\r\ntwo\r\n\u0085\r\nthree", "last"} {
		if l := p.Blocks[i].Loc; src[l.Offset:l.Offset+l.Length] != want {
			t.Errorf("block %d placed on %q, want %q", i, src[l.Offset:l.Offset+l.Length], want)
		}
	}
	// A name that is U+0085 alone is a name, and a transfer encoding with
	// one after it is not the one without.
	doc = extract(t, string(msgtest.Build(msgtest.Msg{Attachments: []msgtest.Attachment{
		{Props: []msgtest.Prop{{ID: 0x3707, Value: "\u0085"}, {ID: 0x3704, Value: "short.bin"}}}}})), nil)
	if got := doc.Children[0].Source.Name; got != "…" {
		t.Errorf("attachment name %q", got)
	}
	doc = extract(t, "Content-Transfer-Encoding: base64\u0085\r\n\r\nQUJD\r\n", nil)
	if got := doc.Parts[0].Blocks[0].Text; got != "QUJD" {
		t.Errorf("body %q", got)
	}
	one(t, &doc.Parts[0], gofastcore.WarnInputRepaired, "transfer encoding")
}

// TestControlsCountedOnce: a control character is counted in the text
// that gives it, once, though the metadata and a block both give it.
func TestControlsCountedOnce(t *testing.T) {
	for _, c := range []struct {
		in   string
		want string // "" for no warning
	}{
		{"BEGIN:VCARD\r\nFN:a\x01b\r\nEND:VCARD\r\n", "1 control character with"},
		{"BEGIN:VCARD\r\nORG:a\x01b;c\r\nUID:x\x01y\r\nEND:VCARD\r\n", "2 control characters"},
		{"BEGIN:VCALENDAR\r\nBEGIN:VEVENT\r\nSUMMARY:s\r\nDTSTART;TZID=Z\x01one:20261125T100000\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n", "1 control character with"},
		{"Content-Type: application/pdf; name=\"a\x01b.pdf\"\r\n\r\n%PDF", "1 control character with"},
		{"Content-Type: multipart/mixed; boundary=b\r\n\r\n--b\r\nContent-Type: application/pdf; name=\"a\x01b.pdf\"\r\n\r\n%PDF\r\n--b--\r\n", "1 control character with"},
		{"Content-Type: multipart/mixed; boundary=b\r\n\r\n--b\r\nContent-Type: text/plain; name=\"a\x01b.txt\"\r\n\r\nText.\r\n--b--\r\n", ""},
		{"From x\x01y\r\nSubject: s\r\n\r\nText.\r\n", "1 control character with"},
	} {
		doc := extract(t, c.in, nil)
		ws := warnings(&doc.Parts[0], gofastcore.WarnTextControlCharactersRemoved)
		switch {
		case c.want == "" && len(ws) == 0:
		case c.want == "" || len(ws) != 1 || !strings.HasPrefix(ws[0].Message, c.want):
			t.Errorf("%q: %+v, want %q", c.in, ws, c.want)
		}
	}
}

// TestHTMLCountedByChild: the HTML of a body is read, and what cleaning
// does to it counted, by its extractor alone.
func TestHTMLCountedByChild(t *testing.T) {
	for _, src := range []string{
		"Content-Type: text/html; charset=utf-8\r\n\r\n<p>5 \u0080\x01</p>\r\n",
		string(msgtest.Build(msgtest.Msg{Props: []msgtest.Prop{{ID: 0x1013, Value: "<p>5 \u0080\x01</p>"}}})),
		"BEGIN:VCALENDAR\r\nBEGIN:VEVENT\r\nSUMMARY:s\r\nX-ALT-DESC;FMTTYPE=text/html:<p>5 \u0080\x01</p>\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n",
	} {
		var got []seen
		doc := extract(t, src, &gofastcore.Options{Child: dispatcher(&got)})
		if len(got) != 1 || !strings.Contains(string(got[0].data), "5 \u0080\x01") {
			t.Errorf("handed on: %+v", got)
		}
		if ws := doc.Parts[0].Warnings; len(warnings(&doc.Parts[0], gofastcore.WarnTextC1ReadAsWindows1252))+
			len(warnings(&doc.Parts[0], gofastcore.WarnTextControlCharactersRemoved)) != 0 {
			t.Errorf("%s: %+v", doc.Source.Format, ws)
		}
	}
}
