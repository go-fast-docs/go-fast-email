// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

// Package oxocal reads two structures of Outlook's calendar items
// ([MS-OXOCAL]): the definition of a time zone and the pattern by which an
// item repeats. It trusts nothing it reads: what does not hold together is
// not given.
package oxocal

import (
	"encoding/binary"
	"fmt"
	"strings"
	"time"
	"unicode/utf16"
)

var le = binary.LittleEndian

// Zone is a time zone, by the rule in force for the item.
type Zone struct {
	Name               string // the key Windows has it under: "Eastern Standard Time"
	standard, daylight time.Duration
	toStandard, toDay  change
}

// change is when a zone's clocks change: a day of the week in a month, its
// nth (5, the last), at a time of the day by the clock until then; or, with
// a year, the day of the month.
type change struct {
	year, month, weekday, day, hour, minute, second int
}

// ParseZone reads a time zone definition ([MS-OXOCAL] 2.2.1.41): a header,
// the zone's name, and its rules, of which one is marked as the item's.
// Without a mark the last is taken, that of the latest year.
func ParseZone(b []byte) (Zone, bool) {
	var z Zone
	if len(b) < 8 || b[0] != 2 {
		return z, false
	}
	n := int(le.Uint16(b[6:]))
	at := 8 + 2*n
	if len(b) < at+2 {
		return z, false
	}
	name := make([]uint16, n)
	for i := range name {
		name[i] = le.Uint16(b[8+2*i:])
	}
	z.Name = strings.TrimRight(string(utf16.Decode(name)), "\x00")
	rules := int(le.Uint16(b[at:]))
	b = b[at+2:]
	const size, effective = 66, 2
	found := false
	for ; rules > 0 && len(b) >= size; rules, b = rules-1, b[size:] {
		minutes := func(at int) time.Duration { return -time.Duration(int32(le.Uint32(b[at:]))) * time.Minute }
		z.standard = minutes(22) + minutes(26)
		z.daylight = minutes(22) + minutes(30)
		z.toStandard, z.toDay = parseChange(b[34:]), parseChange(b[50:])
		found = true
		if le.Uint16(b[4:])&effective != 0 {
			break
		}
	}
	const most = 24 * time.Hour
	ok := found && z.standard.Abs() < most && z.daylight.Abs() < most
	return z, ok
}

func parseChange(b []byte) change {
	v := func(i int) int { return int(le.Uint16(b[2*i:])) }
	return change{v(0), v(1), v(2), v(3), v(4), v(5), v(6)}
}

// at is the time of the change in a year, by the clock until then, as if
// that clock were UTC; false where there is none.
func (c change) at(year int) (time.Time, bool) {
	if c.month < 1 || c.month > 12 || c.day < 1 || c.day > 31 || c.weekday > 6 || c.year != 0 && c.year != year {
		return time.Time{}, false
	}
	day := c.day
	if c.year == 0 {
		first := time.Date(year, time.Month(c.month), 1, 0, 0, 0, 0, time.UTC)
		day = 1 + (c.weekday-int(first.Weekday())+7)%7 + 7*(min(c.day, 5)-1)
		for last := first.AddDate(0, 1, -1).Day(); day > last; {
			day -= 7
		}
	}
	return time.Date(year, time.Month(c.month), day, c.hour, c.minute, c.second, 0, time.UTC), true
}

// Offset is the zone's distance from UTC at a time.
func (z Zone) Offset(t time.Time) time.Duration {
	year := t.UTC().Add(z.standard).Year()
	day, ok1 := z.toDay.at(year)
	std, ok2 := z.toStandard.at(year)
	if !ok1 || !ok2 {
		return z.standard
	}
	day, std = day.Add(-z.standard), std.Add(-z.daylight)
	after, before := !t.Before(day), t.Before(std)
	if day.Before(std) && after && before || std.Before(day) && (after || before) {
		return z.daylight
	}
	return z.standard
}

// Recurrence is how an item repeats. Its times are those of the item's own
// time zone, given as if it were UTC.
type Recurrence struct {
	Rule      string    // as a calendar's RRULE is written: "FREQ=WEEKLY;BYDAY=MO,TH"
	Until     time.Time // the last day; zero if it does not end
	Cancelled []time.Time
	Changed   []Change
}

// Change is an occurrence moved, or changed otherwise.
type Change struct{ Original, Start time.Time }

// maxDates bounds the cancelled and changed occurrences read.
const maxDates = 10_000

