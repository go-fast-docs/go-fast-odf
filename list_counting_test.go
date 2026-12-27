// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastodf

import (
	"strings"
	"testing"
)

// countingStyles are the list styles of the counting tests: N and M
// number two levels (1. and a)), B has a bullet at the first level and
// numbers at the second.
const countingStyles = `<text:list-style style:name="N">` +
	`<text:list-level-style-number text:level="1" style:num-format="1" style:num-suffix="."/>` +
	`<text:list-level-style-number text:level="2" style:num-format="a" style:num-suffix=")"/>` +
	`<text:list-level-style-number text:level="3" style:num-format="i" style:num-suffix="."/></text:list-style>` +
	`<text:list-style style:name="M">` +
	`<text:list-level-style-number text:level="1" style:num-format="A" style:num-suffix="."/>` +
	`<text:list-level-style-number text:level="2" style:num-format="1" style:num-suffix=")"/></text:list-style>` +
	`<text:list-style style:name="B">` +
	`<text:list-level-style-bullet text:level="1" text:bullet-char="-"/>` +
	`<text:list-level-style-number text:level="2" style:num-format="1" style:num-suffix="."/></text:list-style>`

// li is a list item of the content given; para is a paragraph.
func li(content ...string) string {
	return `<text:list-item>` + strings.Join(content, "") + `</text:list-item>`
}

const para = `<text:p>x</text:p>`

// list is a text:list with the attributes given and its items.
func list(attrs string, items ...string) string {
	return `<text:list ` + attrs + `>` + strings.Join(items, "") + `</text:list>`
}

// labels extracts a text document of the body given, with
// countingStyles, and returns the labels of its blocks, one after
// another with a space between; a block with none is "_".
func labels(t *testing.T, auto, text string) string {
	t.Helper()
	var out []string
	for _, m := range markers(body(t, extract(t, textDoc(t, auto, text), nil))) {
		if m == "" {
			m = "_"
		}
		out = append(out, m)
	}
	return strings.Join(out, " ")
}

// TestContinueNumberingSameStyle: a list that says
// text:continue-numbering="true" goes on from the list before it of the
// same list style, also when lists of other styles stand between them,
// and starts its numbers again when no list before it has its style
// (ODF 1.3 part 3, section 19.786: the numbering of the preceding list is
// continued if its numbering style is the same). It went on from the
// list before it of any style.
func TestContinueNumberingSameStyle(t *testing.T) {
	cont := `text:continue-numbering="true"`
	for _, c := range []struct{ name, body, want string }{
		{"another style before",
			list(`text:style-name="N"`, li(para), li(para)) +
				list(`text:style-name="M" `+cont, li(para), li(para)),
			"1. 2. A. B."},
		{"the first list of the document",
			list(`text:style-name="N" `+cont, li(para), li(para)),
			"1. 2."},
		{"the same style, with others between",
			list(`text:style-name="N" `+cont, li(para), li(para)) +
				list(`text:style-name="M" `+cont, li(para)) +
				list(`text:style-name="M" `+cont, li(para)) +
				list(`text:style-name="N" `+cont, li(para)) +
				list(`text:style-name="M" `+cont, li(para)),
			"1. 2. A. B. 3. C."},
		{"not asked for",
			list(`text:style-name="N"`, li(para)) + list(`text:style-name="N"`, li(para)),
			"1. 1."},
		{"the levels below go on too",
			list(`text:style-name="N"`, li(para, list(``, li(para), li(para)))) +
				list(`text:style-name="M" `+cont, li(para, list(``, li(para)))) +
				list(`text:style-name="N" `+cont, li(list(``, li(para))), li(para)),
			"1. a) b) A. 1) c) 2."},
	} {
		if got := labels(t, countingStyles, c.body); got != c.want {
			t.Errorf("%s:\n got %s\nwant %s", c.name, got, c.want)
		}
	}
}

