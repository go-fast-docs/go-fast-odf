// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastodf

import (
	"testing"

	"github.com/go-fast-docs/go-fast-core"
)

// A member whose name holds a control character is named, as the block
// of the stored part read from it records its location, as go-fast-core's
// PathEscape writes it, and PathUnescape gives the name back; a name with
// none is as the archive writes it, a percent sign included.
func TestMemberNameWithControlIsEscaped(t *testing.T) {
	for _, name := range []string{"Scripts/js/a\x01b.js", "Scripts/js/a\u0080b%.js", "Scripts/js/a%20b.js"} {
		doc := extract(t, textDoc(t, "", `<text:p>Body</text:p>`, member{name: name, data: "x()"}), nil)
		var loc *gofastcore.Location
		for _, p := range doc.Parts {
			for i, b := range p.Blocks {
				if b.Kind == gofastcore.KindCode {
					loc = &p.Blocks[i].Loc
				}
			}
		}
		if loc == nil {
			t.Fatalf("%q: no block of its code", name)
		}
		if want := gofastcore.PathEscape(name); loc.Path != want || !gofastcore.PathOK(loc.Path) || gofastcore.PathUnescape(loc.Path) != name {
			t.Errorf("%q: path %q, want %q", name, loc.Path, want)
		}
		if err := doc.Validate(); err != nil {
			t.Errorf("%q: %v", name, err)
		}
	}
}
