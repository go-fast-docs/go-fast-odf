// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastodf_test

import (
	"context"
	"fmt"
	"log"

	"github.com/go-fast-docs/go-fast-odf"
)

// A file held in memory, here a flat text document, written as Markdown.
func ExampleExtractBytes() {
	const file = `<office:document xmlns:office="urn:oasis:names:tc:opendocument:xmlns:office:1.0"
	xmlns:text="urn:oasis:names:tc:opendocument:xmlns:text:1.0"
	office:version="1.3" office:mimetype="application/vnd.oasis.opendocument.text">
	<office:body><office:text>
	<text:h text:outline-level="1">Report</text:h>
	<text:p>Sales rose.</text:p>
	</office:text></office:body></office:document>`
	doc, err := gofastodf.ExtractBytes(context.Background(), []byte(file), nil)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(doc.Source.Format)
	fmt.Println(doc.Markdown())
	// Output:
	// fodt
	// # Report
	//
	// Sales rose.
}
