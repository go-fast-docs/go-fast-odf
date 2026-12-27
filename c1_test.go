// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastodf

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-odf/internal/meta"
)

// The characters go-fast-core writes for code points from U+0080 to
// U+009F, made from their code points so that the sources hold none of
// them literally.
var (
	euro     = string(rune(0x20AC)) // U+0080
	ellipsis = string(rune(0x2026)) // U+0085
	dagger   = string(rune(0x2020)) // U+0086
	apos     = string(rune(0x2019)) // U+0092
	bullet   = string(rune(0x2022)) // U+0095
	enDash   = string(rune(0x2013)) // U+0096
	tradeM   = string(rune(0x2122)) // U+0099
	noChar   = string(rune(0xFFFD)) // U+0081, U+008D, U+008F, U+0090, U+009D
)

// c1Warning is the message of the document's
// text.c1_read_as_windows_1252, or "".
func c1Warning(t *testing.T, doc *gofastcore.Document) string {
	t.Helper()
	if n := countWarnings(doc, gofastcore.WarnTextC1ReadAsWindows1252); n > 1 {
		t.Fatalf("%d warnings %s, want one", n, gofastcore.WarnTextC1ReadAsWindows1252)
	}
	w := warningOf(doc, gofastcore.WarnTextC1ReadAsWindows1252)
	if w == nil {
		return ""
	}
	if w.Severity != gofastcore.SeverityWarning {
		t.Errorf("severity %v, want warning", w.Severity)
	}
	return w.Message
}

// A code point from U+0080 to U+009F is read as the windows-1252
// character it stands for, and one of the five with none as U+FFFD
// (go-fast-core's rule for every library); U+0085 is the ellipsis, not
// white space and not a line end. The document says how many, in core's
// words, and counts none of them as a control character removed.
func TestC1ReadAsWindows1252(t *testing.T) {
	doc := extract(t, textDoc(t, "",
		"<text:h text:outline-level=\"1\">Price 5\u0080</text:h>"+
			"<text:p>it\u0092s \u0081 here\u0085</text:p>"+
			"<text:p>\u0085 and so</text:p>"), nil)
	check(t, body(t, doc), `
heading1 Price 5`+euro+`
paragraph it`+apos+`s `+noChar+` here`+ellipsis+`
paragraph `+ellipsis+` and so`)
	if got, want := c1Warning(t, doc), "4 characters in the range U+0080 to U+009F in the text were read as the windows-1252 characters they stand for (U+0080, for example, as the euro sign); 1 more with no windows-1252 character was replaced by U+FFFD"; got != want {
		t.Errorf("warning %q, want %q", got, want)
	}
	if hasWarning(doc, gofastcore.WarnTextControlCharactersRemoved) {
		t.Error("the characters are counted as control characters removed")
	}
	// A control character with no meaning as text is removed as before,
	// and said in core's words.
	doc = extract(t, textDoc(t, "", "<text:p>a\u0001b\u0096c</text:p>"), nil)
	check(t, body(t, doc), "paragraph ab"+enDash+"c")
	if w := warningOf(doc, gofastcore.WarnTextControlCharactersRemoved); w == nil || w.Message != "1 control character with no meaning as text was removed from the text" {
		t.Errorf("removed: %+v", w)
	}
	if got, want := c1Warning(t, doc), "1 character in the range U+0080 to U+009F in the text was read as the windows-1252 character it stands for (U+0080, for example, as the euro sign)"; got != want {
		t.Errorf("warning %q, want %q", got, want)
	}
}

