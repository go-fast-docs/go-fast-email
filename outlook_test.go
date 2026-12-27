// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastemail_test

import (
	"encoding/binary"
	"strings"
	"testing"
	"time"
	"unicode/utf16"

	"github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-email/internal/msgtest"
)

// unreadContent is the message of the document's input.unread_content
// warnings, "" for none.
func unreadContent(doc *gofastcore.Document) string {
	var out []string
	for _, w := range doc.AllWarnings() {
		if w.Code == gofastcore.WarnInputUnreadContent {
			out = append(out, w.Message)
		}
	}
	return strings.Join(out, "; ")
}

func prop(set string, lid uint32, v any) msgtest.Prop {
	return msgtest.Prop{Set: set, LID: lid, Value: v}
}

// zone is a time zone definition of one rule; the biases are in minutes,
// the changes month, weekday and nth.
func zone(name string, bias, daylight int32, std, day [3]uint16) []byte {
	le := binary.LittleEndian
	n := utf16.Encode([]rune(name))
	b := []byte{2, 1, 0, 0, 2, 0}
	b = le.AppendUint16(b, uint16(len(n)))
	for _, u := range n {
		b = le.AppendUint16(b, u)
	}
	b = le.AppendUint16(b, 1)
	rule := make([]byte, 66)
	rule[0], rule[1], rule[2], rule[4] = 2, 1, 0x3E, 2
	le.PutUint32(rule[22:], uint32(bias))
	le.PutUint32(rule[30:], uint32(daylight))
	for i, c := range [][3]uint16{std, day} {
		at := rule[34+16*i:]
		le.PutUint16(at[2:], c[0])
		le.PutUint16(at[4:], c[1])
		le.PutUint16(at[6:], c[2])
		le.PutUint16(at[8:], 2)
	}
	return append(b, rule...)
}

// weekly is a recurrence pattern: every Friday from 6 January to 31
// December 2023, from 12:00, that of the 6th cancelled and that of the
// 13th on the 12th at 14:30, in another place.
func weekly() []byte {
	le := binary.LittleEndian
	day := func(m time.Month, d, minute int) uint32 {
		return uint32((time.Date(2023, m, d, 0, minute, 0, 0, time.UTC).Unix() + 11644473600) / 60)
	}
	var b []byte
	for _, v := range []uint16{0x3004, 0x3004, 0x200B, 1, 0} {
		b = le.AppendUint16(b, v)
	}
	for _, v := range []uint32{0, 1, 0, 0x20, 0x2021, 52, 0, 2, day(1, 6, 0), day(1, 13, 0), 1, day(1, 12, 0), day(1, 6, 0), day(12, 31, 0),
		0x3006, 0x3009, 720, 780} {
		b = le.AppendUint32(b, v)
	}
	b = le.AppendUint16(b, 1)
	b = le.AppendUint32(b, day(1, 12, 870))
	b = le.AppendUint32(b, day(1, 12, 930))
	b = le.AppendUint32(b, day(1, 13, 720))
	b = le.AppendUint16(b, 0x10) // its place
	b = le.AppendUint16(b, 5)
	b = le.AppendUint16(b, 4)
	return append(b, "Cafe"...)
}

// oneOff is a member of a contact list, its name and address in it.
func oneOff(name, addr string) []byte {
	b := []byte("\x00\x00\x00\x00\x81\x2B\x1F\xA4\xBE\xA3\x10\x19\x9D\x6E\x00\xDD\x01\x0F\x54\x02\x00\x00\x01\x80")
	for _, s := range []string{name, "SMTP", addr} {
		for _, u := range utf16.Encode([]rune(s + "\x00")) {
			b = binary.LittleEndian.AppendUint16(b, u)
		}
	}
	return b
}

