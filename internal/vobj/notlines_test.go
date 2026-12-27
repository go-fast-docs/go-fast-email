// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package vobj

import (
	"context"
	"runtime"
	"strings"
	"testing"
)

// notLines is a card whose NOTE is followed by n lines that are not
// content lines, each continuing its value.
func notLines(n int) []byte {
	return []byte("BEGIN:VCARD\r\nNOTE:x\r\n" + strings.Repeat("y\r\n", n) + "END:VCARD\r\n")
}

// A run of lines that are not content lines is gathered in one buffer:
// the bytes allocated are in proportion to the input, where joining each
// line to a string allocated the whole value again for every line (at
// 2,000 lines 4 MB, and four times that at twice the lines).
func TestNotContentLinesLinear(t *testing.T) {
	allocated := func(n int) uint64 {
		src := notLines(n)
		var before, after runtime.MemStats
		runtime.GC()
		runtime.ReadMemStats(&before)
		p := NewParser(src)
		var note *Property
		for {
			e, ok := p.Next()
			if !ok {
				break
			}
			if e.Kind == Prop {
				note = e.Prop
			}
		}
		runtime.ReadMemStats(&after)
		if want := "x" + strings.Repeat("\ny", n); note == nil || note.Value != want || p.Problems.NotLines != n {
			t.Fatalf("%d lines: the NOTE's value or the count of lines is wrong (%d counted)", n, p.Problems.NotLines)
		}
		if note.Length != len("NOTE:x\r\n")+3*n-2 {
			t.Errorf("%d lines: span of %d bytes", n, note.Length)
		}
		got := after.TotalAlloc - before.TotalAlloc
		// The buffer as it grows, and the string: a few times the input.
		if limit := uint64(16*len(src) + 4096); got > limit {
			t.Errorf("%d lines (%d bytes): %d bytes allocated, more than %d", n, len(src), got, limit)
		}
		return got
	}
	// Four times the lines: in proportion, four times the bytes (as the
	// buffer grows, at most eight); joined line by line, sixteen.
	a, b := allocated(2000), allocated(8000)
	if b > 8*a {
		t.Errorf("four times the lines allocated %d bytes after %d: more than in proportion", b, a)
	}
}

// countdown is a context that ends after its Err was asked a number of
// times.
type countdown struct {
	context.Context
	left int
}

func (c *countdown) Err() error {
	if c.left <= 0 {
		return context.Canceled
	}
	c.left--
	return nil
}

// A parser given a context stops when it ends: at once when it has ended
// already, and inside a run of lines that give no event.
func TestContextEndsParser(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	p := NewParser(notLines(10))
	p.SetContext(ctx)
	if e, ok := p.Next(); ok {
		t.Errorf("an event after the context ended: %+v", e)
	}
	if p.steps != 0 {
		t.Errorf("%d lines read after the context ended", p.steps)
	}

	// The context ends the third time it is looked at: the BEGIN line is
	// given, then the run of 10,000 lines is left before its end.
	p = NewParser(notLines(10000))
	p.SetContext(&countdown{Context: context.Background(), left: 2})
	n := 0
	for {
		e, ok := p.Next()
		if !ok {
			break
		}
		if e.Kind != Begin {
			t.Errorf("event %+v", e)
		}
		n++
	}
	if n != 1 || p.steps != 2*ctxEvery || p.done {
		t.Errorf("%d events, %d lines read, done %v; want 1, %d, false", n, p.steps, p.done, 2*ctxEvery)
	}
}
