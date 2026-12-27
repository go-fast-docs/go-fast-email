// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package msgtest

import (
	"encoding/binary"
	"fmt"
	"math"
	"time"
	"unicode/utf16"
)

// Property types (MS-OXCDATA 2.11.1).
const (
	TypeInt32   = 0x0003
	TypeBool    = 0x000B
	TypeObject  = 0x000D
	TypeString8 = 0x001E
	TypeUnicode = 0x001F
	TypeTime    = 0x0040
	TypeBinary  = 0x0102
)

// Prop is one property. Value is a string (written as PT_UNICODE unless
// Type says PT_STRING8), []byte, int16, int32, float64, bool, time.Time,
// or several values: []string or [][]byte.
type Prop struct {
	ID    uint16
	Type  uint16 // zero: from the value
	Value any
	// Set, for a named property, is its property set, a GUID of 16 bytes
	// as stored; it is known in the set by its number LID, or by Name. ID
	// is not used: the builder gives it one.
	Set  string
	LID  uint32
	Name string
}

// Property sets ([MS-OXPROPS] 1.3.2).
const (
	SetAppointment = "\x02\x20\x06\x00\x00\x00\x00\x00\xC0\x00\x00\x00\x00\x00\x00\x46"
	SetTask        = "\x03\x20\x06\x00\x00\x00\x00\x00\xC0\x00\x00\x00\x00\x00\x00\x46"
	SetAddress     = "\x04\x20\x06\x00\x00\x00\x00\x00\xC0\x00\x00\x00\x00\x00\x00\x46"
	SetCommon      = "\x08\x20\x06\x00\x00\x00\x00\x00\xC0\x00\x00\x00\x00\x00\x00\x46"
	SetPublic      = "\x29\x03\x02\x00\x00\x00\x00\x00\xC0\x00\x00\x00\x00\x00\x00\x46"
)

// nameMap gathers the named properties of a file: their GUIDs, entries and
// names, as "__nameid_version1.0" holds them.
type nameMap struct {
	ids            map[string]uint16
	guids, entries []byte
	names          []byte
}

func (n *nameMap) id(p Prop) uint16 {
	key := fmt.Sprintf("%s %d %s", p.Set, p.LID, p.Name)
	if id, ok := n.ids[key]; ok {
		return id
	}
	le := binary.LittleEndian
	index := uint16(len(n.ids))
	kind := uint16(2) << 1 // PS_PUBLIC_STRINGS has a number of its own
	if p.Set != SetPublic {
		kind = uint16(3+len(n.guids)/16) << 1
		n.guids = append(n.guids, p.Set...)
	}
	v := p.LID
	if p.Name != "" {
		kind |= 1
		v = uint32(len(n.names))
		text := utf16le(p.Name)
		text = text[:len(text)-2]
		n.names = le.AppendUint32(n.names, uint32(len(text)))
		n.names = append(n.names, text...)
		for len(n.names)%4 != 0 {
			n.names = append(n.names, 0)
		}
	}
	n.entries = le.AppendUint32(n.entries, v)
	n.entries = le.AppendUint16(n.entries, kind)
	n.entries = le.AppendUint16(n.entries, index)
	n.ids[key] = 0x8000 + index
	return n.ids[key]
}

// Msg is an Outlook message to write.
type Msg struct {
	Props       []Prop
	Recipients  [][]Prop
	Attachments []Attachment
}

// Attachment is one attachment: its properties, and for an embedded
// message (method 5) the message.
type Attachment struct {
	Props    []Prop
	Embedded *Msg
}

// Build returns the message as a .msg file.
func Build(m Msg) []byte {
	streams := map[string][]byte{}
	names := &nameMap{ids: map[string]uint16{}}
	m.streams(streams, "", 32, names)
	if len(names.ids) > 0 {
		const dir = "__nameid_version1.0/__substg1.0_"
		streams[dir+"00020102"], streams[dir+"00030102"], streams[dir+"00040102"] = names.guids, names.entries, names.names
	}
	return Compound(streams)
}