// The details of an Outlook calendar item, task, contact or contact list
// are given as a paragraph, from an Outlook message and a TNEF stream
// alike; where the file does not hold them in a form that can be read,
// that is said.
func TestOutlookItemDetails(t *testing.T) {
	const appt, task, addr, common, public = msgtest.SetAppointment, msgtest.SetTask, msgtest.SetAddress, msgtest.SetCommon, msgtest.SetPublic
	at := func(y int, m time.Month, d, h, min int) time.Time { return time.Date(y, m, d, h, min, 0, 0, time.UTC) }
	eastern := zone("Eastern Standard Time", 300, -60, [3]uint16{11, 0, 1}, [3]uint16{3, 0, 2})
	tokyo := zone("Tokyo Standard Time", -540, -60, [3]uint16{}, [3]uint16{})
	keywords := msgtest.Prop{Set: public, Name: "Keywords", Value: []string{"Work", "Travel"}}
	for _, c := range []struct {
		name, class string
		props       []msgtest.Prop
		want        string
		unread      string
	}{
		{"an appointment in winter and summer time", "IPM.Appointment", []msgtest.Prop{
			prop(appt, 0x820D, at(2026, 3, 8, 6, 30)), prop(appt, 0x820E, at(2026, 3, 8, 7, 30)),
			prop(appt, 0x825E, eastern), prop(appt, 0x825F, eastern),
			prop(appt, 0x8208, "Room 4"), prop(appt, 0x8205, int32(3)), prop(appt, 0x8218, int32(3)),
			prop(common, 0x8503, true), prop(common, 0x8501, int32(15)), keywords,
		}, "Start: 2026-03-08T01:30:00-05:00 (Eastern Standard Time)\nEnd: 2026-03-08T03:30:00-04:00 (Eastern Standard Time)\n" +
			"Location: Room 4\nResponse: accepted\nShow as: out of office\nCategories: Work, Travel\nAlarm: 15 minutes before", ""},
		{"a whole day", "IPM.Appointment", []msgtest.Prop{
			prop(appt, 0x820D, at(2022, 12, 1, 15, 0)), prop(appt, 0x820E, at(2022, 12, 2, 15, 0)),
			prop(appt, 0x825E, tokyo), prop(appt, 0x8215, true),
		}, "Start: 2022-12-02\nEnd: 2022-12-03", ""},
		{"a whole day without its zone's rules", "IPM.Appointment", []msgtest.Prop{
			prop(appt, 0x820D, at(2003, 6, 8, 22, 0)), prop(appt, 0x8215, true), prop(appt, 0x8234, "(GMT+01:00) Berlin"),
		}, "Start: 2003-06-08T22:00:00Z (all day)\nTime zone: (GMT+01:00) Berlin", ""},
		{"a repeated appointment, in the file's words", "IPM.Appointment", []msgtest.Prop{
			prop(appt, 0x820D, at(2023, 1, 6, 3, 0)), prop(appt, 0x825E, tokyo),
			prop(appt, 0x8223, true), prop(appt, 0x8232, "every Friday"), prop(appt, 0x8216, weekly()),
		}, "Start: 2023-01-06T12:00:00+09:00 (Tokyo Standard Time)\nRepeats: every Friday\nRepeats until: 2023-12-31\n" +
			"Not on: 2023-01-06\nChanged: 2023-01-13T12:00:00 to 2023-01-12T14:30:00", ""},
		{"a repeated appointment, without words", "IPM.Appointment", []msgtest.Prop{
			prop(appt, 0x8223, true), prop(appt, 0x8216, weekly()),
		}, "Repeats: FREQ=WEEKLY;BYDAY=FR;UNTIL=20231231\nNot on: 2023-01-06\nChanged: 2023-01-13T12:00:00 to 2023-01-12T14:30:00", ""},
		{"a pattern cut short", "IPM.Appointment", []msgtest.Prop{
			prop(appt, 0x8208, "Room 4"), prop(appt, 0x8223, true), prop(appt, 0x8216, weekly()[:60]),
		}, "Location: Room 4", "1 calendar item's repetition"},
		{"a meeting cancelled", "IPM.Schedule.Meeting.Canceled", []msgtest.Prop{
			prop(common, 0x8516, at(2026, 12, 3, 14, 0)), prop(common, 0x8503, true), prop(common, 0x8501, int32(0x5AE980E1)),
		}, "Start: 2026-12-03T14:00:00Z\nStatus: cancelled", ""},
		{"a meeting declined, another time proposed", "IPM.Schedule.Meeting.Resp.Neg", []msgtest.Prop{
			prop(appt, 0x820D, at(2026, 12, 3, 14, 0)), prop(appt, 0x8257, true), prop(appt, 0x8250, at(2026, 12, 4, 9, 0)),
		}, "Start: 2026-12-03T14:00:00Z\nProposed start: 2026-12-04T09:00:00Z\nResponse: declined", ""},
		{"a task", "IPM.Task", []msgtest.Prop{
			prop(task, 0x8104, at(2026, 12, 1, 0, 0)), prop(task, 0x8105, at(2026, 12, 24, 0, 0)), prop(task, 0x810F, at(2026, 12, 20, 0, 0)),
			prop(task, 0x8101, int32(1)), prop(task, 0x8102, 0.07), prop(task, 0x811F, "Ann Lee"), prop(task, 0x8111, int32(90)),
			prop(common, 0x8503, true), prop(common, 0x8502, at(2026, 12, 24, 8, 0)),
		}, "Start: 2026-12-01\nDue: 2026-12-24\nCompleted: 2026-12-20\nStatus: in progress\nComplete: 7 %\nOwner: Ann Lee\nEstimated work: 90 minutes\nAlarm: 2026-12-24T08:00:00Z", ""},
		{"a task in a state with no word", "IPM.Task", []msgtest.Prop{prop(task, 0x8101, int32(9)), prop(task, 0x8126, true)},
			"Status: 9", "1 task's repetition"},
		{"a contact", "IPM.Contact", []msgtest.Prop{
			{ID: 0x3001, Value: "Dr Ann Lee"}, {ID: 0x3A16, Value: "Acme"}, {ID: 0x3A18, Value: "Research"}, {ID: 0x3A17, Value: "Director"},
			{ID: 0x3A08, Value: "+33 1 23"}, {ID: 0x3A1C, Value: "+33 6 45"}, {ID: 0x3A24, Value: "+33 1 24"},
			prop(addr, 0x8082, "EX"), prop(addr, 0x8083, "/o=Acme/cn=ann"), prop(addr, 0x8084, "ann@example.com"), prop(addr, 0x8093, "lee@example.org"),
			prop(addr, 0x801B, "12 Lazy Lane\r\nSpringfield  01234"), prop(addr, 0x8046, "Springfield"), prop(addr, 0x8047, "Lazy L"), prop(addr, 0x8049, "France"),
			{ID: 0x3A15, Value: "12 Lazy Lane\r\nSpringfield  01234"}, {ID: 0x3A26, Value: "France"}, {ID: 0x3A28, Value: "Lazy L"},
			{ID: 0x3A5D, Value: "1 Home Street"}, {ID: 0x3A59, Value: "Lyon"},
			prop(addr, 0x802B, "example.com"), {ID: 0x3A51, Value: "example.com"},
			{ID: 0x3A42, Value: at(1999, 12, 31, 15, 0)}, prop(addr, 0x80DE, at(2000, 1, 1, 0, 0)), {ID: 0x3A4D, Value: int16(1)},
			{ID: 0x3A58, Value: []string{"Bo", "Cy"}}, {ID: 0x3A19, Value: "B 12"}, prop(addr, 0x8050, "Second"),
		}, "Name: Dr Ann Lee\nOrganization: Acme, Research\nTitle: Director\nEmail: ann@example.com\nEmail: lee@example.org\n" +
			"Phone: +33 1 23 (work)\nPhone: +33 6 45 (mobile)\nPhone: +33 1 24 (work, fax)\n" +
			"Address: 12 Lazy Lane, Springfield  01234, Lazy L, France (work)\nAddress: 1 Home Street, Lyon (home)\nURL: example.com\n" +
			"Birthday: 2000-01-01\nGender: female\nOffice: B 12\nChildren: Bo, Cy\nUser field 2: Second", ""},
		{"a contact list", "IPM.DistList", []msgtest.Prop{
			prop(addr, 0x8055, [][]byte{[]byte("in an address book"), oneOff("Lee, Bo", "bo@example.com"), []byte("in an address book")}),
			prop(addr, 0x8054, [][]byte{oneOff("Lee, Ann", "ann@example.com"), {}, {}}),
		}, "Member: Lee, Ann <ann@example.com>\nMember: Lee, Bo <bo@example.com>", "1 contact list member"},
		{"a mail", "IPM.Note", []msgtest.Prop{prop(appt, 0x8208, "Room 4")}, "", ""},
		{"not a subclass", "IPM.Appointments", []msgtest.Prop{prop(appt, 0x8208, "Room 4")}, "", ""},
		{"no details", "IPM.Appointment", nil, "", ""},
	} {
		props := append([]msgtest.Prop{{ID: 0x0037, Value: "Weekly review"}, {ID: 0x001A, Value: c.class}}, c.props...)
		for form, data := range map[string][]byte{
			".msg": msgtest.Build(msgtest.Msg{Props: props}),
			"TNEF": msgtest.TNEF(msgtest.TNEFAttr(1, 0x00069003, msgtest.TNEFProps(msgtest.TNEFOf(props)...))),
		} {
			doc := extractBytes(t, data, nil)
			got := ""
			for _, b := range doc.Parts[0].Blocks {
				if b.Attrs["component"] != "" {
					got += b.Text
				}
			}
			if got != c.want {
				t.Errorf("%s, %s:\n%s\nwant\n%s", c.name, form, got, c.want)
			}
			if got := unreadContent(doc); got != c.unread {
				t.Errorf("%s, %s: unread %q, want %q", c.name, form, got, c.unread)
			}
			if doc.Metadata.Title != "Weekly review" {
				t.Errorf("%s, %s: title %q", c.name, form, doc.Metadata.Title)
			}
		}
	}
}