// The same in every text the library gives: each place below holds one
// such code point, and each is read and counted, those of the document
// properties apart from those of the text.
func TestC1EveryPlace(t *testing.T) {
	type place struct {
		name string
		data []byte
		opts *gofastcore.Options
		// want is text the document gives, in a block's text, a label,
		// a cell, a detail or an attribute.
		want           string
		text, replaced int // in the text: read as characters, replaced
		props          int // in the document properties
	}
	text := func(body string, more ...member) []byte { return textDoc(t, "", body, more...) }
	sheetDocOf := func(body string) []byte { return sheetDocOf("<office:spreadsheet>" + body + "</office:spreadsheet>") }
	slides := func(body string) []byte {
		return pkg(t, "application/vnd.oasis.opendocument.presentation", member{name: "content.xml",
			data: strings.Replace(strings.Replace(content("", body), "<office:text>", "<office:presentation>", 1), "</office:text>", "</office:presentation>", 1)})
	}
	places := []place{
		{name: "paragraph", data: text("<text:p>a\u0096b</text:p>"), want: "a" + enDash + "b", text: 1},
		{name: "a cell of a table", data: text(`<table:table><table:table-row><table:table-cell><text:p>` + "c\u0080" + `</text:p></table:table-cell></table:table-row></table:table>`), want: "c" + euro, text: 1},
		{name: "the label a list item gives", data: text(`<text:list><text:list-item><text:number>` + "\u0095" + `</text:number><text:p>item</text:p></text:list-item></text:list>`), want: bullet, text: 1},
		{name: "the label a paragraph gives", data: text(`<text:list><text:list-item><text:p><text:number>` + "\u0095" + `</text:number>item</text:p></text:list-item></text:list>`), want: bullet, text: 1},
		{name: "a note and its mark", data: text(`<text:p>n<text:note text:note-class="footnote"><text:note-citation>` + "\u0086" + `</text:note-citation><text:note-body><text:p>` + "note\u0099" + `</text:p></text:note-body></text:note></text:p>`), want: "note" + tradeM, text: 2},
		{name: "a note's mark", data: text(`<text:p>n<text:note text:note-class="footnote"><text:note-citation text:label="` + "\u0086" + `">x</text:note-citation><text:note-body><text:p>note</text:p></text:note-body></text:note></text:p>`), want: dagger, text: 1},
		{name: "a ruby's guide", data: text(`<text:p><text:ruby><text:ruby-base>base</text:ruby-base><text:ruby-text>` + "g\u0092" + `</text:ruby-text></text:ruby></text:p>`), want: "base(g" + apos + ")", text: 1},
		{name: "a field's instruction", data: text(`<text:p>x<text:conditional-text text:condition="` + "a\u0092b" + `" text:string-value-if-true="t" text:string-value-if-false="f">t</text:conditional-text></text:p>`), want: "IF a" + apos + "b THEN", text: 1},
		{name: "a user field", data: text(`<text:user-field-decls><text:user-field-decl text:name="u" office:value-type="string" office:string-value="` + "v\u0080" + `"/></text:user-field-decls><text:p>x</text:p>`), want: "u: v" + euro, text: 1},
		{name: "alternative text", data: text(`<text:p><draw:frame draw:name="f"><draw:image xlink:href="Pictures/a.png"/><svg:title>` + "t\u0080" + `</svg:title></draw:frame></text:p>`), want: "t" + euro, text: 1},
		{name: "a script", data: text(`<text:p>x<text:script xmlns:script="urn:oasis:names:tc:opendocument:xmlns:script:1.0" script:language="JavaScript">` + "say('\u0092')" + `</text:script></text:p>`), want: "say('" + apos + "')", text: 1},
		{name: "a form control", data: text(`<office:forms><form:form form:name="F"><form:text form:id="c1" form:name="N" form:current-value="` + "v\u0085" + `"/></form:form></office:forms><text:p><draw:control draw:control="c1"/></text:p>`), want: "v" + ellipsis, text: 1},
		{name: "a formula", data: text(`<text:p><draw:frame><draw:object><math:math><math:mi>` + "x\u0096" + `</math:mi></math:math></draw:object></draw:frame></text:p>`), want: "x" + enDash, text: 1},
		{name: "a sheet's cell", data: sheetDocOf(`<table:table table:name="S"><table:table-row><table:table-cell office:value-type="string"><text:p>` + "c\u008D" + `</text:p></table:table-cell></table:table-row></table:table>`), want: "c" + noChar, replaced: 1},
		{name: "a sheet cell's value", data: sheetDocOf(`<table:table table:name="S"><table:table-row><table:table-cell office:value-type="float" office:value="` + "1\u0080" + `"/></table:table-row></table:table>`), want: "1" + euro, text: 1},
		{name: "a sheet cell's value as its detail", opts: &gofastcore.Options{Cells: true}, data: sheetDocOf(`<table:table table:name="S"><table:table-row><table:table-cell office:value-type="float" office:value="` + "1\u0080" + `"><text:p>one</text:p></table:table-cell></table:table-row></table:table>`), want: "1" + euro, text: 1},
		{name: "a list of values a cell offers", data: sheetDocOf(`<table:content-validations><table:content-validation table:name="v" table:condition="of:cell-content-is-in-list(&quot;` + "a\u0080" + `&quot;;&quot;b&quot;)"/></table:content-validations><table:table table:name="S"><table:table-row><table:table-cell table:content-validation-name="v" office:value-type="string"><text:p>b</text:p></table:table-cell></table:table-row></table:table>`), want: "a" + euro, text: 1},
		{name: "a named range", data: sheetDocOf(`<table:table table:name="S"><table:table-row><table:table-cell office:value-type="string"><text:p>b</text:p></table:table-cell></table:table-row></table:table><table:named-expressions><table:named-expression table:name="n" table:expression="` + "1\u0080" + `"/></table:named-expressions>`), want: "n: 1" + euro, text: 1},
		{name: "a slide's footer", data: slides(`<presentation:footer-decl presentation:name="f">` + "foot\u0099" + `</presentation:footer-decl><draw:page draw:name="p" presentation:use-footer-name="f"><draw:frame presentation:class="footer"><draw:text-box><text:p><presentation:footer/></text:p></draw:text-box></draw:frame></draw:page>`), want: "foot" + tradeM, text: 1},
		{name: "the document properties", data: text("<text:p>x</text:p>", member{name: "meta.xml", data: metaXML("<dc:title>T\u0080</dc:title><dc:subject>S\u0081</dc:subject>")}), want: "T" + euro, props: 2},
		{name: "a custom property", data: text("<text:p>x</text:p>", member{name: "meta.xml", data: metaXML(`<meta:user-defined meta:name="k">` + "v\u0092" + `</meta:user-defined>`)}), want: "v" + apos, props: 1},
		{name: "the text and the document properties", data: text("<text:p>a\u0096b\u0090</text:p>", member{name: "meta.xml", data: metaXML("<dc:title>T\u0080</dc:title>")}), want: "a" + enDash + "b" + noChar, text: 1, replaced: 1, props: 1},
	}
	for _, p := range places {
		doc := extract(t, p.data, p.opts)
		if !gives(doc, p.want) {
			js, _ := json.Marshal(doc)
			t.Errorf("%s: the document does not give %q: %s", p.name, p.want, js)
		}
		where := ""
		switch all := p.text + p.replaced; {
		case p.props > 0 && all > 0:
			where = "the text (" + itoa(all) + ") and the document properties (" + itoa(p.props) + ")"
		case p.props > 0:
			where = "the document properties"
		}
		mapped, replaced := p.text+p.props, p.replaced
		if p.name == "the document properties" {
			mapped, replaced = 1, 1
		}
		if got, want := c1Warning(t, doc), gofastcore.C1ReadAsWindows1252Message(mapped, replaced, where); got != want {
			t.Errorf("%s: warning %q, want %q", p.name, got, want)
		}
		if hasWarning(doc, gofastcore.WarnTextControlCharactersRemoved) {
			t.Errorf("%s: counted as a control character removed", p.name)
		}
	}
}

