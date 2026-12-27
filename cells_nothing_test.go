// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastodf

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/go-fast-docs/go-fast-core"
)

// The cells of a sheet that show nothing and hold something: the formula
// ="" as LibreOffice Calc stores it (no value type, and an empty
// paragraph), a formula whose result the file states as text, and empty,
// and a formula with no value type and no paragraph. The first has a
// result, the empty display the file states; the last is stored without
// one, and is the one table.formula_no_value counts.
const (
	calcEmpty   = `<table:table-cell table:formula="of:=&quot;&quot;"><text:p/></table:table-cell>`
	emptyResult = `<table:table-cell table:formula="of:=&quot;&quot;" office:value-type="string"/>`
	noResult    = `<table:table-cell table:formula="of:=Z9"/>`
)

// sheetTables gives a sheet's tables, each as its range, origin, text,
// header rows, merges and what it declares, and the entries of their
// cells.
func sheetTables(doc *gofastcore.Document) (tables, details []string) {
	for _, b := range doc.Parts[0].Blocks {
		if b.Table == nil {
			continue
		}
		t := b.Table
		tables = append(tables, strings.TrimSpace(fmt.Sprintf("%s %s %q %s", b.Loc.Range, b.Origin, t.Rows, b.Display)))
		if t.HeaderRows != 0 || len(t.Merges) != 0 || len(t.Display) != 0 {
			tables[len(tables)-1] += fmt.Sprintf(" header %d merges %+v display %+v", t.HeaderRows, t.Merges, t.Display)
		}
		for _, d := range t.Cells {
			details = append(details, fmt.Sprintf("%s %d,%d formula=%q type=%s value=%q", b.Loc.Range, d.Row, d.Col, d.Formula, d.Type, d.Value))
		}
	}
	return tables, details
}

func row(cells ...string) string {
	return `<table:table-row>` + strings.Join(cells, "") + `</table:table-row>`
}