// A file with named properties that does not say which they are gives what
// needs no name, and says that the details are not read.
func TestOutlookItemWithoutNames(t *testing.T) {
	doc := extractBytes(t, msgtest.Build(msgtest.Msg{Props: []msgtest.Prop{
		{ID: 0x001A, Value: "IPM.Contact"}, {ID: 0x3A17, Value: "Director"}, {ID: 0x8005, Value: "ann@example.com"}}}), nil)
	if got, want := unreadContent(doc), "1 contact's details"; got != want {
		t.Errorf("unread %q, want %q", got, want)
	}
	if b := doc.Parts[0].Blocks; len(b) != 1 || b[0].Text != "Title: Director" {
		t.Errorf("blocks %+v", b)
	}
}

// A message attached to another has its named properties in the file's one
// map of names.
func TestOutlookItemAttached(t *testing.T) {
	item := &msgtest.Msg{Props: []msgtest.Prop{{ID: 0x001A, Value: "IPM.Task"}, prop(msgtest.SetTask, 0x811F, "Ann Lee")}}
	doc := extractBytes(t, msgtest.Build(msgtest.Msg{
		Props:       []msgtest.Prop{{ID: 0x001A, Value: "IPM.TaskRequest"}, prop(msgtest.SetCommon, 0x8535, "Client 4")},
		Attachments: []msgtest.Attachment{{Embedded: item}}}), nil)
	if got := doc.Parts[0].Blocks[0].Text; got != "Billing: Client 4" {
		t.Errorf("the request: %q", got)
	}
	if len(doc.Children) != 1 || len(doc.Children[0].Parts[0].Blocks) != 1 || doc.Children[0].Parts[0].Blocks[0].Text != "Owner: Ann Lee" {
		t.Errorf("the task attached: %+v", doc.Children)
	}
}

