// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastemail

import (
	"fmt"
	"io"

	"github.com/go-fast-docs/go-fast-core"
)

// unread is the error of an input that is read whole and cannot be: err,
// the reader's, and gofastcore.ErrMalformed; or the context's, when it is
// done.
func (r *reader) unread(err error) error {
	if r.ctx.Err() != nil {
		return r.ctx.Err()
	}
	if err == nil {
		err = io.ErrUnexpectedEOF
	}
	return fmt.Errorf("gofastemail: reading: %w: %w", err, gofastcore.ErrMalformed)
}