// With Options.Cells, a cell that shows nothing keeps what it holds: a
// formula whose result the file states as text, and empty, its formula
// and type; a formula the file states no result for its formula, and no
// type, as the file gives none. The text the cell shows
// stays empty, and the tables are as without the option; such cells
// outside every table make tables among themselves, of empty cells, in
// reading order.
func TestCellDetailsOfCellsThatShowNothing(t *testing.T) {
	num := func(n string) string {
		return `<table:table-cell office:value-type="float" office:value="` + n + `" table:formula="of:=` + n + `"><text:p>` + n + `</text:p></table:table-cell>`
	}
	gap := func(n int) string { return fmt.Sprintf(`<table:table-cell table:number-columns-repeated="%d"/>`, n) }
	skip := func(n int) string {
		return fmt.Sprintf(`<table:table-row table:number-rows-repeated="%d"><table:table-cell/></table:table-row>`, n)
	}
	kinds := []struct {
		name, cell, entry string
	}{
		{"as LibreOffice Calc stores it", calcEmpty, `formula="of:=\"\"" type= value=""`},
		{"the empty string", emptyResult, `formula="of:=\"\"" type=text value=""`},
		{"no result", noResult, `formula="of:=Z9" type= value=""`},
	}
	cases := []struct {
		name string
		rows func(x string) string
		// The tables without the option, the tables the option adds, in
		// the order of all, and the entries with the option; X stands
		// for the entry of the cell that shows nothing.
		plain, lone []string
		order       []int // with the option: an index of plain, or -1-i for lone[i]
		details     []string
	}{
		{"in a table", func(x string) string { return row(cell("a"), cell("b"), cell("c")) + row(num("1"), x, num("2")) },
			[]string{`A1:C2 inferred [["a" "b" "c"] ["1" "" "2"]]`}, nil, []int{0},
			[]string{`A1:C2 1,0 formula="of:=1" type=number value=""`, `A1:C2 1,1 X`, `A1:C2 1,2 formula="of:=2" type=number value=""`}},
		{"alone", func(x string) string { return row(cell("a")) + skip(3) + row(gap(3), x) },
			[]string{`A1 inferred [["a"]]`}, []string{`D5 inferred [[""]]`}, []int{0, -1},
			[]string{`D5 0,0 X`}},
		{"the only cell of a sheet", func(x string) string { return skip(1) + row(gap(1), x) },
			nil, []string{`B2 inferred [[""]]`}, []int{-1},
			[]string{`B2 0,0 X`}},
		{"a column of ten", func(x string) string {
			return strings.Replace(row(x), `<table:table-row>`, `<table:table-row table:number-rows-repeated="10">`, 1)
		},
			nil, []string{`A1:A10 inferred [[""] [""] [""] [""] [""] [""] [""] [""] [""] [""]]`}, []int{-1},
			[]string{`A1:A10 0,0 X`, `A1:A10 1,0 X`, `A1:A10 2,0 X`, `A1:A10 3,0 X`, `A1:A10 4,0 X`, `A1:A10 5,0 X`, `A1:A10 6,0 X`, `A1:A10 7,0 X`, `A1:A10 8,0 X`, `A1:A10 9,0 X`}},
		{"between two values in a row", func(x string) string { return row(cell("1"), x, cell("2")) },
			[]string{`A1 inferred [["1"]]`, `C1 inferred [["2"]]`}, []string{`B1 inferred [[""]]`}, []int{0, -1, 1},
			[]string{`B1 0,0 X`}},
		{"between two values in a column", func(x string) string { return row(cell("1")) + row(x) + row(cell("2")) },
			[]string{`A1 inferred [["1"]]`, `A3 inferred [["2"]]`}, []string{`A2 inferred [[""]]`}, []int{0, -1, 1},
			[]string{`A2 0,0 X`}},
		{"beside a table and in it", func(x string) string { return row(cell("a"), cell("b"), gap(1), x) + row(cell("c"), x, gap(1), x) },
			[]string{`A1:B2 inferred [["a" "b"] ["c" ""]]`}, []string{`D1:D2 inferred [[""] [""]]`}, []int{0, -1},
			[]string{`A1:B2 1,1 X`, `D1:D2 0,0 X`, `D1:D2 1,0 X`}},
	}
	for _, k := range kinds {
		for _, c := range cases {
			data := sheetDoc(t, `<table:table table:name="S">`+c.rows(k.cell)+`</table:table>`)
			off := extract(t, data, nil)
			on := extract(t, data, &gofastcore.Options{Cells: true})
			name := k.name + ", " + c.name
			tables, details := sheetTables(off)
			if strings.Join(tables, "\n") != strings.Join(c.plain, "\n") || len(details) != 0 {
				t.Errorf("%s, without Cells: tables\n%s\nwant\n%s\ndetails %q", name, strings.Join(tables, "\n"), strings.Join(c.plain, "\n"), details)
			}
			var want []string
			for _, i := range c.order {
				if i >= 0 {
					want = append(want, c.plain[i])
				} else {
					want = append(want, c.lone[-1-i])
				}
			}
			var wantDetails []string
			for _, d := range c.details {
				wantDetails = append(wantDetails, strings.Replace(d, "X", k.entry, 1))
			}
			tables, details = sheetTables(on)
			if strings.Join(tables, "\n") != strings.Join(want, "\n") {
				t.Errorf("%s, with Cells: tables\n%s\nwant\n%s", name, strings.Join(tables, "\n"), strings.Join(want, "\n"))
			}
			if strings.Join(details, "\n") != strings.Join(wantDetails, "\n") {
				t.Errorf("%s, with Cells: details\n%s\nwant\n%s", name, strings.Join(details, "\n"), strings.Join(wantDetails, "\n"))
			}
			// The tables of the cells that show something are the same
			// blocks, but for the entries of their cells.
			var shown []gofastcore.Block
			for _, b := range on.Parts[0].Blocks {
				if b.Table == nil || strings.Trim(fmt.Sprint(b.Table.Rows), "[] ") == "" {
					continue
				}
				tb := *b.Table
				tb.Cells = nil
				b.Table = &tb
				shown = append(shown, b)
			}
			var plain []gofastcore.Block
			for _, b := range off.Parts[0].Blocks {
				if b.Table != nil {
					plain = append(plain, b)
				}
			}
			if !reflect.DeepEqual(shown, plain) {
				t.Errorf("%s: the tables with Cells\n%+v\nwithout\n%+v", name, shown, plain)
			}
			if on.Markdown() != off.Markdown() || on.Text() != off.Text() {
				t.Errorf("%s: the Markdown or the text differs with Cells:\n%q\n%q", name, on.Markdown(), off.Markdown())
			}
			// A formula whose result the file states as text, or whose
			// displayed text it states as nothing (an empty paragraph),
			// has a result; one with no value and no paragraph is
			// counted, the same with and without Cells.
			count := strings.Count(c.rows("X"), "X")
			if strings.Contains(c.name, "ten") {
				count = 10
			}
			for _, doc := range []*gofastcore.Document{off, on} {
				w := warningOf(doc, gofastcore.WarnTableFormulaNoValue)
				switch {
				case k.cell != noResult && w != nil:
					t.Errorf("%s: %+v", name, w)
				case k.cell == noResult && (w == nil || !strings.HasPrefix(w.Message, fmt.Sprintf("%d formula", count))):
					t.Errorf("%s: want %d formulas without a result, got %+v", name, count, w)
				}
			}
		}
	}
}