// A TNEF stream may give the message's class in its older attribute alone,
// by the name an older program had for it.
func TestTNEFClassAttribute(t *testing.T) {
	for old, want := range map[string]string{
		"IPM.Appointment\x00":                   "IPM.Appointment",
		"IPM.Microsoft Schedule.MtgCncl\x00":    "IPM.Schedule.Meeting.Canceled",
		"IPM.Microsoft Mail.Note\x00":           "IPM.Note",
		"IPM.Microsoft Schedule.MtgRespA\x00":   "IPM.Schedule.Meeting.Resp.Tent",
		"IPM.Microsoft Mail.Something else\x00": "IPM.Microsoft Mail.Something else",
	} {
		doc := extractBytes(t, msgtest.TNEF(msgtest.TNEFAttr(1, 0x00078008, []byte(old)),
			msgtest.TNEFAttr(1, 0x00069003, msgtest.TNEFProps(msgtest.TNEFOf([]msgtest.Prop{prop(msgtest.SetAppointment, 0x8208, "Room 4")})...))), nil)
		if got := doc.Metadata.Extra["message-class"]; got != want {
			t.Errorf("%q: class %q, want %q", old, got, want)
		}
		calendar := want == "IPM.Appointment" || strings.HasPrefix(want, "IPM.Schedule")
		if got := len(doc.Parts[0].Blocks) == 1; got != calendar {
			t.Errorf("%q: a paragraph of details: %v, want %v", old, got, calendar)
		}
	}
}

// Outlook names ISO-2022-JP as the Internet code page of mail in Japanese,
// and writes its 8-bit strings in the locale's code page: Shift_JIS. That
// holds for the code page of the other languages of East Asia as well.
func TestMsgStringsLocaleEastAsia(t *testing.T) {
	const s8 = msgtest.TypeString8
	for _, c := range []struct {
		cp, lcid int32
		b, want  string
	}{
		{50220, 0x0411, "\x93\xfa\x96{", "日本"},
		{50221, 0x0411, "\x1b$BF|K\\\x1b(B", "日本"}, // of seven bits: as it says
		{65001, 0x0411, "\x93\xfa\x96{", "日本"},
		{65001, 0x0412, "\xc7\xd1\xb1\xdb", "한글"},
		{65001, 0x0804, "\xd6\xd0\xce\xc4", "中文"},
		{65001, 0x0404, "\xa4\xa4\xa4\xe5", "中文"},
		{65001, 0x0411, "日本", "日本"},
	} {
		doc := extractBytes(t, msgtest.Build(msgtest.Msg{Props: []msgtest.Prop{
			{ID: 0x3FDE, Value: c.cp}, {ID: 0x3FF1, Value: c.lcid}, {ID: 0x0037, Type: s8, Value: c.b}}}), nil)
		if doc.Metadata.Title != c.want {
			t.Errorf("code page %d, locale %04x: %q, want %q", c.cp, c.lcid, doc.Metadata.Title, c.want)
		}
	}
}
