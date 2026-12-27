// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastodf

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-core/limittest"
)

// skipRows skips the tests of tables of millions of rows with -short, and
// under the race detector: it makes them ten times slower, half a minute of
// the suite, and has nothing to find in them, each table being read on
// one goroutine. CI runs them, at both limits, in a step of their own
// without it.
func skipRows(t *testing.T) {
	t.Helper()
	if testing.Short() {
		t.Skip("reads tables of two million rows")
	}
	if limittest.Race {
		t.Skip("reads tables of two million rows on one goroutine: run without -race")
	}
}

// A table of many small rows takes its rows from the text budget, in
// every reader of tables: go-fast-core's limittest.CheckRows reads two
// million rows of one empty cell, of one cell of one byte and of no cell
// under a limit of 4 and of 16 MiB, and fails where the document keeps
// more rows than the limit holds at gofastcore.RowCost a row, or holds
// more memory than the limit allows. As every case about the text limit
// of this library, it sets the decompression limit to the same value
// (TestAmplification).
//
// What a format cannot say is written as near as it can be, and the
// memory the reading holds is measured all the same:
//   - A table in which no cell has text gives no block, and its rows
//     past the last that has text give none, in every reader. The rows
//     of one empty cell therefore follow one row whose cell is "x": they
//     are read and held, and the table is that one row.
//   - A row of no cell is a table:table-row with nothing in it, which
//     gives no table. No row is kept, as CheckRows allows.
//   - A sheet has no empty cell (a cell with no text is not kept), so
//     its table is that one row too.
//
// A text document's table is read once more under the text limit alone,
// the decompression limit left at its default: its rows wait for the
// table to be made, and are read only while what they will take of the
// budget is left (tableIn.held). Reading every row held some 700 MiB
// under either limit.
//
// What limittest counts as held is the heap, garbage not yet collected
// included, so these checks hold at any setting of the collector only
// if the reader leaves little garbage: with GOGC=off what is held is all
// that was allocated. They pass at the default, GOGC=5 and GOGC=off
// (the most allocated: 220 MiB of the 288 allowed at 16 MiB).
//
// It is not run under the race detector (skipRows).
func TestTextLimitRows(tt *testing.T) {
	skipRows(tt)
	for _, c := range []struct {
		name string
		mime string
		// head and tail stand around the rows in content.xml.
		head, tail string
	}{
		{"odt", textMIME, contentHead() + `<office:text><table:table table:name="T">`, `</table:table></office:text>` + contentTail},
		{"odp", slideMIME, contentHead() + `<office:presentation><draw:page draw:name="p"><draw:frame svg:width="20cm" svg:height="10cm"><table:table>`, `</table:table></draw:frame></draw:page></office:presentation>` + contentTail},
		{"odg", drawMIME, contentHead() + `<office:drawing><draw:page draw:name="p"><draw:frame svg:width="20cm" svg:height="10cm"><table:table>`, `</table:table></draw:frame></draw:page></office:drawing>` + contentTail},
		{"ods", sheetMIME, contentHead() + `<office:spreadsheet><table:table table:name="S">`, `</table:table></office:spreadsheet>` + contentTail},
	} {
		inputs := map[string][]byte{}
		for _, r := range limittest.SmallRows {
			inputs[r.Name] = rowsPackage(c.mime, c.head, c.tail, rowXML(r, ""), r.Count, r.Cells > 0 && r.Text == "")
		}
		check := func(name string, decoded bool) {
			limittest.CheckRows(tt, name, func(r limittest.Rows, limit int64) (int, error) {
				tables, err := tablesKept(inputs[r.Name], limit, decoded)
				kept := 0
				for _, t := range tables {
					kept += len(t.Rows)
				}
				return kept, err
			})
		}
		check(c.name, true)
		if c.mime == textMIME {
			check(c.name+", the text limit alone", false)
		}
	}
}

