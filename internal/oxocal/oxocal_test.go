// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package oxocal

import (
	"encoding/binary"
	"testing"
	"time"
)

func day(y int, m time.Month, d int) uint32 {
	return uint32((time.Date(y, m, d, 0, 0, 0, 0, time.UTC).Unix() + 11644473600) / 60)
}

// recurrence is a pattern without changed occurrences, from 1 January 2026.
func recurrence(freq, kind, calendar uint16, period, sliding uint32, specific []uint32, end, count, last uint32, deleted ...uint32) []byte {
	le := binary.LittleEndian
	var b []byte
	for _, v := range []uint16{0x3004, 0x3004, freq, kind, calendar} {
		b = le.AppendUint16(b, v)
	}
	all := append([]uint32{0, period, sliding}, specific...)
	all = append(all, end, count, 0, uint32(len(deleted)))
	all = append(append(all, deleted...), 0, day(2026, 1, 1), last)
	for _, v := range all {
		b = le.AppendUint32(b, v)
	}
	return b
}

func TestParseRecurrence(t *testing.T) {
	const never = 0x2023
	last := day(2026, 12, 31)
	for _, c := range []struct {
		b    []byte
		want string // "" for one that is not read
	}{
		{recurrence(0x200A, 0, 0, 1440, 0, nil, never, 10, last), "FREQ=DAILY"},
		{recurrence(0x200A, 0, 0, 4320, 0, nil, 0x2022, 7, last), "FREQ=DAILY;INTERVAL=3;COUNT=7"},
		{recurrence(0x200A, 1, 0, 1, 0, []uint32{0x3E}, never, 10, last), "FREQ=WEEKLY;BYDAY=MO,TU,WE,TH,FR"},
		{recurrence(0x200B, 1, 0, 2, 0, []uint32{0x41}, 0x2021, 9, last), "FREQ=WEEKLY;BYDAY=SA,SU;INTERVAL=2;UNTIL=20261231"},
		{recurrence(0x200C, 2, 0, 1, 0, []uint32{12}, never, 10, last), "FREQ=MONTHLY;BYMONTHDAY=12"},
		{recurrence(0x200C, 2, 0, 1, 0, []uint32{30}, never, 10, last), "FREQ=MONTHLY;BYMONTHDAY=28,29,30;BYSETPOS=-1"},
		{recurrence(0x200D, 2, 0, 12, 0, []uint32{25}, 0xFFFFFFFF, 10, last), "FREQ=MONTHLY;BYMONTHDAY=25;INTERVAL=12"},
		{recurrence(0x200C, 3, 0, 1, 0, []uint32{4, 2}, never, 10, last), "FREQ=MONTHLY;BYDAY=TU;BYSETPOS=2"},
		{recurrence(0x200C, 3, 0, 1, 0, []uint32{0x20, 5}, never, 10, last), "FREQ=MONTHLY;BYDAY=FR;BYSETPOS=-1"},
		{recurrence(0x200C, 4, 0, 1, 0, []uint32{31}, never, 10, last), "FREQ=MONTHLY;BYMONTHDAY=-1"},

		{nil, ""},
		{recurrence(0x200A, 0, 0, 1440, 1, nil, never, 10, last), ""},         // from the day it is done
		{recurrence(0x200A, 0, 0, 90, 0, nil, never, 10, last), ""},           // not of whole days
		{recurrence(0x200A, 0, 0, 0, 0, nil, never, 10, last), ""},            // no period
		{recurrence(0x200B, 1, 0, 1, 0, []uint32{0}, never, 10, last), ""},    // no day
		{recurrence(0x200C, 2, 0, 1, 0, []uint32{40}, never, 10, last), ""},   // no such day
		{recurrence(0x200C, 3, 0, 1, 0, []uint32{4, 9}, never, 10, last), ""}, // no such week
		{recurrence(0x200C, 0xA, 6, 1, 0, []uint32{12}, never, 10, last), ""}, // the Hijri calendar
		{recurrence(0x200A, 0, 0, 1440, 0, nil, 7, 10, last), ""},             // no such end
		{recurrence(0x200A, 0, 0, 1440, 0, nil, never, 10, last)[:40], ""},    // cut short
	} {
		r, ok := ParseRecurrence(c.b)
		if r.Rule != c.want || ok != (c.want != "") {
			t.Errorf("%q, %v; want %q", r.Rule, ok, c.want)
		}
	}
	r, _ := ParseRecurrence(recurrence(0x200A, 0, 0, 1440, 0, nil, 0x2022, 9, last, day(2026, 1, 5)))
	if len(r.Cancelled) != 1 || r.Cancelled[0].Format("2006-01-02") != "2026-01-05" || r.Until.Format("2006-01-02") != "2026-12-31" {
		t.Errorf("cancelled %v, until %v", r.Cancelled, r.Until)
	}
}