// A cell that shows nothing given as a table of its own is declared
// hidden in a hidden row or column, as any table's cells are, and takes
// from the text budget: past it, the sheet is cut off and limit.exceeded
// says so.
func TestLoneCellThatShowsNothing(t *testing.T) {
	for _, x := range []string{calcEmpty, emptyResult, noResult} {
		entry := `{Row:0 Col:0 Href: Formula:of:="" Type:text Value:}`
		switch x {
		case calcEmpty:
			entry = `{Row:0 Col:0 Href: Formula:of:="" Type: Value:}`
		case noResult:
			entry = `{Row:0 Col:0 Href: Formula:of:=Z9 Type: Value:}`
		}
		sheets := map[string]string{
			`<table:table-row table:number-rows-repeated="3"><table:table-cell/></table:table-row>` +
				`<table:table-row table:visibility="collapse"><table:table-cell/>` + x + `</table:table-row>`: `B4 hidden [[""]] [{Row:0 Col:0 RowSpan:1 ColSpan:1 Display:hidden}] [` + entry + `]`,
			`<table:table-column/><table:table-column table:visibility="collapse"/>` +
				`<table:table-row table:number-rows-repeated="3"><table:table-cell/></table:table-row>` +
				`<table:table-row><table:table-cell/>` + x + `</table:table-row>`: `B4 hidden [[""]] [{Row:0 Col:0 RowSpan:1 ColSpan:1 Display:hidden}] [` + entry + `]`,
			`<table:table-row table:number-rows-repeated="3"><table:table-cell/></table:table-row>` +
				`<table:table-row><table:table-cell/>` + x + `</table:table-row>`: `B4  [[""]] [] [` + entry + `]`,
		}
		for sheet, want := range sheets {
			data := sheetDoc(t, `<table:table table:name="S">`+sheet+`</table:table>`)
			doc := extract(t, data, &gofastcore.Options{Cells: true})
			var got []string
			for _, b := range doc.Parts[0].Blocks {
				if b.Table != nil {
					got = append(got, fmt.Sprintf("%s %s %q %+v %+v", b.Loc.Range, b.Display, b.Table.Rows, b.Table.Display, b.Table.Cells))
				}
			}
			if strings.Join(got, "\n") != want {
				t.Errorf("got\n%s\nwant\n%s", strings.Join(got, "\n"), want)
			}
			// What the table takes: its block, its row, its cell, and its
			// entry with the formula.
			formula := `of:=""`
			if x == noResult {
				formula = `of:=Z9`
			}
			on := minTextLimit(t, data, true)
			if want := int64(gofastcore.BlockCost + gofastcore.RowCost + gofastcore.CellCost + gofastcore.DetailCost + len(formula)); on != want {
				t.Errorf("the table takes %d from the text budget, want %d", on, want)
			}
			doc = extract(t, data, &gofastcore.Options{Cells: true, Limits: gofastcore.Limits{MaxTextBytes: on - 1}})
			for _, b := range doc.Parts[0].Blocks {
				if b.Table != nil {
					t.Errorf("a table past the budget: %+v", b)
				}
			}
			if !hasWarning(doc, gofastcore.WarnLimitExceeded) {
				t.Errorf("no limit.exceeded: %+v", doc.AllWarnings())
			}
		}
	}
}

