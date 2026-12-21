package odt

import (
	"bytes"
	"encoding/binary"
	"math"
	"strconv"
	"strings"

	"github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-core/clean"
	"github.com/go-fast-docs/go-fast-core/metafile"
	"github.com/go-fast-docs/go-fast-core/order"
	"github.com/go-fast-docs/go-fast-core/picture"
	"github.com/go-fast-docs/go-fast-core/xmlscan"
	"github.com/go-fast-docs/go-fast-odf/internal/ns"
	"github.com/go-fast-docs/go-fast-odf/internal/style"
)

// shapeBox returns the box on its page of the drawing element whose Start
// is current, in points, upright, as go-fast-ooxml gives a shape's box:
// from draw:transform where there is one (the shape of svg:width and
// svg:height at the origin, rotated, scaled, skewed and moved as it
// says), else from svg:x, svg:y, svg:width and svg:height, else for a
// line, a connector or a measure from its two ends (svg:x1 to svg:y2).
// ok is false for an element that gives no place (a group, whose box is
// its shapes').
func (r *reader) shapeBox() (gofastcore.Rect, bool) {
	w, _ := r.coord(ns.SVG, "width")
	h, _ := r.coord(ns.SVG, "height")
	if t, ok := r.s.Attr(ns.Draw, "transform"); ok {
		if m, ok := parseTransform(string(t)); ok {
			return m.bounds(w, h), true
		}
	}
	x, okx := r.coord(ns.SVG, "x")
	y, oky := r.coord(ns.SVG, "y")
	if okx || oky {
		return rect(x, y, x+w, y+h), true
	}
	x1, ok1 := r.coord(ns.SVG, "x1")
	y1, ok2 := r.coord(ns.SVG, "y1")
	x2, ok3 := r.coord(ns.SVG, "x2")
	y2, ok4 := r.coord(ns.SVG, "y2")
	if ok1 || ok2 || ok3 || ok4 {
		return rect(min(x1, x2), min(y1, y2), max(x1, x2), max(y1, y2)), true
	}
	return gofastcore.Rect{}, false
}

// shown is how a frame shows its picture: what it cuts off it, in points
// of the picture at the size it is stored with, and the position of what
// is left.
type shown struct {
	clip style.Clip
	turn picture.Turn
}

// pictureShown returns how the frame whose Start is current shows its
// picture: cropped by its graphic style (fo:clip), then mirrored by it
// (style:mirror), and then turned by draw:transform, to the nearest
// position. A group's transform and a mirror for odd or even pages alone
// are not looked at.
//
// The crop is of the picture as it is stored, also where it is mirrored:
// what is cut off at its left is then missing at the right. A file of
// LibreOffice's with two halves of one picture, one of them mirrored,
// shows it: they meet only so.
func (r *reader) pictureShown() shown {
	if r.opts.Images == gofastcore.ImagesNone {
		return shown{}
	}
	var clip style.Clip
	var across, down bool
	family, name := "graphic", r.attr(ns.Draw, "style-name")
	if name == "" {
		family, name = "presentation", r.attr(ns.Presentation, "style-name")
	}
	if name != "" {
		clip = r.set.Clip(r.sc, family, name)
		across, down = r.set.Mirror(r.sc, family, name)
	}
	m := identity
	if t, ok := r.s.Attr(ns.Draw, "transform"); ok {
		m, _ = parseTransform(string(t))
	}
	if across {
		m.a, m.b = -m.a, -m.b
	}
	if down {
		m.c, m.d = -m.c, -m.d
	}
	return shown{clip, picture.Of(m.a, m.b, m.c, m.d)}
}

// place makes the picture of b, which is as it is stored, describe it as it
// is shown (picture.Marks). res returns what its file says of its size
// (measured), with which the crop is measured. For a drawing of Windows, drawn is what was
// read of it, and the note with its text is returned.
func (r *reader) place(b *gofastcore.Block, drawn *metafile.Info, format string, as shown, res func() measure) *gofastcore.Block {
	img := b.Image
	var cut picture.Cut
	if c := as.clip; c.Left > 0 || c.Top > 0 || c.Right > 0 || c.Bottom > 0 {
		m := res()
		w, h := m.width, m.height
		if img.Width > 0 && img.Height > 0 {
			w, h = float64(img.Width)/m.across*72, float64(img.Height)/m.down*72
		}
		if w <= 0 || h <= 0 {
			// What part of it is cut off is not known.
			r.marks.Keep(img, "the document crops it, so that its data holds more than the document shows, and its size cannot be read here")
			if drawn == nil {
				return nil
			}
			img.MIME = drawn.MIME
			return r.drawnNote(drawn, &gofastcore.Block{}, img.ID, picture.Cut{}, as.turn)
		}
		cut = picture.Cut{Left: c.Left / w, Top: c.Top / h, Right: c.Right / w, Bottom: c.Bottom / h}
	}
	if drawn != nil {
		return r.drawnNote(drawn, b, img.ID, cut, as.turn)
	}
	r.marks.Place(img, format, cut, as.turn)
	return nil
}

