// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package rtfcp

import (
	"encoding/binary"
	"errors"
	"strings"
	"testing"
)

func TestPrebuf(t *testing.T) {
	if len(prebuf) != 207 {
		t.Fatalf("the dictionary's initial text is %d bytes, the specification's 207", len(prebuf))
	}
}

// TestSpecExample decompresses the example of [MS-OXRTFCP] 4.1, as
// remembered from the specification (to be checked against it).
func TestSpecExample(t *testing.T) {
	data := []byte{
		0x2d, 0x00, 0x00, 0x00, 0x2b, 0x00, 0x00, 0x00, 0x4c, 0x5a, 0x46, 0x75, 0xf1, 0xc5, 0xc7, 0xa7,
		0x03, 0x00, 0x0a, 0x00, 0x72, 0x63, 0x70, 0x67, 0x31, 0x32, 0x35, 0x42, 0x32, 0x0a, 0xf3, 0x20,
		0x68, 0x65, 0x6c, 0x09, 0x00, 0x20, 0x62, 0x77, 0x05, 0xb0, 0x6c, 0x64, 0x7d, 0x0a, 0x80, 0x0f, 0xa0,
	}
	got, short, err := Decompress(data, 1<<20)
	if want := "{\\rtf1\\ansi\\ansicpg1252\\pard hello world}\r\n"; err != nil || short.Any() || string(got) != want {
		t.Fatalf("got %q, %v; want %q", got, err, want)
	}
}

// literal builds compressed data of literal bytes only, ended by a
// reference to the write position.
func literal(text string) []byte {
	var body []byte
	write := len(prebuf)
	for i := 0; i < len(text); i += 8 {
		end := min(i+8, len(text))
		body = append(body, 0)
		body = append(body, text[i:end]...)
		write += end - i
	}
	if len(text)%8 == 0 {
		body = append(body, 0x01)
	} else {
		body[len(body)-(len(text)%8)-1] |= 1 << (len(text) % 8)
	}
	ref := (write & 4095) << 4
	body = append(body, byte(ref>>8), byte(ref))
	head := make([]byte, 16)
	binary.LittleEndian.PutUint32(head[0:], uint32(len(body)+12))
	binary.LittleEndian.PutUint32(head[4:], uint32(len(text)))
	binary.LittleEndian.PutUint32(head[8:], typeCompressed)
	return append(head, body...)
}

func TestLiteralAndLimit(t *testing.T) {
	text := "{\\rtf1 plain text in a literal stream}"
	got, short, err := Decompress(literal(text), 1<<20)
	if err != nil || short.Any() || string(got) != text {
		t.Fatalf("got %q, %v", got, err)
	}
	if got, short, err := Decompress(literal(text), 5); !errors.Is(err, ErrLimit) || short.Any() || len(got) != 5 {
		t.Fatalf("limit: %q %v", got, err)
	}
	if _, _, err := Decompress([]byte("short"), 10); !errors.Is(err, ErrFormat) {
		t.Fatalf("short: %v", err)
	}
}

// A stream cut short is read as far as it goes, and Short says what is
// missing: of the stream's bytes when the header still states its whole
// size, of the RTF's bytes always.
func TestCutShort(t *testing.T) {
	text := "{\\rtf1 " + strings.Repeat("A clause of the agreement.\\par ", 20) + "}"
	whole := literal(text)
	if _, short, err := Decompress(whole, 1<<20); err != nil || short.Any() {
		t.Fatalf("whole: %+v %v", short, err)
	}
	cut := whole[:len(whole)*6/10]
	got, short, err := Decompress(cut, 1<<20)
	if err != nil || !strings.HasPrefix(text, string(got)) || len(got) == 0 || len(got) >= len(text) {
		t.Fatalf("cut: %d bytes, %v", len(got), err)
	}
	if want := (Short{StreamGot: int64(len(cut)), StreamStated: int64(len(whole)), RawGot: int64(len(got)), RawStated: int64(len(text))}); short != want {
		t.Errorf("cut: %+v, want %+v", short, want)
	}
	// The header's compressed size made to agree with the bytes there.
	agree := append([]byte(nil), cut...)
	binary.LittleEndian.PutUint32(agree[0:], uint32(len(agree)-4))
	got2, short, err := Decompress(agree, 1<<20)
	if want := (Short{RawGot: int64(len(got)), RawStated: int64(len(text))}); err != nil || string(got2) != string(got) || short != want {
		t.Errorf("size agrees: %+v, want %+v (%v)", short, want, err)
	}
	// Stored as it is ("MELA"), fewer bytes than the raw size states.
	mela := make([]byte, 16, 32)
	binary.LittleEndian.PutUint32(mela[0:], 12+10)
	binary.LittleEndian.PutUint32(mela[4:], 10)
	binary.LittleEndian.PutUint32(mela[8:], typeUncompressed)
	mela = append(mela, "{\\rtf1"...)
	got, short, err = Decompress(mela, 1<<20)
	if want := (Short{StreamGot: 22, StreamStated: 26, RawGot: 6, RawStated: 10}); err != nil || string(got) != "{\\rtf1" || short != want {
		t.Errorf("stored: %q %+v, want %+v (%v)", got, short, want, err)
	}
	// Cut by the limit before its end: nothing is said of the raw size.
	if _, short, err := Decompress(cut, 16); !errors.Is(err, ErrLimit) || short.RawStated != 0 || short.StreamStated == 0 {
		t.Errorf("limit: %+v %v", short, err)
	}
}

// FuzzDecompress checks that no input makes the decompressor panic or
// exceed its limit.
func FuzzDecompress(f *testing.F) {
	f.Add(literal("{\\rtf1 x}"))
	f.Fuzz(func(t *testing.T, data []byte) {
		got, short, err := Decompress(data, 1<<16)
		if len(got) > 1<<16 {
			t.Fatalf("%d bytes", len(got))
		}
		// What is said of a stream cut short is true of it.
		if short.StreamStated != 0 && (short.StreamGot != int64(len(data)) || short.StreamGot >= short.StreamStated) {
			t.Fatalf("stream %d of %d, data of %d bytes", short.StreamGot, short.StreamStated, len(data))
		}
		if short.RawStated != 0 && (err != nil || short.RawGot != int64(len(got)) || short.RawGot >= short.RawStated) {
			t.Fatalf("raw %d of %d, %d bytes out, %v", short.RawGot, short.RawStated, len(got), err)
		}
	})
}
