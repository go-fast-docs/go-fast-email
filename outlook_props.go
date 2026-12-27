// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastemail

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
	"strings"
	"unicode"
	"unicode/utf8"

	gofastcore "github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-core/rfc822"
)

// propSet is a set of named properties ([MS-OXPROPS] 1.3.2).
type propSet byte

const (
	setAppointment propSet = iota + 1
	setTask
	setAddress
	setCommon
	setMeeting
	setPublic
)

// The sets' GUIDs, as stored.
var propSets = map[string]propSet{
	"\x02\x20\x06\x00\x00\x00\x00\x00\xC0\x00\x00\x00\x00\x00\x00\x46": setAppointment,
	"\x03\x20\x06\x00\x00\x00\x00\x00\xC0\x00\x00\x00\x00\x00\x00\x46": setTask,
	"\x04\x20\x06\x00\x00\x00\x00\x00\xC0\x00\x00\x00\x00\x00\x00\x46": setAddress,
	"\x08\x20\x06\x00\x00\x00\x00\x00\xC0\x00\x00\x00\x00\x00\x00\x46": setCommon,
	"\x90\xDA\xD8\x6E\x0B\x45\x1B\x10\x98\xDA\x00\xAA\x00\x3F\x13\x05": setMeeting,
	"\x29\x03\x02\x00\x00\x00\x00\x00\xC0\x00\x00\x00\x00\x00\x00\x46": setPublic,
}

// named is the name of a named property: its set, and its number or its
// name in lower case.
type named struct {
	set  propSet
	lid  uint32
	name string
}

// maxValues bounds the values read of one property of several values.
const maxValues = 10_000

// loadNames reads which named property each id from 0x8000 is, for the
// sets above. A compound file holds that once, for the message and those
// attached to it ("__nameid_version1.0", [MS-OXMSG] 2.2.3): a stream of
// GUIDs, one of names, and one of an entry of eight bytes a property, in
// the order of the ids. A TNEF stream gives each property its name
// (tnefProps). It reports whether the names could be read.
func (p *props) loadNames() bool {
	if p.f == nil {
		return true
	}
	q := &props{f: p.f, prefix: []string{"__nameid_version1.0"}, limit: p.limit, m: p.m, r: p.r, serial: p.serial}
	entries, ok := q.read(0x0003, ptBinary)
	if !ok || len(entries) < 8 {
		return false
	}
	guids, _ := q.read(0x0002, ptBinary)
	text, _ := q.read(0x0004, ptBinary)
	p.names = map[named]uint16{}
	le := binary.LittleEndian
	for ; len(entries) >= 8; entries = entries[8:] {
		v, kind, index := le.Uint32(entries), le.Uint16(entries[4:]), le.Uint16(entries[6:])
		if index >= 0x8000 {
			continue
		}
		var n named
		switch g := int(kind >> 1); {
		case g == 2:
			n.set = setPublic
		case g >= 3 && (g-3)*16+16 <= len(guids):
			n.set = propSets[string(guids[(g-3)*16:(g-3)*16+16])]
		}
		if n.set == 0 {
			continue
		}
		n.lid = v
		if kind&1 != 0 {
			// The place of a name: its length in bytes, then UTF-16.
			if uint64(v)+4 > uint64(len(text)) {
				continue
			}
			size := uint64(le.Uint32(text[v:]))
			if size > maxPropName || uint64(v)+4+size > uint64(len(text)) {
				continue
			}
			s, _ := rfc822.DecodeUTF16(text[uint64(v)+4:uint64(v)+4+size], true)
			n.lid, n.name = 0, strings.ToLower(s)
		}
		if _, ok := p.names[n]; !ok {
			p.names[n] = 0x8000 + index
		}
	}
	return true
}

// maxPropName bounds the name of a named property, in bytes: the names
// looked for are short, and Outlook writes none longer.
const maxPropName = 1024

// double returns a floating-point property.
func (p *props) double(id uint16) (float64, bool) {
	v, ok := p.fixed[uint32(id)<<16|ptDouble]
	return math.Float64frombits(v), ok
}