// maxHead is how much of a picture's file is looked at for its
// resolution.
const maxHead = 64 << 10

// measure is what the file of a picture says of its size: of one of pixels,
// how many there are to an inch, across and down; of a drawing of Windows,
// its width and height in points, 0 where it states none.
type measure struct{ across, down, width, height float64 }

// measured returns what the file that begins with head says of its size.
func measured(head []byte) (m measure) {
	if m.width, m.height = drawingSize(head); m.width == 0 {
		m.across, m.down = resolution(head)
	}
	return m
}

// drawingSize returns the width and height in points that the drawing of
// Windows whose file begins with head states: the frame in the header of an
// EMF, in hundredths of a millimetre ([MS-EMF] 2.2.9), or the box of a
// placeable WMF and its units to an inch ([MS-WMF] 2.3.2.3). They are 0 for a
// WMF that is not placeable, which states none, for a frame or a box of
// nothing, and for another file.
func drawingSize(head []byte) (width, height float64) {
	le := binary.LittleEndian
	side := func(from, to float64, toInch uint16) float64 { return math.Abs(to-from) * 72 / float64(toInch) }
	switch {
	case len(head) >= 44 && le.Uint32(head) == 1 && le.Uint32(head[40:]) == 0x464D4520:
		at := func(i int) float64 { return float64(int32(le.Uint32(head[i:]))) }
		width, height = side(at(24), at(32), 2540), side(at(28), at(36), 2540)
	case len(head) >= 22 && le.Uint32(head) == 0x9AC6CDD7 && le.Uint16(head[14:]) > 0:
		at := func(i int) float64 { return float64(int16(le.Uint16(head[i:]))) }
		width, height = side(at(6), at(10), le.Uint16(head[14:])), side(at(8), at(12), le.Uint16(head[14:]))
	}
	if width == 0 || height == 0 {
		return 0, 0
	}
	return width, height
}

// resolution returns the pixels to an inch, across and down, of the
// picture whose file begins with head: what a PNG says in its pHYs or a
// JPEG in its JFIF segment, and 96 where the file says none. A style's
// fo:clip is measured with it: the crops of the files tried have the
// proportions of their frames only so.
func resolution(head []byte) (across, down float64) {
	head = head[:min(len(head), maxHead)]
	const inch = 0.0254 // metres
	if data, ok := bytes.CutPrefix(head, []byte("\x89PNG\r\n\x1a\n")); ok {
		for len(data) >= 8 {
			n, kind := int64(binary.BigEndian.Uint32(data)), string(data[4:8])
			if data = data[8:]; kind == "IDAT" || n+4 > int64(len(data)) {
				break
			}
			if kind == "pHYs" && n == 9 && data[8] == 1 {
				across, down = float64(binary.BigEndian.Uint32(data))*inch, float64(binary.BigEndian.Uint32(data[4:]))*inch
				break
			}
			data = data[n+4:]
		}
	} else {
		picture.JPEGSegments(head, func(marker byte, p []byte) {
			if marker != 0xE0 || len(p) < 12 || !bytes.HasPrefix(p, []byte("JFIF\x00")) || across != 0 {
				return
			}
			unit := map[byte]float64{1: 1, 2: 2.54}[p[7]] // 0 gives a shape of the pixels, no size
			across, down = float64(binary.BigEndian.Uint16(p[8:]))*unit, float64(binary.BigEndian.Uint16(p[10:]))*unit
		})
	}
	if across <= 0 || down <= 0 {
		return 96, 96
	}
	return across, down
}

// coord reads a coordinate or length attribute in points.
func (r *reader) coord(space xmlscan.Space, local string) (float64, bool) {
	v, ok := r.s.Attr(space, local)
	if !ok {
		return 0, false
	}
	return style.Coordinate(string(v))
}

// rect is a box with its corners rounded to a hundredth of a point, as
// go-fast-ooxml rounds a shape's; the empty box where a corner is no
// number.
func rect(x0, y0, x1, y1 float64) gofastcore.Rect {
	for _, v := range [...]float64{x0, y0, x1, y1} {
		if v != v || math.IsInf(v, 0) {
			// Lengths that are numbers each and none together, as two near
			// the largest there is: no box.
			return gofastcore.Rect{}
		}
	}
	return gofastcore.Rect{X0: round(x0), Y0: round(y0), X1: round(x1), Y1: round(y1)}
}

func round(v float64) float64 {
	if v < 0 {
		return -round(-v)
	}
	if !(v < 1<<52) {
		// So large that it has no hundredths, or no number: as it is. An
		// int64 cannot hold a hundred times it, and what comes of trying
		// was a corner on the wrong side of the other.
		return v
	}
	return float64(int64(v*100+0.5)) / 100
}

// affine is a transformation of the plane: x' = a x + c y + e, y' = b x +
// d y + f.
type affine struct{ a, b, c, d, e, f float64 }

var identity = affine{a: 1, d: 1}

