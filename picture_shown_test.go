// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastodf

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/go-fast-docs/go-fast-core"
)

// grid is a picture as the letters of its pixels, a string a row.
type grid []string

// storedGrid is the picture the tests place: no two of its eight
// positions are alike.
var storedGrid = grid{"abc", "def"}

// png writes the grid as a PNG: a letter is a shade.
func (g grid) png(t testing.TB) []byte {
	t.Helper()
	img := image.NewGray(image.Rect(0, 0, len(g[0]), len(g)))
	for y, row := range g {
		for x := range row {
			img.SetGray(x, y, color.Gray{row[x]})
		}
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// readGrid reads a grid back from the data of a picture.
func readGrid(t testing.TB, data []byte) string {
	t.Helper()
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	var rows grid
	for y := range img.Bounds().Dy() {
		row := ""
		for x := range img.Bounds().Dx() {
			row += string(rune(color.GrayModel.Convert(img.At(x, y)).(color.Gray).Y))
		}
		rows = append(rows, row)
	}
	return strings.Join(rows, "/")
}

// shown returns the grid as the document shows it: mirrored first, then turned
// clockwise by quarters.
func (g grid) shown(flipH, flipV bool, quarters int) string {
	rows := make([][]byte, len(g))
	for i, r := range g {
		rows[i] = []byte(r)
		if flipH {
			slices.Reverse(rows[i])
		}
	}
	if flipV {
		slices.Reverse(rows)
	}
	for range quarters {
		turned := make([][]byte, len(rows[0]))
		for x := range turned {
			for _, row := range slices.Backward(rows) {
				turned[x] = append(turned[x], row[x])
			}
		}
		rows = turned
	}
	return string(bytes.Join(rows, []byte("/")))
}

// turnedFrame is a draw:frame with the picture in the member name,
// mirrored by its style and then turned clockwise by a number of degrees.
func turnedFrame(style, name string, degrees float64) string {
	place := ` svg:x="2cm" svg:y="1cm"`
	if degrees != 0 {
		// ODF's angle is in radians and turns the other way.
		place = fmt.Sprintf(` draw:transform="rotate (%.10f) translate (2cm 1cm)"`, -degrees*3.14159265358979/180)
	}
	return `<draw:frame ` + style + ` svg:width="3cm" svg:height="2cm"` + place + `><draw:image xlink:href="` + name + `"/></draw:frame>`
}

const mirrorStyles = `<style:style style:name="H" style:family="graphic"><style:graphic-properties style:mirror="horizontal"/></style:style>` +
	`<style:style style:name="V" style:family="graphic"><style:graphic-properties style:mirror="vertical"/></style:style>` +
	`<style:style style:name="HV" style:family="graphic"><style:graphic-properties style:mirror="vertical horizontal"/></style:style>` +
	`<style:style style:name="N" style:family="graphic" style:parent-style-name="H"><style:graphic-properties style:mirror="none"/></style:style>` +
	`<style:style style:name="C" style:family="graphic" style:parent-style-name="H"><style:graphic-properties draw:stroke="none"/></style:style>` +
	`<style:style style:name="P" style:family="presentation"><style:graphic-properties style:mirror="horizontal"/></style:style>`

// placement is a way a file can say a position, and what the ID then has
// after it.
type placement struct {
	style        string
	flipH, flipV bool
	rot          float64 // degrees
	quarters     int     // the nearest
	suffix       string
}

var placements = []placement{
	{"", false, false, 0, 0, ""}, {"", false, false, 90, 1, "-r90"}, {"", false, false, 180, 2, "-r180"}, {"", false, false, 270, 3, "-r270"},
	{`draw:style-name="H"`, true, false, 0, 0, "-m"}, {`draw:style-name="H"`, true, false, 90, 1, "-m90"},
	{`draw:style-name="C"`, true, false, 180, 2, "-m180"}, {`presentation:style-name="P"`, true, false, 270, 3, "-m270"},
	{`draw:style-name="V"`, false, true, 0, 0, "-m180"}, {`draw:style-name="V"`, false, true, 90, 1, "-m270"}, {`draw:style-name="HV"`, true, true, 0, 0, "-r180"},
	{`draw:style-name="N"`, false, false, 0, 0, ""}, {"", false, false, 12, 0, ""}, {"", false, false, -80, 3, "-r270"},
}

// images returns the images of a document.
func images(doc *gofastcore.Document) (out []*gofastcore.Image) {
	for i := range doc.Parts {
		for j := range doc.Parts[i].Blocks {
			if img := doc.Parts[i].Blocks[j].Image; img != nil {
				out = append(out, img)
			}
		}
	}
	return out
}

// TestPictureAsShown: the data of a picture that a document turns or
// mirrors is the picture as it is shown there, each position is an image
// with an ID of its own that has its data once, and the ID and the size
// are the same without the data.
func TestPictureAsShown(t *testing.T) {
	data := storedGrid.png(t)
	pic := member{name: "Pictures/a.png", data: string(data)}
	var text, slide, sheet, inline strings.Builder
	for _, p := range placements {
		f := turnedFrame(p.style, "Pictures/a.png", p.rot)
		text.WriteString(`<text:p>` + f + `</text:p>`)
		slide.WriteString(f)
		sheet.WriteString(f)
		inline.WriteString(`<text:p>` + strings.Replace(f, `<draw:image xlink:href="Pictures/a.png"/>`,
			`<draw:image><office:binary-data>`+base64.StdEncoding.EncodeToString(data)+`</office:binary-data></draw:image>`, 1) + `</text:p>`)
	}
	files := map[string][]byte{
		"odt": textDoc(t, mirrorStyles, text.String(), pic),
		"odp": bodyDoc(t, slideMIME, mirrorStyles, `<office:presentation><draw:page>`+slide.String()+`</draw:page></office:presentation>`, pic),
		"odg": bodyDoc(t, "application/vnd.oasis.opendocument.graphics", mirrorStyles, `<office:drawing><draw:page>`+slide.String()+`</draw:page></office:drawing>`, pic),
		"ods": bodyDoc(t, "application/vnd.oasis.opendocument.spreadsheet", mirrorStyles, `<office:spreadsheet><table:table><table:shapes>`+sheet.String()+
			`</table:shapes><table:table-row><table:table-cell><text:p>x</text:p></table:table-cell></table:table-row></table:table></office:spreadsheet>`, pic),
		"fodt": []byte(strings.Replace(strings.Replace(content(mirrorStyles, inline.String()), "document-content", `document office:mimetype="`+textMIME+`"`, 1), "</office:document-content>", "</office:document>", 1)),
	}
	for name, file := range files {
		with := images(extract(t, file, &gofastcore.Options{Images: gofastcore.ImagesData}))
		without := images(extract(t, file, nil))
		if len(with) != len(placements) || len(without) != len(placements) {
			t.Fatalf("%s: %d and %d images, want %d", name, len(with), len(without), len(placements))
		}
		// The shapes of a page are in reading order.
		order := make([]int, len(placements))
		for i := range order {
			order[i] = i
		}
		if name == "odp" || name == "odg" {
			order = nil
			for _, img := range with {
				order = append(order, slices.IndexFunc(placements, func(p placement) bool {
					return strings.HasSuffix(img.ID, ".png"+p.suffix)
				}))
			}
		}
		base := with[slices.Index(order, 0)].ID
		given, suffixes := map[string]bool{}, map[string]int{}
		for i, img := range with {
			p := placements[order[i]]
			want := storedGrid.shown(p.flipH, p.flipV, p.quarters)
			suffixes[p.suffix]++
			if img.ID != base+p.suffix || img.Width != strings.Index(want, "/") || img.Height != strings.Count(want, "/")+1 || img.MIME != "image/png" {
				t.Errorf("%s %+v: %s %s %dx%d, want %s as %s", name, p, img.ID, img.MIME, img.Width, img.Height, base+p.suffix, want)
			}
			if m := without[i]; m.ID != img.ID || m.Width != img.Width || m.Height != img.Height || m.Data != nil {
				t.Errorf("%s %+v: without data %+v", name, p, m)
			}
			if given[img.ID] {
				if img.Data != nil {
					t.Errorf("%s %+v: the data is given twice", name, p)
				}
				continue
			}
			given[img.ID] = true
			if img.Data == nil {
				t.Errorf("%s %+v: no data", name, p)
			} else if got := readGrid(t, img.Data); got != want {
				t.Errorf("%s %+v: %s, want %s", name, p, got, want)
			}
			if p.suffix == "" && !bytes.Equal(img.Data, data) {
				t.Errorf("%s %+v: a picture shown as it is stored has other bytes", name, p)
			}
		}
		for _, p := range placements {
			if suffixes[p.suffix]--; p.suffix != "" && suffixes[p.suffix] < 0 {
				t.Errorf("%s: no image shown as %q", name, p.suffix)
			}
		}
	}
}

// TestPictureAsShownOnEverySlide: a mirrored picture of a master page is
// on every slide, and the first has its data; a slide asked for by itself
// has it too.
func TestPictureAsShownOnEverySlide(t *testing.T) {
	master := `<style:master-page style:name="M" style:page-layout-name="PM1">` + turnedFrame(`draw:style-name="H"`, "Pictures/a.png", 0) + `</style:master-page>`
	styles := stylesXML("", mirrorStyles+`<style:page-layout style:name="PM1"><style:page-layout-properties fo:page-width="28cm" fo:page-height="20cm"/></style:page-layout>`, master)
	page := `<draw:page draw:master-page-name="M"/>`
	// In the content, H is another style.
	file := bodyDoc(t, slideMIME, strings.Replace(mirrorStyles, `"horizontal"`, `"vertical"`, 1), `<office:presentation>`+strings.Repeat(page, 2)+
		`<draw:page draw:master-page-name="M">`+turnedFrame(`draw:style-name="H"`, "Pictures/a.png", 0)+`</draw:page></office:presentation>`,
		member{name: "styles.xml", data: styles}, member{name: "Pictures/a.png", data: string(storedGrid.png(t))})
	got := images(extract(t, file, &gofastcore.Options{Images: gofastcore.ImagesData}))
	if len(got) != 4 {
		t.Fatalf("%d images, want 4", len(got))
	}
	for i, want := range []string{"-m", "-m", "-m180", "-m"} {
		if got[i].ID != "Pictures/a.png"+want || (got[i].Data != nil) != (i == 0 || i == 2) {
			t.Errorf("image %d: %s, %d bytes; want %s", i, got[i].ID, len(got[i].Data), want)
		}
	}
	if readGrid(t, got[0].Data) != "cba/fed" || readGrid(t, got[2].Data) != "def/abc" {
		t.Errorf("%s and %s", readGrid(t, got[0].Data), readGrid(t, got[2].Data))
	}
	got = images(extract(t, file, &gofastcore.Options{Images: gofastcore.ImagesData, Parts: gofastcore.PartRange{First: 2, Last: 2}}))
	if len(got) != 1 || got[0].Data == nil || readGrid(t, got[0].Data) != "cba/fed" {
		t.Errorf("slide 2 alone: %+v", got)
	}
}

// asStored returns the messages of image.as_stored of the parts.
func asStored(doc *gofastcore.Document) (out []string) {
	for _, p := range doc.Parts {
		for _, w := range p.Warnings {
			if w.Code == gofastcore.WarnImageAsStored && w.Severity == gofastcore.SeverityWarning {
				out = append(out, w.Message)
			}
		}
	}
	return out
}

// TestPictureAsStored: a turned picture that cannot be decoded, or that a
// limit leaves no room for, is given as it is stored, with its size, and
// the part says so.
func TestPictureAsStored(t *testing.T) {
	var g bytes.Buffer
	if err := gif.Encode(&g, image.NewGray(image.Rect(0, 0, 5, 3)), nil); err != nil {
		t.Fatal(err)
	}
	stored := storedGrid.png(t)
	for _, c := range []struct {
		name     string
		data     []byte
		limit    int64
		id       string
		w, h     int
		message  string
		exceeded bool
	}{
		{"a.gif", g.Bytes(), 0, "Pictures/a.gif", 5, 3, "its format is not decoded here: image/gif", false},
		{"a.svg", []byte("<svg/>"), 0, "Pictures/a.svg", 0, 0, "its format is not decoded here: image/svg+xml", false},
		{"a.png", stored[:50], 0, "Pictures/a.png", 3, 2, "it is not decoded: png: invalid format", false},
		{"a.png", pngOf(t, 400, 300), 800000 / gofastcore.PictureWork, "Pictures/a.png", 400, 300, "it is not decoded: decoding it would take more than the limits allow", true},
	} {
		f := `<text:p>` + turnedFrame("", "Pictures/"+c.name, 90) + `</text:p>`
		file := textDoc(t, "", f+f, member{name: "Pictures/" + c.name, data: string(c.data)})
		doc := extract(t, file, &gofastcore.Options{Images: gofastcore.ImagesData, Limits: gofastcore.Limits{MaxDecodedBytes: c.limit}})
		got := images(doc)
		if len(got) != 2 || !bytes.Equal(got[0].Data, c.data) || got[1].Data != nil {
			t.Fatalf("%s: %+v", c.name, got)
		}
		for _, img := range got {
			if img.ID != c.id || img.Width != c.w || img.Height != c.h {
				t.Errorf("%s: %s %dx%d, want %s %dx%d", c.name, img.ID, img.Width, img.Height, c.id, c.w, c.h)
			}
		}
		msgs := asStored(doc)
		if len(msgs) != 1 || !strings.HasPrefix(msgs[0], "the data of 2 images is not as the document shows them; of the first: the document turns or mirrors it, and "+c.message) {
			t.Errorf("%s: %q", c.name, msgs)
		}
		if doc.Parts[0].Has(gofastcore.WarnLimitExceeded) != c.exceeded {
			t.Errorf("%s: warnings %v", c.name, doc.Parts[0].Warnings)
		}
		// Without the data there is nothing to say.
		if msgs := asStored(extract(t, file, nil)); len(msgs) != 0 {
			t.Errorf("%s: without data %q", c.name, msgs)
		}
	}
}

// croppedGrid is the picture the crops are tried on.
var croppedGrid = grid{"abcd", "efgh"}

// crops are the ways a file can crop it: what is cut off each side, the
// position it is shown in, and what the ID then has after it for that
// position. A cropped picture is given whole, so shown is the whole picture
// in its position, and empty the whole picture as it is stored.
var crops = []struct {
	cut           gofastcore.ImageCrop // as the file says it
	flipH         bool
	quarters      int
	suffix, shown string
	says          *gofastcore.ImageCrop
}{
	{gofastcore.ImageCrop{Left: 0.25, Bottom: 0.5}, false, 0, "", "", &gofastcore.ImageCrop{Left: 0.25, Bottom: 0.5, Width: 4, Height: 2}},
	// The side cut is that of the picture as it is stored.
	{gofastcore.ImageCrop{Left: 0.25, Bottom: 0.5}, true, 0, "-m", "dcba/hgfe", &gofastcore.ImageCrop{Left: 0.25, Bottom: 0.5, Width: 4, Height: 2}},
	{gofastcore.ImageCrop{Right: 0.5}, false, 1, "-r90", "ea/fb/gc/hd", &gofastcore.ImageCrop{Right: 0.5, Width: 4, Height: 2}},
	// A border is not added, and not said.
	{gofastcore.ImageCrop{Left: -0.5, Right: 0.25}, false, 0, "", "", &gofastcore.ImageCrop{Right: 0.25, Width: 4, Height: 2}},
	{gofastcore.ImageCrop{Left: -0.5, Top: -0.5}, false, 0, "", "", nil},
	// Less than half a pixel.
	{gofastcore.ImageCrop{Left: 0.1}, false, 0, "", "", nil},
	// A crop that leaves nothing.
	{gofastcore.ImageCrop{Left: 0.5, Right: 0.5}, false, 0, "", "", &gofastcore.ImageCrop{Left: 0.5, Right: 0.5, Width: 4, Height: 2}},
}

// checkCrops checks the images of a document that shows croppedGrid in
// each way of crops, stored with the given ID and bytes.
func checkCrops(t *testing.T, name, id string, stored []byte, extract func(gofastcore.ImageMode) *gofastcore.Document) {
	t.Helper()
	doc := extract(gofastcore.ImagesData)
	with, without := images(doc), images(extract(gofastcore.ImagesMeta))
	if len(with) != len(crops) || len(without) != len(crops) {
		t.Fatalf("%s: %d and %d images, want %d", name, len(with), len(without), len(crops))
	}
	given := false
	for i, c := range crops {
		img, want := with[i], c.shown
		if want == "" {
			want = strings.Join(croppedGrid, "/")
		}
		if img.ID != id+c.suffix || img.Width != strings.Index(want+"/", "/") || img.Height != strings.Count(want, "/")+1 || !reflect.DeepEqual(img.Crop, c.says) {
			t.Errorf("%s %+v: %s %dx%d, crop %+v", name, c, img.ID, img.Width, img.Height, img.Crop)
		}
		if m := without[i]; m.ID != img.ID || m.Width != img.Width || m.Height != img.Height || m.Data != nil || !reflect.DeepEqual(m.Crop, c.says) {
			t.Errorf("%s %+v: without data %+v", name, c, m)
		}
		switch {
		case c.suffix != "":
			if img.Data == nil || readGrid(t, img.Data) != want {
				t.Errorf("%s %+v: %q, want %s", name, c, img.Data, want)
			}
		case given != (img.Data == nil) || !given && !bytes.Equal(img.Data, stored):
			t.Errorf("%s %+v: the stored picture is not given once, as it is", name, c)
		default:
			given = true
		}
	}
	if w := asStored(doc); len(w) != 0 {
		t.Errorf("%s: %q", name, w)
	}
}

// clipped is a graphic style that cuts off the picture what c says, of
// croppedGrid at 96 pixels to an inch, 3pt by 1.5pt, and mirrors it.
func clipped(name string, c gofastcore.ImageCrop, flipH bool) string {
	mirror := ""
	if flipH {
		mirror = ` style:mirror="horizontal"`
	}
	return fmt.Sprintf(`<style:style style:name="%s" style:family="graphic"><style:graphic-properties fo:clip="rect(%.4fpt, %.4fpt, %.4fpt, %.4fpt)"%s/></style:style>`,
		name, c.Top*1.5, c.Right*3, c.Bottom*1.5, c.Left*3, mirror)
}

// TestPictureCropped: the data of a picture that a document crops is the
// whole picture, the image says what is cut off and how large the picture
// is whole, and each position is an image with an ID of its own.
func TestPictureCropped(t *testing.T) {
	stored := croppedGrid.png(t)
	pic := member{name: "Pictures/a.png", data: string(stored)}
	var styles, text, page strings.Builder
	for i, c := range crops {
		name := fmt.Sprintf("Crop%d", i)
		styles.WriteString(clipped(name, c.cut, c.flipH))
		f := turnedFrame(`draw:style-name="`+name+`"`, "Pictures/a.png", float64(90*c.quarters))
		text.WriteString(`<text:p>` + f + `</text:p>`)
		page.WriteString(`<draw:page>` + f + `</draw:page>`)
	}
	for name, file := range map[string][]byte{
		"odt": textDoc(t, styles.String(), text.String(), pic),
		"odp": bodyDoc(t, slideMIME, styles.String(), `<office:presentation>`+page.String()+`</office:presentation>`, pic),
		"ods": bodyDoc(t, "application/vnd.oasis.opendocument.spreadsheet", styles.String(), `<office:spreadsheet><table:table><table:shapes>`+strings.NewReplacer("<draw:page>", "", "</draw:page>", "").Replace(page.String())+
			`</table:shapes><table:table-row><table:table-cell><text:p>x</text:p></table:table-cell></table:table-row></table:table></office:spreadsheet>`, pic),
	} {
		checkCrops(t, name, "Pictures/a.png", stored, func(m gofastcore.ImageMode) *gofastcore.Document {
			return extract(t, file, &gofastcore.Options{Images: m})
		})
	}
}

// TestPictureClip: fo:clip is measured on the picture at the size its
// file says it has, at 96 pixels to an inch where it says none, and is
// taken from the nearest style that has one.
func TestPictureClip(t *testing.T) {
	stored := croppedGrid.png(t)
	// The picture with the resolution said: n pixels to a metre.
	phys := func(n uint32, unit byte) []byte {
		chunk := binary.BigEndian.AppendUint32([]byte("pHYs"), n)
		chunk = append(binary.BigEndian.AppendUint32(chunk, n), unit)
		out := append([]byte(nil), stored[:33]...) // the signature and IHDR
		out = binary.BigEndian.AppendUint32(out, 9)
		out = append(out, chunk...)
		out = binary.BigEndian.AppendUint32(out, crc32.ChecksumIEEE(chunk))
		return append(out, stored[33:]...)
	}
	// A JPEG of 8 by 8 pixels, with its JFIF segment.
	jfif := func(unit byte, n uint16) []byte {
		var b bytes.Buffer
		if err := jpeg.Encode(&b, image.NewGray(image.Rect(0, 0, 8, 8)), nil); err != nil {
			t.Fatal(err)
		}
		seg := binary.BigEndian.AppendUint16([]byte("\xFF\xD8\xFF\xE0\x00\x10JFIF\x00\x01\x01"+string(rune(unit))), n)
		return append(append(binary.BigEndian.AppendUint16(seg, n), 0, 0), b.Bytes()[2:]...)
	}
	clip := func(v string) string {
		return `<style:style style:name="X" style:family="graphic"><style:graphic-properties fo:clip="` + v + `"/></style:style>`
	}
	child := func(parent, props string) string {
		return strings.Replace(parent, `"X"`, `"Y"`, 1) + `<style:style style:name="X" style:family="graphic" style:parent-style-name="Y"><style:graphic-properties` + props + `/></style:style>`
	}
	for _, c := range []struct {
		name, styles string
		crop         *gofastcore.ImageCrop
		data         []byte
	}{
		{"no resolution said", clip("rect(0cm, 0cm, 0cm, 0.75pt)"), &gofastcore.ImageCrop{Left: 0.25, Width: 4, Height: 2}, stored},
		{"no commas", clip("rect(0cm 0cm 0cm 0.75pt)"), &gofastcore.ImageCrop{Left: 0.25, Width: 4, Height: 2}, stored},
		{"auto", clip("rect(auto, auto, auto, 0.75pt)"), &gofastcore.ImageCrop{Left: 0.25, Width: 4, Height: 2}, stored},
		{"auto alone", clip("auto"), nil, stored},
		{"three sides", clip("rect(1pt, 1pt, 1pt)"), nil, stored},
		{"48 pixels to an inch", clip("rect(0in, 0in, 0in, 1.5pt)"), &gofastcore.ImageCrop{Left: 0.25003, Width: 4, Height: 2}, phys(1890, 1)}, // 1890 to a metre
		{"a ratio of the pixels only", clip("rect(0in, 0in, 0in, 0.75pt)"), &gofastcore.ImageCrop{Left: 0.25, Width: 4, Height: 2}, phys(1890, 0)},
		{"JFIF, 72 to an inch", clip("rect(0pt, 2pt, 0pt, 0pt)"), &gofastcore.ImageCrop{Right: 0.25, Width: 8, Height: 8}, jfif(1, 72)},
		{"JFIF, 28 to a centimetre", clip("rect(0pt, 2pt, 0pt, 0pt)"), &gofastcore.ImageCrop{Right: 0.24694, Width: 8, Height: 8}, jfif(2, 28)},
		{"JFIF, no unit", clip("rect(0pt, 1.5pt, 0pt, 0pt)"), &gofastcore.ImageCrop{Right: 0.25, Width: 8, Height: 8}, jfif(0, 1)},
		{"of the parent", child(clip("rect(0cm, 0cm, 0cm, 0.75pt)"), ` draw:stroke="none"`), &gofastcore.ImageCrop{Left: 0.25, Width: 4, Height: 2}, stored},
		{"not of the parent", child(clip("rect(0cm, 0cm, 0cm, 0.75pt)"), ` fo:clip="rect(0cm, 0cm, 0cm, 0cm)"`), nil, stored},
	} {
		file := textDoc(t, c.styles, `<text:p>`+turnedFrame(`draw:style-name="X"`, "Pictures/a", 0)+`</text:p>`, member{name: "Pictures/a", data: string(c.data)})
		for _, mode := range []gofastcore.ImageMode{gofastcore.ImagesMeta, gofastcore.ImagesData} {
			got := images(extract(t, file, &gofastcore.Options{Images: mode}))
			if len(got) != 1 || got[0].ID != "Pictures/a" || !reflect.DeepEqual(got[0].Crop, c.crop) {
				t.Errorf("%s: %+v, crop %+v", c.name, got[0], got[0].Crop)
			}
		}
	}
	// Of a drawing, an EMF of 72 by 57.6 points or a WMF of 100 by 50, what is
	// cut off is measured on the size its header states.
	wmf := func(box bool) []byte {
		le := binary.LittleEndian
		var b []byte
		if box {
			for _, n := range []uint16{0xCDD7, 0x9AC6, 0, 10, 20, 210, 120, 144, 0, 0, 0} {
				b = le.AppendUint16(b, n)
			}
		}
		for _, n := range []uint16{1, 9, 0x300, 12, 0, 0, 3, 0, 0, 3, 0, 0} {
			b = le.AppendUint16(b, n)
		}
		return b
	}
	photo, err := png.Decode(bytes.NewReader(stored))
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name string
		data []byte
		clip string
		id   string
		crop *gofastcore.ImageCrop
	}{
		{"EMF", emf(nil, false, "label"), "rect(5.76pt, 0pt, 0pt, 18pt)", "Pictures/a", &gofastcore.ImageCrop{Left: 0.25, Top: 0.1}},
		{"EMF of one bitmap", emf(photo, false), "rect(0pt, 0pt, 28.8pt, 24pt)", "Pictures/a-bitmap", &gofastcore.ImageCrop{Left: 0.33333, Bottom: 0.5, Width: 4, Height: 2}},
		{"placeable WMF", wmf(true), "rect(0pt, 20pt, 10pt, 0pt)", "Pictures/a", &gofastcore.ImageCrop{Right: 0.2, Bottom: 0.2}},
		{"WMF that states no size", wmf(false), "rect(0pt, 20pt, 10pt, 0pt)", "Pictures/a", nil},
	} {
		file := textDoc(t, clip(c.clip), `<text:p>`+turnedFrame(`draw:style-name="X"`, "Pictures/a", 0)+`</text:p>`, member{name: "Pictures/a", data: string(c.data)})
		for _, mode := range []gofastcore.ImageMode{gofastcore.ImagesMeta, gofastcore.ImagesData} {
			got := images(extract(t, file, &gofastcore.Options{Images: mode}))
			if len(got) != 1 || got[0].ID != c.id || c.crop != nil && (got[0].Crop == nil || *got[0].Crop != *c.crop) {
				t.Errorf("%s: %+v %+v", c.name, got[0], got[0].Crop)
			}
		}
	}
	// How much is cut off a picture whose size cannot be read is not known.
	doc := extract(t, textDoc(t, clip("rect(0cm, 0cm, 0cm, 1cm)"), `<text:p>`+turnedFrame(`draw:style-name="X"`, "Pictures/a.svm", 0)+`</text:p>`,
		member{name: "Pictures/a.svm", data: "VCLMTF"}), &gofastcore.Options{Images: gofastcore.ImagesData})
	const want = "the data of 1 image is not as the document shows it: the document crops it, so that its data holds more than the document shows, and its size cannot be read here"
	if got := images(doc); got[0].ID != "Pictures/a.svm" || got[0].Crop != nil || string(got[0].Data) != "VCLMTF" {
		t.Errorf("no size: %+v", got[0])
	}
	if msgs := asStored(doc); len(msgs) != 1 || msgs[0] != want {
		t.Errorf("no size: %q", msgs)
	}
}

// TestPictureNames: a picture whose name is that of another and what a
// turn adds to it is an image of its own, and has its data.
func TestPictureNames(t *testing.T) {
	stored, other := string(storedGrid.png(t)), string(croppedGrid.png(t))
	file := textDoc(t, "", `<text:p>`+turnedFrame("", "Pictures/a.png", 180)+turnedFrame("", "Pictures/a.png-r180", 0)+`</text:p>`,
		member{name: "Pictures/a.png", data: stored}, member{name: "Pictures/a.png-r180", data: other})
	for _, mode := range []gofastcore.ImageMode{gofastcore.ImagesMeta, gofastcore.ImagesData} {
		got := images(extract(t, file, &gofastcore.Options{Images: mode}))
		if len(got) != 2 || got[0].ID != "Pictures/a.png-r180" || got[1].ID != "Pictures/a.png-r180-r0" || mode == gofastcore.ImagesData && (got[0].Data == nil || string(got[1].Data) != other) {
			t.Errorf("%+v", got)
		}
	}
}

// checkInks checks the images that extract gives of a document that shows
// testdata/cmyk.jpg, a JPEG of four inks: they have the IDs of want, the
// first has an RGB JPEG as its data, and without data they are the same.
func checkInks(t testing.TB, name string, extract func(gofastcore.ImageMode) *gofastcore.Document, want ...string) {
	t.Helper()
	with, without := extract(gofastcore.ImagesData), images(extract(gofastcore.ImagesMeta))
	got := images(with)
	if len(got) != len(want) || len(without) != len(want) {
		t.Fatalf("%s: %d and %d images, want %d", name, len(got), len(without), len(want))
	}
	for i, img := range got {
		if m := without[i]; img.ID != want[i] || m.ID != want[i] || m.Width != img.Width || m.Height != img.Height || m.Data != nil {
			t.Errorf("%s: image %d is %s %dx%d, without data %s %dx%d; want %s", name, i+1, img.ID, img.Width, img.Height, m.ID, m.Width, m.Height, want[i])
		}
		if i > 0 && want[i] == want[0] {
			if img.Data != nil {
				t.Errorf("%s: image %d has its data again", name, i+1)
			}
			continue
		}
		cfg, format, err := image.DecodeConfig(bytes.NewReader(img.Data))
		if err != nil || format != "jpeg" || cfg.ColorModel != color.YCbCrModel || cfg.Width != img.Width || cfg.Height != img.Height {
			t.Errorf("%s: image %d is a %s of %dx%d, %v", name, i+1, format, cfg.Width, cfg.Height, err)
		}
	}
	for _, p := range with.Parts {
		if p.Has(gofastcore.WarnImageAsStored) {
			t.Errorf("%s: %v", name, p.Warnings)
		}
	}
}

// inks returns testdata/cmyk.jpg, which go-fast-core's
// picture/testdata/make.py makes: 23 wide and 17 high.
func inks(t testing.TB) []byte {
	t.Helper()
	data, err := os.ReadFile("testdata/cmyk.jpg")
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// TestPictureInks: a JPEG of four inks is given as an RGB JPEG, also where
// the document neither crops nor turns it, with the ID it has as it is
// stored.
func TestPictureInks(t *testing.T) {
	data := inks(t)
	file := textDoc(t, "", `<text:p>`+turnedFrame("", "Pictures/a.jpg", 0)+turnedFrame("", "Pictures/a.jpg", 0)+turnedFrame("", "Pictures/a.jpg", 180)+`</text:p>`, member{name: "Pictures/a.jpg", data: string(data)})
	checkInks(t, "a member", func(m gofastcore.ImageMode) *gofastcore.Document {
		return extract(t, file, &gofastcore.Options{Images: m})
	}, "Pictures/a.jpg", "Pictures/a.jpg", "Pictures/a.jpg-r180")
	flat := []byte(strings.Replace(strings.Replace(content("", `<text:p><draw:frame svg:width="3cm" svg:height="2cm"><draw:image><office:binary-data>`+base64.StdEncoding.EncodeToString(data)+`</office:binary-data></draw:image></draw:frame></text:p>`),
		"document-content", `document office:mimetype="`+textMIME+`"`, 1), "</office:document-content>", "</office:document>", 1))
	sum := sha256.Sum256(data)
	checkInks(t, "in a flat file", func(m gofastcore.ImageMode) *gofastcore.Document {
		return extract(t, flat, &gofastcore.Options{Images: m})
	}, "inline-"+hex.EncodeToString(sum[:8]))
}

// TestPictureAnyWorkers: many pictures of one part are the same, each with
// its data in the same block, and so are the warnings, for any number of
// workers and under any limit.
func TestPictureAnyWorkers(t *testing.T) {
	stored := make([][]byte, 5)
	for i := range stored {
		g := make(grid, 30+10*i)
		for y := range g {
			row := make([]byte, 50)
			for x := range row {
				row[x] = 'a' + byte((x*x*7+y*13+x*y*i)%26)
			}
			g[y] = string(row)
		}
		stored[i] = g.png(t)
	}
	stored[4] = stored[4][:len(stored[4])-30]
	members := make([]member, len(stored))
	for i, data := range stored {
		members[i] = member{name: fmt.Sprintf("Pictures/%d.png", i), data: string(data)}
	}
	var body strings.Builder
	for i := range 20 {
		body.WriteString(`<text:p>` + turnedFrame([]string{"", `draw:style-name="H"`, `draw:style-name="V"`}[i%3], members[i%5].name, float64(i%4*90)) + `</text:p>`)
	}
	file := bodyDoc(t, textMIME, mirrorStyles, `<office:text>`+body.String()+`</office:text>`, members...)
	for _, limit := range []int64{0, 60_000, 20_000, 12_000} {
		var first []byte
		for _, workers := range []int{1, 2, 7} {
			doc := extract(t, file, &gofastcore.Options{Images: gofastcore.ImagesData, Workers: workers, Limits: gofastcore.Limits{MaxDecodedBytes: limit}})
			js, err := json.Marshal(doc)
			if err != nil {
				t.Fatal(err)
			}
			if first == nil {
				first = js
			} else if !bytes.Equal(first, js) {
				t.Errorf("limit %d: %d workers give another document", limit, workers)
			}
			if limit == 0 && len(images(doc)) != 20 {
				t.Errorf("%d images", len(images(doc)))
			}
		}
	}
}

// TestPictureInLastPart: a picture of the last part, which is still
// being made when all is read, is there as the document shows it.
func TestPictureInLastPart(t *testing.T) {
	big := make(grid, 500)
	for y := range big {
		big[y] = strings.Repeat("abcdefg", 100)
	}
	file := bodyDoc(t, slideMIME, mirrorStyles, `<office:presentation><draw:page/><draw:page/><draw:page>`+turnedFrame("", "Pictures/a.png", 90)+`</draw:page></office:presentation>`,
		member{name: "Pictures/a.png", data: string(big.png(t))})
	for _, workers := range []int{1, 4} {
		got := images(extract(t, file, &gofastcore.Options{Images: gofastcore.ImagesData, Workers: workers}))
		if len(got) != 1 || got[0].ID != "Pictures/a.png-r90" || got[0].Data == nil || readGrid(t, got[0].Data) != big.shown(false, false, 1) {
			t.Errorf("%d workers: %d images", workers, len(got))
		}
	}
}

// TestPictureAsShownCancelled: the end of the context while a picture is
// turned ends the reading.
func TestPictureAsShownCancelled(t *testing.T) {
	data := textDoc(t, "", `<text:p>`+turnedFrame("", "Pictures/a.png", 90)+`</text:p>`, member{name: "Pictures/a.png", data: string(pngOf(t, 800, 600))})
	opts := &gofastcore.Options{Images: gofastcore.ImagesData}
	ctx := &asked{Context: t.Context()}
	if _, err := Extract(ctx, bytes.NewReader(data), int64(len(data)), opts); err != nil {
		t.Fatal(err)
	}
	// The last looks are those of the writing of the picture.
	for _, before := range []int64{3, 10} {
		ended := &asked{Context: t.Context()}
		ended.doneAt.Store(ctx.times.Load() - before)
		if _, err := Extract(ended, bytes.NewReader(data), int64(len(data)), opts); !errors.Is(err, context.Canceled) {
			t.Errorf("ended %d looks before the end: %v", before, err)
		}
	}
}
