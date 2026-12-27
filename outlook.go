// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastemail

import (
	"math"
	"strconv"
	"strings"
	"time"

	gofastcore "github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-email/internal/clean"
	"github.com/go-fast-docs/go-fast-email/internal/oxocal"
)

// An Outlook item other than a mail (an appointment, a meeting request, a
// task, a contact, a contact list) is a message whose details are in
// properties of their own, most of them named properties: a property set
// and a number ([MS-OXPROPS]), which the file maps to property ids. They
// are given as a paragraph of "Label: value" lines, under the labels a
// calendar's and a contact list's have (vobject.go).

// The kinds of Outlook item with details, the values of
// Attrs["component"] on the paragraph that gives them.
const (
	itemCalendar = "calendar_item"
	itemTask     = "task"
	itemContact  = "contact"
	itemList     = "contact_list"
)

// outlookItems are the kinds by message class: a class or one of its
// subclasses. one and many name the details where they cannot be read.
var outlookItems = []struct {
	class     string
	kind      string
	one, many string
}{
	{"ipm.appointment", itemCalendar, "calendar item's time and place", "calendar items' times and places"},
	{"ipm.schedule.meeting", itemCalendar, "calendar item's time and place", "calendar items' times and places"},
	{"ipm.ole.class.{00061055-0000-0000-c000-000000000046}", itemCalendar, "calendar item's time and place", "calendar items' times and places"},
	{"ipm.task", itemTask, "task's dates and status", "tasks' dates and statuses"},
	{"ipm.taskrequest", itemTask, "task's dates and status", "tasks' dates and statuses"},
	{"ipm.contact", itemContact, "contact's details", "contacts' details"},
	{"ipm.distlist", itemList, "contact list's members", "contact lists' members"},
}

// Named properties ([MS-OXPROPS]).
var (
	// Appointments and meetings.
	lidBusyStatus      = named{set: setAppointment, lid: 0x8205}
	lidLocation        = named{set: setAppointment, lid: 0x8208}
	lidStart           = named{set: setAppointment, lid: 0x820D}
	lidEnd             = named{set: setAppointment, lid: 0x820E}
	lidAllDay          = named{set: setAppointment, lid: 0x8215}
	lidRecurrence      = named{set: setAppointment, lid: 0x8216}
	lidState           = named{set: setAppointment, lid: 0x8217}
	lidResponse        = named{set: setAppointment, lid: 0x8218}
	lidRecurring       = named{set: setAppointment, lid: 0x8223}
	lidRecurrenceText  = named{set: setAppointment, lid: 0x8232}
	lidZoneText        = named{set: setAppointment, lid: 0x8234}
	lidProposedStart   = named{set: setAppointment, lid: 0x8250}
	lidProposedEnd     = named{set: setAppointment, lid: 0x8251}
	lidCounterProposal = named{set: setAppointment, lid: 0x8257}
	lidStartZone       = named{set: setAppointment, lid: 0x825E}
	lidEndZone         = named{set: setAppointment, lid: 0x825F}
	lidWhere           = named{set: setMeeting, lid: 0x0002}

	// Common to all items.
	lidReminderDelta = named{set: setCommon, lid: 0x8501}
	lidReminderTime  = named{set: setCommon, lid: 0x8502}
	lidReminderSet   = named{set: setCommon, lid: 0x8503}
	lidCommonStart   = named{set: setCommon, lid: 0x8516}
	lidCommonEnd     = named{set: setCommon, lid: 0x8517}
	lidMileage       = named{set: setCommon, lid: 0x8534}
	lidBilling       = named{set: setCommon, lid: 0x8535}
	lidCompanies     = named{set: setCommon, lid: 0x8539}
	namKeywords      = named{set: setPublic, name: "keywords"}

	// Tasks.
	lidTaskStatus     = named{set: setTask, lid: 0x8101}
	lidTaskPercent    = named{set: setTask, lid: 0x8102}
	lidTaskStart      = named{set: setTask, lid: 0x8104}
	lidTaskDue        = named{set: setTask, lid: 0x8105}
	lidTaskCompleted  = named{set: setTask, lid: 0x810F}
	lidTaskActual     = named{set: setTask, lid: 0x8110}
	lidTaskEstimated  = named{set: setTask, lid: 0x8111}
	lidTaskRecurrence = named{set: setTask, lid: 0x8116}
	lidTaskOwner      = named{set: setTask, lid: 0x811F}
	lidTaskAssigner   = named{set: setTask, lid: 0x8121}
	lidTaskRecurring  = named{set: setTask, lid: 0x8126}

	// Contacts.
	lidHomeAddress   = named{set: setAddress, lid: 0x801A}
	lidWorkAddress   = named{set: setAddress, lid: 0x801B}
	lidOtherAddress  = named{set: setAddress, lid: 0x801C}
	lidWebPage       = named{set: setAddress, lid: 0x802B}
	lidWorkStreet    = named{set: setAddress, lid: 0x8045}
	lidWorkCity      = named{set: setAddress, lid: 0x8046}
	lidWorkState     = named{set: setAddress, lid: 0x8047}
	lidWorkPostal    = named{set: setAddress, lid: 0x8048}
	lidWorkCountry   = named{set: setAddress, lid: 0x8049}
	lidListOneOffs   = named{set: setAddress, lid: 0x8054}
	lidListMembers   = named{set: setAddress, lid: 0x8055}
	lidInstantMsg    = named{set: setAddress, lid: 0x8062}
	lidBirthdayLocal = named{set: setAddress, lid: 0x80DE}
	lidWeddingLocal  = named{set: setAddress, lid: 0x80DF}
)