// minTextLimit is the least MaxTextBytes at which data is read whole.
func minTextLimit(t *testing.T, data []byte, cells bool) int64 {
	t.Helper()
	lo, hi := int64(1), int64(1<<20)
	for lo < hi {
		mid := (lo + hi) / 2
		if hasWarning(extract(t, data, &gofastcore.Options{Cells: cells, Limits: gofastcore.Limits{MaxTextBytes: mid}}), gofastcore.WarnLimitExceeded) {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	return lo
}

// In a table, the entries of the cells that show nothing take from the
// text budget what they hold, with the table's other cells.
func TestCellThatShowsNothingInATableTakesFromTheBudget(t *testing.T) {
	formula := "of:=" + strings.Repeat("9", 500)
	data := sheetDoc(t, `<table:table table:name="S">`+row(cell("a"), `<table:table-cell table:formula="`+formula+`" office:value-type="string"/>`, cell("b"))+row(cell("c"), cell("d"), cell("e"))+`</table:table>`)
	// The block, its two rows, its six cells, the text of five, and
	// the entry with the formula.
	on := minTextLimit(t, data, true)
	if want := int64(gofastcore.BlockCost + 2*gofastcore.RowCost + 6*gofastcore.CellCost + 5 + gofastcore.DetailCost + len(formula)); on != want {
		t.Errorf("the table takes %d from the text budget, want %d", on, want)
	}
	// A byte less, the sheet is cut off before its second row, and the
	// table of both is not given: what is given of the first row stands
	// on its own, the cell that shows nothing in no table.
	tables, details := sheetTables(extract(t, data, &gofastcore.Options{Cells: true, Limits: gofastcore.Limits{MaxTextBytes: on - 1}}))
	if strings.Contains(strings.Join(tables, "\n"), `"c"`) || len(details) != 0 {
		t.Errorf("past the budget: %q %q", tables, details)
	}
}

// A cell a merge spans from, empty, is a cell of its table with and
// without Options.Cells, and keeps its entry there.
func TestMergedCellThatShowsNothing(t *testing.T) {
	data := sheetDoc(t, `<table:table table:name="S">`+row(cell("a"),
		`<table:table-cell table:formula="of:=&quot;&quot;" office:value-type="string" table:number-columns-spanned="2"/>`, `<table:covered-table-cell/>`)+`</table:table>`)
	want := `A1:C1 inferred [["a" "" ""]] header 0 merges [{Row:0 Col:1 RowSpan:1 ColSpan:2}] display []`
	tables, details := sheetTables(extract(t, data, nil))
	if strings.Join(tables, "\n") != want || len(details) != 0 {
		t.Errorf("without Cells: %q %q", tables, details)
	}
	tables, details = sheetTables(extract(t, data, &gofastcore.Options{Cells: true}))
	if strings.Join(tables, "\n") != want || strings.Join(details, "\n") != `A1:C1 0,1 formula="of:=\"\"" type=text value=""` {
		t.Errorf("with Cells: %q %q", tables, details)
	}
}

// table.formula_no_value goes by what the file states of the cell's
// displayed text, as a value shown as nothing does: a formula with no
// value whose cell has a paragraph with nothing in it (the formula =""
// as LibreOffice Calc stores it) has a result, the empty display, and is
// not counted; one with no paragraph at all is stored without a result,
// and counted. A sheet with both counts the second only. The entry is
// the same in both cases: the formula, and no type, as the file states
// none.
func TestFormulaWithAnEmptyParagraphHasAResult(t *testing.T) {
	sheet := func(name string, cells ...string) string {
		return `<table:table table:name="` + name + `">` + row(cells...) + `</table:table>`
	}
	data := sheetDoc(t, sheet("paragraph", calcEmpty)+sheet("none", noResult)+sheet("both", calcEmpty, noResult, calcEmpty, noResult)+
		sheet("typed", `<table:table-cell table:formula="of:=Z9" office:value-type="float"><text:p/></table:table-cell>`,
			`<table:table-cell table:formula="of:=Z9" office:value-type="float"/>`))
	want := []string{"", "1 formulas", "2 formulas", "1 formulas"}
	for _, cells := range []bool{false, true} {
		doc := extract(t, data, &gofastcore.Options{Cells: cells})
		for i, p := range doc.Parts[:4] {
			got := ""
			for _, w := range p.Warnings {
				if w.Code == gofastcore.WarnTableFormulaNoValue {
					got = w.Message
				}
			}
			if want[i] == "" && got != "" || want[i] != "" && !strings.HasPrefix(got, want[i]+" ") {
				t.Errorf("Cells %v, sheet %s: warning %q, want %q", cells, p.Name, got, want[i])
			}
		}
		if !cells {
			continue
		}
		var got []string
		for _, p := range doc.Parts[:2] {
			for _, b := range p.Blocks {
				if b.Table != nil {
					got = append(got, fmt.Sprintf("%s %q %+v", b.Loc.Range, b.Table.Rows, b.Table.Cells))
				}
			}
		}
		if w := "A1 [[\"\"]] [{Row:0 Col:0 Href: Formula:of:=\"\" Type: Value:}]\nA1 [[\"\"]] [{Row:0 Col:0 Href: Formula:of:=Z9 Type: Value:}]"; strings.Join(got, "\n") != w {
			t.Errorf("entries\n%s\nwant\n%s", strings.Join(got, "\n"), w)
		}
	}
}
