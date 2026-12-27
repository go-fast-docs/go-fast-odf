// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// look is an EMF drawing that draws the word "label": the picture that
// stands for an embedded document.
const look = "AQAAAGQAAAAAAAAAAAAAAGMAAABPAAAAAAAAAAAAAADsCQAA8AcAACBFTUYAAAEA0AAAAAMAAAAQAAAAAAAAAAAAAAAAAAAA6AMAAOgDAAD+AAAA/gAAAAAAAAAAAAAAAAAAAFQAAABYAAAAAAAAAAAAAABkAAAAUAAAAAEAAAAAAIA/AACAPwIAAAAAAAAABQAAAEwAAAAAAAAAAAAAAAAAAAD//////////wAAAABsAGEAYgBlAGwAAAAOAAAAFAAAAAAAAAAAAAAAFAAAAA=="

// TestPreviewText: the text drawn in the picture of an embedded document is
// not given where the document is read and written, and is given where
// -children=false leaves the document out.
func TestPreviewText(t *testing.T) {
	picture, err := base64.StdEncoding.DecodeString(look)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "outer.odt")
	writeODT(t, path, `<text:p><draw:frame><draw:object xlink:href="./Object 1"/><draw:image xlink:href="./ObjectReplacements/Object 1"/></draw:frame></text:p>`,
		"Object 1/content.xml", content+`<office:body><office:text><text:p>inside</text:p></office:text></office:body></office:document-content>`,
		"ObjectReplacements/Object 1", string(picture),
		"META-INF/manifest.xml", `<manifest:manifest xmlns:manifest="urn:oasis:names:tc:opendocument:xmlns:manifest:1.0"><manifest:file-entry manifest:full-path="Object 1/" manifest:media-type="application/vnd.oasis.opendocument.text"/></manifest:manifest>`)
	for args, labels := range map[string]int{"-format=json": 0, "-format=text": 0, "-format=text -children=separate": 0, "-format=text -children=false": 1, "-format=json -children=false": 0} {
		var out, errs bytes.Buffer
		if status := run(context.Background(), append(strings.Fields("-quiet "+args), path), &out, &errs); status != 0 {
			t.Fatalf("%s: status %d: %s", args, status, errs.String())
		}
		if n := strings.Count(out.String(), "label"); n != labels {
			t.Errorf("%s: the text of the picture is there %d times, want %d:\n%s", args, n, labels, out.String())
		}
		if inner := strings.Contains(out.String(), "inside"); inner != (args != "-format=text -children=false") {
			t.Errorf("%s: the text of the embedded document: %v", args, inner)
		}
	}
}

// TestReads: what the command says of an embedded file beforehand
// (Options.ChildReads) is whether it reads it.
func TestReads(t *testing.T) {
	file := func(extra ...string) []byte {
		path := filepath.Join(t.TempDir(), "a.odt")
		writeODT(t, path, `<text:p>inside</text:p>`, extra...)
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	const text = "application/vnd.oasis.opendocument.text"
	plain := file()
	for _, c := range []struct {
		name, mime string
		data       []byte
		want       bool
	}{
		{"a document", text, plain, true},
		{"one with a manifest", text, file("META-INF/manifest.xml", "<manifest/>"), true},
		{"an encrypted one", text, file("META-INF/manifest.xml", "<manifest><encryption-data/></manifest>"), false},
		{"one cut off", text, plain[:len(plain)/4], false},
		{"a flat file", text + "-flat-xml", []byte("<office:document/>"), true},
		{"a chart", "application/vnd.oasis.opendocument.chart", plain, false},
		{"a workbook", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", plain, false},
		{"nothing", text, nil, false},
	} {
		if got := reads(c.name, c.mime, bytes.NewReader(c.data), int64(len(c.data))); got != c.want {
			t.Errorf("%s: %v", c.name, got)
		}
	}
	if reads("Object 1", text, nil, 0) {
		t.Error("without the bytes it cannot be told")
	}
}