// Properties of a contact that have an id of their own.
const (
	pidDepartment   = 0x3A18
	pidCompany      = 0x3A16
	pidWedding      = 0x3A41
	pidBirthday     = 0x3A42
	pidGender       = 0x3A4D
	pidPersonalPage = 0x3A50
	pidBusinessPage = 0x3A51
	pidChildren     = 0x3A58
	pidPostalAddr   = 0x3A15
)

// contactPhones are a contact's telephone numbers, with the types a
// vCard's would have.
var contactPhones = []struct {
	id    uint16
	types string
}{
	{0x3A1A, "primary"}, {0x3A08, "work"}, {0x3A1B, "work"}, {0x3A57, "company main"}, {0x3A1C, "mobile"},
	{0x3A09, "home"}, {0x3A2F, "home"}, {0x3A1F, "other"}, {0x3A2E, "assistant"}, {0x3A1E, "car"},
	{0x3A1D, "radio"}, {0x3A02, "callback"}, {0x3A21, "pager"}, {0x3A2D, "isdn"}, {0x3A2C, "telex"},
	{0x3A4B, "tty"}, {0x3A24, "work, fax"}, {0x3A25, "home, fax"}, {0x3A23, "fax"},
}

// contactMore are the further properties of a contact given as they are,
// after those a vCard has.
var contactMore = []struct {
	id    uint16
	label string
}{
	{0x3A46, "Profession"}, {0x3A19, "Office"}, {0x3A4E, "Manager"}, {0x3A30, "Assistant"}, {0x3A48, "Spouse"},
	{pidChildren, "Children"}, {0x3A43, "Hobbies"}, {0x3A47, "Referred by"}, {0x3A00, "Account"},
	{0x3A4A, "Customer ID"}, {0x3A07, "Government ID"},
}

// itemDetails gathers the lines of an item's details, and what cleaning
// did to the values in them, counted if the paragraph is given.
type itemDetails struct {
	p     *props
	lines []string
	n     clean.Counts
}

// add adds a line, its values joined by ", "; empty ones are left out.
func (d *itemDetails) add(label string, values ...string) {
	if v := filled(values); len(v) > 0 {
		d.lines = append(d.lines, label+": "+strings.Join(v, ", "))
	}
}

// line returns a string property as one line, and str a named one.
func (d *itemDetails) line(id uint16) string {
	s, n := clean.LineN(d.p.str(id))
	d.n.Add(n)
	return s
}

func (d *itemDetails) str(n named) string {
	if id := d.p.names[n]; id != 0 {
		return d.line(id)
	}
	return ""
}

// strs returns a property of several strings, each as one line.
func (d *itemDetails) strs(id uint16) []string {
	var out []string
	if id == 0 {
		return nil
	}
	for _, s := range d.p.strs(id) {
		t, n := clean.LineN(s)
		d.n.Add(n)
		out = append(out, t)
	}
	return out
}

func (d *itemDetails) int(n named) (int32, bool) { return d.p.int32(d.p.names[n]) }
func (d *itemDetails) bool(n named) bool         { return d.p.bool(d.p.names[n]) }

func (d *itemDetails) time(n named) (time.Time, bool) { return d.p.time(d.p.names[n]) }

func (d *itemDetails) bytes(n named) []byte {
	id := d.p.names[n]
	if id == 0 {
		return nil
	}
	b, _ := d.p.read(id, ptBinary)
	return b
}

