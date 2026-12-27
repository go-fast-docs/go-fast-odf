// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package odt

import (
	"strconv"

	"github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-core/clean"
	"github.com/go-fast-docs/go-fast-core/xmlscan"
	"github.com/go-fast-docs/go-fast-odf/internal/ns"
)

// maxCols bounds the columns of a table. A text document's table has a
// few; repetition attributes can ask for billions.
const maxCols = 1 << 14

// maxRepeat bounds what one repetition attribute may ask for.
const maxRepeat = 1 << 20

type cellIn struct {
	text             string
	href             string // where the cell links to, with Options.Spans: its first link
	hidden           gofastcore.Display
	repeat           int
	colSpan, rowSpan int
}

type rowIn struct {
	cells  []cellIn
	repeat int
	header bool
	hidden gofastcore.Display
	// from and length are its element's place in the stream the table
	// is in (Table.RowLocs, the table's Loc.Path), which its repetitions
	// share: two numbers, not a Location, while the rows wait for their
	// table, so that a table of many rows holds less than they cost.
	from, length int64
	// after are the blocks its cells hold that are not their text (notes,
	// comments, drawings): they follow the table when the row is given.
	after []gofastcore.Block
}

type tableIn struct {
	loc  gofastcore.Location // its element's place
	rows []rowIn
	cols []gofastcore.Display // per column, as far as declared
	// given is how many of rows buildTable gave a copy of: those past a
	// cut are not given, nor what their cells hold besides their text.
	given int
	// colStyles is each column's default cell style
	// (table:default-cell-style-name), as far as declared.
	colStyles []string
	// declared: the table has table:table-header-rows. firstRow: its
	// first row is its header unless it declares header rows (a table in
	// a frame whose template styles the first row as a header).
	declared, firstRow bool
	// held is what the rows read take from the text budget at the
	// least (rowIn.need), counted in reader.heldRows until the table is
	// made; full says the budget left cannot hold more, and the rows
	// past those read are not read.
	held int64
	full bool
	// read are the counts of the text read in each row that has any
	// (reader.inText), so that a row not given is not counted.
	read []rowCounts
}

// rowCounts are the counts of the text read in row i of a table.
type rowCounts struct {
	i int
	n clean.Counts
}

// unreadRows takes off the counts of the rows of t from the first not
// given on (all, with from 0, for a table not given).
func (r *reader) unreadRows(t *tableIn, from int) {
	for _, rc := range t.read {
		if rc.i >= from {
			r.notGiven(rc.n)
		}
	}
	t.read = nil
}

func repeat(s string) int { return int(min(asked(s), maxRepeat)) }

// asked reads a repetition attribute as the file gives it: at least 1,
// and 1 for a value that is not a number.
func asked(s string) int64 {
	if s == "" {
		return 1 // absent, as most are: no error to make
	}
	n, err := strconv.ParseInt(clean.TrimSpace(s), 10, 64)
	if err != nil || n < 1 {
		return 1
	}
	return n
}

func visibility(v string) gofastcore.Display {
	if v == "collapse" || v == "filter" {
		return gofastcore.DisplayHidden
	}
	return 0
}

// table reads table:table.
func (r *reader) table(c ctxt, dst *[]gofastcore.Block) { r.namedTable(c, "", false, dst) }

