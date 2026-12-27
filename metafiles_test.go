// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastodf

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"math"
	"strings"
	"testing"
	"unicode/utf16"

	"github.com/go-fast-docs/go-fast-core"
)

// emf is an EMF file of 100 by 80 pixels that draws lines of text, one
// under the other, or where there are none paints m over all of it. One
// that is cut ends before its records do.
func emf(m image.Image, cut bool, lines ...string) []byte {
	long := func(b []byte, v ...int) []byte {
		for _, v := range v {
			b = binary.LittleEndian.AppendUint32(b, uint32(v))
		}
		return b
	}
	var recs []byte
	n := 2
	rec := func(kind int, fields []int, tail []byte) {
		recs = append(long(long(recs, kind, 8+4*len(fields)+len(tail)), fields...), tail...)
		n++
	}
	for i, s := range lines {
		u := utf16.Encode([]rune(s))
		b := make([]byte, (2*len(u)+3)&^3)
		for k, c := range u {
			binary.LittleEndian.PutUint16(b[2*k:], c)
		}
		one := int(math.Float32bits(1))
		rec(84, []int{0, 0, 100, 80, 1, one, one, 2, 20 * i, len(u), 76, 0, 0, 0, -1, -1, 0}, b) // EMR_EXTTEXTOUTW
	}
	if m != nil {
		w, h := m.Bounds().Dx(), m.Bounds().Dy()
		head := long(binary.LittleEndian.AppendUint16(binary.LittleEndian.AppendUint16(long(nil, 40, w, h), 1), 24), 0, 0, 0, 0, 0, 0)
		var pix []byte
		for y := h - 1; y >= 0; y-- {
			row := make([]byte, (3*w+3)&^3)
			for x := range w {
				c := color.NRGBAModel.Convert(m.At(x, y)).(color.NRGBA)
				row[3*x], row[3*x+1], row[3*x+2] = c.B, c.G, c.R
			}
			pix = append(pix, row...)
		}
		rec(81, []int{0, 0, 99, 79, 0, 0, 0, 0, w, h, 80, len(head), 80 + len(head), len(pix), 0, 0x00CC0020, 100, 80}, append(head, pix...)) // EMR_STRETCHDIBITS
	}
	if !cut {
		recs = long(recs, 14, 20, 0, 0, 20)
	}
	b := long(nil, 1, 100, 0, 0, 99, 79, 0, 0, 2540, 2032, 0x464D4520, 0x10000, 100+len(recs), n, 16, 0, 0, 0, 1000, 1000, 254, 254, 0, 0, 0)
	return append(b, recs...)
}

// emfIcon is the EMF file of an icon with a label, as OLE makes it.
func emfIcon(label string) []byte {
	b := append(emf(image.NewGray(image.Rect(0, 0, 4, 2)), true), emf(nil, true, label)[100:]...)
	for range 2 {
		b = append(b, 70, 0, 0, 0, 32, 0, 0, 0, 18, 0, 0, 0) // EMR_COMMENT
		for _, c := range "IconOnly\x00\x00" {
			b = append(b, byte(c), 0)
		}
	}
	return append(b, 14, 0, 0, 0, 20, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 20, 0, 0, 0) // EMR_EOF
}

// drawnLines is what the pictures of a document and the text drawn in them
// are.
func drawnLines(doc *gofastcore.Document) string {
	var out []string
	for _, p := range doc.Parts {
		for i := range p.Blocks {
			b := &p.Blocks[i]
			switch {
			case b.Image != nil:
				s := fmt.Sprintf("%d %s %s", p.Number, b.Image.ID, b.Image.MIME)
				if c := b.Attrs[gofastcore.AttrChild]; c != "" {
					s += " child " + c
				}
				out = append(out, s)
			case b.Attrs[gofastcore.AttrNoteType] == gofastcore.NotePictureText:
				s := fmt.Sprintf("%d %q of %s", p.Number, b.Text, b.Attrs[gofastcore.AttrPicture])
				if b.Display != 0 {
					s += " " + b.Display.String()
				}
				if i > 0 && p.Blocks[i-1].Image != nil && p.Blocks[i-1].Loc != b.Loc {
					s += " at another place than its picture"
				}
				out = append(out, s)
			}
		}
	}
	return strings.Join(out, "\n")
}