// gives reports whether the document gives want: in the text, the label
// or an attribute of a block, in a cell or a cell's detail, or in the
// document properties.
func gives(doc *gofastcore.Document, want string) bool {
	has := func(s string) bool { return strings.Contains(s, want) }
	if has(doc.Metadata.Title) || has(doc.Metadata.Subject) {
		return true
	}
	for _, p := range doc.Parts {
		for _, b := range p.Blocks {
			if has(b.Text) || has(b.Marker) {
				return true
			}
			for _, v := range b.Attrs {
				if has(v) {
					return true
				}
			}
			if b.Table == nil {
				continue
			}
			for _, row := range b.Table.Rows {
				if slices.ContainsFunc(row, has) {
					return true
				}
			}
			for _, d := range b.Table.Cells {
				if has(d.Value) || has(d.Formula) {
					return true
				}
			}
		}
	}
	return false
}

// U+0085 is text, not white space, where a value is trimmed or split
// before it is cleaned: at the ends of a formula's text it stays, and a
// number followed by it is not that number.
func TestU0085IsNotWhiteSpace(t *testing.T) {
	doc := extract(t, textDoc(t, "", `<text:p><draw:frame><draw:object><math:math><math:mi>`+"\u0085x\u0085"+`</math:mi></math:math></draw:object></draw:frame></text:p>`), nil)
	if !gives(doc, ellipsis+"x"+ellipsis) {
		t.Errorf("the formula lost a U+0085 at an end: %q", summary(body(t, doc)))
	}
	// text:s asks for three spaces; "3" and U+0085 is no number, so the
	// element is one space, as any text:c that is not a number.
	three := extract(t, textDoc(t, "", `<text:p>a<text:s text:c="3"/>b</text:p>`), nil)
	not := extract(t, textDoc(t, "", `<text:p>a<text:s text:c="`+"3\u0085"+`"/>b</text:p>`), nil)
	if got := body(t, three)[0].Text; got != "a   b" {
		t.Fatalf("text:c 3: %q", got)
	}
	if got := body(t, not)[0].Text; got != "a b" {
		t.Errorf("text:c of 3 and U+0085: %q, want one space", got)
	}
}