// namedTable reads table:table, named by its table:name, else by
// fallback (the name of the frame that holds it). inFrame says the table
// stands directly in a frame (a table of Impress or Draw, or one in a
// frame of a text document): there, a table that declares no header rows
// and says its first row takes the header styles of its template
// (table:use-first-row-styles, as PowerPoint's a:tblPr firstRow) has that
// row as its header.
func (r *reader) namedTable(c ctxt, fallback string, inFrame bool, dst *[]gofastcore.Block) {
	c.cell = false // its cells are a table's, not the sheet cell's
	var cuts int64
	name := r.attr(ns.Table, "name")
	if name == "" {
		name = fallback
	}
	name = cutName(name, &cuts)
	t := &tableIn{firstRow: inFrame && r.attr(ns.Table, "use-first-row-styles") == "true"}
	from := r.at
	r.tableBody(c, t, false)
	t.loc = r.loc(from)
	r.heldRows -= t.held
	if r.stopped {
		r.unreadRows(t, 0)
		return
	}
	// A table whose rows the budget left could not hold is made of the
	// rows read, as far as the budget goes, and the document is cut off
	// there.
	defer func() {
		if t.full {
			r.stop(textCut)
		}
	}()
	b, ok := r.buildTable(t)
	if ok {
		r.unreadRows(t, t.given)
	} else {
		r.unreadRows(t, 0) // no table: its cells' text is not given
	}
	if ok {
		if name != "" {
			b.Attrs = map[string]string{gofastcore.AttrName: name}
			r.lost(capLabel, cuts)
		}
		whole(&b, c.hidden)
		*dst = append(*dst, b) // charged as it was built
	}
	for _, row := range t.rows[:t.given] {
		*dst = append(*dst, row.after...)
	}
}

func (r *reader) tableBody(c ctxt, t *tableIn, header bool) {
	if !r.enter() {
		r.flatRows(c, t, header)
		return
	}
	defer r.leave()
	s := &r.s
	depth := s.Depth()
	for !t.full {
		k := r.next()
		if k == xmlscan.EOF || k == xmlscan.End && s.Depth() < depth {
			return
		}
		if k != xmlscan.Start || !r.alive() {
			continue
		}
		if s.Space() != ns.Table {
			s.Skip()
			continue
		}
		switch string(s.Local()) {
		case "table-column":
			r.tableColumn(t)
		case "table-columns", "table-header-columns", "table-column-group", "table-rows", "table-row-group":
			r.tableBody(c, t, header)
		case "table-header-rows":
			t.declared = true
			r.tableBody(c, t, true)
		case "table-row":
			r.row(c, t, header)
		default:
			s.Skip()
		}
	}
}

// tableColumn reads table:table-column, whose Start is current.
func (r *reader) tableColumn(t *tableIn) {
	n := min(repeat(r.attr(ns.Table, "number-columns-repeated")), maxCols-len(t.cols))
	h := visibility(r.attr(ns.Table, "visibility"))
	def := r.attr(ns.Table, "default-cell-style-name")
	for range n {
		t.cols = append(t.cols, h)
		t.colStyles = append(t.colStyles, def)
	}
	r.s.Skip()
}