// TestDrawings: the text that a drawing of Windows (EMF) draws follows it,
// whatever Options.Images is and whatever its name says it is, at the first
// of the places that show it. One that is one bitmap and no more is given as
// that.
func TestDrawings(t *testing.T) {
	photo, err := png.Decode(strings.NewReader(string(storedGrid.png(t))))
	if err != nil {
		t.Fatal(err)
	}
	labels, bitmap := emf(nil, false, "Größe", "1 000 €"), emf(photo, false)
	members := []member{{name: "Pictures/a.png", data: string(labels)}, {name: "Pictures/b", data: string(bitmap)}}
	frame := func(name string) string { return turnedFrame("", "Pictures/"+name, 0) }
	turned := turnedFrame("", "Pictures/b", 90)
	master := stylesXML("", "", `<style:master-page style:name="M">`+frame("a.png")+`</style:master-page>`)
	page := `<draw:page draw:master-page-name="M">`
	flat := func(data []byte) string {
		return `<draw:frame><draw:image><office:binary-data>` + base64.StdEncoding.EncodeToString(data) + `</office:binary-data></draw:image></draw:frame>`
	}
	const note = `1 "Größe\n1 000 €" of Pictures/a.png`
	for _, c := range []struct {
		name string
		data []byte
		note string
		rest string
		grid string
	}{
		{"text", textDoc(t, "", `<text:p>x`+frame("a.png")+`</text:p><text:p>y`+turned+frame("a.png")+`</text:p>`, members...), note,
			"1 Pictures/b-bitmap-r90 image/png\n1 Pictures/a.png image/emf", "da/eb/fc"},
		{"sheet", bodyDoc(t, sheetMIME, "", `<office:spreadsheet><table:table table:name="S"><table:table-row><table:table-cell office:value-type="string"><text:p>x</text:p>`+frame("a.png")+turned+`</table:table-cell><table:table-cell>`+frame("a.png")+`</table:table-cell></table:table-row></table:table></office:spreadsheet>`, members...), note,
			"1 Pictures/b-bitmap-r90 image/png\n1 Pictures/a.png image/emf", "da/eb/fc"},
		{"slides", bodyDoc(t, slideMIME, "", `<office:presentation>`+page+`</draw:page>`+page+turned+`</draw:page></office:presentation>`, append(members, member{name: "styles.xml", data: master})...), note,
			"2 Pictures/b-bitmap-r90 image/png\n2 Pictures/a.png image/emf", "da/eb/fc"},
		{"flat", []byte(`<office:document` + namespaces + ` office:mimetype="` + textMIME + `"><office:body><office:text><text:p>x` + flat(labels) + `</text:p><text:p>y` + flat(bitmap) + flat(labels) + `</text:p></office:text></office:body></office:document>`),
			strings.Replace(note, "Pictures/a.png", "inline-"+sum8(labels), 1), "1 inline-" + sum8(bitmap) + "-bitmap image/png\n1 inline-" + sum8(labels) + " image/emf", "abc/def"},
	} {
		first := c.note[strings.LastIndex(c.note, " ")+1:]
		shown := "1 " + first + " image/emf\n" + c.note + "\n" + c.rest
		for mode, want := range map[gofastcore.ImageMode]string{gofastcore.ImagesMeta: shown, gofastcore.ImagesData: shown, gofastcore.ImagesNone: c.note} {
			doc := extract(t, c.data, &gofastcore.Options{Images: mode})
			if got := drawnLines(doc); got != want {
				t.Errorf("%s, images %v:\n%s\nwant:\n%s", c.name, mode, got, want)
			}
			for _, img := range images(doc) {
				if mode == gofastcore.ImagesData && img.MIME == "image/png" && readGrid(t, img.Data) != c.grid {
					t.Errorf("%s: the bitmap is %s, want %s", c.name, readGrid(t, img.Data), c.grid)
				}
			}
			for _, w := range doc.Warnings {
				if w.Code == gofastcore.WarnInputUnreadContent || w.Code == gofastcore.WarnInputStreamDamaged {
					t.Errorf("%s: %v", c.name, w)
				}
			}
		}
	}
}