// ParseRecurrence reads a recurrence pattern ([MS-OXOCAL] 2.2.1.44.1), and
// after it, for an appointment, the occurrences changed (2.2.1.44.5). It
// gives none for a pattern of another calendar than the Gregorian, for a
// task repeated some time after it was done, or where the structure does
// not hold together.
func ParseRecurrence(b []byte) (Recurrence, bool) {
	var r Recurrence
	none := func() (Recurrence, bool) { return Recurrence{}, false }
	p := pattern{b: b}
	p.u16() // versions of the reader and the writer
	p.u16()
	freq, kind, calendar := p.u16(), p.u16(), p.u16()
	p.u32() // where the first occurrence falls in the period
	period, sliding := p.u32(), p.u32()
	if calendar > 1 || sliding != 0 || period == 0 {
		return none()
	}
	const daily, weekly, monthly, yearly = 0x200A, 0x200B, 0x200C, 0x200D
	rule := ""
	switch {
	case freq == daily && kind == 0:
		if period%1440 != 0 {
			return none()
		}
		period /= 1440
		rule = "FREQ=DAILY"
	case (freq == daily || freq == weekly) && kind == 1:
		rule = "FREQ=WEEKLY;BYDAY=" + days(p.u32())
	case (freq == monthly || freq == yearly) && kind == 2:
		day := p.u32()
		if day < 1 || day > 31 {
			return none()
		}
		rule = fmt.Sprintf("FREQ=MONTHLY;BYMONTHDAY=%d", day)
		if day > 28 {
			// In a month without that day, its last.
			rule = "FREQ=MONTHLY;BYMONTHDAY=28"
			for d := uint32(29); d <= day; d++ {
				rule += fmt.Sprintf(",%d", d)
			}
			rule += ";BYSETPOS=-1"
		}
	case (freq == monthly || freq == yearly) && kind == 3:
		mask, nth := p.u32(), p.u32()
		if nth < 1 || nth > 5 {
			return none()
		}
		pos := int(nth)
		if nth == 5 {
			pos = -1
		}
		rule = fmt.Sprintf("FREQ=MONTHLY;BYDAY=%s;BYSETPOS=%d", days(mask), pos)
	case (freq == monthly || freq == yearly) && kind == 4:
		p.u32()
		rule = "FREQ=MONTHLY;BYMONTHDAY=-1"
	default:
		return none()
	}
	if strings.Contains(rule, "BYDAY=;") || strings.HasSuffix(rule, "BYDAY=") {
		return none()
	}
	if period > 1 {
		rule += fmt.Sprintf(";INTERVAL=%d", period)
	}
	const endDate, endCount, endNever, endNeverToo = 0x2021, 0x2022, 0x2023, 0xFFFFFFFF
	end, count := p.u32(), p.u32()
	p.u32() // the first day of the week
	deleted := p.dates()
	moved := p.dates()
	p.u32() // the first day
	last := p.minutes()
	if p.short {
		return none()
	}
	switch end {
	case endDate:
		r.Until = last
		rule += ";UNTIL=" + last.Format("20060102")
	case endCount:
		r.Until = last
		rule += fmt.Sprintf(";COUNT=%d", count)
	case endNever, endNeverToo:
	default:
		return none()
	}
	r.Rule = rule

	// The days of the occurrences that are not as the pattern has them:
	// those changed are among them, and the rest are cancelled.
	changed := map[time.Time]bool{}
	if len(moved) > 0 {
		p.skip(16) // versions, and the times the item starts and ends
		n := int(p.u16())
		for range min(n, len(moved)) {
			c := Change{Start: p.minutes()}
			p.u32() // its end
			c.Original = p.minutes()
			p.override()
			if p.short {
				return none()
			}
			r.Changed = append(r.Changed, c)
			changed[c.Original.Truncate(24*time.Hour)] = true
		}
		if n != len(moved) {
			return none()
		}
	}
	for _, d := range deleted {
		if !changed[d.Truncate(24*time.Hour)] {
			r.Cancelled = append(r.Cancelled, d)
		}
	}
	return r, true
}

// days writes the days of the week of a mask, Sunday first in it, as an
// RRULE does, from Monday.
func days(mask uint32) string {
	var out []string
	for i, d := range []string{"MO", "TU", "WE", "TH", "FR", "SA", "SU"} {
		if mask&(1<<((i+1)%7)) != 0 {
			out = append(out, d)
		}
	}
	return strings.Join(out, ",")
}

// pattern reads the fields of a recurrence pattern in order; short is set
// once one is not there.
type pattern struct {
	b     []byte
	short bool
}

func (p *pattern) skip(n int) []byte {
	if n > len(p.b) {
		p.short, p.b = true, nil
		return make([]byte, 4)
	}
	v := p.b[:n]
	p.b = p.b[n:]
	return v
}

func (p *pattern) u16() uint32 { return uint32(le.Uint16(p.skip(2))) }
func (p *pattern) u32() uint32 { return le.Uint32(p.skip(4)) }

// minutes reads a time: minutes since 1601.
func (p *pattern) minutes() time.Time {
	const to1970 = 11644473600 // seconds: more minutes than a Duration holds
	return time.Unix(int64(p.u32())*60-to1970, 0).UTC()
}

// dates reads a count and that many times.
func (p *pattern) dates() []time.Time {
	n := p.u32()
	if n > maxDates || int(n)*4 > len(p.b) {
		p.short = true
		return nil
	}
	out := make([]time.Time, n)
	for i := range out {
		out[i] = p.minutes()
	}
	return out
}

// override skips what a changed occurrence has of its own: flags, then for
// each its value, in this order.
func (p *pattern) override() {
	flags := p.u16()
	for bit := uint32(1); bit <= 0x100; bit <<= 1 {
		if flags&bit == 0 {
			continue
		}
		if bit == 0x01 || bit == 0x10 { // its subject; its place
			p.u16() // the length and one more
			p.skip(int(p.u16()))
			continue
		}
		p.u32()
	}
}
