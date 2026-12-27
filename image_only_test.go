// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastodf

import (
	"strings"
	"testing"

	"github.com/go-fast-docs/go-fast-core"
)

// A part of pictures alone is part.image_only (warning), with their
// number, whatever Options.Images says; one that holds nothing is
// part.no_text (info). A picture's alternative text is the picture's, not
// text of the part: the part has the warning whether its pictures have
// alternative text or not, with ImagesNone too, where the alternative
// text stands as a note; the title note of a picture's frame is the
// picture's in the same way. Anything else is text: the text written on
// a picture, the note of an area of its image map, of a QR code. A
// picture that is the drawing of the frame's table is not a picture of
// the part. A slide's pictures and its master's count together.
func TestPartImageOnly(t *testing.T) {
	pic := `<draw:frame svg:x="1cm" svg:y="1cm"><draw:image xlink:href="Pictures/a.png"/></draw:frame>`
	alt := `<draw:frame svg:x="1cm" svg:y="1cm"><draw:image xlink:href="Pictures/a.png"/><svg:desc>A logo</svg:desc></draw:frame>`
	both := `<draw:frame svg:x="1cm" svg:y="1cm"><draw:image xlink:href="Pictures/a.png"/><svg:title>Logo</svg:title><svg:desc>A logo</svg:desc></draw:frame>`
	in := func(inner string) string {
		return `<draw:frame svg:x="1cm" svg:y="1cm"><draw:image xlink:href="Pictures/a.png"/><svg:desc>A logo</svg:desc>` + inner + `</draw:frame>`
	}
	png := member{name: "Pictures/a.png", data: "png"}
	slide := func(inner string) string {
		return `<office:presentation><draw:page draw:name="page1" draw:master-page-name="M">` + inner + `</draw:page></office:presentation>`
	}
	master := func(inner string) member {
		return member{name: "styles.xml", data: stylesXML("", "", `<style:master-page style:name="M">`+inner+`</style:master-page>`)}
	}
	const only, none = gofastcore.WarnPartImageOnly, gofastcore.WarnPartNoText
	cases := []struct {
		name string
		data []byte
		// The codes wanted of the two, with images on and with none, and
		// the message of part.image_only.
		on, off, msg string
	}{
		{"one picture", textDoc(t, "", `<text:p>`+pic+`</text:p>`, png), only, only, "1 image, no text"},
		{"two pictures", textDoc(t, "", `<text:p>`+pic+`</text:p><text:p>`+pic+`</text:p>`, png), only, only, "2 images, no text"},
		{"a picture with alternative text", textDoc(t, "", `<text:p>`+alt+`</text:p>`, png), only, only, "1 image, no text"},
		{"a picture with a title and a description", textDoc(t, "", `<text:p>`+both+`</text:p>`, png), only, only, "1 image, no text"},
		{"pictures with alternative text and without", textDoc(t, "", `<text:p>`+alt+`</text:p><text:p>`+pic+both+`</text:p>`, png), only, only, "3 images, no text"},
		{"a picture with text written on it", textDoc(t, "", `<text:p><draw:frame><draw:image xlink:href="Pictures/a.png"><text:p>ABC</text:p></draw:image><svg:desc>A logo</svg:desc></draw:frame></text:p>`, png), "", "", ""},
		{"a picture with an image map", textDoc(t, "", `<text:p>`+in(`<draw:image-map><draw:area-rectangle xlink:href="https://example.org/"><svg:title>Home</svg:title></draw:area-rectangle></draw:image-map>`)+`</text:p>`, png), "", "", ""},
		{"a QR code", textDoc(t, "", `<text:p>`+in(`<loext:qrcode office:string-value="https://example.org/"/>`)+`</text:p>`, png), "", "", ""},
		{"a picture and text", textDoc(t, "", `<text:p>Text`+pic+`</text:p>`, png), "", "", ""},
		{"nothing", textDoc(t, "", `<text:p/>`), none, none, ""},
		{"a table and its drawing", textDoc(t, "", `<text:p><draw:frame><table:table><table:table-row><table:table-cell><text:p>cell</text:p></table:table-cell></table:table-row></table:table>`+
			`<draw:image xlink:href="Pictures/a.png"/></draw:frame></text:p>`, png), "", "", ""},
		{"a sheet with a picture", bodyDoc(t, sheetMIME, "", `<office:spreadsheet><table:table table:name="S"><table:shapes>`+pic+`</table:shapes><table:table-row><table:table-cell/></table:table-row></table:table></office:spreadsheet>`, png), only, only, "1 image, no text"},
		{"a slide with a picture", bodyDoc(t, slideMIME, "", slide(pic), png, master("")), only, only, "1 image, no text"},
		{"a slide with a picture, text on its master", bodyDoc(t, slideMIME, "", slide(pic), png,
			master(`<draw:frame svg:x="1cm" svg:y="5cm"><draw:text-box><text:p>Company</text:p></draw:text-box></draw:frame>`)), "", "", ""},
		{"an empty slide, a picture on its master", bodyDoc(t, slideMIME, "", slide(""), png, master(pic)), only, only, "1 image, no text"},
		{"a slide and its master with a picture each", bodyDoc(t, slideMIME, "", slide(pic), png, master(pic)), only, only, "2 images, no text"},
		{"a slide and its master with a described picture each", bodyDoc(t, slideMIME, "", slide(alt), png, master(both)), only, only, "2 images, no text"},
		{"a described picture on a slide, text on its master", bodyDoc(t, slideMIME, "", slide(alt), png,
			master(`<draw:frame svg:x="1cm" svg:y="5cm"><draw:text-box><text:p>Company</text:p></draw:text-box></draw:frame>`)), "", "", ""},
		{"an empty slide, an empty master", bodyDoc(t, slideMIME, "", slide(""), master("")), none, none, ""},
		{"a page of a drawing with a picture", bodyDoc(t, drawMIME, "", `<office:drawing><draw:page draw:name="page1">`+pic+`</draw:page></office:drawing>`, png), only, only, "1 image, no text"},
	}
	for _, c := range cases {
		for _, images := range []gofastcore.ImageMode{gofastcore.ImagesMeta, gofastcore.ImagesNone} {
			want, mode := c.on, "images on"
			if images == gofastcore.ImagesNone {
				want, mode = c.off, "ImagesNone"
			}
			doc := extract(t, c.data, &gofastcore.Options{Images: images})
			p := &doc.Parts[0]
			var got []string
			for _, w := range p.Warnings {
				if w.Code != only && w.Code != none {
					continue
				}
				got = append(got, w.Code)
				switch {
				case w.Code == only && (w.Severity != gofastcore.SeverityWarning || w.Message != c.msg):
					t.Errorf("%s, %s: part.image_only %s %q, want warning %q", c.name, mode, w.Severity, w.Message, c.msg)
				case w.Code == none && w.Severity != gofastcore.SeverityInfo:
					t.Errorf("%s, %s: part.no_text %s", c.name, mode, w.Severity)
				}
			}
			if g := strings.Join(got, " "); g != want {
				t.Errorf("%s, %s: %q, want %q (blocks %s)", c.name, mode, g, want, summary(p.Blocks))
			}
		}
	}
}