// sum8 is what inlineID has of data.
func sum8(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:8])
}

// TestDrawingNotRead: a drawing that ends before its records do is said,
// once however many slides show it, and the text up to there is given. A
// slide of drawings alone holds no text but pictures. Where the first slide
// that shows a drawing is hidden, the first that is not has its text too.
func TestDrawingNotRead(t *testing.T) {
	page := `<draw:page%s>` + turnedFrame("", "Pictures/a.wmf", 0) + `</draw:page>`
	data := bodyDoc(t, slideMIME, `<style:style style:name="H" style:family="drawing-page"><style:drawing-page-properties presentation:visibility="hidden"/></style:style>`,
		`<office:presentation>`+fmt.Sprintf(page, ` draw:style-name="H"`)+strings.Repeat(fmt.Sprintf(page, ""), 2)+`</office:presentation>`,
		member{name: "Pictures/a.wmf", data: string(emf(nil, true, "before"))})
	for mode, want := range map[gofastcore.ImageMode]string{
		gofastcore.ImagesNone: "1 \"before\" of Pictures/a.wmf hidden\n2 \"before\" of Pictures/a.wmf",
		gofastcore.ImagesMeta: "1 Pictures/a.wmf image/emf\n1 \"before\" of Pictures/a.wmf hidden\n2 Pictures/a.wmf image/emf\n2 \"before\" of Pictures/a.wmf\n3 Pictures/a.wmf image/emf",
	} {
		doc := extract(t, data, &gofastcore.Options{Images: mode})
		if got := drawnLines(doc); got != want {
			t.Errorf("images %v:\n%s\nwant:\n%s", mode, got, want)
		}
		if w := warningOf(doc, gofastcore.WarnInputUnreadContent); w == nil || w.Message != gofastcore.UnreadContentMessage([]gofastcore.Unread{{N: 1, One: "damaged drawing (WMF or EMF)"}}) {
			t.Errorf("images %v: %v", mode, doc.Warnings)
		}
		for _, p := range doc.Parts {
			if !p.Has(gofastcore.WarnPartImageOnly) {
				t.Errorf("images %v, slide %d: %v", mode, p.Number, p.Warnings)
			}
		}
	}
}

// TestObjectPictures: the picture of an embedded file names it, also in a
// group with other pictures and where the file is shown again, and the text
// drawn in it is given only where the file is not read. The label of an icon
// is given always. The picture of a chart, which is read where it stands, is not given, nor is its text.
func TestObjectPictures(t *testing.T) {
	object := func(n int, look string) string {
		return fmt.Sprintf(`<draw:frame><draw:object xlink:href="./Object %d"/><draw:image xlink:href="./ObjectReplacements/%s"/></draw:frame>`, n, look)
	}
	inner := content("", `<text:p>label</text:p>`)
	chart := `<office:document-content` + namespaces + `><office:body><office:chart><chart:chart chart:class="chart:bar"><chart:title><text:p>T</text:p></chart:title></chart:chart></office:chart></office:body></office:document-content>`
	for _, icon := range []bool{false, true} {
		look := emf(nil, false, "label")
		if icon {
			look = emfIcon("label")
		}
		data := textDoc(t, "", `<text:p>a`+object(3, "c")+`</text:p><text:p>b<draw:g>`+turnedFrame("", "Pictures/a.png", 0)+object(1, "a")+object(2, "b")+`</draw:g></text:p><text:p>c`+object(1, "a")+`</text:p>`,
			member{name: "Object 1/content.xml", data: inner}, member{name: "Object 2/content.xml", data: inner}, member{name: "Object 3/content.xml", data: chart},
			member{name: "Pictures/a.png", data: string(storedGrid.png(t))},
			member{name: "ObjectReplacements/a", data: string(look)},
			member{name: "ObjectReplacements/b", data: string(emf(nil, false, "other"))},
			member{name: "ObjectReplacements/c", data: string(emf(nil, true, "chart"))})
		const replacement = "1 ObjectReplacements/%s image/emf child %d\n"
		a, b := fmt.Sprintf(replacement, "a", 1), fmt.Sprintf(replacement, "b", 2)
		first := "1 Pictures/a.png image/png\n"
		child := func(ctx context.Context, name, mime string, r io.ReaderAt, size int64, o *gofastcore.Options) (*gofastcore.Document, error) {
			return Extract(ctx, r, size, o)
		}
		reads := func(name, mime string, r io.ReaderAt, size int64) bool { return name == "Object 1" }
		labels, other := "1 \"label\" of ObjectReplacements/a\n", "1 \"other\" of ObjectReplacements/b\n"
		kept := ""
		if icon {
			kept = labels
		}
		for _, c := range []struct {
			opts gofastcore.Options
			want string
		}{
			{gofastcore.Options{Child: child, ChildReads: reads}, first + a + kept + b + other + a},
			{gofastcore.Options{Child: child}, first + a + labels + b + other + a},
			{gofastcore.Options{ChildReads: reads}, first + a + labels + b + other + a},
			{gofastcore.Options{Child: child, ChildReads: reads, Images: gofastcore.ImagesNone}, kept + other},
		} {
			doc := extract(t, data, &c.opts)
			if got := drawnLines(doc) + "\n"; got != c.want {
				t.Errorf("%s\nwant:\n%s", got, c.want)
			}
			if len(doc.Children) != 2 || doc.Children[0].Source.Name != "Object 1" || doc.Children[1].Source.Name != "Object 2" {
				t.Errorf("%d children", len(doc.Children))
			}
			if w := warningOf(doc, gofastcore.WarnInputUnreadContent); w != nil {
				t.Error(w)
			}
		}
	}
}

