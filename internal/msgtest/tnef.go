// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package msgtest

import (
	"encoding/binary"
	"math"
	"time"
	"unicode/utf16"
)

// TNEF returns a TNEF stream ([MS-OXTNEF]) of the given attributes.
func TNEF(attrs ...[]byte) []byte {
	out := binary.LittleEndian.AppendUint32(nil, 0x223E9F78)
	out = binary.LittleEndian.AppendUint16(out, 0x0001)
	for _, a := range attrs {
		out = append(out, a...)
	}
	return out
}

// TNEFAttr returns one attribute: level 1 for the message, 2 for an
// attachment; id is the full 32-bit id (type in the high word).
func TNEFAttr(level byte, id uint32, data []byte) []byte {
	out := []byte{level}
	out = binary.LittleEndian.AppendUint32(out, id)
	out = binary.LittleEndian.AppendUint32(out, uint32(len(data)))
	out = append(out, data...)
	var sum uint16
	for _, c := range data {
		sum += uint16(c)
	}
	return binary.LittleEndian.AppendUint16(out, sum)
}

// TNEFProp is one MAPI property of a TNEF property list. Value is a
// string, []byte (binary, or with Type 0x000D an object), int16, int32,
// float64, bool or uint64 (a time), or several values: []string or [][]byte.
type TNEFProp struct {
	ID    uint16
	Type  uint16 // 0 to take it from Value
	Value any
	// LID, for a named property (ID from 0x8000), is its number in its
	// property set, written after the ID with the set's GUID (zero where
	// Set is empty) and kind 0; Name, its name there, written with kind 1.
	LID  uint32
	Set  string
	Name string
}

// TNEFOf returns the properties of a message as those of a TNEF stream,
// the named ones with ids of the stream's own.
func TNEFOf(props []Prop) []TNEFProp {
	var out []TNEFProp
	for i, p := range props {
		q := TNEFProp{ID: p.ID, Type: p.Type, Value: p.Value, LID: p.LID, Set: p.Set, Name: p.Name}
		if p.Set != "" {
			q.ID = 0x8000 + uint16(i)
		}
		if t, ok := p.Value.(time.Time); ok {
			q.Value = uint64(t.Unix()*10_000_000 + 116444736000000000)
		}
		out = append(out, q)
	}
	return out
}

// TNEFProps encodes a property list (attMsgProps, attAttachment).
func TNEFProps(props ...TNEFProp) []byte {
	le := binary.LittleEndian
	out := le.AppendUint32(nil, uint32(len(props)))
	pad := func() {
		for len(out)%4 != 0 {
			out = append(out, 0)
		}
	}
	for _, p := range props {
		typ := p.Type
		var fixed, variable []byte
		var several [][]byte
		switch v := p.Value.(type) {
		case string:
			if typ == 0 {
				typ = 0x001F
			}
			if typ == 0x001E {
				variable = append([]byte(v), 0)
			} else {
				variable = utf16le(v)
			}
		case []byte:
			if typ == 0 {
				typ = 0x0102
			}
			variable = v
		case []string:
			typ = 0x101F
			for _, s := range v {
				several = append(several, utf16le(s))
			}
		case [][]byte:
			typ, several = 0x1102, v
		case int16:
			typ, fixed = 0x0002, le.AppendUint32(nil, uint32(uint16(v)))
		case float64:
			typ, fixed = 0x0005, le.AppendUint64(nil, math.Float64bits(v))
		case int32:
			typ, fixed = 0x0003, le.AppendUint32(nil, uint32(v))
		case bool:
			typ, fixed = 0x000B, []byte{0, 0, 0, 0}
			if v {
				fixed[0] = 1
			}
		case uint64:
			typ, fixed = 0x0040, le.AppendUint64(nil, v)
		}
		if variable == nil && fixed == nil && several == nil {
			panic("msgtest: TNEFProp value of an unknown type")
		}
		out = le.AppendUint16(out, typ)
		out = le.AppendUint16(out, p.ID)
		if p.ID >= 0x8000 {
			set := make([]byte, 16)
			copy(set, p.Set)
			out = append(out, set...)
			if p.Name == "" {
				out = le.AppendUint32(out, 0) // MNID_ID
				out = le.AppendUint32(out, p.LID)
			} else {
				name := utf16le(p.Name)
				out = le.AppendUint32(out, 1) // MNID_STRING
				out = le.AppendUint32(out, uint32(len(name)))
				out = append(out, name...)
				pad()
			}
		}
		if variable != nil {
			several = [][]byte{variable}
		}
		if several != nil {
			out = le.AppendUint32(out, uint32(len(several)))
			for _, v := range several {
				out = le.AppendUint32(out, uint32(len(v)))
				out = append(out, v...)
				pad()
			}
		} else {
			out = append(out, fixed...)
		}
	}
	return out
}

func utf16le(s string) []byte {
	var out []byte
	for _, u := range utf16.Encode([]rune(s)) {
		out = binary.LittleEndian.AppendUint16(out, u)
	}
	return append(out, 0, 0)
}