func (r *reader) row(c ctxt, t *tableIn, header bool) {
	s := &r.s
	from := r.at
	mark := r.inText
	rows := asked(r.attr(ns.Table, "number-rows-repeated"))
	row := rowIn{repeat: int(min(rows, maxRepeat)), header: header,
		hidden: visibility(r.attr(ns.Table, "visibility"))}
	rowStyle := r.attr(ns.Table, "default-cell-style-name")
	hasText := false
	var lostCols int64 // cells with text past the last column
	width := 0
	depth := s.Depth()
	for {
		k := r.next()
		if k == xmlscan.EOF || k == xmlscan.End && s.Depth() < depth {
			break
		}
		if k != xmlscan.Start || !r.alive() {
			continue
		}
		if s.Space() != ns.Table || (string(s.Local()) != "table-cell" && string(s.Local()) != "covered-table-cell") {
			s.Skip()
			continue
		}
		cols := asked(r.attr(ns.Table, "number-columns-repeated"))
		cell := cellIn{repeat: min(int(min(cols, maxRepeat)), maxCols-width),
			colSpan: repeat(r.attr(ns.Table, "number-columns-spanned")), rowSpan: repeat(r.attr(ns.Table, "number-rows-spanned"))}
		if string(s.Local()) == "covered-table-cell" {
			cell.colSpan, cell.rowSpan = 1, 1
		}
		// The cell's style: its own, else the row's default, else its
		// column's, as a sheet's cell takes it.
		styleName := r.attr(ns.Table, "style-name")
		if styleName == "" {
			styleName = rowStyle
		}
		if styleName == "" && width < len(t.colStyles) {
			styleName = t.colStyles[width]
		}
		inner := ctxt{hidden: c.hidden}
		// The cell's blocks are read into the reader's buffer, which a
		// table in the cell does not share (it finds none), and are
		// done with once flattened.
		content := r.cellBlocks
		r.cellBlocks = nil
		r.blocks(inner, &content)
		text, spans, hid, rest := r.flatten(content, false, false)
		clear(content)
		r.cellBlocks = content[:0]
		if text != "" && styleName != "" {
			// What the cell's style declares (text:display, no ink).
			cs := r.cellStyle(nil, styleName)
			hid |= reasons(&run{eff: cs})
		}
		cell.text, cell.hidden = text, hid
		if r.opts.Spans {
			// Where the cell links to (Table.Cells), as a sheet's cell
			// says it: its first link.
			for _, sp := range spans {
				if sp.Href != "" {
					cell.href = sp.Href
					break
				}
			}
		}
		row.after = append(row.after, rest...)
		if text != "" {
			hasText = true
			lostCols = satAdd(lostCols, cols-int64(max(cell.repeat, 0)))
		}
		if cell.repeat <= 0 {
			continue // past the last column kept
		}
		width += cell.repeat
		row.cells = append(row.cells, cell)
	}
	if hasText {
		r.lost(capTableCols, satMul(lostCols, int64(row.repeat)))
		r.lost(capTableRows, rows-int64(row.repeat))
	}
	if n := subCounts(r.inText, mark); n != (clean.Counts{}) {
		t.read = append(t.read, rowCounts{i: len(t.rows), n: n})
	}
	l := r.loc(from)
	row.from, row.length = l.Offset, l.Length
	t.rows = append(room(t.rows), row)
	// The rows held until the table is made are bounded by what they
	// take from the text budget at the least, against what is left of
	// it, so that a table of many rows does not hold more than the
	// budget can give.
	n := row.need()
	t.held += n
	r.heldRows += n
	if r.budget != nil && int64(r.held)+r.heldRows > r.budget.Left() {
		t.full = true
	}
}

// room gives s room for one more, growing it to twice its size where
// append grows a long slice by a quarter, so that a slice of many
// entries read one by one (the rows of a table, the slides of a
// presentation) leaves fewer copies of itself behind as garbage: about
// as much as it holds, against four times as much.
func room[T any](s []T) []T {
	if len(s) < cap(s) {
		return s
	}
	return append(make([]T, 0, max(2*cap(s), 8)), s...)
}

// need is what the row takes from the text budget at the least, as it
// stands in the file: RowCost, and CellCost and the text and address of
// each of its cells, as buildTable charges a row once (a row or a cell
// repeated is charged once, and cells past the last column with text
// are charged here and not in the table).
func (row *rowIn) need() int64 {
	n := int64(gofastcore.RowCost + gofastcore.CellCost*len(row.cells))
	for _, c := range row.cells {
		n += int64(len(c.text) + len(c.href))
	}
	return n
}

