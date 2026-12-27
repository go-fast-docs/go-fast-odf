// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastodf

import (
	"fmt"
	"strings"
	"testing"

	"github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-core/numbering"
)

// The numbers the format tests ask for: 1 to 12, then 20, 21 and 100.
var formatValues = []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 20, 21, 100}

// numberedItems is a list in the style L of an item for each of
// formatValues: twelve one after another, then one that sets its number
// to 20, the one after it, and one that sets its number to 100. Each
// paragraph is in the paragraph style para, if one is named.
func numberedItems(para string) string {
	p := `<text:p>x</text:p>`
	if para != "" {
		p = `<text:p text:style-name="` + para + `">x</text:p>`
	}
	return `<text:list text:style-name="L">` + strings.Repeat(`<text:list-item>`+p+`</text:list-item>`, 12) +
		`<text:list-item text:start-value="20">` + p + `</text:list-item><text:list-item>` + p + `</text:list-item>` +
		`<text:list-item text:start-value="100">` + p + `</text:list-item></text:list>`
}

// levelStyle is a list style L of one level in a numbering format.
func levelStyle(format, more string) string {
	return `<text:list-style style:name="L"><text:list-level-style-number text:level="1" style:num-format="` + format + `"` + more + `/></text:list-style>`
}

func markers(blocks []gofastcore.Block) []string {
	var out []string
	for _, b := range blocks {
		out = append(out, b.Marker)
	}
	return out
}

// TestListNumberFormats: a numbering format that go-fast-core's numbering
// writes gives the labels it writes, which are those go-fast-ooxml,
// go-fast-msbin and go-fast-rtf give the same format: ODF's own i and I,
// and the names LibreOffice gives its ordinal numbers, its numbers in
// words, its ordinals in words and its numbers of two digits, each under
// the name it chose and under the one made of its first three numbers.
// With no language stated the words are English. None of them is said
// to be a format not read.
func TestListNumberFormats(t *testing.T) {
	for _, c := range []struct {
		format, core string
		want         string
	}{
		{"i", "lowerRoman", "i ii iii iv v vi vii viii ix x xi xii xx xxi c"},
		{"I", "upperRoman", "I II III IV V VI VII VIII IX X XI XII XX XXI C"},
		{"1st, 2nd, 3rd, ...", "ordinal", "1st 2nd 3rd 4th 5th 6th 7th 8th 9th 10th 11th 12th 20th 21st 100th"},
		{"1st", "ordinal", "1st 2nd 3rd 4th 5th 6th 7th 8th 9th 10th 11th 12th 20th 21st 100th"},
		{"One, Two, Three, ...", "cardinalText", "One Two Three Four Five Six Seven Eight Nine Ten Eleven Twelve Twenty Twenty-one 100"},
		{"One", "cardinalText", "One Two Three Four Five Six Seven Eight Nine Ten Eleven Twelve Twenty Twenty-one 100"},
		{"First, Second, Third, ...", "ordinalText", "First Second Third Fourth Fifth Sixth Seventh Eighth Ninth Tenth Eleventh Twelfth Twentieth Twenty-first 100"},
		{"First", "ordinalText", "First Second Third Fourth Fifth Sixth Seventh Eighth Ninth Tenth Eleventh Twelfth Twentieth Twenty-first 100"},
		{"01, 02, 03, ...", "decimalZero", "01 02 03 04 05 06 07 08 09 10 11 12 20 21 100"},
	} {
		doc := extract(t, textDoc(t, levelStyle(c.format, ""), numberedItems("")), nil)
		got := markers(body(t, doc))
		if g := strings.Join(got, " "); g != c.want {
			t.Errorf("%q:\n got %s\nwant %s", c.format, g, c.want)
		}
		for i, v := range formatValues {
			if i < len(got) && got[i] != numbering.FormatNumber(v, c.core) {
				t.Errorf("%q: %d is %q, and core's %s writes %q", c.format, v, got[i], c.core, numbering.FormatNumber(v, c.core))
			}
		}
		for _, code := range []string{gofastcore.WarnInputUnreadContent, gofastcore.WarnTextNumberingFormatUnknown} {
			if w := warningOf(doc, code); w != nil {
				t.Errorf("%q: %s", c.format, w.Message)
			}
		}
	}
}

