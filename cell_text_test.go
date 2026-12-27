// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastodf

import (
	"reflect"
	"strings"
	"testing"

	"github.com/go-fast-docs/go-fast-core"
)

// A sheet cell's text keeps the white space that text:s, text:tab and
// text:line-break state at its ends (D21): it is what the cell holds.
// Ordinary spaces at the ends collapse away, as OpenDocument says: at the
// start of a paragraph, and after the last stated white space; between
// text and a stated space one is kept. A cell of stated white space alone is a cell. A table in a
// text document, a comment and a shape's text keep the rule for blocks.
func TestSheetCellStatedSpace(t *testing.T) {
	p := func(s string) string { return `<text:p>` + s + `</text:p>` }
	tc := func(ps ...string) string {
		return `<table:table-cell>` + strings.Join(ps, "") + `</table:table-cell>`
	}
	body := `<office:spreadsheet><table:table table:name="Ends">` +
		`<table:table-row>` + tc(p(`<text:s text:c="2"/>au bord<text:s text:c="2"/>`)) + tc(p(`  au bord  `)) + tc(p(`<text:s/>`)) +
		tc(p(`<text:tab/>x<text:line-break/>`)) + tc(p(`a <text:s/>`)) + tc(p(`x<text:s/> `)) + `</table:table-row>` +
		`<table:table-row>` + tc(p(`<text:s/>one`), p(`two<text:s/>`)) + tc(p(` <text:s/>b`)) +
		`<table:table-cell><office:annotation><dc:creator>A</dc:creator>` + p(`<text:s/>note<text:s/>`) + `</office:annotation>` + p(`<text:s/>c`) + `</table:table-cell>` +
		tc(p(`<text:span><text:s/>d</text:span>`)) + `</table:table-row>` +
		`</table:table></office:spreadsheet>`
	doc := extract(t, bodyDoc(t, sheetMIME, "", body), nil)
	var table *gofastcore.Table
	var notes []string
	for i := range doc.Parts[0].Blocks {
		b := &doc.Parts[0].Blocks[i]
		switch {
		case b.Table != nil:
			table = b.Table
		case b.Kind == gofastcore.KindNote:
			notes = append(notes, b.Text)
		}
	}
	if table == nil {
		t.Fatalf("no table: %+v", doc.Parts[0].Blocks)
	}
	want := [][]string{
		{"  au bord  ", "au bord", " ", "\tx\n", "a  ", "x "},
		{" one\ntwo ", " b", " c", " d", "", ""},
	}
	if !reflect.DeepEqual(table.Rows, want) {
		t.Errorf("cells:\n%q\nwant\n%q", table.Rows, want)
	}
	if !reflect.DeepEqual(notes, []string{"note"}) {
		t.Errorf("notes %q", notes)
	}

	// A table of a text document: its cells are a table's, trimmed.
	text := extract(t, bodyDoc(t, textMIME, "", `<office:text><table:table table:name="T"><table:table-row>`+
		tc(p(`<text:s text:c="2"/>au bord<text:s/>`))+`</table:table-row></table:table></office:text>`), nil)
	for _, b := range text.Parts[0].Blocks {
		if b.Table != nil && !reflect.DeepEqual(b.Table.Rows, [][]string{{"au bord"}}) {
			t.Errorf("text table %q", b.Table.Rows)
		}
	}
}

// A sheet cell's empty paragraphs are empty lines of its text (core's
// blocktext.Lines with KeepEnds, CORE-R4): the cell holds them, between
// two lines and at the ends. One empty paragraph alone is an empty
// cell. An empty paragraph in the "Horizontal Line" style and an empty
// heading are empty lines too. A list in a cell and a table of a text
// document keep the rule for blocks: an empty paragraph is no line.
func TestSheetCellEmptyParagraphs(t *testing.T) {
	p := func(s string) string { return `<text:p>` + s + `</text:p>` }
	tc := func(ps ...string) string {
		return `<table:table-cell office:value-type="string">` + strings.Join(ps, "") + `</table:table-cell>`
	}
	gone := `<text:p><text:hidden-paragraph text:condition="ooow:x" text:is-hidden="true"/></text:p>`
	auto := `<style:style style:name="Horizontal_20_Line" style:display-name="Horizontal Line" style:family="paragraph"/>`
	rule := `<text:p text:style-name="Horizontal_20_Line"/>`
	item := func(s string) string { return `<text:list-item>` + s + `</text:list-item>` }
	body := `<office:spreadsheet><table:table table:name="Lines">` +
		`<table:table-row>` + tc(p("a"), `<text:p/>`, p("b")) + tc(`<text:p/>`, p("x")) + tc(p("x"), p("")) +
		tc(`<text:p/>`) + tc(`<text:p/>`, `<text:p/>`) + tc(p("a"), p(""), p(""), p("b")) + `</table:table-row>` +
		`<table:table-row>` + tc(p("a"), gone, p("b")) + tc(p("a"), rule, p("b")) +
		tc(`<text:list>`+item(p("one"))+item(`<text:p/>`)+item(p("three"))+`</text:list>`) +
		tc(p("a"), `<text:h/>`, p("b")) + tc(gone) + tc(p(`<text:s/>`), `<text:p/>`) + `</table:table-row>` +
		`</table:table></office:spreadsheet>`
	doc := extract(t, bodyDoc(t, sheetMIME, auto, body), nil)
	var table *gofastcore.Table
	var block *gofastcore.Block
	for i := range doc.Parts[0].Blocks {
		if b := &doc.Parts[0].Blocks[i]; b.Table != nil {
			table, block = b.Table, b
		}
	}
	if table == nil {
		t.Fatalf("no table: %+v", doc.Parts[0].Blocks)
	}
	want := [][]string{
		{"a\n\nb", "\nx", "x\n", "", "\n", "a\n\n\nb"},
		{"a\n\nb", "a\n\nb", "one\nthree", "a\n\nb", "", " \n"},
	}
	if !reflect.DeepEqual(table.Rows, want) {
		t.Errorf("cells:\n%q\nwant\n%q", table.Rows, want)
	}
	// What hides an empty paragraph is the cell's reason, as it is for a
	// paragraph with text: a cell has one set of reasons.
	wantDisplay := []gofastcore.DisplayCells{
		{Row: 1, Col: 0, RowSpan: 1, ColSpan: 1, Display: gofastcore.DisplayHidden},
	}
	if !reflect.DeepEqual(table.Display, wantDisplay) || block.Display != gofastcore.DisplayHidden {
		t.Errorf("display %+v, block %v, want %+v", table.Display, block.Display, wantDisplay)
	}

	// A table of a text document: blocks, where an empty paragraph is
	// none.
	ttc := func(ps ...string) string {
		return `<table:table-cell>` + strings.Join(ps, "") + `</table:table-cell>`
	}
	text := extract(t, bodyDoc(t, textMIME, "", `<office:text><table:table table:name="T"><table:table-row>`+
		ttc(p("a"), `<text:p/>`, p("b"))+ttc(`<text:p/>`, p("x"))+`</table:table-row></table:table></office:text>`), nil)
	found := false
	for _, b := range text.Parts[0].Blocks {
		if b.Table != nil {
			found = true
			if !reflect.DeepEqual(b.Table.Rows, [][]string{{"a\nb", "x"}}) {
				t.Errorf("text table %q", b.Table.Rows)
			}
		}
	}
	if !found {
		t.Error("no table in the text document")
	}
}
