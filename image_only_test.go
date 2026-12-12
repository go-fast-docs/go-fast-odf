package gofastodf

import (
	"strings"
	"testing"

	"github.com/go-fast-docs/go-fast-core"
)

// A part with no text that holds pictures is part.image_only (warning),
// with their number, whatever Options.Images says; one that holds nothing
// is part.no_text (info). A part has text when it has a block that is not
// a picture, or a picture with alternative text: with ImagesNone the note
// of a picture's alternative text is text, as go-fast-html has it. A
// picture that is the drawing of the frame's table is not a picture of
// the part. A slide's pictures and its master's count together.
func TestPartImageOnly(t *testing.T) {
	pic := `<draw:frame svg:x="1cm" svg:y="1cm"><draw:image xlink:href="Pictures/a.png"/></draw:frame>`
	alt := `<draw:frame svg:x="1cm" svg:y="1cm"><draw:image xlink:href="Pictures/a.png"/><svg:desc>A logo</svg:desc></draw:frame>`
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
		{"a picture with alternative text", textDoc(t, "", `<text:p>`+alt+`</text:p>`, png), "", "", ""},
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