// TestListLetterSync: letters count a, b, ..., z, aa, ab as ODF asks, and
// with style:num-letter-sync a, b, ..., z, aa, bb, which is the sequence
// go-fast-core's numbering writes for Word's letters.
func TestListLetterSync(t *testing.T) {
	items := func(values ...int) string {
		var sb strings.Builder
		sb.WriteString(`<text:list text:style-name="L">`)
		for _, v := range values {
			fmt.Fprintf(&sb, `<text:list-item text:start-value="%d"><text:p>x</text:p></text:list-item>`, v)
		}
		return sb.String() + `</text:list>`
	}
	values := []int{1, 2, 26, 27, 28, 52, 53, 54, 100}
	for _, c := range []struct {
		format, sync, core, want string
	}{
		{"a", "", "", "a b z aa ab az ba bb cv"},
		{"A", "", "", "A B Z AA AB AZ BA BB CV"},
		{"a", ` style:num-letter-sync="false"`, "", "a b z aa ab az ba bb cv"},
		{"a", ` style:num-letter-sync="true"`, "lowerLetter", "a b z aa bb zz aaa bbb vvvv"},
		{"A", ` style:num-letter-sync="true"`, "upperLetter", "A B Z AA BB ZZ AAA BBB VVVV"},
	} {
		doc := extract(t, textDoc(t, levelStyle(c.format, c.sync), items(values...)), nil)
		got := markers(body(t, doc))
		if g := strings.Join(got, " "); g != c.want {
			t.Errorf("%q%s:\n got %s\nwant %s", c.format, c.sync, g, c.want)
		}
		for i, v := range values {
			if c.core != "" && i < len(got) && got[i] != numbering.FormatNumber(v, c.core) {
				t.Errorf("%q%s: %d is %q, and core's %s writes %q", c.format, c.sync, v, got[i], c.core, numbering.FormatNumber(v, c.core))
			}
		}
	}
}