// The stored part of pictures alone (those of a master page no slide
// uses, read with Options.UnusedMasters) is part.image_only with every Options.Images, as the other parts
// are: with alternative text or without, and with ImagesNone too, where a
// picture with no alternative text leaves no block and the part is there
// to say what the file holds. Text among them (a master's own text) and
// the part is not one of pictures alone.
func TestStoredPartImageOnly(t *testing.T) {
	pic := `<draw:frame svg:x="1cm" svg:y="1cm"><draw:image xlink:href="Pictures/a.png"/></draw:frame>`
	alt := `<draw:frame svg:x="1cm" svg:y="1cm"><draw:image xlink:href="Pictures/a.png"/><svg:title>Logo</svg:title><svg:desc>A logo</svg:desc></draw:frame>`
	text := `<draw:frame svg:x="1cm" svg:y="5cm"><draw:text-box><text:p>Company</text:p></draw:text-box></draw:frame>`
	png := member{name: "Pictures/a.png", data: "png"}
	body := `<office:presentation><draw:page draw:name="page1" draw:master-page-name="M"><draw:frame svg:x="1cm" svg:y="1cm"><draw:text-box><text:p>Text</text:p></draw:text-box></draw:frame></draw:page></office:presentation>`
	cases := []struct {
		name, unused string
		want         bool
		on, off      string // the stored part's blocks
	}{
		{"a picture", pic, true, "image\n", ""},
		{"a described picture", alt, true, "image A logo\nnote Logo\n", "note A logo\nnote Logo\n"},
		{"two pictures", pic + alt, true, "image\nimage A logo\nnote Logo\n", "note A logo\nnote Logo\n"},
		{"a picture and text", pic + text, false, "image\nheader Company\n", "header Company\n"},
	}
	for _, c := range cases {
		data := bodyDoc(t, slideMIME, "", body, png, member{name: "styles.xml", data: stylesXML("", "",
			`<style:master-page style:name="M"/><style:master-page style:name="U">`+c.unused+`</style:master-page>`)})
		for _, images := range []gofastcore.ImageMode{gofastcore.ImagesMeta, gofastcore.ImagesNone} {
			want, mode := c.on, "images on"
			if images == gofastcore.ImagesNone {
				want, mode = c.off, "ImagesNone"
			}
			doc := extract(t, data, &gofastcore.Options{Images: images, UnusedMasters: true})
			var st *gofastcore.Part
			for i := range doc.Parts {
				if doc.Parts[i].Kind == gofastcore.PartStored {
					st = &doc.Parts[i]
				}
			}
			if st == nil {
				t.Errorf("%s, %s: no stored part", c.name, mode)
				continue
			}
			if got := summary(st.Blocks); got != want {
				t.Errorf("%s, %s: stored blocks %q, want %q", c.name, mode, got, want)
			}
			if got := st.Has(gofastcore.WarnPartImageOnly); got != c.want {
				t.Errorf("%s, %s: part.image_only %v, want %v (warnings %+v)", c.name, mode, got, c.want, st.Warnings)
			}
		}
	}
}
