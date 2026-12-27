// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastodf

import (
	"bytes"
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/go-fast-docs/go-fast-core"
)

// part.no_text and part.image_only state what a sheet shows, and
// Options.Cells, which adds details, does not change them: a sheet of
// only cells that show nothing has part.no_text with the option and
// without, and with the option also its table of those cells; a sheet
// with one shown cell has no such warning either way.
func TestNoTextTheSameWithCells(t *testing.T) {
	const zero = `<table:table-cell office:value-type="float" office:value="0"><text:p/></table:table-cell>`
	const none, only, noValue, split = gofastcore.WarnPartNoText, gofastcore.WarnPartImageOnly, gofastcore.WarnTableFormulaNoValue, gofastcore.WarnTableRegionSplit
	pic := `<table:shapes><draw:frame svg:x="1cm" svg:y="1cm"><draw:image xlink:href="Pictures/a.png"/></draw:frame></table:shapes>`
	// Forty cells that show nothing down a diagonal: one area, thin
	// enough to be written as a table per run of cells.
	var diagonal strings.Builder
	for i := range 40 {
		diagonal.WriteString(`<table:table-row>`)
		if i > 0 {
			fmt.Fprintf(&diagonal, `<table:table-cell table:number-columns-repeated="%d"/>`, i)
		}
		diagonal.WriteString(calcEmpty + `</table:table-row>`)
	}
	one := func(n int) []string { return slices.Repeat([]string{`[[""]]`}, n) }
	cases := []struct {
		name, sheet string
		// The codes wanted on the sheet without Options.Cells, those the
		// option adds, and the text of the tables the option adds.
		codes, added string
		tables       []string
	}{
		{"a formula as LibreOffice Calc stores it", row(calcEmpty), none, "", one(1)},
		{"a formula whose result is the empty string", row(emptyResult), none, "", one(1)},
		{"a zero shown as nothing", row(zero), none, "", one(1)},
		{"three such cells in a row, and one apart", row(calcEmpty, emptyResult, zero) + row(`<table:table-cell/>`) + row(`<table:table-cell/>`, zero), none, "", []string{`[["" "" ""]]`, `[[""]]`}},
		// table.formula_no_value is said with the option and without, and
		// part.no_text is for a part with no other warning.
		{"a formula with no result", row(noResult), noValue, "", one(1)},
		{"cells that show nothing, thinly spread", diagonal.String(), none, split, one(40)},
		{"a picture and a cell that shows nothing", pic + row(calcEmpty), only, "", one(1)},
		{"one shown cell", row(cell("a")), "", "", nil},
		{"one shown cell and cells that show nothing", row(cell("a")) + row(`<table:table-cell/>`) + row(`<table:table-cell/>`, calcEmpty, zero), "", "", []string{`[["" ""]]`}},
		{"a number shown as nothing and not zero", row(`<table:table-cell office:value-type="float" office:value="5"><text:p/></table:table-cell>`), "", "", nil},
		{"an empty sheet", row(`<table:table-cell/>`), none, "", nil},
	}
	for _, c := range cases {
		data := bodyDoc(t, sheetMIME, "", `<office:spreadsheet><table:table table:name="S">`+c.sheet+`</table:table></office:spreadsheet>`, member{name: "Pictures/a.png", data: "png"})
		for _, cells := range []bool{false, true} {
			doc := extract(t, data, &gofastcore.Options{Cells: cells})
			p := &doc.Parts[0]
			var codes, tables []string
			for _, w := range p.Warnings {
				codes = append(codes, w.Code)
				if w.Code == none && (w.Severity != gofastcore.SeverityInfo || w.Message != "the sheet has no text and no images") {
					t.Errorf("%s, Cells %v: part.no_text %s %q", c.name, cells, w.Severity, w.Message)
				}
			}
			for _, b := range p.Blocks {
				if b.Table != nil && strings.Trim(fmt.Sprint(b.Table.Rows), "[] ") == "" {
					tables = append(tables, fmt.Sprintf("%q", b.Table.Rows))
					if len(b.Table.Cells) == 0 {
						t.Errorf("%s, Cells %v: a table of empty cells with no entries at %s", c.name, cells, b.Loc.Range)
					}
				}
			}
			want, wantTables := c.codes, []string(nil)
			if cells {
				want, wantTables = strings.TrimSpace(c.codes+" "+c.added), c.tables
			}
			if got := strings.Join(codes, " "); got != want {
				t.Errorf("%s, Cells %v: warnings %q, want %q", c.name, cells, got, want)
			}
			if strings.Join(tables, "\n") != strings.Join(wantTables, "\n") {
				t.Errorf("%s, Cells %v: tables of empty cells %q, want %q", c.name, cells, tables, wantTables)
			}
		}
	}
}