// TestListLabelLanguage: the formats made of a language's words are
// written in the language of the paragraph the label stands before: the
// one its style states (fo:language, fo:country), else the nearest style
// it inherits from, else the default paragraph style, else the
// document's (dc:language); French for a French tag and English for any
// other or none, as go-fast-core's numbering writes them for every
// library. A span's language is not the label's.
func TestListLabelLanguage(t *testing.T) {
	lang := func(name, parent, language, country string) string {
		s := `<style:style style:name="` + name + `" style:family="paragraph"`
		if parent != "" {
			s += ` style:parent-style-name="` + parent + `"`
		}
		s += `><style:text-properties fo:font-weight="bold"`
		if language != "" {
			s += ` fo:language="` + language + `"`
		}
		if country != "" {
			s += ` fo:country="` + country + `"`
		}
		return s + `/></style:style>`
	}
	def := func(language, country string) string {
		return `<style:default-style style:family="paragraph"><style:text-properties fo:language="` + language + `" fo:country="` + country + `"/></style:default-style>`
	}
	french := "1er 2e 3e 4e 5e 6e 7e 8e 9e 10e 11e 12e 20e 21e 100e"
	english := "1st 2nd 3rd 4th 5th 6th 7th 8th 9th 10th 11th 12th 20th 21st 100th"
	for _, c := range []struct {
		name         string
		auto, common string
		para, meta   string
		want         string
	}{
		{name: "the paragraph's style", auto: lang("P1", "", "fr", "CA"), para: "P1", want: french},
		{name: "a style it inherits from", auto: lang("P1", "Base", "", ""), common: lang("Base", "", "fr", "FR"), para: "P1", want: french},
		{name: "the nearest style", auto: lang("P1", "Base", "en", "GB"), common: lang("Base", "", "fr", "FR"), para: "P1", want: english},
		{name: "the default paragraph style", common: def("fr", "BE"), want: french},
		{name: "a style before the default", auto: lang("P1", "", "en", "US"), common: def("fr", "FR"), para: "P1", want: english},
		{name: "the document's language", meta: "fr-FR", want: french},
		{name: "a style before the document's", common: def("en", "GB"), meta: "fr-FR", want: english},
		{name: "another language", common: def("de", "DE"), want: english},
		{name: "none stated", want: english},
	} {
		members := []member{{name: "styles.xml", data: stylesXML(c.common, "", "")}}
		if c.meta != "" {
			members = append(members, member{name: "meta.xml", data: metaXML(`<dc:language>` + c.meta + `</dc:language>`)})
		}
		doc := extract(t, textDoc(t, c.auto+levelStyle("1st, 2nd, 3rd, ...", ""), numberedItems(c.para), members...), nil)
		if g := strings.Join(markers(body(t, doc)), " "); g != c.want {
			t.Errorf("%s:\n got %s\nwant %s", c.name, g, c.want)
		}
	}

	// The words, in French as core writes them for every library, and a
	// heading's number from the outline style in its paragraph's language.
	auto := lang("P1", "", "fr", "FR")
	for _, c := range []struct{ format, core string }{{"One, Two, Three, ...", "cardinalText"}, {"First, Second, Third, ...", "ordinalText"}} {
		doc := extract(t, textDoc(t, auto+levelStyle(c.format, ""), numberedItems("P1")), nil)
		got := markers(body(t, doc))
		for i, v := range formatValues {
			if want := numbering.FormatNumberIn(v, c.core, "fr-FR"); i >= len(got) || got[i] != want {
				t.Errorf("%q in French: %d is %q, want %q", c.format, v, got, want)
				break
			}
		}
	}
	if got := markers(body(t, extract(t, textDoc(t, auto+levelStyle("One, Two, Three, ...", ""), numberedItems("P1")), nil)))[1]; got != "Deux" {
		t.Errorf("2 in French words: %q, want Deux", got)
	}
	outline := `<text:outline-style style:name="Outline"><text:outline-level-style text:level="1" style:num-format="1st, 2nd, 3rd, ..."/></text:outline-style>`
	data := textDoc(t, auto, `<text:h text:outline-level="1" text:style-name="P1">Un</text:h><text:h text:outline-level="1">Two</text:h>`,
		member{name: "styles.xml", data: stylesXML(outline, "", "")})
	check(t, body(t, extract(t, data, nil)), "heading1[1er] Un\nheading1[2nd] Two")

	// A span's language is not the label's.
	data = textDoc(t, `<style:style style:name="T1" style:family="text"><style:text-properties fo:language="fr" fo:country="FR"/></style:style>`+
		levelStyle("1st, 2nd, 3rd, ...", ""), `<text:list text:style-name="L"><text:list-item><text:p><text:span text:style-name="T1">un</text:span></text:p></text:list-item></text:list>`)
	check(t, body(t, extract(t, data, nil)), "list_item1[1st] un")
}

// A numbering format LibreOffice names by its first three numbers, made
// from its code points: heavenly stems.
var stems = string([]rune{0x7532, ',', ' ', 0x4E59, ',', ' ', 0x4E19, ',', ' ', '.', '.', '.'})