// outlookDetails gives the details of an Outlook item of a kind above as a
// paragraph, after the message's headers. A message of another class has
// none. Where the item has named properties and the file does not say
// which they are, or a part of the details cannot be read, that is said
// in input.unread_content.
func (r *reader) outlookDetails(m *message, p *props, class string) {
	c := strings.ToLower(class)
	for _, it := range outlookItems {
		if c != it.class && !strings.HasPrefix(c, it.class+".") {
			continue
		}
		if p.named && !p.loadNames() {
			m.unreadItem(1, it.one, it.many)
		}
		d := &itemDetails{p: p}
		switch it.kind {
		case itemCalendar:
			d.calendar(c)
		case itemTask:
			d.task()
		case itemContact:
			d.contact()
		case itemList:
			d.list()
		}
		if len(d.lines) == 0 {
			return
		}
		text := gofastcore.ExpandLigatures(strings.Join(d.lines, "\n"))
		if r.take(m, gofastcore.BlockCost+len(text)) {
			m.cleaned.Add(d.n)
			m.part.Blocks = append(m.part.Blocks, gofastcore.Block{Kind: gofastcore.KindParagraph, Text: text,
				Attrs: map[string]string{AttrComponent: it.kind}})
		}
		return
	}
}

// unreadItem says that n details of an item are not read.
func (m *message) unreadItem(n int, one, many string) {
	m.warn(gofastcore.SeverityWarning, gofastcore.WarnInputUnreadContent,
		gofastcore.UnreadContentMessage([]gofastcore.Unread{{N: n, One: one, Many: many}}))
}

const (
	isoTime = "2006-01-02T15:04:05Z07:00"
	isoDate = "2006-01-02"
)

// when writes a time in the zone the item gives for it, with its distance
// from UTC and the zone's name; in UTC if it gives none. The start and the
// end of an item of whole days are dates: midnight in that zone.
func when(t time.Time, zone []byte, allDay bool) string {
	z, ok := oxocal.ParseZone(zone)
	if ok {
		t = t.In(time.FixedZone("", int(z.Offset(t)/time.Second)))
	}
	midnight := t.Hour() == 0 && t.Minute() == 0 && t.Second() == 0
	if allDay && midnight && ok {
		return t.Format(isoDate)
	}
	s := t.Format(isoTime)
	if name := clean.Line(z.Name); ok && name != "" && name != "UTC" {
		s += " (" + name + ")"
	}
	if allDay {
		s += " (all day)"
	}
	return s
}

func (d *itemDetails) calendar(class string) {
	allDay := d.bool(lidAllDay)
	zones := map[named][]byte{lidStartZone: d.bytes(lidStartZone), lidEndZone: d.bytes(lidEndZone)}
	if zones[lidEndZone] == nil {
		zones[lidEndZone] = zones[lidStartZone]
	}
	timed := false
	date := func(label string, zone named, props ...named) {
		for _, n := range props {
			if t, ok := d.time(n); ok {
				d.add(label, when(t, zones[zone], allDay))
				timed = true
				return
			}
		}
	}
	date("Start", lidStartZone, lidStart, lidCommonStart)
	date("End", lidEndZone, lidEnd, lidCommonEnd)
	if _, ok := oxocal.ParseZone(zones[lidStartZone]); timed && !ok {
		d.add("Time zone", d.str(lidZoneText))
	}
	if d.bool(lidCounterProposal) {
		date("Proposed start", lidStartZone, lidProposedStart)
		date("Proposed end", lidEndZone, lidProposedEnd)
	}
	d.repeats(d.bool(lidRecurring), d.str(lidRecurrenceText), d.bytes(lidRecurrence), "calendar item's repetition", "calendar items' repetitions")
	place := d.str(lidLocation)
	if place == "" {
		place = d.str(lidWhere)
	}
	d.add("Location", place)
	if v, _ := d.int(lidState); v&4 != 0 || strings.HasPrefix(class, "ipm.schedule.meeting.canceled") {
		d.add("Status", "cancelled")
	}
	response := ""
	switch {
	case strings.HasPrefix(class, "ipm.schedule.meeting.resp.pos"):
		response = "accepted"
	case strings.HasPrefix(class, "ipm.schedule.meeting.resp.tent"):
		response = "tentative"
	case strings.HasPrefix(class, "ipm.schedule.meeting.resp.neg"):
		response = "declined"
	default:
		v, _ := d.int(lidResponse)
		response = map[int32]string{2: "tentative", 3: "accepted", 4: "declined"}[v]
	}
	d.add("Response", response)
	if v, ok := d.int(lidBusyStatus); ok {
		d.add("Show as", word(v, "free", "tentative", "busy", "out of office", "working elsewhere"))
	}
	d.common()
	// 0x5AE980E1 stands for the reader's own default.
	if v, ok := d.int(lidReminderDelta); ok && d.bool(lidReminderSet) && v >= 0 && v != 0x5AE980E1 {
		d.add("Alarm", things(int(v), "minute")+" before")
	}
}