// TestHeadingWithListStyleNotOutlineNumbered: the outline style numbers
// the headings whose paragraph style names no list style (ODF 1.3 part
// 3, section 16.36), so a heading whose style names one, its own or one
// it inherits, has no number from the outline style and takes none of
// its numbers; and outside a list it has none from that list style
// either, which is for paragraphs in a list (section 19.500). A style
// that names the empty list style inherits none and is numbered. Every
// such heading had the next number of the outline.
func TestHeadingWithListStyleNotOutlineNumbered(t *testing.T) {
	common := `<text:outline-style style:name="Outline">` +
		`<text:outline-level-style text:level="1" style:num-format="1" style:num-suffix="."/>` +
		`<text:outline-level-style text:level="2" style:num-format="1" text:display-levels="2"/>` +
		`</text:outline-style>` +
		`<style:style style:name="Listed" style:family="paragraph" style:list-style-name="N"/>` +
		`<style:style style:name="Child" style:family="paragraph" style:parent-style-name="Listed"/>` +
		`<style:style style:name="Freed" style:family="paragraph" style:parent-style-name="Listed" style:list-style-name=""/>`
	h := func(level, style string) string {
		if style != "" {
			style = ` text:style-name="` + style + `"`
		}
		return `<text:h text:outline-level="` + level + `"` + style + `>x</text:h>`
	}
	text := h("1", "") + h("2", "") + h("1", "Listed") + h("2", "") + h("2", "Child") + h("1", "Freed") + h("2", "Listed") + h("2", "") +
		list(`text:style-name="N"`, `<text:list-item>`+h("1", "Listed")+`</text:list-item>`, `<text:list-item>`+h("1", "")+`</text:list-item>`) +
		h("1", "")
	doc := extract(t, textDoc(t, countingStyles, text, member{name: "styles.xml", data: stylesXML(common, "", "")}), nil)
	var out []string
	for _, m := range markers(body(t, doc)) {
		if m == "" {
			m = "_"
		}
		out = append(out, m)
	}
	// In the list, both headings are items of it, numbered by its style.
	if got, want := strings.Join(out, " "), "1. 1.1 _ 1.2 _ 2. _ 2.1 1. 2. 3."; got != want {
		t.Errorf("\n got %s\nwant %s", got, want)
	}
}

// TestLevelPassedOverTakesItsFirstNumber: a list item that holds only
// the list below it has no number and takes none, but when the items
// below come before the list has any item of its own at that level, the
// level is taken as begun with its first number, as LibreOffice numbers
// it, and the item that comes at that level later has the second. A
// list header with a paragraph stands at its level, with no number, and
// the first item after it has the first. The item after the level
// passed over had the first number in every case.
func TestLevelPassedOverTakesItsFirstNumber(t *testing.T) {
	cont := `text:continue-numbering="true"`
	header := func(content ...string) string {
		return `<text:list-header>` + strings.Join(content, "") + `</text:list-header>`
	}
	styles := countingStyles + `<text:list-style style:name="S">` +
		`<text:list-level-style-number text:level="1" style:num-format="1" style:num-suffix="." text:start-value="3"/>` +
		`<text:list-level-style-number text:level="2" style:num-format="1" text:display-levels="2"/></text:list-style>`
	for _, c := range []struct{ name, body, want string }{
		{"the first item holds only a list",
			list(`text:style-name="N"`, li(list(``, li(para), li(para))), li(para), li(para)),
			"a) b) 2. 3."},
		{"an item after the first holds only a list",
			list(`text:style-name="N"`, li(para, list(``, li(para))), li(list(``, li(para))), li(para)),
			"1. a) b) 2."},
		{"two levels passed over",
			list(`text:style-name="N"`, li(list(``, li(list(``, li(para), li(para))))), li(para, list(``, li(para)))),
			"i. ii. 2. a)"},
		{"the list that continues it goes on from the level passed over",
			list(`text:style-name="N"`, li(list(``, li(list(``, li(para)))))) +
				list(`text:style-name="N" `+cont, li(list(``, li(para), li(para)))) +
				list(`text:style-name="N" `+cont, li(para)),
			"i. b) c) 2."},
		{"the level's first number is the one its style starts at",
			list(`text:style-name="S"`, li(list(``, li(para), li(para))), li(para, list(``, li(para)))),
			"3.1 3.2 4. 4.1"},
		{"a list header with a paragraph is not passed over",
			list(`text:style-name="N"`, header(para, list(``, li(para), li(para))), li(para), li(para)),
			"_ a) b) 1. 2."},
		{"a list header with no paragraph is",
			list(`text:style-name="N"`, header(list(``, li(para))), li(para)),
			"a) 2."},
		{"a list in a table cell of an item counts for itself",
			list(`text:style-name="N"`, li(para), li(`<table:table><table:table-column/><table:table-row><table:table-cell>`+
				list(`text:style-name="N"`, li(list(``, li(para))), li(para))+
				`</table:table-cell></table:table-row></table:table>`), li(para)),
			"1. _ 2."},
	} {
		if got := labels(t, styles, c.body); got != c.want {
			t.Errorf("%s:\n got %s\nwant %s", c.name, got, c.want)
		}
	}
}