// TestListNumberFormatNotKnown: a numbering format this version does not
// know is written in decimal, as before, and the document says so once,
// in text.numbering_format_unknown (warning), in go-fast-core's words
// (numbering.UnknownFormats): each such format by the name the file gives
// it, with how many numbers of the labels given were written in decimal
// in its place. A label the file gives itself (text:number)
// is the file's and is not counted, nor is the label of a paragraph that
// is not given; a label of two numbers in such formats counts two.
func TestListNumberFormatNotKnown(t *testing.T) {
	auto := `<text:list-style style:name="L">` +
		`<text:list-level-style-number text:level="1" style:num-format="` + stems + `" style:num-suffix="."/>` +
		`<text:list-level-style-number text:level="2" style:num-format="001, 002, 003, ..." text:display-levels="2"/>` +
		`</text:list-style>`
	data := textDoc(t, auto, `<text:list text:style-name="L">`+
		`<text:list-item><text:p>One</text:p></text:list-item>`+
		`<text:list-item><text:p>Two</text:p><text:list><text:list-item><text:p>Deep</text:p></text:list-item></text:list></text:list-item>`+
		`<text:list-item><text:number>III.</text:number><text:p>Given</text:p></text:list-item>`+
		`<text:list-item><text:p></text:p></text:list-item>`+
		`<text:list-item><text:p>Five</text:p></text:list-item>`+
		`</text:list>`)
	doc := extract(t, data, nil)
	check(t, body(t, doc), `
list_item1[1.] One
list_item1[2.] Two
list_item2[2.1] Deep
list_item1[III.] Given
list_item1[5.] Five`)
	want := `5 label numbers with a numbering format not known were written in decimal: 4 in "` + stems + `", 1 in "001, 002, 003, ..."`
	n := 0
	for _, w := range doc.AllWarnings() {
		if w.Code == gofastcore.WarnTextNumberingFormatUnknown {
			n++
			if w.Message != want || w.Severity != gofastcore.SeverityWarning {
				t.Errorf("warning: %s %q\nwant %q", w.Severity, w.Message, want)
			}
		}
	}
	if n != 1 {
		t.Errorf("%d text.numbering_format_unknown warnings, want 1", n)
	}
	if hasWarning(doc, gofastcore.WarnInputUnreadContent) {
		t.Errorf("input.unread_content: %+v", warningOf(doc, gofastcore.WarnInputUnreadContent))
	}

	// A heading's number from the outline style is counted the same.
	outline := `<text:outline-style style:name="Outline"><text:outline-level-style text:level="1" style:num-format="` + stems + `"/></text:outline-style>`
	doc = extract(t, textDoc(t, "", `<text:h text:outline-level="1">A</text:h><text:h text:outline-level="1">B</text:h>`,
		member{name: "styles.xml", data: stylesXML(outline, "", "")}), nil)
	check(t, body(t, doc), "heading1[1] A\nheading1[2] B")
	if w := warningOf(doc, gofastcore.WarnTextNumberingFormatUnknown); w == nil || w.Message != `2 label numbers in the numbering format "`+stems+`" were written in decimal, as the format is not known` {
		t.Errorf("outline: %+v", w)
	}

	// Past eight formats named, the numbers in the others are counted
	// together.
	var styles, lists strings.Builder
	for i := range 10 {
		fmt.Fprintf(&styles, `<text:list-style style:name="L%d"><text:list-level-style-number text:level="1" style:num-format="format %d"/></text:list-style>`, i, i)
		fmt.Fprintf(&lists, `<text:list text:style-name="L%d"><text:list-item><text:p>x</text:p></text:list-item></text:list>`, i)
	}
	w := warningOf(extract(t, textDoc(t, styles.String(), lists.String()), nil), gofastcore.WarnTextNumberingFormatUnknown)
	if w == nil || !strings.HasPrefix(w.Message, "10 label numbers with a numbering format not known were written in decimal: 1 in \"format 0\", ") ||
		!strings.HasSuffix(w.Message, ", 1 in \"format 7\", 2 in any other format") || strings.Count(w.Message, "1 in \"format ") != 8 {
		t.Errorf("ten formats: %+v", w)
	}
}

