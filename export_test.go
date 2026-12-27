// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastemail

func init() {
	// Every test runs with released memory overwritten: see reuse_test.go.
	poisonReleased = true
}
