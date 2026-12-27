// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastodf

import (
	"fmt"
	"strings"
	"testing"

	"github.com/go-fast-docs/go-fast-core"
)

// The data styles LibreOffice Calc writes for the formats ;;; (N129:
// nothing, whatever the value) and 0;-0;;@ (N130: a zero as nothing),
// and the cell styles that name them, as in a file it saved. They are
// not read: the empty paragraph of a cell says that it shows nothing.
const (
	numberNS       = ` xmlns:number="urn:oasis:names:tc:opendocument:xmlns:datastyle:1.0"`
	nothingFormats = `<number:number-style` + numberNS + ` style:name="N129P0" style:volatile="true"><number:text/></number:number-style>` +
		`<number:number-style` + numberNS + ` style:name="N129P1" style:volatile="true"><number:text/></number:number-style>` +
		`<number:number-style` + numberNS + ` style:name="N129P2" style:volatile="true"><number:text/></number:number-style>` +
		`<number:text-style` + numberNS + ` style:name="N129"><number:text/><style:map style:condition="value()&gt;0" style:apply-style-name="N129P0"/>` +
		`<style:map style:condition="value()&lt;0" style:apply-style-name="N129P1"/><style:map style:condition="value()=0" style:apply-style-name="N129P2"/></number:text-style>` +
		`<number:number-style` + numberNS + ` style:name="N130P0" style:volatile="true"><number:number number:decimal-places="0" number:min-decimal-places="0" number:min-integer-digits="1"/></number:number-style>` +
		`<number:number-style` + numberNS + ` style:name="N130P1" style:volatile="true"><number:text>-</number:text><number:number number:decimal-places="0" number:min-decimal-places="0" number:min-integer-digits="1"/></number:number-style>` +
		`<number:number-style` + numberNS + ` style:name="N130"><number:text/><style:map style:condition="value()&gt;0" style:apply-style-name="N130P0"/>` +
		`<style:map style:condition="value()&lt;0" style:apply-style-name="N130P1"/></number:number-style>` +
		`<style:style style:name="Default" style:family="table-cell"/>`
	nothingCellStyles = `<style:style style:name="ce1" style:family="table-cell" style:parent-style-name="Default" style:data-style-name="N129"/>` +
		`<style:style style:name="ce2" style:family="table-cell" style:parent-style-name="Default" style:data-style-name="N130"/>`
	// The cells of that file: 5 under ;;;, 0 under the format that shows
	// a zero as nothing, and 5 as it is shown.
	hiddenFive = `<table:table-cell table:style-name="ce1" office:value-type="float" office:value="5"><text:p/></table:table-cell>`
	blankZero  = `<table:table-cell table:style-name="ce2" office:value-type="float" office:value="0"><text:p/></table:table-cell>`
	shownFive  = `<table:table-cell office:value-type="float" office:value="5"><text:p>5</text:p></table:table-cell>`
)

// valueSheet builds a workbook of one sheet with those styles.
func valueSheet(t *testing.T, rows string) []byte {
	t.Helper()
	return bodyDoc(t, sheetMIME, nothingCellStyles, `<office:spreadsheet><table:table table:name="S">`+rows+`</table:table></office:spreadsheet>`,
		member{name: "styles.xml", data: stylesXML(nothingFormats, "", "")})
}