// TestDrawingLimits: the text drawn in pictures is taken from the text the
// document may hold, and what they expand to from what it may decode. Both
// end at the same place, and the document is the same, with any number of
// workers and in every mode.
func TestDrawingLimits(t *testing.T) {
	var members []member
	var pages strings.Builder
	for i := range 40 {
		name := fmt.Sprintf("Pictures/%d", i)
		members = append(members, member{name: name, data: string(emf(nil, false, fmt.Sprintf("drawing %d %s", i, strings.Repeat("label ", 100))))})
		pages.WriteString(`<draw:page><draw:frame><draw:text-box><text:p>` + strings.Repeat("slide ", 20) + `</text:p></draw:text-box></draw:frame>` + turnedFrame("", name, 0) + `</draw:page>`)
	}
	data := bodyDoc(t, slideMIME, "", `<office:presentation>`+pages.String()+`</office:presentation>`, members...)
	for _, mode := range []gofastcore.ImageMode{gofastcore.ImagesNone, gofastcore.ImagesMeta, gofastcore.ImagesData} {
		var first []byte
		for _, workers := range []int{1, 2, 8} {
			doc := extract(t, data, &gofastcore.Options{Images: mode, Workers: workers, Limits: gofastcore.Limits{MaxTextBytes: 32 << 10}})
			js, err := json.Marshal(doc)
			if err != nil {
				t.Fatal(err)
			}
			if first == nil {
				first = js
				n := strings.Count(drawnLines(doc), "drawing")
				if n < 5 || n > 35 || !strings.Contains(string(js), "the text of 1 drawing (WMF or EMF) is left out") || strings.Count(string(js), `"slide slide`) != 40 {
					t.Fatalf("images %v: the text of %d drawings is given", mode, n)
				}
			}
			if string(js) != string(first) {
				t.Errorf("images %v: %d workers give another document", mode, workers)
			}
		}
	}
	doc := extract(t, textDoc(t, "", `<text:p>a`+turnedFrame("", "Pictures/0", 0)+`</text:p>`, member{name: "Pictures/0", data: string(emf(nil, false, strings.Repeat("label ", 4000)))}),
		&gofastcore.Options{Images: gofastcore.ImagesNone, Limits: gofastcore.Limits{MaxDecodedBytes: 8 << 10}})
	if w := warningOf(doc, gofastcore.WarnLimitExceeded); w == nil || !strings.Contains(w.Message, "pictures were not read") && !strings.Contains(fmt.Sprint(doc.Warnings), "pictures were not read") {
		t.Errorf("a drawing past the limit on decoded bytes: %v", doc.Warnings)
	}
}
