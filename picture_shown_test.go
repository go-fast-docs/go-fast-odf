package gofastodf

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/gif"
	"image/png"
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
			for y := len(rows) - 1; y >= 0; y-- {
				turned[x] = append(turned[x], rows[y][x])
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
		{"a.png", stored[:50], 0, "Pictures/a.png-r90", 3, 2, "it is not decoded: png: invalid format", false},
		{"a.png", pngOf(t, 400, 300), 100000, "Pictures/a.png-r90", 400, 300, "it is not decoded: decoding it would take more than the limits allow", true},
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