// A number has every digit of its office:value, in the form its text shows;
// with Options.Rounded it is the text as the file states it, and
// Options.Cells then gives the value beside it.
func TestFullPrecision(t *testing.T) {
	val := func(vt, value, text string) string {
		return `<table:table-cell office:value-type="` + vt + `" office:value="` + value + `"><text:p>` + text + `</text:p></table:table-cell>`
	}
	data := sheetDoc(t, `<table:table table:name="S">`+row(val("float", "12.349999", "12.35"), val("float", "1840.582", "1,841"),
		val("percentage", "0.29536178", "29.54%"), val("currency", "12.349999", "12.35 €"), val("float", "5", "5.00"), val("float", "7.25", "seven"))+`</table:table>`)
	for _, c := range []struct {
		opts gofastcore.Options
		want []string
	}{
		{gofastcore.Options{}, []string{"12.349999", "1,840.582", "29.536178%", "12.349999 €", "5.00", "seven"}},
		{gofastcore.Options{Rounded: true, Cells: true}, []string{"12.35", "1,841", "29.54%", "12.35 €", "5.00", "seven"}},
	} {
		doc, err := Extract(context.Background(), bytes.NewReader(data), int64(len(data)), &c.opts)
		if err != nil {
			t.Fatal(err)
		}
		tb := doc.Parts[0].Blocks[0].Table
		if !slices.Equal(tb.Rows[0], c.want) {
			t.Errorf("rounded %v: %q, want %q", c.opts.Rounded, tb.Rows[0], c.want)
		}
		if c.opts.Rounded && (len(tb.Cells) == 0 || tb.Cells[0].Value != "12.349999") {
			t.Errorf("the stored value: %+v", tb.Cells)
		}
	}
}

// The data of a chart follows the same rule.
func TestFullPrecisionChart(t *testing.T) {
	data := textDoc(t, "", `<text:p><draw:frame draw:name="C"><draw:object><chart:chart chart:class="chart:bar"><table:table table:name="local-table"><table:table-row>`+
		`<table:table-cell office:value-type="string"><text:p>1.5</text:p></table:table-cell>`+
		`<table:table-cell office:value-type="float" office:value="12.349999"><text:p>12.35</text:p></table:table-cell>`+
		`<table:table-cell office:value-type="float" office:value="NaN"><text:p>NaN</text:p></table:table-cell>`+
		`</table:table-row></table:table></chart:chart></draw:object></draw:frame></text:p>`)
	for rounded, want := range map[bool][]string{false: {"1.5", "12.349999", "NaN"}, true: {"1.5", "12.35", "NaN"}} {
		doc, err := Extract(context.Background(), bytes.NewReader(data), int64(len(data)), &gofastcore.Options{Rounded: rounded})
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, b := range doc.Parts[0].Blocks {
			if b.Table != nil && b.Attrs[gofastcore.AttrRole] == gofastcore.RoleChart {
				found = true
				if !slices.Equal(b.Table.Rows[0], want) {
					t.Errorf("rounded %v: %q, want %q", rounded, b.Table.Rows[0], want)
				}
			}
		}
		if !found {
			t.Error("no chart")
		}
	}
}