// A bound of the library's own is on the text as given: a value of the
// document properties that cleaning writes longer than it read is cut
// to the bound, and said to be cut.
func TestC1WithinBounds(t *testing.T) {
	// 30,000 code points U+0080: 60,000 bytes read, within the bound,
	// and 90,000 bytes written.
	doc := extract(t, textDoc(t, "", "<text:p>x</text:p>",
		member{name: "meta.xml", data: metaXML("<dc:description>" + strings.Repeat("\u0080", 30000) + "</dc:description>")}), nil)
	got := doc.Metadata.Extra["description"]
	if len(got) == 0 || len(got) > meta.MaxValueBytes || strings.Trim(got, euro) != "" {
		t.Errorf("the value is %d bytes, want euro signs within %d", len(got), meta.MaxValueBytes)
	}
	saysOnce(t, doc, -1, "metadata values longer than 65536 bytes were cut there")
	// What is counted is the part given, not the part cut off.
	if w, want := warningOf(doc, gofastcore.WarnTextC1ReadAsWindows1252), gofastcore.C1ReadAsWindows1252Message(len(got)/len(euro), 0, "the document properties"); w == nil || w.Message != want {
		t.Errorf("the cut value says %+v, want %q", w, want)
	}
	// So is a formula's text: 60,000 bytes read, within its bound, and
	// 90,000 written.
	doc = extract(t, textDoc(t, "", `<text:p><draw:frame><draw:object><math:math><math:mi>`+strings.Repeat("\u0080", 30000)+`</math:mi></math:math></draw:object></draw:frame></text:p>`), nil)
	var formula string
	for _, b := range body(t, doc) {
		if b.Kind == gofastcore.KindFormula {
			formula = b.Text
		}
	}
	if len(formula) == 0 || len(formula) > 64<<10 || strings.Trim(formula, euro) != "" {
		t.Errorf("the formula is %d bytes, want euro signs within %d", len(formula), 64<<10)
	}
	saysOnce(t, doc, 0, "formula text longer than 65536 bytes was cut there")
}