// word is the word of a number a property holds, or the number where it
// has none.
func word(v int32, words ...string) string {
	if v >= 0 && int(v) < len(words) {
		return words[v]
	}
	return strconv.Itoa(int(v))
}

// repeats gives how an item repeats: in the file's own words where it has
// them, else as the rule its recurrence pattern holds, written as a
// calendar's RRULE is; then the date it ends on, the occurrences
// cancelled, and those moved or changed.
func (d *itemDetails) repeats(recurring bool, text string, pattern []byte, one, many string) {
	if !recurring && len(pattern) == 0 {
		d.add("Repeats", text)
		return
	}
	rec, ok := oxocal.ParseRecurrence(pattern)
	switch {
	case text != "":
		d.add("Repeats", text)
	case ok:
		d.add("Repeats", rec.Rule)
	}
	if !ok {
		d.p.m.unreadItem(1, one, many)
		return
	}
	if text != "" && !rec.Until.IsZero() {
		d.add("Repeats until", rec.Until.Format(isoDate))
	}
	var gone, changed []string
	for _, t := range rec.Cancelled {
		gone = append(gone, t.Format(isoDate))
	}
	const local = "2006-01-02T15:04:05"
	for _, c := range rec.Changed {
		s := c.Original.Format(local)
		if !c.Start.Equal(c.Original) {
			s += " to " + c.Start.Format(local)
		}
		changed = append(changed, s)
	}
	d.add("Not on", gone...)
	d.add("Changed", changed...)
}

// common gives what appointments, tasks and contacts share.
func (d *itemDetails) common() {
	d.add("Categories", d.strs(d.p.names[namKeywords])...)
	d.add("Companies", d.strs(d.p.names[lidCompanies])...)
	d.add("Billing", d.str(lidBilling))
	d.add("Mileage", d.str(lidMileage))
}

// day writes a date a file holds as midnight UTC, or as written where it
// has a time of the day.
func day(t time.Time) string {
	if t.Equal(t.Truncate(24 * time.Hour)) {
		return t.Format(isoDate)
	}
	return t.Format(isoTime)
}

func (d *itemDetails) task() {
	date := func(label string, n named) {
		if t, ok := d.time(n); ok {
			d.add(label, day(t))
		}
	}
	date("Start", lidTaskStart)
	date("Due", lidTaskDue)
	date("Completed", lidTaskCompleted)
	d.repeats(d.bool(lidTaskRecurring), "", d.bytes(lidTaskRecurrence), "task's repetition", "tasks' repetitions")
	if v, ok := d.int(lidTaskStatus); ok {
		d.add("Status", word(v, "not started", "in progress", "completed", "waiting on someone else", "deferred"))
	}
	if v, ok := d.p.double(d.p.names[lidTaskPercent]); ok && v >= 0 && v <= 1 {
		d.add("Complete", strconv.FormatFloat(math.Round(v*1e6)/1e4, 'f', -1, 64)+" %")
	}
	d.add("Owner", d.str(lidTaskOwner))
	d.add("Assigned by", d.str(lidTaskAssigner))
	work := func(label string, n named) {
		if v, _ := d.int(n); v > 0 {
			d.add(label, things(int(v), "minute"))
		}
	}
	work("Estimated work", lidTaskEstimated)
	work("Actual work", lidTaskActual)
	d.common()
	if t, ok := d.time(lidReminderTime); ok && d.bool(lidReminderSet) {
		d.add("Alarm", t.Format(isoTime))
	}
}