// buildTable makes the table block, charging it to the budget by
// go-fast-core's rule (tableCost: BlockCost, RowCost for each row,
// CellCost and the text of each cell, DetailCost and the address of
// each cell that links), and its cells to the cell limit. It reports
// false for a table with no text.
func (r *reader) buildTable(t *tableIn) (gofastcore.Block, bool) {
	t.given = len(t.rows)
	// The columns that matter end at the last cell with text or a span.
	width := 0
	lastRow := -1
	for i, row := range t.rows {
		col := 0
		for _, cell := range row.cells {
			if cell.text != "" {
				width = max(width, col+cell.repeat)
				lastRow = i
			}
			col += cell.repeat
		}
	}
	if width == 0 {
		return gofastcore.Block{}, false
	}
	rows := t.rows[:lastRow+1]
	if !r.budget.Take(gofastcore.BlockCost) {
		r.stop(textCut)
		t.given = 0
		return gofastcore.Block{}, false
	}
	// The rows given, as many as the budget left can hold at
	// RowCost each, are made once.
	n := int64(0)
	for _, row := range rows {
		n += int64(row.repeat)
	}
	n = max(min(n, r.budget.Left()/gofastcore.RowCost+1), 0)
	if r.maxCells >= 0 {
		n = min(n, r.maxCells/int64(width)+1)
	}
	tb := &gofastcore.Table{Rows: make([][]string, 0, n), RowLocs: make([]gofastcore.Location, 0, n)}
	var hiddenAll gofastcore.Display
	headerDone := false
	type span struct{ row, col, rows, cols int }
	var spans []span
	cut := false
	for i, row := range rows {
		for rep := 0; rep < row.repeat && !cut; rep++ {
			if r.maxCells >= 0 && r.cells+int64(width) > r.maxCells {
				r.stop("the limit on table cells (Extractor.MaxCells) was reached; the document is cut off there")
				cut = true
				t.given = i + min(rep, 1) // a row given once is given
				break
			}
			cells := make([]string, width)
			need := gofastcore.RowCost + gofastcore.CellCost*width
			col := 0
			at := len(tb.Rows)
			details := len(tb.Cells)
			for _, cell := range row.cells {
				for k := 0; k < cell.repeat && col < width; k++ {
					cells[col] = cell.text
					need += len(cell.text)
					if cell.href != "" {
						tb.Cells = append(tb.Cells, gofastcore.CellDetail{Row: at, Col: col, Href: cell.href})
						need += gofastcore.DetailCost + len(cell.href)
					}
					if cell.hidden != 0 {
						tb.Display = append(tb.Display, gofastcore.DisplayCells{Row: at, Col: col, RowSpan: 1, ColSpan: 1, Display: cell.hidden})
						hiddenAll |= cell.hidden
					}
					if cell.colSpan > 1 || cell.rowSpan > 1 {
						spans = append(spans, span{at, col, cell.rowSpan, cell.colSpan})
					}
					col++
				}
			}
			if !r.budget.Take(need) {
				r.stop(textCut)
				cut = true
				t.given = i + min(rep, 1)
				// Regions recorded for this row go with it.
				kept := tb.Display[:0]
				for _, h := range tb.Display {
					if h.Row < at {
						kept = append(kept, h)
					}
				}
				tb.Display = kept
				tb.Cells = tb.Cells[:details]
				break
			}
			r.cells += int64(width)
			tb.Rows = append(tb.Rows, cells)
			tb.RowLocs = append(tb.RowLocs, gofastcore.Location{Path: t.loc.Path, Offset: row.from, Length: row.length})
			if row.hidden != 0 {
				tb.Display = append(tb.Display, gofastcore.DisplayCells{Row: at, Col: 0, RowSpan: 1, ColSpan: width, Display: row.hidden})
				hiddenAll |= row.hidden
			}
			if row.header && !headerDone {
				tb.HeaderRows++
			} else {
				headerDone = true
			}
		}
		if cut {
			break
		}
	}
	if len(tb.Rows) == 0 {
		return gofastcore.Block{}, false
	}
	if t.firstRow && !t.declared {
		tb.HeaderRows = 1
	}
	// Header rows may be every row, where the file declares them so (core:
	// HeaderRows): a one-row table whose row is a header row.
	tb.HeaderRows = min(tb.HeaderRows, len(tb.Rows))
	// Merges, cut to the table as it is, and none over another. Finding
	// overlaps is bounded work, as it is for sheets: a file can give many
	// merges that each overlap one before only at the far end.
	for _, sp := range spans {
		if sp.row >= len(tb.Rows) {
			continue
		}
		rs, cs := min(sp.rows, len(tb.Rows)-sp.row), min(sp.cols, width-sp.col)
		if rs*cs <= 1 {
			continue
		}
		tb.Merges = append(tb.Merges, gofastcore.Merge{Row: sp.row, Col: sp.col, RowSpan: rs, ColSpan: cs})
	}
	tb.Merges = noOverlap(tb.Merges, len(tb.Rows), width)
	for j := 0; j < width && j < len(t.cols); j++ {
		if h := t.cols[j]; h != 0 {
			tb.Display = append(tb.Display, gofastcore.DisplayCells{Row: 0, Col: j, RowSpan: len(tb.Rows), ColSpan: 1, Display: h})
			hiddenAll |= h
		}
	}
	return gofastcore.Block{Kind: gofastcore.KindTable, Table: tb, Display: hiddenAll, Loc: t.loc}, true
}