// Only text that is given is counted: a list of values no cell offers and
// a footer no slide names are read and given nowhere, and say nothing; a
// list two sheets give, and a footer two slides name, are counted once.
func TestC1CountedWhereGiven(t *testing.T) {
	list := `<table:content-validations><table:content-validation table:name="v" table:condition="of:cell-content-is-in-list(&quot;` + "a\u0080" + `&quot;)"/></table:content-validations>`
	offered := `<table:table-row><table:table-cell table:content-validation-name="v" office:value-type="string"><text:p>b</text:p></table:table-cell></table:table-row>`
	plain := `<table:table-row><table:table-cell office:value-type="string"><text:p>b</text:p></table:table-cell></table:table-row>`
	slides := func(body string) []byte {
		return pkg(t, "application/vnd.oasis.opendocument.presentation", member{name: "content.xml",
			data: strings.Replace(strings.Replace(content("", body), "<office:text>", "<office:presentation>", 1), "</office:text>", "</office:presentation>", 1)})
	}
	decl := `<presentation:footer-decl presentation:name="f">` + "foot\u0099" + `</presentation:footer-decl>`
	page := func(name string) string {
		return `<draw:page draw:name="` + name + `" presentation:use-footer-name="f"><draw:frame presentation:class="footer"><draw:text-box><text:p><presentation:footer/></text:p></draw:text-box></draw:frame></draw:page>`
	}
	for _, c := range []struct {
		name string
		data []byte
		want int
	}{
		{"a list no cell offers", sheetDocOf(`<office:spreadsheet>` + list + `<table:table table:name="S">` + plain + `</table:table></office:spreadsheet>`), 0},
		{"a list two sheets offer", sheetDocOf(`<office:spreadsheet>` + list + `<table:table table:name="S">` + offered + `</table:table><table:table table:name="T">` + offered + `</table:table></office:spreadsheet>`), 1},
		{"a footer no slide names", slides(decl + `<draw:page draw:name="p"><draw:frame><draw:text-box><text:p>x</text:p></draw:text-box></draw:frame></draw:page>`), 0},
		{"a footer two slides name", slides(decl + page("p") + page("q")), 1},
	} {
		doc := extract(t, c.data, nil)
		want := gofastcore.C1ReadAsWindows1252Message(c.want, 0, "the text")
		if got := c1Warning(t, doc); got != want {
			t.Errorf("%s: warning %q, want %q", c.name, got, want)
		}
	}
}

// Text a limit leaves out is not given, and is not counted: a paragraph
// that does not fit, the rows of a table past the cut, the cells of a
// sheet that no table made gives. Each document is read under every
// limit up to 1 KiB; under each that gives its first piece of text and
// not its second, only the first is counted.
func TestC1LeftOutByALimitNotCounted(t *testing.T) {
	long := strings.Repeat("x", 96)
	row := func(text string) string {
		return `<table:table-row><table:table-cell><text:p>` + text + `</text:p></table:table-cell></table:table-row>`
	}
	for _, c := range []struct {
		name string
		data []byte
	}{
		{"a paragraph", textDoc(t, "", "<text:p>a\u0080</text:p><text:p>b\u0080"+long+"</text:p>")},
		{"the rows of a table", textDoc(t, "", `<table:table table:name="T">`+row("a\u0080")+row("b\u0080"+long)+`</table:table>`)},
		{"the cells of a sheet", sheetDocOf(`<office:spreadsheet><table:table table:name="S">` + row("a\u0080") + row("b\u0080"+long) + `</table:table></office:spreadsheet>`)},
	} {
		found := false
		for limit := int64(1); limit < 1024; limit++ {
			doc := extract(t, c.data, &gofastcore.Options{Limits: gofastcore.Limits{MaxTextBytes: limit}})
			var text strings.Builder
			for _, p := range doc.Parts {
				for _, b := range p.Blocks {
					text.WriteString(b.Text)
					if b.Table != nil {
						for _, r := range b.Table.Rows {
							text.WriteString(strings.Join(r, ""))
						}
					}
				}
			}
			if !strings.Contains(text.String(), "a"+euro) || strings.Contains(text.String(), "b") {
				continue
			}
			found = true
			want := gofastcore.C1ReadAsWindows1252Message(1, 0, "the text")
			if w := warningOf(doc, gofastcore.WarnTextC1ReadAsWindows1252); w == nil || w.Message != want {
				t.Errorf("%s, limit %d: %+v, want %q", c.name, limit, w, want)
			}
		}
		if !found {
			t.Errorf("%s: no limit gives the first text alone", c.name)
		}
	}
}