// With Options.Cells, every cell whose office:value-type states a number,
// a date, a time or a truth value has its type in Table.Cells, as
// go-fast-ooxml and go-fast-msbin give it, and its value only where its
// text does not show it in full. A cell of text has no entry, nor has a
// cell with a value type and nothing else.
func TestCellTypeOfEveryStoredValue(t *testing.T) {
	val := func(vt, attr, value, text string) string {
		return `<table:table-cell office:value-type="` + vt + `" office:` + attr + `="` + value + `"><text:p>` + text + `</text:p></table:table-cell>`
	}
	rows := row(val("float", "value", "5", "5"), val("float", "value", "1234.5", "1,234.50"), val("percentage", "value", "0.5", "50%"),
		val("currency", "value", "12", "12"), val("currency", "value", "12", "12.00 €")) +
		row(val("date", "date-value", "2026-03-04", "4 March 2026"), val("date", "date-value", "2026-03-04T10:00:00", "4 March"),
			val("time", "time-value", "PT14H30M00S", "14:30"), val("boolean", "boolean-value", "true", "TRUE"), val("boolean", "boolean-value", "false", "FALSE")) +
		row(cell("text"), cell("text", `office:value-type="string"`), val("string", "string-value", "text", "text"), val("made-up", "value", "5", "5"),
			`<table:table-cell office:value-type="float"><text:p>no value</text:p></table:table-cell>`) +
		row(`<table:table-cell office:value-type="float" office:value="7"/>`, `<table:table-cell table:formula="of:=A1+2" office:value-type="float" office:value="7"><text:p>7</text:p></table:table-cell>`,
			`<table:table-cell table:number-columns-repeated="2" office:value-type="float" office:value="8"><text:p>8</text:p></table:table-cell>`, cell("end")) +
		row(cell("m", `table:number-columns-spanned="2"`), `<table:covered-table-cell office:value-type="float" office:value="9"><text:p>9</text:p></table:covered-table-cell>`,
			`<table:table-cell office:value-type="float"/>`, `<table:table-cell office:value-type="date"><text:p/></table:table-cell>`, cell("end"))
	data := sheetDoc(t, `<table:table table:name="S">`+rows+`</table:table>`)
	wantTable := `A1:E5 inferred [["5" "1,234.50" "50%" "12" "12.00 €"] ["2026-03-04" "2026-03-04T10:00:00" "14:30:00" "TRUE" "FALSE"] ["text" "text" "text" "5" "no value"] ["7" "7" "8" "8" "end"] ["m" "9" "" "" "end"]] header 0 merges [{Row:4 Col:0 RowSpan:1 ColSpan:2}] display []`
	want := []string{
		`0,0 formula="" type=number value=""`,
		`0,1 formula="" type=number value="1234.5"`,
		`0,2 formula="" type=number value="0.5"`,
		`0,3 formula="" type=number value=""`,
		`0,4 formula="" type=number value="12"`,
		`1,0 formula="" type=date value=""`,
		`1,1 formula="" type=date value=""`,
		`1,2 formula="" type=date value="PT14H30M00S"`,
		`1,3 formula="" type=bool value="true"`,
		`1,4 formula="" type=bool value="false"`,
		`2,4 formula="" type=number value=""`,
		`3,0 formula="" type=number value=""`,
		`3,1 formula="of:=A1+2" type=number value=""`,
		`3,2 formula="" type=number value=""`,
		`3,3 formula="" type=number value=""`,
		`4,1 formula="" type=number value=""`,
	}
	off := extract(t, data, nil)
	on := extract(t, data, &gofastcore.Options{Cells: true})
	tables, details := sheetTables(off)
	if len(tables) != 1 || tables[0] != wantTable || len(details) != 0 {
		t.Errorf("without Cells: tables %q, details %q", tables, details)
	}
	tables, details = sheetTables(on)
	if len(tables) != 1 || tables[0] != wantTable {
		t.Errorf("with Cells: tables %q", tables)
	}
	for i := range details {
		details[i] = strings.TrimPrefix(details[i], "A1:E5 ")
	}
	if strings.Join(details, "\n") != strings.Join(want, "\n") {
		t.Errorf("details\n%s\nwant\n%s", strings.Join(details, "\n"), strings.Join(want, "\n"))
	}
	if on.Markdown() != off.Markdown() || on.Text() != off.Text() {
		t.Error("the Markdown or the text differs with Cells")
	}
	// An entry with a type alone takes DetailCost from the text budget
	// (go-fast-core's rule since v0.9.1), and its cell counts against
	// MaxCells once, as without the option: a sheet of ten numbers, each
	// shown in full, is the block, its row, and ten cells of one byte
	// with an entry each.
	ten := sheetDoc(t, `<table:table table:name="S">`+row(`<table:table-cell table:number-columns-repeated="10" office:value-type="float" office:value="5"><text:p>5</text:p></table:table-cell>`)+`</table:table>`)
	if _, details := sheetTables(extract(t, ten, &gofastcore.Options{Cells: true})); len(details) != 10 {
		t.Errorf("ten numbers: %d entries", len(details))
	}
	if with, want := minTextLimit(t, ten, true), int64(gofastcore.BlockCost+gofastcore.RowCost+10*(gofastcore.CellCost+1+gofastcore.DetailCost)); with != want {
		t.Errorf("ten numbers need a text budget of %d with Cells, want %d", with, want)
	}
	for _, cells := range []bool{false, true} {
		for max, cut := range map[int64]bool{10: false, 9: true} {
			doc, err := (&Extractor{MaxCells: max}).Extract(t.Context(), bytes.NewReader(ten), int64(len(ten)), &gofastcore.Options{Cells: cells})
			if err != nil {
				t.Fatal(err)
			}
			if got := hasWarning(doc, gofastcore.WarnLimitExceeded); got != cut {
				t.Errorf("ten numbers, MaxCells %d, Cells %v: limit.exceeded %v, want %v", max, cells, got, cut)
			}
		}
	}
}