// multi returns the values of a property of several strings or binary
// values. In a compound file each is a stream of its own, and one more
// holds their lengths ([MS-OXMSG] 2.1.4).
func (p *props) multi(id, typ uint16) [][]byte {
	tag := uint32(id)<<16 | uint32(typ|ptMulti)
	if p.f == nil {
		return p.lists[tag]
	}
	lengths, ok := p.open(substg(id, typ|ptMulti))
	if !ok {
		return nil
	}
	n := lengths.Size() / 4
	if typ == ptBinary {
		n /= 2
	}
	if n > maxValues {
		p.m.warn(gofastcore.SeverityError, gofastcore.WarnLimitExceeded, fmt.Sprintf("a property has more than %d values; the rest are not read", maxValues))
		n = maxValues
	}
	var out [][]byte
	for i := range uint32(n) {
		b, _ := p.stream(fmt.Sprintf("%s-%08x", substg(id, typ|ptMulti), i), id, typ|ptMulti)
		if p.m.undecode {
			break
		}
		out = append(out, b)
	}
	return out
}

// strs returns a property of several strings, or of one.
func (p *props) strs(id uint16) []string {
	var out []string
	if list := p.multi(id, ptUnicode); list != nil {
		for _, b := range list {
			out = append(out, p.text(b, ptUnicode))
		}
		return out
	}
	if list := p.multi(id, ptString8); list != nil {
		for _, b := range list {
			out = append(out, p.text(b, ptString8))
		}
		return out
	}
	if s := p.str(id); s != "" {
		return []string{s}
	}
	return nil
}

// text is the text of a string's bytes.
func (p *props) text(b []byte, typ uint16) string {
	s, _ := p.decode(b, typ)
	return s
}

// binaries returns a property of several binary values.
func (p *props) binaries(id uint16) [][]byte {
	if id == 0 {
		return nil
	}
	return p.multi(id, ptBinary)
}

// oneOffID marks an entry id that holds the name and address themselves
// ([MS-OXCDATA] 2.2.5.1).
const oneOffID = "\x81\x2B\x1F\xA4\xBE\xA3\x10\x19\x9D\x6E\x00\xDD\x01\x0F\x54\x02"

// oneOff reads the name and the address of a one-off entry id: flags, the
// id above, a version, flags, then the name, the kind of address and the
// address, each ended by NUL.
func (p *props) oneOff(b []byte) (name, addr string, ok bool) {
	if len(b) < 24 || string(b[4:20]) != oneOffID {
		return "", "", false
	}
	wide := binary.LittleEndian.Uint16(b[22:])&0x8000 != 0
	typ := uint16(ptString8)
	if wide {
		typ = ptUnicode
	}
	b = b[24:]
	var parts [3]string
	for i := range parts {
		var s []byte
		if s, b, ok = cutNUL(b, wide); !ok && i < 2 {
			return "", "", false
		}
		parts[i] = p.text(s, typ)
	}
	return parts[0], parts[2], parts[0] != "" || parts[2] != ""
}

// cutNUL cuts b after its first NUL, of two bytes where wide.
func cutNUL(b []byte, wide bool) (s, rest []byte, ok bool) {
	if !wide {
		return bytes.Cut(b, []byte{0})
	}
	for i := 0; i+1 < len(b); i += 2 {
		if b[i] == 0 && b[i+1] == 0 {
			return b[:i], b[i+2:], true
		}
	}
	return b, nil, false
}

// wordAt reports whether a letter or digit stands at the end of s, or at
// its beginning.
func wordAt(s string, end bool) bool {
	c, _ := utf8.DecodeRuneInString(s)
	if end {
		c, _ = utf8.DecodeLastRuneInString(s)
	}
	return s != "" && (unicode.IsLetter(c) || unicode.IsDigit(c))
}

// ascii reports whether b has no byte past ASCII.
func ascii(b []byte) bool {
	for _, c := range b {
		if c >= 0x80 {
			return false
		}
	}
	return true
}
