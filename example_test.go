// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastemail_test

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-email"
)

// A message held in memory, and what it quotes. An attachment is read by
// the extractor given as Options.Child; without one it is listed.
func ExampleExtract() {
	const message = "From: Ada <ada@example.com>\r\n" +
		"To: Ben <ben@example.com>\r\n" +
		"Subject: Minutes\r\n" +
		"\r\n" +
		"The minutes are ready.\r\n" +
		"\r\n" +
		"> Are they?\r\n"
	doc, err := gofastemail.Extract(context.Background(), strings.NewReader(message), int64(len(message)), nil)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(doc.Source.Format, doc.Metadata.Title)
	for _, b := range doc.Parts[0].Blocks {
		if b.Kind == gofastcore.KindQuote {
			fmt.Println("quoted:", b.Text)
		}
	}
	// Output:
	// eml Minutes
	// quoted: Are they?
}