func TestZoneOffset(t *testing.T) {
	eastern := Zone{standard: -5 * time.Hour, daylight: -4 * time.Hour,
		toStandard: change{0, 11, 0, 1, 2, 0, 0}, toDay: change{0, 3, 0, 2, 2, 0, 0}}
	paris := Zone{standard: time.Hour, daylight: 2 * time.Hour,
		toStandard: change{0, 10, 0, 5, 3, 0, 0}, toDay: change{0, 3, 0, 5, 2, 0, 0}}
	sydney := Zone{standard: 10 * time.Hour, daylight: 11 * time.Hour,
		toStandard: change{0, 4, 0, 1, 3, 0, 0}, toDay: change{0, 10, 0, 1, 2, 0, 0}}
	once := Zone{standard: time.Hour, daylight: 2 * time.Hour,
		toStandard: change{2026, 10, 0, 25, 3, 0, 0}, toDay: change{2026, 3, 0, 29, 2, 0, 0}}
	for _, c := range []struct {
		name string
		z    Zone
		at   string
		want time.Duration
	}{
		{"New York before the change", eastern, "2026-03-08T06:59:59Z", -5 * time.Hour},
		{"New York after it", eastern, "2026-03-08T07:00:00Z", -4 * time.Hour},
		{"New York before the change back", eastern, "2026-11-01T05:59:59Z", -4 * time.Hour},
		{"New York after it", eastern, "2026-11-01T06:00:00Z", -5 * time.Hour},
		{"Paris before the change", paris, "2026-03-29T00:59:59Z", time.Hour},
		{"Paris after it", paris, "2026-03-29T01:00:00Z", 2 * time.Hour},
		{"Paris before the change back", paris, "2026-10-25T00:59:59Z", 2 * time.Hour},
		{"Paris after it", paris, "2026-10-25T01:00:00Z", time.Hour},
		{"Sydney in January", sydney, "2026-01-10T00:00:00Z", 11 * time.Hour},
		{"Sydney in July", sydney, "2026-07-10T00:00:00Z", 10 * time.Hour},
		{"Sydney in December", sydney, "2026-12-10T00:00:00Z", 11 * time.Hour},
		{"Sydney on New Year's Day, in the year before by UTC", sydney, "2025-12-31T20:00:00Z", 11 * time.Hour},
		{"dates of one year", once, "2026-07-01T00:00:00Z", 2 * time.Hour},
		{"dates of another year", once, "2027-07-01T00:00:00Z", time.Hour},
		{"no changes", Zone{standard: 9 * time.Hour, daylight: 10 * time.Hour}, "2026-07-01T00:00:00Z", 9 * time.Hour},
	} {
		at, err := time.Parse(time.RFC3339, c.at)
		if err != nil {
			t.Fatal(err)
		}
		if got := c.z.Offset(at); got != c.want {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
}

// The changes agree with the time zones Go has, for forty years.
func TestZoneOffsetAgainstGo(t *testing.T) {
	paris, err := time.LoadLocation("Europe/Paris")
	if err != nil {
		t.Skip("no time zone data")
	}
	z := Zone{standard: time.Hour, daylight: 2 * time.Hour,
		toStandard: change{0, 10, 0, 5, 3, 0, 0}, toDay: change{0, 3, 0, 5, 2, 0, 0}}
	for at := time.Date(1997, 1, 1, 0, 0, 0, 0, time.UTC); at.Year() < 2037; at = at.Add(7 * time.Hour) {
		_, want := at.In(paris).Zone()
		if got := z.Offset(at); got != time.Duration(want)*time.Second {
			t.Fatalf("%v: %v, want %d s", at, got, want)
		}
	}
}

func FuzzParse(f *testing.F) {
	f.Add(recurrence(0x200B, 1, 0, 2, 0, []uint32{0x41}, 0x2021, 9, day(2026, 12, 31), day(2026, 1, 5)))
	f.Add([]byte{2, 1, 0, 0, 2, 0, 1, 0, 'A', 0, 1, 0, 2, 1})
	f.Fuzz(func(t *testing.T, b []byte) {
		if r, ok := ParseRecurrence(b); ok == (r.Rule == "") {
			t.Fatalf("%v with the rule %q", ok, r.Rule)
		}
		if z, ok := ParseZone(b); ok {
			for _, at := range []int64{0, 1e9, -1e10, 1e11} {
				if d := z.Offset(time.Unix(at, 0)); d <= -24*time.Hour || d >= 24*time.Hour {
					t.Fatalf("offset %v", d)
				}
			}
		}
	})
}
