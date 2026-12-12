package gofastodf

import (
	"reflect"
	"testing"

	"github.com/go-fast-docs/go-fast-core"
)

// With Options.Images ImagesNone a picture has no block, and its
// alternative text is kept: a note of type attribute where the picture
// stood, once, before the text written on the picture, at the picture's
// location, named as the file names the text: svg:desc, else svg:title,
// the one the picture's block has with images on. A picture with no
// alternative text gives no note, nor one whose frame's table or object
// stands for it. The note carries the display reasons the picture's
// block carries with images on (a frame not displayed, a hidden section,
// a paragraph a field hides), and nothing else of the picture.
// With images on nothing changes: the picture's block has the text.
func TestAltTextKeptWithoutImages(t *testing.T) {
	frame := func(attrs, inner string) string {
		return `<draw:frame ` + attrs + `><draw:image xlink:href="Pictures/a.png"/>` + inner + `</draw:frame>`
	}
	body := `<text:p>Both` + frame(`draw:name="F1"`, `<svg:title>Logo</svg:title><svg:desc>Company logo</svg:desc>`) + `</text:p>` +
		`<text:p>Title` + frame(`draw:name="F2"`, `<svg:title>A title</svg:title>`) + `</text:p>` +
		`<text:p>Empty description` + frame(`draw:name="F3"`, `<svg:title>Kept</svg:title><svg:desc></svg:desc>`) + `</text:p>` +
		`<text:p>None` + frame(`draw:name="F4"`, ``) + `</text:p>` +
		`<text:p>Empty` + frame(`draw:name="F5"`, `<svg:title/><svg:desc> </svg:desc>`) + `</text:p>` +
		`<text:p>Text on it<draw:frame draw:name="F6"><draw:image xlink:href="Pictures/a.png"><text:p>ABC</text:p></draw:image>` +
		`<draw:image xlink:href="Pictures/b.png"/><svg:desc>Drawn letters</svg:desc></draw:frame></text:p>` +
		`<text:p>Not displayed` + frame(`draw:name="F7" draw:display="none"`, `<svg:desc>Unseen</svg:desc>`) + `</text:p>` +
		`<text:section text:name="S" text:display="none"><text:p>In a hidden section` + frame(`draw:name="F9"`, `<svg:title>In hiding</svg:title>`) + `</text:p></text:section>` +
		`<text:p>Hidden by a field<text:hidden-paragraph text:condition="ooow:x" text:is-hidden="true"/>` + frame(`draw:name="F10"`, `<svg:desc>With its paragraph</svg:desc>`) + `</text:p>` +
		`<text:p>Table<draw:frame draw:name="F8"><table:table><table:table-row><table:table-cell><text:p>cell</text:p></table:table-cell></table:table-row></table:table>` +
		`<draw:image xlink:href="Pictures/a.png"/><svg:desc>Its preview</svg:desc></draw:frame></text:p>`
	data := textDoc(t, "", body, member{name: "Pictures/a.png", data: "png"}, member{name: "Pictures/b.png", data: "png"})

	on := body2(t, data, nil)
	check(t, on, `
paragraph Both
image Company logo
paragraph Title
image A title
paragraph Empty description
image Kept
paragraph None
image
paragraph Empty
image
paragraph Text on it
image Drawn letters
paragraph ABC
paragraph Not displayed
image{hidden} Unseen
paragraph{hidden} In a hidden section
image{hidden} In hiding
paragraph{hidden} Hidden by a field
image{hidden} With its paragraph
paragraph Table
table |cell`)
	for _, b := range on {
		if b.Kind == gofastcore.KindNote {
			t.Errorf("with images on, a note: %+v", b)
		}
	}

	none := body2(t, data, &gofastcore.Options{Images: gofastcore.ImagesNone})
	check(t, none, `
paragraph Both
note Company logo
paragraph Title
note A title
paragraph Empty description
note Kept
paragraph None
paragraph Empty
paragraph Text on it
note Drawn letters
paragraph ABC
paragraph Not displayed
note{hidden} Unseen
paragraph{hidden} In a hidden section
note{hidden} In hiding
paragraph{hidden} Hidden by a field
note{hidden} With its paragraph
paragraph Table
table |cell`)
	// Each note: its type and the name of the text, and nothing else in
	// Attrs; the display reasons and the location the picture's block
	// has with images on.
	want := map[string]string{"Company logo": "svg:desc", "A title": "svg:title", "Kept": "svg:title", "Drawn letters": "svg:desc",
		"Unseen": "svg:desc", "In hiding": "svg:title", "With its paragraph": "svg:desc"}
	images := map[string]gofastcore.Location{}
	shown := map[string]gofastcore.Display{}
	for _, b := range on {
		if b.Kind == gofastcore.KindImage && b.Text != "" {
			images[b.Text] = b.Loc
			shown[b.Text] = b.Display
		}
	}
	seen := 0
	for _, b := range none {
		if b.Kind == gofastcore.KindImage {
			t.Errorf("an image block with ImagesNone: %+v", b)
		}
		if b.Kind != gofastcore.KindNote {
			continue
		}
		seen++
		if got := (map[string]string{gofastcore.AttrNoteType: gofastcore.NoteAttribute, "attribute": want[b.Text]}); !reflect.DeepEqual(b.Attrs, got) {
			t.Errorf("note %q: attrs %v, want %v", b.Text, b.Attrs, got)
		}
		if b.Display != shown[b.Text] || len(b.Spans) != 0 || b.Image != nil {
			t.Errorf("note %q: display %v, its picture's %v; spans %v, image %v", b.Text, b.Display, shown[b.Text], b.Spans, b.Image)
		}
		if loc, ok := images[b.Text]; !ok || b.Loc != loc || loc.Length == 0 {
			t.Errorf("note %q at %+v, its picture at %+v", b.Text, b.Loc, loc)
		}
	}
	if seen != len(want) {
		t.Errorf("%d notes, want %d", seen, len(want))
	}

	// On a slide the note has the frame's box, as the picture has.
	slide := `<office:presentation><draw:page draw:name="page1">` +
		`<draw:frame svg:x="2cm" svg:y="5cm" svg:width="4cm" svg:height="3cm"><draw:image xlink:href="Pictures/a.png"/><svg:desc>Chart of sales</svg:desc></draw:frame>` +
		`<draw:frame svg:x="2cm" svg:y="1cm" svg:width="4cm" svg:height="1cm"><draw:text-box><text:p>Above</text:p></draw:text-box></draw:frame>` +
		`</draw:page></office:presentation>`
	sdata := bodyDoc(t, slideMIME, "", slide, member{name: "Pictures/a.png", data: "png"})
	son := extract(t, sdata, nil).Parts[0].Blocks
	snone := extract(t, sdata, &gofastcore.Options{Images: gofastcore.ImagesNone}).Parts[0].Blocks
	check(t, son, `
paragraph Above
image Chart of sales`)
	check(t, snone, `
paragraph Above
note Chart of sales`)
	if len(son) == 2 && len(snone) == 2 {
		if snone[1].Loc != son[1].Loc || snone[1].Loc.BBox == (gofastcore.Rect{}) {
			t.Errorf("slide: note at %+v, picture at %+v", snone[1].Loc, son[1].Loc)
		}
		if snone[1].Attrs["attribute"] != "svg:desc" || snone[1].Attrs[gofastcore.AttrNoteType] != gofastcore.NoteAttribute {
			t.Errorf("slide: note attrs %v", snone[1].Attrs)
		}
	}
}

// body2 extracts data with opts and returns the blocks of the body part.
func body2(t *testing.T, data []byte, opts *gofastcore.Options) []gofastcore.Block {
	t.Helper()
	return body(t, extract(t, data, opts))
}
