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