// A cell's detail takes gofastcore.DetailCost from the text budget, in
// each reader that gives details: a sheet's cells with Options.Cells
// (rows of numbers, each with its type as a detail and no string), and
// the cells of a text document's table that are links, with
// Options.Spans (each with its address as a detail). It is not run under
// the race detector (skipRows).
func TestTextLimitDetails(tt *testing.T) {
	skipRows(tt)
	for _, c := range []struct {
		name       string
		mime       string
		head, tail string
		cell       string
	}{
		{"ods", sheetMIME, contentHead() + `<office:spreadsheet><table:table table:name="S">`, `</table:table></office:spreadsheet>` + contentTail,
			`<table:table-cell office:value-type="float" office:value="1"><text:p>1</text:p></table:table-cell>`},
		{"odt", textMIME, contentHead() + `<office:text><table:table table:name="T">`, `</table:table></office:text>` + contentTail,
			`<table:table-cell><text:p><text:a xlink:href="h">1</text:a></text:p></table:table-cell>`},
	} {
		inputs := map[string][]byte{}
		for _, r := range limittest.DetailRows {
			inputs[r.Name] = rowsPackage(c.mime, c.head, c.tail, rowXML(r, c.cell), r.Count, false)
		}
		limittest.CheckDetails(tt, c.name, func(r limittest.Rows, limit int64) ([]*gofastcore.Table, error) {
			return tablesKept(inputs[r.Name], limit, true)
		})
	}
}

// contentHead and contentTail stand around the body of a content.xml.
func contentHead() string {
	return `<?xml version="1.0" encoding="UTF-8"?><office:document-content` + namespaces + ` office:version="1.3"><office:body>`
}

const contentTail = `</office:body></office:document-content>`

// rowXML is one row of r: r.Cells cells of r.Text, each written as cell
// where cell is given.
func rowXML(r limittest.Rows, cell string) string {
	if cell == "" {
		cell = `<table:table-cell/>`
		if r.Text != "" {
			cell = `<table:table-cell><text:p>` + r.Text + `</text:p></table:table-cell>`
		}
	}
	return `<table:table-row>` + strings.Repeat(cell, r.Cells) + `</table:table-row>`
}

// rowsPackage is a package of the media type whose content.xml is head,
// row count times and tail, deflated without holding it; with first, the
// rows follow one whose cell is "x".
func rowsPackage(mime, head, tail, row string, count int, first bool) []byte {
	if first {
		head += `<table:table-row><table:table-cell><text:p>x</text:p></table:table-cell></table:table-row>`
	}
	return pack(mime, "", limittest.Member{Name: "content.xml", Big: &limittest.Repeat{Head: []byte(head), Body: []byte(row), Count: int64(count), Tail: []byte(tail)}})
}

// tablesKept reads data under a text limit, and with decoded a
// decompression limit of the same, with all that makes a table cost most
// (the details of cells, links), and returns the tables kept.
func tablesKept(data []byte, limit int64, decoded bool) ([]*gofastcore.Table, error) {
	o := &gofastcore.Options{Cells: true, Spans: true, Limits: gofastcore.Limits{MaxTextBytes: limit}}
	if decoded {
		o.Limits.MaxDecodedBytes = limit
	}
	doc, err := Extract(context.Background(), bytes.NewReader(data), int64(len(data)), o)
	if err != nil {
		return nil, err
	}
	if err := doc.Validate(); err != nil {
		return nil, err
	}
	var tables []*gofastcore.Table
	for _, p := range doc.Parts {
		for _, b := range p.Blocks {
			if b.Table != nil {
				tables = append(tables, b.Table)
			}
		}
	}
	return tables, nil
}