// A cell with a stored value whose displayed text the file states as
// nothing (a paragraph with nothing in it, as LibreOffice Calc writes a
// number that its format shows as nothing) shows nothing: a value that is
// not zero is written in full and declared hidden; a number that is zero
// has no text, is not hidden, and with Options.Cells keeps its type and
// value, apart from the cells that show something, so that the tables
// are the same with the option and without. A cell with a value and no
// paragraph shows its value, as before. With Options.Cells every cell
// that stores a number, a date, a time or a truth value has its type in
// its entry, and its value only where its text does not show it in full.
func TestValueShownAsNothing(t *testing.T) {
	gap := `<table:table-cell/>`
	skip := `<table:table-row><table:table-cell/></table:table-row>`
	hidden := func(i, j int) string {
		return fmt.Sprintf(" header 0 merges [] display [{Row:%d Col:%d RowSpan:1 ColSpan:1 Display:hidden}]", i, j)
	}
	cases := []struct {
		name string
		rows string
		// The tables without Options.Cells; those the option adds, each
		// before the table of plain whose index is given (len(plain):
		// last); the entries with the option.
		plain   []string
		lone    map[int]string
		details []string
	}{
		{"the cells of the file, in a table", row(cell("a"), hiddenFive, cell("b")) + row(cell("c"), blankZero, cell("d")) + row(cell("e"), shownFive, cell("f")),
			[]string{`A1:C3 inferred [["a" "5" "b"] ["c" "" "d"] ["e" "5" "f"]] hidden` + hidden(0, 1)}, nil,
			[]string{`A1:C3 0,1 formula="" type=number value=""`, `A1:C3 1,1 formula="" type=number value="0"`, `A1:C3 2,1 formula="" type=number value=""`}},
		{"the cells of the file, in a column", row(hiddenFive) + row(blankZero) + row(shownFive),
			[]string{`A1 inferred [["5"]] hidden` + hidden(0, 0), `A3 inferred [["5"]]`}, map[int]string{1: `A2 inferred [[""]]`},
			[]string{`A1 0,0 formula="" type=number value=""`, `A2 0,0 formula="" type=number value="0"`, `A3 0,0 formula="" type=number value=""`}},
		{"a value shown as nothing, alone", skip + row(gap, hiddenFive),
			[]string{`B2 inferred [["5"]] hidden` + hidden(0, 0)}, nil,
			[]string{`B2 0,0 formula="" type=number value=""`}},
		{"a zero shown as nothing, alone", skip + row(gap, blankZero),
			nil, map[int]string{0: `B2 inferred [[""]]`},
			[]string{`B2 0,0 formula="" type=number value="0"`}},
		{"a zero shown as nothing between two values", row(cell("1"), blankZero, cell("2")),
			[]string{`A1 inferred [["1"]]`, `C1 inferred [["2"]]`}, map[int]string{1: `B1 inferred [[""]]`},
			[]string{`B1 0,0 formula="" type=number value="0"`}},
		{"values with no paragraph", row(`<table:table-cell office:value-type="float" office:value="5"/>`, `<table:table-cell office:value-type="float" office:value="0"/>`,
			`<table:table-cell table:style-name="ce1" office:value-type="float" office:value="7"/>`),
			[]string{`A1:C1 inferred [["5" "0" "7"]]`}, nil,
			[]string{`A1:C1 0,0 formula="" type=number value=""`, `A1:C1 0,1 formula="" type=number value=""`, `A1:C1 0,2 formula="" type=number value=""`}},
		{"formulas", row(`<table:table-cell table:style-name="ce1" table:formula="of:=2+3" office:value-type="float" office:value="5"><text:p/></table:table-cell>`,
			`<table:table-cell table:style-name="ce2" table:formula="of:=1-1" office:value-type="float" office:value="0"><text:p/></table:table-cell>`, cell("x")),
			[]string{`A1 inferred [["5"]] hidden` + hidden(0, 0), `C1 inferred [["x"]]`}, map[int]string{1: `B1 inferred [[""]]`},
			[]string{`A1 0,0 formula="of:=2+3" type=number value=""`, `B1 0,0 formula="of:=1-1" type=number value="0"`}},
		{"a percentage, a currency and a number written 0.0, zero", row(`<table:table-cell office:value-type="percentage" office:value="0"><text:p/></table:table-cell>`,
			`<table:table-cell office:value-type="currency" office:currency="EUR" office:value="0"><text:p/></table:table-cell>`,
			`<table:table-cell office:value-type="float" office:value="0.0"><text:p/></table:table-cell>`,
			`<table:table-cell office:value-type="float" office:value="-0.25"><text:p/></table:table-cell>`),
			[]string{`D1 inferred [["-0.25"]] hidden` + hidden(0, 0)}, map[int]string{0: `A1:C1 inferred [["" "" ""]]`},
			[]string{`A1:C1 0,0 formula="" type=number value="0"`, `A1:C1 0,1 formula="" type=number value="0"`, `A1:C1 0,2 formula="" type=number value="0.0"`, `D1 0,0 formula="" type=number value=""`}},
		{"a date, a time and truth values", row(`<table:table-cell office:value-type="date" office:date-value="2026-03-04"><text:p/></table:table-cell>`,
			`<table:table-cell office:value-type="time" office:time-value="PT14H30M00S"><text:p/></table:table-cell>`,
			`<table:table-cell office:value-type="boolean" office:boolean-value="true"><text:p/></table:table-cell>`,
			`<table:table-cell office:value-type="boolean" office:boolean-value="false"><text:p/></table:table-cell>`,
			`<table:table-cell office:value-type="time" office:time-value="PT0S"><text:p/></table:table-cell>`),
			[]string{`A1:E1 inferred [["2026-03-04" "14:30:00" "TRUE" "FALSE" "00:00:00"]] hidden header 0 merges [] display [{Row:0 Col:0 RowSpan:1 ColSpan:1 Display:hidden} {Row:0 Col:1 RowSpan:1 ColSpan:1 Display:hidden} {Row:0 Col:2 RowSpan:1 ColSpan:1 Display:hidden} {Row:0 Col:3 RowSpan:1 ColSpan:1 Display:hidden} {Row:0 Col:4 RowSpan:1 ColSpan:1 Display:hidden}]`}, nil,
			[]string{`A1:E1 0,0 formula="" type=date value=""`, `A1:E1 0,1 formula="" type=date value="PT14H30M00S"`, `A1:E1 0,2 formula="" type=bool value="true"`, `A1:E1 0,3 formula="" type=bool value="false"`, `A1:E1 0,4 formula="" type=date value="PT0S"`}},
		{"a cell a merge covers", row(cell("m", `table:number-columns-spanned="2"`), `<table:covered-table-cell office:value-type="float" office:value="5"><text:p/></table:covered-table-cell>`),
			[]string{`A1:B1 inferred [["m" "5"]] hidden header 0 merges [{Row:0 Col:0 RowSpan:1 ColSpan:2}] display [{Row:0 Col:1 RowSpan:1 ColSpan:1 Display:hidden}]`}, nil,
			[]string{`A1:B1 0,1 formula="" type=number value=""`}},
		{"text, and text with nothing in it", row(`<table:table-cell office:value-type="string"><text:p/></table:table-cell>`, cell("t", `office:value-type="string"`), `<table:table-cell><text:p/></table:table-cell>`),
			[]string{`B1 inferred [["t"]]`}, nil, nil},
	}
	for _, c := range cases {
		data := valueSheet(t, c.rows)
		off := extract(t, data, nil)
		on := extract(t, data, &gofastcore.Options{Cells: true})
		tables, details := sheetTables(off)
		if strings.Join(tables, "\n") != strings.Join(c.plain, "\n") || len(details) != 0 {
			t.Errorf("%s, without Cells: tables\n%s\nwant\n%s\ndetails %q", c.name, strings.Join(tables, "\n"), strings.Join(c.plain, "\n"), details)
		}
		var want []string
		for i := 0; i <= len(c.plain); i++ {
			if l, ok := c.lone[i]; ok {
				want = append(want, l)
			}
			if i < len(c.plain) {
				want = append(want, c.plain[i])
			}
		}
		tables, details = sheetTables(on)
		if strings.Join(tables, "\n") != strings.Join(want, "\n") {
			t.Errorf("%s, with Cells: tables\n%s\nwant\n%s", c.name, strings.Join(tables, "\n"), strings.Join(want, "\n"))
		}
		if strings.Join(details, "\n") != strings.Join(c.details, "\n") {
			t.Errorf("%s, with Cells: details\n%s\nwant\n%s", c.name, strings.Join(details, "\n"), strings.Join(c.details, "\n"))
		}
		if on.Markdown() != off.Markdown() || on.Text() != off.Text() {
			t.Errorf("%s: the Markdown or the text differs with Cells:\n%q\n%q", c.name, on.Markdown(), off.Markdown())
		}
		for _, doc := range []*gofastcore.Document{off, on} {
			if w := warningOf(doc, gofastcore.WarnTableFormulaNoValue); w != nil {
				t.Errorf("%s: %+v", c.name, w)
			}
		}
	}
}

// A flat file's cells are read by the same reader.
func TestValueShownAsNothingInAFlatFile(t *testing.T) {
	data := []byte(`<?xml version="1.0" encoding="UTF-8"?><office:document` + namespaces + ` office:version="1.3" office:mimetype="` + sheetMIME + `">` +
		`<office:body><office:spreadsheet><table:table table:name="S">` + row(cell("a"), hiddenFive, blankZero, shownFive) + `</table:table></office:spreadsheet></office:body></office:document>`)
	tables, details := sheetTables(extract(t, data, &gofastcore.Options{Cells: true}))
	want := []string{`A1:B1 inferred [["a" "5"]] hidden header 0 merges [] display [{Row:0 Col:1 RowSpan:1 ColSpan:1 Display:hidden}]`, `C1 inferred [[""]]`, `D1 inferred [["5"]]`}
	if strings.Join(tables, "\n") != strings.Join(want, "\n") || strings.Join(details, "\n") != `A1:B1 0,1 formula="" type=number value=""`+"\n"+`C1 0,0 formula="" type=number value="0"`+"\n"+`D1 0,0 formula="" type=number value=""` {
		t.Errorf("tables %q, details %q", tables, details)
	}
}