// then returns t followed by u.
func (t affine) then(u affine) affine {
	return affine{
		a: u.a*t.a + u.c*t.b, b: u.b*t.a + u.d*t.b,
		c: u.a*t.c + u.c*t.d, d: u.b*t.c + u.d*t.d,
		e: u.a*t.e + u.c*t.f + u.e, f: u.b*t.e + u.d*t.f + u.f,
	}
}

func (t affine) apply(x, y float64) (float64, float64) {
	return t.a*x + t.c*y + t.e, t.b*x + t.d*y + t.f
}

// bounds is the upright box around the rectangle of size w, h at the
// origin once transformed.
func (t affine) bounds(w, h float64) gofastcore.Rect {
	x0, y0 := math.Inf(1), math.Inf(1)
	x1, y1 := math.Inf(-1), math.Inf(-1)
	for _, p := range [4][2]float64{{0, 0}, {w, 0}, {0, h}, {w, h}} {
		x, y := t.apply(p[0], p[1])
		x0, y0, x1, y1 = min(x0, x), min(y0, y), max(x1, x), max(y1, y)
	}
	return rect(x0, y0, x1, y1)
}

// parseTransform reads draw:transform: rotate, translate, scale, skewX,
// skewY and matrix, applied in the order written, as LibreOffice applies
// them. An angle is in radians, positive turning the shape
// anticlockwise on the page (LibreOffice writes the angle mirrored, and
// reads it so); translate and the last two numbers of matrix are lengths.
// ok is false for a list it cannot read.
func parseTransform(v string) (affine, bool) {
	t := identity
	n := 0
	for v = clean.TrimSpace(v); v != ""; v = clean.TrimSpace(v) {
		open := strings.IndexByte(v, '(')
		end := strings.IndexByte(v, ')')
		if open < 0 || end < open || n >= 32 {
			return identity, false
		}
		n++
		name := clean.TrimSpace(v[:open])
		args := strings.FieldsFunc(v[open+1:end], func(c rune) bool { return c == ' ' || c == ',' || c == '\t' || c == '\n' || c == '\r' })
		v = v[end+1:]
		num := func(i int) (float64, bool) {
			if i >= len(args) {
				return 0, false
			}
			f, err := strconv.ParseFloat(args[i], 64)
			return f, err == nil && !math.IsNaN(f) && !math.IsInf(f, 0)
		}
		length := func(i int) (float64, bool) {
			if i >= len(args) {
				return 0, false
			}
			if f, ok := style.Coordinate(args[i]); ok {
				return f, true
			}
			return num(i) // a number with no unit
		}
		var u affine
		switch name {
		case "rotate":
			a, ok := num(0)
			if !ok {
				return identity, false
			}
			sin, cos := math.Sincos(a)
			u = affine{a: cos, b: -sin, c: sin, d: cos}
		case "translate":
			x, ok := length(0)
			if !ok {
				return identity, false
			}
			y, _ := length(1)
			u = affine{a: 1, d: 1, e: x, f: y}
		case "scale":
			sx, ok := num(0)
			if !ok {
				return identity, false
			}
			sy, ok := num(1)
			if !ok {
				sy = sx
			}
			u = affine{a: sx, d: sy}
		case "skewX", "skewY":
			a, ok := num(0)
			if !ok {
				return identity, false
			}
			u = affine{a: 1, d: 1, c: math.Tan(a)}
			if name == "skewY" {
				u = affine{a: 1, d: 1, b: math.Tan(a)}
			}
		case "matrix":
			var m [6]float64
			for i := range m {
				f, ok := num(i)
				if i >= 4 {
					f, ok = length(i)
				}
				if !ok {
					return identity, false
				}
				m[i] = f
			}
			u = affine{a: m[0], b: m[1], c: m[2], d: m[3], e: m[4], f: m[5]}
		default:
			return identity, false
		}
		t = t.then(u)
	}
	return t, true
}

// boxOf returns the box around the boxes of blocks: the box of the shape
// or group they came from, and whether any has one.
func boxOf(blocks []gofastcore.Block) (gofastcore.Rect, bool) {
	var box gofastcore.Rect
	boxed := false
	for i := range blocks {
		b := blocks[i].Loc.BBox
		if b == (gofastcore.Rect{}) {
			continue
		}
		if !boxed {
			box, boxed = b, true
			continue
		}
		box = gofastcore.Rect{X0: min(box.X0, b.X0), Y0: min(box.Y0, b.Y0), X1: max(box.X1, b.X1), Y1: max(box.Y1, b.Y1)}
	}
	return box, boxed
}

// orderItem is what core's order sorts for a shape whose blocks are
// blocks, on a page of the given size (zero where it is not known).
func orderItem(blocks []gofastcore.Block, i int, w, h float64) order.Item {
	box, boxed := boxOf(blocks)
	rect := order.Rect{X0: box.X0, Y0: box.Y0, X1: box.X1, Y1: box.Y1}
	return order.Item{Box: rect, Rank: order.Rank(rect, boxed, w, h), First: i, End: i + 1}
}