// TestSlideLabelNotGivenNotCounted: on a slide the label of a title, a
// subtitle or a speaker note is not given, so its number in a format not
// known was not written and is not counted; that of an ordinary shape is.
func TestSlideLabelNotGivenNotCounted(t *testing.T) {
	list := func(text string) string {
		return `<text:list text:style-name="L"><text:list-item><text:p>` + text + `</text:p></text:list-item></text:list>`
	}
	box := func(attrs, text string) string {
		return `<draw:frame ` + attrs + ` svg:width="8in" svg:height="1in"><draw:text-box>` + list(text) + `</draw:text-box></draw:frame>`
	}
	body := `<office:presentation><draw:page>` +
		box(`presentation:class="title" svg:x="1in" svg:y="0.25in"`, "Title") +
		box(`presentation:class="subtitle" svg:x="1in" svg:y="1.3in"`, "Subtitle") +
		box(`svg:x="1in" svg:y="3in"`, "Point") +
		`<presentation:notes>` + box(`presentation:class="notes" svg:x="1in" svg:y="5in"`, "Said aloud") + `</presentation:notes>` +
		`</draw:page></office:presentation>`
	doc := extract(t, bodyDoc(t, slideMIME, levelStyle(stems, ""), body), nil)
	check(t, doc.Parts[0].Blocks, "heading1 Title\nheading2 Subtitle\nlist_item1[1] Point\nnote Said aloud")
	if w := warningOf(doc, gofastcore.WarnTextNumberingFormatUnknown); w == nil || w.Message != `1 label number in the numbering format "`+stems+`" was written in decimal, as the format is not known` {
		t.Errorf("warning: %+v", w)
	}
}

// TestOutlineAndDisplayLevelsKept: outline numbering and the labels of
// nested levels that show the levels above them are what they were.
func TestOutlineAndDisplayLevelsKept(t *testing.T) {
	outline := `<text:outline-style style:name="Outline">` +
		`<text:outline-level-style text:level="1" style:num-format="I" style:num-suffix="."/>` +
		`<text:outline-level-style text:level="2" style:num-format="a" text:display-levels="2" style:num-prefix="(" style:num-suffix=")"/>` +
		`<text:outline-level-style text:level="3" style:num-format="1" text:display-levels="3"/>` +
		`</text:outline-style>`
	auto := `<text:list-style style:name="L">` +
		`<text:list-level-style-number text:level="1" style:num-format="1" style:num-suffix="."/>` +
		`<text:list-level-style-number text:level="2" style:num-format="A" style:num-letter-sync="true" text:display-levels="2"/>` +
		`<text:list-level-style-number text:level="3" style:num-format="i" text:display-levels="3" text:start-value="4"/>` +
		`</text:list-style>`
	nest := func(text string, inner string) string {
		return `<text:list-item><text:p>` + text + `</text:p>` + inner + `</text:list-item>`
	}
	data := textDoc(t, auto, `<text:h text:outline-level="1">One</text:h><text:h text:outline-level="2">One a</text:h>`+
		`<text:h text:outline-level="2">One b</text:h><text:h text:outline-level="3">One b 1</text:h><text:h text:outline-level="1">Two</text:h>`+
		`<text:h text:outline-level="3">Two, no second</text:h>`+
		`<text:list text:style-name="L">`+nest("First", "")+
		nest("Second", `<text:list>`+nest("Second A", "")+nest("Second B", `<text:list>`+nest("Deep", "")+nest("Deep again", "")+`</text:list>`)+`</text:list>`)+
		`</text:list>`, member{name: "styles.xml", data: stylesXML(outline, "", "")})
	doc := extract(t, data, nil)
	check(t, body(t, doc), `
heading1[I.] One
heading2[(I.a)] One a
heading2[(I.b)] One b
heading3[I.b.1] One b 1
heading1[II.] Two
heading3[II.a.1] Two, no second
list_item1[1.] First
list_item1[2.] Second
list_item2[2.A] Second A
list_item2[2.B] Second B
list_item3[2.B.iv] Deep
list_item3[2.B.v] Deep again`)
	for _, code := range []string{gofastcore.WarnInputUnreadContent, gofastcore.WarnTextNumberingFormatUnknown} {
		if hasWarning(doc, code) {
			t.Errorf("warning: %+v", warningOf(doc, code))
		}
	}
}