// A table takes from the text budget what go-fast-core's rule says: a
// document whose blocks are a table cost what its blocks do
// (limittest.TableCost for a table, BlockCost and the text for another
// block), is whole under that limit and cut under one byte less. The
// cases: a text table with a link, rows of one, two and three cells
// (each row as wide as the widest); a table in a cell of another, whose
// text is the cell's; a chart's table, which takes its attributes too;
// and a table on a master page, given on each of two slides. The
// address of a link in a cell is taken once more than the rule asks:
// with the paragraph the cell's text is read from, as the address of
// any link is taken where it is read, and with the cell's detail.
func TestTableCostExact(t *testing.T) {
	link := `<table:table-cell><text:p><text:a xlink:href="h">b</text:a></text:p></table:table-cell>`
	text := `<table:table table:name="T"><table:table-row>` + cell("a") + link + `</table:table-row>` +
		`<table:table-row>` + cell("cc") + `</table:table-row>` +
		`<table:table-row>` + cell("d") + cell("e") + cell("f") + `</table:table-row></table:table>`
	nested := `<table:table table:name="O"><table:table-row>` + cell("x") +
		`<table:table-cell><table:table table:name="I"><table:table-row>` + cell("in") + cell("ner") + `</table:table-row></table:table></table:table-cell>` +
		`</table:table-row></table:table>`
	chartContent := `<?xml version="1.0" encoding="UTF-8"?><office:document-content` + namespaces + ` office:version="1.3"><office:body><office:chart>` +
		`<chart:chart chart:class="chart:bar"><table:table table:name="local-table"><table:table-rows>` +
		`<table:table-row>` + cell("", `office:value-type="string"`) + cell("Q1", `office:value-type="string"`) + `</table:table-row>` +
		`<table:table-row>` + cell("x", `office:value-type="string"`) + cell("1", `office:value-type="float" office:value="1"`) + `</table:table-row>` +
		`</table:table-rows></table:table></chart:chart></office:chart></office:body></office:document-content>`
	chart := pkg(t, textMIME, member{name: "content.xml", data: content("", `<text:p><draw:frame draw:name="C"><draw:object xlink:href="./Object 1"/></draw:frame></text:p>`)},
		member{name: "Object 1/content.xml", data: chartContent})
	master := `<style:master-page style:name="M" style:page-layout-name="PM1"><draw:frame svg:x="1cm" svg:y="1cm" svg:width="8cm" svg:height="2cm"><table:table>` +
		`<table:table-row>` + cell("m") + cell("n") + `</table:table-row></table:table></draw:frame></style:master-page>`
	styles := stylesXML("", `<style:page-layout style:name="PM1"><style:page-layout-properties fo:page-width="28cm" fo:page-height="20cm"/></style:page-layout>`, master)
	slides := bodyDoc(t, slideMIME, "", `<office:presentation><draw:page draw:master-page-name="M"/><draw:page draw:master-page-name="M"/></office:presentation>`,
		member{name: "styles.xml", data: styles})
	for _, c := range []struct {
		name string
		data []byte
		more int // taken beyond the rule
	}{
		{"a text table with a link", textDoc(t, "", text), len("h")},
		{"a table in a cell", textDoc(t, "", nested), 0},
		{"a chart's table", chart, 0},
		{"a table on a master page", slides, 0},
	} {
		opts := func(limit int64) *gofastcore.Options {
			return &gofastcore.Options{Spans: true, Cells: true, Limits: gofastcore.Limits{MaxTextBytes: limit}}
		}
		doc := extract(t, c.data, opts(0))
		want := int64(c.more)
		tables := 0
		for _, p := range doc.Parts {
			for _, b := range p.Blocks {
				if b.Table == nil {
					want += int64(gofastcore.BlockCost + len(b.Text) + len(b.Marker))
					continue
				}
				tables++
				want += limittest.TableCost(b.Table)
				if b.Attrs[gofastcore.AttrRole] == gofastcore.RoleChart {
					for _, v := range b.Attrs {
						want += int64(len(v))
					}
				}
			}
		}
		if tables == 0 {
			t.Fatalf("%s: no table: %+v", c.name, doc.Parts)
		}
		if w := warningOf(doc, gofastcore.WarnLimitExceeded); w != nil {
			t.Fatalf("%s: %s", c.name, w.Message)
		}
		if w := warningOf(extract(t, c.data, opts(want)), gofastcore.WarnLimitExceeded); w != nil {
			t.Errorf("%s: cut under a limit of what its blocks cost (%d): %s", c.name, want, w.Message)
		}
		if !hasWarning(extract(t, c.data, opts(want-1)), gofastcore.WarnLimitExceeded) {
			t.Errorf("%s: whole under a limit of %d, a byte less than its blocks cost", c.name, want-1)
		}
	}
}