func (m Msg) streams(out map[string][]byte, prefix string, headerSize int, names *nameMap) {
	head := make([]byte, headerSize)
	if headerSize >= 24 {
		le := binary.LittleEndian
		le.PutUint32(head[8:], uint32(len(m.Recipients)))
		le.PutUint32(head[12:], uint32(len(m.Attachments)))
		le.PutUint32(head[16:], uint32(len(m.Recipients)))
		le.PutUint32(head[20:], uint32(len(m.Attachments)))
	}
	writeProps(out, prefix, head, m.Props, names)
	for i, r := range m.Recipients {
		p := fmt.Sprintf("%s__recip_version1.0_#%08X/", prefix, i)
		writeProps(out, p, make([]byte, 8), r, names)
	}
	for i, a := range m.Attachments {
		p := fmt.Sprintf("%s__attach_version1.0_#%08X/", prefix, i)
		props := a.Props
		if a.Embedded != nil {
			props = append(props, Prop{ID: 0x3705, Value: int32(5)})
			a.Embedded.streams(out, p+"__substg1.0_3701000D/", 24, names)
		}
		writeProps(out, p, make([]byte, 8), props, names)
	}
}

func writeProps(out map[string][]byte, prefix string, head []byte, props []Prop, names *nameMap) {
	le := binary.LittleEndian
	stream := append([]byte(nil), head...)
	for _, p := range props {
		entry := make([]byte, 16)
		typ := p.Type
		if p.Set != "" {
			p.ID = names.id(p)
		}
		var data []byte
		variable := false
		several := func(values [][]byte, one int) {
			for i, v := range values {
				data = le.AppendUint32(data, uint32(len(v)))
				data = append(data, make([]byte, one-4)...)
				out[fmt.Sprintf("%s__substg1.0_%04X%04X-%08X", prefix, p.ID, typ, i)] = v
			}
			variable = true
		}
		switch v := p.Value.(type) {
		case string:
			if typ == TypeString8 {
				data = append([]byte(v), 0)
			} else {
				typ = TypeUnicode
				for _, u := range utf16.Encode([]rune(v)) {
					data = le.AppendUint16(data, u)
				}
				data = append(data, 0, 0)
			}
			variable = true
		case []byte:
			if typ == 0 {
				typ = TypeBinary
			}
			data, variable = v, true
		case []string:
			typ = 0x1000 | TypeUnicode
			var values [][]byte
			for _, s := range v {
				values = append(values, utf16le(s))
			}
			several(values, 4)
		case [][]byte:
			typ = 0x1000 | TypeBinary
			several(v, 8)
		case int16:
			typ = 0x0002
			le.PutUint16(entry[8:], uint16(v))
		case float64:
			typ = 0x0005
			le.PutUint64(entry[8:], math.Float64bits(v))
		case int32:
			typ = TypeInt32
			le.PutUint32(entry[8:], uint32(v))
		case bool:
			typ = TypeBool
			if v {
				entry[8] = 1
			}
		case time.Time:
			typ = TypeTime
			// Hundreds of nanoseconds since 1601 (a time.Duration cannot
			// hold four centuries).
			ft := uint64(v.Unix()*10_000_000 + int64(v.Nanosecond()/100) + 116444736000000000)
			le.PutUint64(entry[8:], ft)
		}
		le.PutUint32(entry[0:], uint32(p.ID)<<16|uint32(typ))
		le.PutUint32(entry[4:], 6)
		if variable {
			le.PutUint32(entry[8:], uint32(len(data)))
			out[fmt.Sprintf("%s__substg1.0_%04X%04X", prefix, p.ID, typ)] = data
		}
		stream = append(stream, entry...)
	}
	out[prefix+"__properties_version1.0"] = stream
}