func (d *itemDetails) contact() {
	if name := d.line(pidDisplayName); name != clean.Line(d.p.str(pidSubject)) {
		d.add("Name", name)
	}
	d.add("Organization", d.line(pidCompany), d.line(pidDepartment))
	d.add("Title", d.line(0x3A17))
	d.add("Nickname", d.line(0x3A4F))
	for _, at := range []uint32{0x8080, 0x8090, 0x80A0} {
		// The address; of one within an Exchange organisation, whose
		// address is its directory's, the name it was entered by where
		// that is an Internet address.
		addr := d.str(named{set: setAddress, lid: at + 3})
		if entered := d.str(named{set: setAddress, lid: at + 4}); addr == "" || !strings.Contains(addr, "@") && strings.Contains(entered, "@") {
			addr = entered
		}
		d.add("Email", addr)
	}
	for _, ph := range contactPhones {
		if v := d.line(ph.id); v != "" {
			d.add("Phone", v+" ("+ph.types+")")
		}
	}
	d.addresses()
	page := d.str(lidWebPage)
	work := d.line(pidBusinessPage)
	if page != work {
		d.add("URL", page)
	}
	d.add("URL", work)
	d.add("URL", d.line(pidPersonalPage))
	date := func(label string, local named, id uint16) {
		t, ok := d.time(local)
		if !ok {
			if t, ok = d.p.time(id); !ok {
				return
			}
		}
		d.add(label, day(t))
	}
	date("Birthday", lidBirthdayLocal, pidBirthday)
	date("Anniversary", lidWeddingLocal, pidWedding)
	if v, ok := d.p.fixed[pidGender<<16|ptInt16]; ok {
		switch uint16(v) {
		case 1:
			d.add("Gender", "female")
		case 2:
			d.add("Gender", "male")
		}
	}
	d.add("IMPP", d.str(lidInstantMsg))
	for _, x := range contactMore {
		if x.id == pidChildren {
			d.add(x.label, d.strs(x.id)...)
			continue
		}
		d.add(x.label, d.line(x.id))
	}
	for i := range uint32(4) {
		d.add("User field "+strconv.Itoa(int(i)+1), d.str(named{set: setAddress, lid: 0x804F + i}))
	}
	d.common()
}

// addresses gives a contact's postal addresses: each as the file has it
// written out, its lines joined by ", ", then the parts it holds beside it
// (street, city, state, postal code, country) that are not in it. The
// mailing address is one of the others, and given only where it is not.
func (d *itemDetails) addresses() {
	write := func(whole string, parts ...string) string {
		list := filled(strings.FieldsFunc(whole, func(c rune) bool { return c == '\r' || c == '\n' }))
		for i, s := range list {
			t, n := clean.LineN(s)
			d.n.Add(n)
			list[i] = t
		}
		text := strings.Join(filled(list), ", ")
		for _, s := range parts {
			if s != "" && !hasWords(text, s) {
				if text != "" {
					text += ", "
				}
				text += s
			}
		}
		return text
	}
	raw := func(n named) string {
		if id := d.p.names[n]; id != 0 {
			return d.p.str(id)
		}
		return ""
	}
	work := write(raw(lidWorkAddress), d.str(lidWorkStreet), d.str(lidWorkCity), d.str(lidWorkState), d.str(lidWorkPostal), d.str(lidWorkCountry))
	home := write(raw(lidHomeAddress), d.line(0x3A5D), d.line(0x3A59), d.line(0x3A5C), d.line(0x3A5B), d.line(0x3A5A))
	other := write(raw(lidOtherAddress), d.line(0x3A63), d.line(0x3A5F), d.line(0x3A62), d.line(0x3A61), d.line(0x3A60))
	mail := write(d.p.str(pidPostalAddr), d.line(0x3A29), d.line(0x3A27), d.line(0x3A28), d.line(0x3A2A), d.line(0x3A26))
	for _, a := range []struct{ text, kind string }{{work, "work"}, {home, "home"}, {other, "other"}} {
		if a.text != "" {
			d.add("Address", a.text+" ("+a.kind+")")
		}
	}
	if mail != work && mail != home && mail != other {
		d.add("Address", mail)
	}
}

// hasWords reports whether text holds s as whole words.
func hasWords(text, s string) bool {
	for from := 0; ; {
		i := strings.Index(text[from:], s)
		if i < 0 {
			return false
		}
		i += from
		if !wordAt(text[:i], true) && !wordAt(text[i+len(s):], false) {
			return true
		}
		from = i + len(s)
	}
}

// list gives the members of a contact list: the name and address the list
// keeps of each. A member it only points to, in an address book the file
// does not hold, is counted as unread.
func (d *itemDetails) list() {
	members := d.p.binaries(d.p.names[lidListMembers])
	kept := d.p.binaries(d.p.names[lidListOneOffs])
	var out []string
	unread := 0
	for i := range max(len(members), len(kept)) {
		var s string
		var n clean.Counts
		for _, list := range [][][]byte{kept, members} {
			if s == "" && i < len(list) {
				if name, addr, ok := d.p.oneOff(list[i]); ok {
					s, n = address(name, addr)
				}
			}
		}
		if s == "" {
			unread++
			continue
		}
		d.n.Add(n)
		out = append(out, s)
	}
	for _, s := range out { // a line each: a name may have commas
		d.add("Member", s)
	}
	d.common()
	if unread > 0 {
		d.p.m.unreadItem(unread, "contact list member", "contact list members")
	}
}
