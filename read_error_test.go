// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastemail_test

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-email"
)

// failsAt reads r until offset at, and fails there and after: with err,
// or, where ctx is given, with the error of ctx, once stop has been
// called and ctx is done.
type failsAt struct {
	r    io.ReaderAt
	at   int64
	err  error
	ctx  context.Context
	stop func()
}

var errDisk = errors.New("the disk is gone")

func (f failsAt) ReadAt(p []byte, off int64) (int, error) {
	if off+int64(len(p)) <= f.at {
		return f.r.ReadAt(p, off)
	}
	n := 0
	if off < f.at {
		n, _ = f.r.ReadAt(p[:f.at-off], off)
	}
	if f.ctx != nil {
		f.stop()
		<-f.ctx.Done()
		return n, f.ctx.Err()
	}
	return n, f.err
}

// checkReadError checks what Extract returns where reading src, said to
// be of the given size, fails at offset at: no document, and an error in
// which errors.Is finds gofastcore.ErrMalformed and the reader's own, and
// whose message begins with prefix and has the reader's. Where the read
// fails because the context is done, the error is the context's, and not
// ErrMalformed.
func checkReadError(t *testing.T, name, src string, at, size int64, prefix string) {
	t.Helper()
	for _, cause := range []error{errDisk, io.ErrUnexpectedEOF} {
		doc, err := gofastemail.Extract(t.Context(), failsAt{r: strings.NewReader(src), at: at, err: cause}, size, nil)
		if doc != nil || !errors.Is(err, gofastcore.ErrMalformed) || !errors.Is(err, cause) ||
			!strings.HasPrefix(err.Error(), prefix) || !strings.Contains(err.Error(), cause.Error()) {
			t.Errorf("%s, a read that fails at %d of %d with %q: document %v, error %v", name, at, size, cause, doc != nil, err)
		}
	}
	for _, cause := range []error{context.Canceled, context.DeadlineExceeded} {
		ctx, stop := context.WithCancel(t.Context())
		f := failsAt{r: strings.NewReader(src), at: at, ctx: ctx, stop: stop}
		if cause == context.DeadlineExceeded {
			f.ctx, stop = context.WithTimeout(t.Context(), time.Millisecond)
			f.stop = func() {}
		}
		doc, err := gofastemail.Extract(f.ctx, f, size, nil)
		stop()
		if doc != nil || !errors.Is(err, cause) || errors.Is(err, gofastcore.ErrMalformed) {
			t.Errorf("%s, a read that fails at %d of %d, the context done: document %v, error %v; want %v", name, at, size, doc != nil, err, cause)
		}
	}
}

// checkFileReadError checks the same of a file that opens and cannot be
// read: a directory.
func checkFileReadError(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	if info, err := os.Stat(dir); err != nil || info.Size() < 512 || runtime.GOOS == "windows" {
		t.Log("a directory has no size to read here")
		return
	}
	doc, err := gofastemail.ExtractFile(t.Context(), dir, nil)
	var cause *fs.PathError
	if doc != nil || !errors.Is(err, gofastcore.ErrMalformed) || !errors.As(err, &cause) {
		t.Errorf("a directory: document %v, error %v", doc != nil, err)
	}
}

// An input that cannot be read is gofastcore.ErrMalformed and the
// reader's error, in every format.
func TestReadError(t *testing.T) {
	mail := "From: a@example.com\r\nSubject: One\r\n\r\n" + strings.Repeat("A line of text.\r\n", 10000)
	one := "From a@example.com Thu Jan  1 00:00:00 2026\n"
	mailbox := one + "Subject: One\n\nText.\n\n" + one + "Subject: Two\n\n" + strings.Repeat("A line of text.\n", 10000)
	for _, c := range []struct{ name, src string }{
		{"a message", mail},
		{"a mailbox", mailbox},
		{"a calendar", "BEGIN:VCALENDAR\r\n" + strings.Repeat("COMMENT:Text\r\n", 1000) + "END:VCALENDAR\r\n"},
		{"a contact list", "BEGIN:VCARD\r\n" + strings.Repeat("NOTE:Text\r\n", 1000) + "END:VCARD\r\n"},
		{"a TNEF stream", string(winmailDat())},
	} {
		size := int64(len(c.src))
		for _, at := range []int64{0, 100, size - 1} {
			checkReadError(t, c.name, c.src, at, size, "gofastemail: reading: ")
		}
	}
	// A compound file: its header, and the sectors that say what it holds.
	// What cannot be read is damage to the package that reads it.
	msg := string(outlookMessage())
	checkReadError(t, "an Outlook message", msg, 0, int64(len(msg)), "gofastemail: ")
	checkReadError(t, "an Outlook message", msg, 600, int64(len(msg)), "gofastemail: ")
	checkFileReadError(t)

	// A message of a mailbox whose header gives its length is passed over
	// by the search for the next, and read after it. A read that failed
	// in it gave the message as far as it was read, and said nothing.
	body := strings.Repeat("A line of text.\n", 10000)
	counted := one + "Subject: One\nContent-Length: " + strconv.Itoa(len(body)) + "\n\n" + body + "\n" + one + "Subject: Two\n\nText.\n"
	gap := failsBetween{strings.NewReader(counted), 100000, 100100}
	doc, err := gofastemail.Extract(t.Context(), gap, int64(len(counted)), nil)
	if doc != nil || !errors.Is(err, gofastcore.ErrMalformed) || !errors.Is(err, errDisk) {
		t.Errorf("a mailbox, a read that fails in a message of a stated length: document %v, error %v", doc != nil, err)
	}
}

// failsBetween reads r, but for the bytes from offset from to offset to.
type failsBetween struct {
	r        io.ReaderAt
	from, to int64
}

func (f failsBetween) ReadAt(p []byte, off int64) (int, error) {
	if off < f.to && off+int64(len(p)) > f.from {
		return failsAt{r: f.r, at: f.from, err: errDisk}.ReadAt(p, off)
	}
	return f.r.ReadAt(p, off)
}
