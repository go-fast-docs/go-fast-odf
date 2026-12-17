package odt

import (
	"bytes"
	"encoding/base64"
	"errors"
	"image"
	_ "image/gif" // pixel sizes of pictures
	_ "image/jpeg"
	_ "image/png"
	"io"
	"path"
	"slices"
	"strconv"
	"strings"

	"github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-core/blocktext"
	"github.com/go-fast-docs/go-fast-core/clean"
	"github.com/go-fast-docs/go-fast-core/order"
	"github.com/go-fast-docs/go-fast-core/picture"
	"github.com/go-fast-docs/go-fast-core/xmlscan"
	"github.com/go-fast-docs/go-fast-odf/internal/ns"
	"github.com/go-fast-docs/go-fast-odf/internal/odpkg"
	"github.com/go-fast-docs/go-fast-odf/internal/style"
)

type imageInfo struct {
	mime          string
	format        string // picture.Format, "" if its header cannot be read
	width, height int
}

// maxHeader bounds what is read of a picture to learn its size.
const maxHeader = 1 << 20

var mimeByExt = map[string]string{
	".png": "image/png", ".jpg": "image/jpeg", ".jpeg": "image/jpeg", ".gif": "image/gif",
	".bmp": "image/bmp", ".tif": "image/tiff", ".tiff": "image/tiff", ".svg": "image/svg+xml",
	".wmf": "image/wmf", ".emf": "image/emf", ".svm": "image/x-svm", ".webp": "image/webp",
}

// drawing reads a drawing element whose Start is current: a frame, a
// group, a link around drawings, or a shape, whose text is read as blocks.
// On a slide or a drawing's page (r.page), each block has the box of the
// shape it comes from (Loc.BBox), as go-fast-ooxml gives it, and the
// shapes of a group are read in the order core's order puts them in.
func (r *reader) drawing(c ctxt, dst *[]gofastcore.Block) {
	c.cell = false // a shape's text is blocks of its own
	if !r.enter() {
		r.flat(c, dst)
		return
	}
	defer r.leave()
	s := &r.s
	start := len(*dst) // dst is not spilled (r.spill) until it returns
	r.holding++
	defer func() { r.holding-- }()
	from := r.at
	kids := len(r.children)
	defer func() {
		// What it gives that has no place of its own (a picture, a
		// formula; a text box's paragraphs have theirs) is at its element.
		r.placeFrom(*dst, start, from)
		// The documents it embeds stand where it does, in this part.
		if len(r.children) > kids {
			loc := r.loc(from)
			for _, c := range r.children[kids:] {
				if c != nil && c.Source.Origin == nil {
					c.Source.Origin = &gofastcore.ChildPlace{Part: r.partNo, Loc: loc}
				}
			}
		}
	}()
	var box gofastcore.Rect
	boxed := false
	if r.page != nil {
		box, boxed = r.shapeBox()
	}
	defer func() {
		if !boxed {
			return
		}
		for i := start; i < len(*dst); i++ {
			if b := &(*dst)[i]; b.Loc.BBox == (gofastcore.Rect{}) {
				b.Loc.BBox = box
			}
		}
	}()
	// A shape not displayed, by its own attribute or its layer's.
	if r.attr(ns.Draw, "display") == "none" || r.set.LayerHidden(r.attr(ns.Draw, "layer")) {
		c.hidden |= gofastcore.DisplayHidden
	}
	switch string(s.Local()) {
	case "frame":
		if r.inNotes {
			r.notesFrame(c, dst)
		} else {
			r.frame(c, dst)
		}
	case "a":
		href := r.attr(ns.XLink, "href")
		macro := isMacro(href)
		if macro {
			r.act(ActMacroLink)
		}
		// A picture in the link links where it goes (Image.Href), with
		// or without spans: the link is the image's own field.
		if l := r.address(href); l != "" {
			c.link = l
		}
		r.drawChildren(c, dst)
		if macro {
			// What it runs, an action after the drawings in it.
			r.macroLink(dst, href, from)
		}
	case "g":
		if r.page != nil {
			r.groupInOrder(c, dst)
		} else {
			r.drawChildren(c, dst)
		}
	case "control":
		r.placeControl(c, dst)
	case "image":
		if r.inNotes {
			r.addUnread(unreadNotesPicture, unreadNotesPictures)
			s.Skip()
		} else {
			at := len(*dst)
			l := r.imageAt(c, shown{}, true, dst)
			if l.given {
				at++
			}
			r.tell(c, l, embedded{}, at, dst)
		}
	default:
		// A shape: its text is block content; the rest of it is geometry.
		r.blocks(c, dst)
	}
}

func (r *reader) drawChildren(c ctxt, dst *[]gofastcore.Block) {
	s := &r.s
	depth := s.Depth()
	for {
		k := r.next()
		if k == xmlscan.EOF || k == xmlscan.End && s.Depth() < depth {
			return
		}
		if k == xmlscan.Start && r.alive() {
			if s.Space() == ns.Draw {
				r.drawing(c, dst)
			} else {
				r.blockAt(c, dst)
			}
		}
	}
}

// The kinds of what a notes page holds besides text and tables, as
// go-fast-ooxml names them in input.unread_content.
const (
	unreadNotesPicture  = "picture in speaker notes"
	unreadNotesPictures = "pictures in speaker notes"
	unreadNotesChart    = "chart in speaker notes"
	unreadNotesCharts   = "charts in speaker notes"
	unreadNotesObject   = "object in speaker notes"
	unreadNotesObjects  = "objects in speaker notes"
	unreadNotesMedia    = "audio or video clip in speaker notes"
	unreadNotesMedias   = "audio or video clips in speaker notes"
)

// notesFrame reads a draw:frame of a notes page or a notes master, whose
// Start is current. Speaker notes are text with its formatting, as
// go-fast-ooxml reads them: a text box's text and a table are read; a
// picture, a chart, another object and a sound or video are not given
// but counted in input.unread_content by kind ("picture in speaker
// notes" and the others), an object given in two forms (an object and
// its replacement picture) once.
func (r *reader) notesFrame(c ctxt, dst *[]gofastcore.Block) {
	s := &r.s
	frameName := r.attr(ns.Draw, "name")
	picture := false
	kind := "" // of an object, its singular
	depth := s.Depth()
	for {
		k := r.next()
		if k == xmlscan.EOF || k == xmlscan.End && s.Depth() < depth {
			break
		}
		if k != xmlscan.Start || !r.alive() {
			continue
		}
		space, local := s.Space(), string(s.Local())
		switch {
		case space == ns.Draw && local == "text-box":
			r.blocks(c, dst)
		case space == ns.Table && local == "table":
			r.namedTable(c, frameName, true, dst)
		case space == ns.Draw && local == "image":
			picture = true
			s.Skip()
		case space == ns.Draw && (local == "object" || local == "object-ole"):
			if kind == "" {
				kind = r.notesObject(local == "object-ole")
			} else {
				s.Skip()
			}
		case space == ns.Draw && local == "plugin":
			if r.attr(ns.XLink, "href") != "" {
				r.external[RefPlugin]++
			}
			if kind == "" {
				kind = unreadNotesMedia
			}
			s.Skip()
		case space == ns.Draw && local == "applet":
			r.applet()
		case space == ns.Office && local == "event-listeners":
			// What they run follows the frame's blocks, as a slide's
			// frame's does.
			r.countActive(dst)
		default:
			s.Skip()
		}
	}
	switch kind {
	case unreadNotesChart:
		r.addUnread(unreadNotesChart, unreadNotesCharts)
	case unreadNotesObject:
		r.addUnread(unreadNotesObject, unreadNotesObjects)
	case unreadNotesMedia:
		r.addUnread(unreadNotesMedia, unreadNotesMedias)
	case "":
		if picture {
			r.addUnread(unreadNotesPicture, unreadNotesPictures)
		}
	}
}

// notesObject reads draw:object or draw:object-ole of a notes page, whose
// Start is current, and says what kind of thing it is: a chart (a
// sub-document of the chart's media type, or holding chart:chart) or
// another object. It is not read further; a link outside the package is
// counted as one, as elsewhere.
func (r *reader) notesObject(ole bool) string {
	s := &r.s
	href := r.attr(ns.XLink, "href")
	if href != "" && odpkg.IsExternal(href) {
		r.external[RefObject]++
	}
	kind := unreadNotesObject
	switch {
	case ole:
		s.Skip()
	case href == "":
		// Held in the element (a flat file).
		depth := s.Depth()
		for {
			k := r.next()
			if k == xmlscan.EOF || k == xmlscan.End && s.Depth() < depth {
				break
			}
			if k == xmlscan.Start && s.Space() == ns.Chart && string(s.Local()) == "chart" {
				kind = unreadNotesChart
			}
		}
	default:
		s.Skip()
		if member := odpkg.Resolve(href); member != "" && r.pkg.MediaType(member+"/") == mimeChart {
			kind = unreadNotesChart
		}
	}
	return kind
}

// groupInOrder reads the shapes of a group (draw:g), whose Start is
// current, on a slide or a page, and gives their blocks in the order core's
// order puts the shapes in, as go-fast-ooxml reads a group: from the top
// down and from the left, by their boxes.
func (r *reader) groupInOrder(c ctxt, dst *[]gofastcore.Block) {
	s := &r.s
	var shapes [][]gofastcore.Block
	depth := s.Depth()
	for {
		k := r.next()
		if k == xmlscan.EOF || k == xmlscan.End && s.Depth() < depth {
			break
		}
		if k != xmlscan.Start || !r.alive() {
			continue
		}
		var one []gofastcore.Block
		if s.Space() == ns.Draw {
			r.drawing(c, &one)
		} else {
			r.blockAt(c, &one)
		}
		if len(one) > 0 {
			shapes = append(shapes, one)
		}
	}
	items := make([]order.Item, len(shapes))
	for i, sh := range shapes {
		items[i] = orderItem(sh, i, r.page.w, r.page.h)
	}
	order.Sort(items)
	for _, it := range items {
		*dst = append(*dst, shapes[it.First]...)
	}
}

// frame reads draw:frame: a text box, a table, a picture, an embedded
// object. The picture's alternative text is the frame's description
// (svg:desc), else its title (svg:title): the text of the picture's
// block, or, where Options.Images asks for no pictures, a note of type
// attribute in the picture's place, named svg:desc or svg:title, with
// the display reasons the picture's block would have. The title of a
// frame that has a description too follows it (titleNote), and then the
// text that a drawing of Windows draws (tell). The picture of an embedded
// file names it (AttrChild).
func (r *reader) frame(c ctxt, dst *[]gofastcore.Block) {
	s := &r.s
	var title, desc string
	var img *gofastcore.Block
	imgAt := -1
	imgSeen := false
	var pic look
	var holds embedded // the first file that an object of the frame holds
	as := r.pictureShown()
	frameName := r.attr(ns.Draw, "name") // as the file gives it: a chart's name, cut where it is given
	replaced := false                    // an object or table of the frame became blocks of its own
	depth := s.Depth()
	for {
		k := r.next()
		if k == xmlscan.EOF || k == xmlscan.End && s.Depth() < depth {
			break
		}
		if k != xmlscan.Start || !r.alive() {
			continue
		}
		space, local := s.Space(), string(s.Local())
		switch {
		case space == ns.Draw && local == "text-box":
			r.blocks(c, dst)
		case space == ns.Table && local == "table":
			// A table directly in the frame, as Impress and Draw write
			// one (ODF 1.3 part 3, 10.4.1). Its name is the table's own,
			// else the frame's, where LibreOffice keeps it. The table is
			// the frame's content: a picture beside it is a drawing of
			// it for programs that cannot read tables, even of a table
			// with no text, which gives no block.
			r.namedTable(c, frameName, true, dst)
			replaced = true
		case space == ns.Draw && local == "image":
			if imgSeen {
				s.Skip() // another form of the same picture
				continue
			}
			imgSeen = true
			var tmp []gofastcore.Block
			if pic = r.imageAt(c, as, !replaced, &tmp); pic.given {
				b := tmp[0]
				img = &b
				imgAt = len(*dst)
				tmp = tmp[1:]
			} else if r.opts.Images == gofastcore.ImagesNone {
				imgAt = len(*dst) // where its alternative text is kept
			}
			*dst = append(*dst, tmp...) // the text on the picture
		case space == ns.Draw && (local == "object" || local == "object-ole"):
			if r.object(c, frameName, dst) {
				replaced = true
			} else if holds.number == 0 {
				holds = r.holds
			}
		case space == ns.Draw && local == "applet":
			r.applet()
		case space == ns.Draw && local == "image-map":
			r.imageMap(c, dst)
		case space == ns.Office && local == "event-listeners":
			// What the frame runs when clicked or the like, as the event
			// handlers of the rest of the document are, after the frame's
			// blocks.
			r.countActive(dst)
		case space == ns.Draw && (local == "plugin" || local == "floating-frame"):
			if href := r.attr(ns.XLink, "href"); href != "" {
				if local == "plugin" {
					r.external[RefPlugin]++
				} else {
					r.external[RefFrame]++
				}
			}
			if local == "plugin" {
				r.addUnread("plug-in", "plug-ins")
			} else {
				r.addUnread("floating frame", "floating frames")
			}
			s.Skip()
		case space == ns.LOExt && local == "qrcode":
			// The text a QR code encodes, which the picture beside it
			// draws as a code.
			r.attrNote(c, dst, ns.Office, "string-value", "office:string-value")
			s.Skip()
		case space == ns.LOExt && local == "signatureline":
			// Who is asked to sign, and the instructions for them.
			for _, a := range signatureAttrs {
				r.attrNote(c, dst, ns.LOExt, a, "loext:"+a)
			}
			s.Skip()
		case space == ns.SVG && local == "title":
			title = r.plain(s.AppendText(nil))
		case space == ns.SVG && local == "desc":
			desc = r.plain(s.AppendText(nil))
		default:
			s.Skip()
		}
	}
	if img == nil && imgAt < 0 {
		return
	}
	if replaced {
		// The picture is the object's or table's drawing of itself
		// (LibreOffice's TablePreview), given already: not a picture of
		// the part (part.image_only).
		if imgSeen {
			r.pics--
		}
		if img != nil {
			r.budget.Return(cost(img))
		}
		return
	}
	alt, name := desc, "svg:desc"
	if alt == "" {
		alt, name = title, "svg:title"
	}
	if img == nil {
		// Options.Images asks for no pictures: the alternative text the
		// picture's block would have had is kept, as a note of type
		// attribute where the picture stood, before what its text box or
		// caption held, named as the file names it. It carries the
		// display reasons the picture's block would have carried (a
		// frame not displayed, a hidden layer or section), as every
		// attribute note of the frame carries those the file declares
		// for the frame, and nothing else of the picture.
		if alt == "" {
			r.tell(c, pic, holds, imgAt, dst)
			return
		}
		b := gofastcore.Block{Kind: gofastcore.KindNote, Text: alt, Level: ofPicture,
			Attrs: map[string]string{gofastcore.AttrNoteType: gofastcore.NoteAttribute, attrAttribute: name}}
		whole(&b, c.hidden)
		r.marked = true
		var note []gofastcore.Block
		if !r.emit(&note, b) {
			return
		}
		*dst = slices.Insert(*dst, imgAt, note[0])
		at := r.titleNote(c, title, desc, imgAt+1, dst)
		r.tell(c, pic, holds, at, dst)
		return
	}
	if alt != "" {
		if !r.budget.Take(len(alt)) {
			r.stop(textCut)
			return
		}
		img.Text = alt
	}
	if holds.number > 0 {
		if img.Attrs == nil {
			img.Attrs = map[string]string{}
		}
		img.Attrs[gofastcore.AttrChild] = strconv.Itoa(holds.number)
	}
	whole(img, c.hidden)
	// The picture stands where the frame began, before what its text box
	// or caption held.
	*dst = append(*dst, gofastcore.Block{})
	copy((*dst)[imgAt+1:], (*dst)[imgAt:])
	(*dst)[imgAt] = *img
	at := r.titleNote(c, title, desc, imgAt+1, dst)
	r.tell(c, pic, holds, at, dst)
}

// titleNote gives the title of a picture's frame (svg:title) where the
// frame has a description too (svg:desc), which is the picture's
// alternative text: a note of type attribute named svg:title, at index at
// of dst, straight after the picture's block (or, with ImagesNone, after
// the note of its alternative text), as go-fast-html gives an image's
// title attribute beside its alt. The picture comes first, as core's rule
// 10 has it for a picture and the text that goes with it; go-fast-html
// gives the note first, at the element's place. A title that repeats the
// description, white space collapsed, is left out, as go-fast-html leaves
// out a title that repeats the alt: that text is given already. A frame
// with a title alone has no such note: the title is the alternative
// text. As the other attribute notes of a frame, it sets no display
// reason of its own and carries those the file declares for the frame
// (c.hidden: a frame not displayed, a hidden layer, section or text),
// which are those the picture's block has. It is the picture's, as the alternative text is, and not
// text of the part (ofPicture): a part whose pictures have a title and a
// description is still a part of pictures alone. It returns the index
// after the note, or at where there is none.
func (r *reader) titleNote(c ctxt, title, desc string, at int, dst *[]gofastcore.Block) int {
	if title == "" || desc == "" || strings.Join(strings.Fields(title), " ") == strings.Join(strings.Fields(desc), " ") {
		return at
	}
	b := gofastcore.Block{Kind: gofastcore.KindNote, Text: title, Level: ofPicture,
		Attrs: map[string]string{gofastcore.AttrNoteType: gofastcore.NoteAttribute, attrAttribute: "svg:title"}}
	whole(&b, c.hidden)
	var note []gofastcore.Block
	if !r.emit(&note, b) {
		return at
	}
	r.marked = true
	*dst = slices.Insert(*dst, at, note[0])
	return at + 1
}

// ofPicture marks, while the document is read, the two notes that are a
// picture's own and not text of the part (tellEmpty): the note of its
// alternative text that Options.ImagesNone keeps, and the title note of
// its frame (titleNote). An image map's area notes have the same names
// (svg:title, svg:desc) and are text, so the names cannot tell them
// apart. The mark is Block.Level, which a note does not use; unmark takes
// it off before the document is returned.
const ofPicture = 255

// pictureNote reports whether b is a note that is a picture's own: one
// marked ofPicture, or the text drawn in a picture.
func pictureNote(b *gofastcore.Block) bool {
	return b.Kind == gofastcore.KindNote && b.Level == ofPicture || pictureText(b)
}

// unmark takes the mark ofPicture off the blocks, once the parts have
// been told what they hold.
func unmark(blocks []gofastcore.Block) {
	for i := range blocks {
		if b := &blocks[i]; b.Kind == gofastcore.KindNote && b.Level == ofPicture {
			b.Level = 0
		}
	}
}

// imageMap reads draw:image-map: the areas of the frame's picture that
// link somewhere. An area's title and description (svg:title, svg:desc;
// the title is what HTML calls an area's alt text) are attribute notes,
// as go-fast-html gives an area's alt; a description that repeats the
// title, or the reverse, is given once. An area's address is an
// ordinary hyperlink, not an external reference: with Options.Spans it
// is a link span over the whole text of each of the area's notes, as
// go-fast-html gives an area's; an area with no title or description
// has no note, and its address is not given. One that runs a macro, and
// the area's event handlers, are active content. The notes carry the
// display reasons the file declares for the frame the map is in
// (c.hidden), as the frame's picture does.
func (r *reader) imageMap(c ctxt, dst *[]gofastcore.Block) {
	s := &r.s
	depth := s.Depth()
	for {
		k := r.next()
		if k == xmlscan.EOF || k == xmlscan.End && s.Depth() < depth {
			return
		}
		if k != xmlscan.Start || !r.alive() {
			continue
		}
		if s.Space() != ns.Draw || !strings.HasPrefix(string(s.Local()), "area-") {
			s.Skip()
			continue
		}
		href, from := r.attr(ns.XLink, "href"), r.at
		macro := isMacro(href)
		if macro {
			r.act(ActMacroLink)
		}
		link := ""
		if r.opts.Spans && r.attr(ns.Draw, "nohref") == "" {
			link = r.address(href)
		}
		r.area(c, link, dst)
		if macro {
			// What it runs, an action after the area's notes.
			r.macroLink(dst, href, from)
		}
	}
}

// area reads an area of an image map (draw:area-rectangle, -circle,
// -polygon) whose Start is current. Its notes carry link, the area's
// address, as a link span over their whole text, and the display reasons
// of the frame (c.hidden).
func (r *reader) area(c ctxt, link string, dst *[]gofastcore.Block) {
	s := &r.s
	var first string // the title or description given first
	depth := s.Depth()
	for {
		k := r.next()
		if k == xmlscan.EOF || k == xmlscan.End && s.Depth() < depth {
			return
		}
		if k != xmlscan.Start || !r.alive() {
			continue
		}
		space, local := s.Space(), string(s.Local())
		switch {
		case space == ns.SVG && (local == "title" || local == "desc"):
			text := r.plain(s.AppendText(nil))
			if text == "" || text == first {
				continue
			}
			if first == "" {
				first = text
			}
			b := gofastcore.Block{Kind: gofastcore.KindNote, Text: text,
				Attrs: map[string]string{gofastcore.AttrNoteType: gofastcore.NoteAttribute, attrAttribute: "svg:" + local}}
			if link != "" {
				// The address counts as a text link's does.
				if !r.budget.Take(len(link)) {
					r.stop(textCut)
					return
				}
				b.Spans = []gofastcore.Span{{Start: 0, End: len(text), Href: link}}
			}
			whole(&b, c.hidden)
			r.emit(dst, b)
		case space == ns.Office && local == "event-listeners":
			r.countActive(dst)
		default:
			s.Skip()
		}
	}
}

// signatureAttrs are the attributes of loext:signatureline that hold
// text: the suggested signer's name, title and e-mail address, and the
// instructions to the signer.
var signatureAttrs = []string{"suggested-signer-name", "suggested-signer-title", "suggested-signer-email", "signing-instructions"}

// attrNote gives the text an element of a frame keeps in the attribute
// space:local (of the element whose Start is current) as a note of type
// attribute, named name. As every attribute note, it sets no display
// reason of its own and carries those the file declares for the element
// the attribute is on, here the frame (c.hidden: a frame not displayed, a
// hidden layer, section or text), as core's README has it.
func (r *reader) attrNote(c ctxt, dst *[]gofastcore.Block, space xmlscan.Space, local, name string) {
	v, _ := r.s.Attr(space, local)
	text := r.plain(v)
	if text == "" {
		return
	}
	b := gofastcore.Block{Kind: gofastcore.KindNote, Text: text,
		Attrs: map[string]string{gofastcore.AttrNoteType: gofastcore.NoteAttribute, attrAttribute: name}}
	whole(&b, c.hidden)
	r.emit(dst, b)
}

// attrAttribute is the key of Attrs naming the attribute of an attribute
// note, as go-fast-html and go-fast-xml name it.
const attrAttribute = "attribute"

// plain is the text of b cleaned as prose, what cleaning did counted
// (Result.Cleaned).
func (r *reader) plain(b []byte) string {
	v, n := clean.StringCounts(b, clean.Prose)
	r.cleaned.Add(n)
	return v
}

// verbatim is plain for text given as written (code): clean.Verbatim.
func (r *reader) verbatim(b []byte) string {
	v, n := clean.StringCounts(b, clean.Verbatim)
	r.cleaned.Add(n)
	return v
}

// imageAt reads draw:image: a picture in the package, a linked one, or
// (in a flat file) one held in the element. Its block goes first in dst,
// then the blocks of the text the element holds (text written on the
// picture: draw:image may hold text:p and text:list), read in the
// context c of the frame it is in; that text is given whatever
// Options.Images says. The picture is shown as "as" says. Its
// bytes, if asked for, are read once and go with every block that shows
// it; which of them keeps them is settled once the document is read
// (Result.Marks). With ImagesNone the picture's block is not given, and
// frame keeps the alternative text; the picture is then read only where it
// is a drawing of Windows, for its text. That text is in what imageAt
// returns, for the caller to give (tell); drawing is false where it is not
// wanted.
func (r *reader) imageAt(c ctxt, as shown, drawing bool, dst *[]gofastcore.Block) (l look) {
	s := &r.s
	href := r.attr(ns.XLink, "href")
	var inline []byte
	var text []gofastcore.Block
	depth := s.Depth()
	for {
		k := r.next()
		if k == xmlscan.EOF || k == xmlscan.End && s.Depth() < depth {
			break
		}
		if k != xmlscan.Start || !r.alive() {
			continue
		}
		switch {
		case s.Space() == ns.Office && string(s.Local()) == "binary-data" && inline == nil:
			inline = r.binaryData()
		case s.Space() == ns.Text:
			r.blockAt(c, &text)
		default:
			s.Skip()
		}
	}
	r.pics++ // a picture of the part, given or not
	if r.opts.Images == gofastcore.ImagesNone {
		*dst = append(*dst, text...)
		switch {
		case !drawing || href != "" && odpkg.IsExternal(href):
		case href != "":
			if name := odpkg.Resolve(href); name != "" && r.pkg.Has(name) {
				l.id, l.drawn = name, r.drawn(name, nil)
			}
		case len(inline) > 0:
			l.id = inlineID(inline)
			l.drawn = r.drawn(l.id, inline)
		}
		if l.drawn != nil {
			l.note = r.drawnNote(l.drawn, &gofastcore.Block{}, l.id, picture.Cut{}, as.turn)
		}
		return l
	}
	b := gofastcore.Block{Kind: gofastcore.KindImage, Image: &gofastcore.Image{Href: c.link}}
	switch {
	case href != "" && odpkg.IsExternal(href):
		r.external[RefPicture]++
		b.Attrs = map[string]string{"href": r.address(href)}
	case href != "":
		name := odpkg.Resolve(href)
		if name == "" || !r.pkg.Has(name) {
			b.Image.ID = r.label(name)
			if r.opts.Images == gofastcore.ImagesData && name != "" {
				r.unreadPicture(name, odpkg.ErrNotFound)
			}
			break
		}
		l.id = name
		info := r.imageInfo(name)
		drawing = drawing && info.format == ""
		b.Image.ID, b.Image.MIME, b.Image.Width, b.Image.Height = name, info.mime, info.width, info.height
		if data, ok := r.data[name]; ok {
			b.Image.Data = data
		} else if r.opts.Images == gofastcore.ImagesData {
			data, err := r.readMember(name)
			if err == nil {
				b.Image.Data = data
				r.data[name] = data
			} else {
				r.notRead(name, err)
				drawing = false // said
			}
		}
		if drawing {
			l.drawn = r.drawn(name, b.Image.Data)
		}
		l.note = r.place(&b, l.drawn, info.format, as, func() (across, down float64) { return r.resolution(name) })
	case len(inline) > 0:
		// A picture held in a flat file.
		id := inlineID(inline)
		l.id, b.Image.ID = id, id
		cfg, format, err := image.DecodeConfig(bytes.NewReader(inline))
		if err == nil {
			b.Image.MIME, b.Image.Width, b.Image.Height = "image/"+format, cfg.Width, cfg.Height
			format = picture.Format(format, cfg)
		}
		if r.opts.Images == gofastcore.ImagesData {
			if _, ok := r.data[id]; !ok {
				r.data[id] = inline
			}
			b.Image.Data = r.data[id]
		}
		if drawing && format == "" {
			l.drawn = r.drawn(id, inline)
		}
		l.note = r.place(&b, l.drawn, format, as, func() (across, down float64) { return resolution(inline) })
	}
	whole(&b, c.hidden)
	if !r.emit(dst, b) {
		return l
	}
	l.given = true
	*dst = append(*dst, text...)
	return l
}

// maxInline bounds the encoded size of a picture held in a flat file. A
// variable so that tests can lower it.
var maxInline = 64 << 20

// SetMaxInlineForTest sets maxInline and returns a function that restores
// it. For tests only; not safe while documents are read.
func SetMaxInlineForTest(n int) (restore func()) {
	old := maxInline
	maxInline = n
	return func() { maxInline = old }
}

// binaryData reads office:binary-data (base64) and decodes it. What it
// holds of it is charged to the decompression budget as it is read; a
// picture over maxInline, or one the budget cannot hold, is skipped and
// nil returned.
func (r *reader) binaryData() []byte {
	s := &r.s
	var enc []byte
	over, spent := false, false
	depth := s.Depth()
	for {
		k := r.next()
		if k == xmlscan.EOF || k == xmlscan.End && s.Depth() < depth {
			break
		}
		if k == xmlscan.Text && !over && !spent {
			held := len(enc)
			for _, c := range s.Text() {
				if c != ' ' && c != '\n' && c != '\r' && c != '\t' {
					enc = append(enc, c)
				}
			}
			if !r.pkg.Charge(int64(len(enc) - held)) {
				spent, enc = true, nil
				continue
			}
			over = len(enc) > maxInline
		}
	}
	if spent {
		r.lost(capPictures, 1)
		return nil
	}
	if over || len(enc) == 0 {
		if over {
			r.lost(capInline, 1)
		}
		return nil
	}
	raw := bytes.TrimRight(enc, "=")
	out := make([]byte, max(base64.StdEncoding.DecodedLen(len(enc)), base64.RawStdEncoding.DecodedLen(len(raw))))
	n, err := base64.StdEncoding.Decode(out, enc)
	if err != nil {
		n, _ = base64.RawStdEncoding.Decode(out, raw)
	}
	if n == 0 {
		return nil
	}
	return out[:n]
}

// imageInfo learns a picture's media type and pixel size, once.
func (r *reader) imageInfo(name string) imageInfo {
	if info, ok := r.images[name]; ok {
		return info
	}
	info := imageInfo{mime: r.pkg.MediaType(name)}
	if info.mime == "" {
		info.mime = mimeByExt[strings.ToLower(path.Ext(name))]
	}
	if rc, err := r.pkg.Open(name); err == nil {
		if cfg, format, err := image.DecodeConfig(io.LimitReader(rc, maxHeader)); err == nil && cfg.Width > 0 && cfg.Height > 0 {
			info.width, info.height, info.format = cfg.Width, cfg.Height, picture.Format(format, cfg)
		}
		rc.Close()
	}
	if len(r.images) < 1<<16 {
		r.images[name] = info
	}
	return info
}

// resolution returns the pixels to an inch, across and down, of the
// picture in the member name (resolution), read once.
func (r *reader) resolution(name string) (across, down float64) {
	if at, ok := r.res[name]; ok {
		return at[0], at[1]
	}
	head := r.data[name]
	if head == nil {
		if rc, err := r.pkg.Open(name); err == nil {
			head, _ = io.ReadAll(io.LimitReader(rc, maxHead))
			rc.Close()
		}
	}
	across, down = resolution(head)
	if r.res == nil {
		r.res = map[string][2]float64{}
	}
	if len(r.res) < 1<<16 {
		r.res[name] = [2]float64{across, down}
	}
	return across, down
}

// UnreadPicture is a member whose bytes Options.ImagesData asked for and
// that could not be read: the picture is given without them.
type UnreadPicture struct {
	Name string // the member's name, made a label
	Why  string // why, said for a warning
}

// maxUnreadPictures bounds the pictures UnreadPictures names; the others
// are counted.
const maxUnreadPictures = 16

// unreadPicture records that the bytes of member name could not be read,
// for err, once for each member.
func (r *reader) unreadPicture(name string, err error) {
	if r.unreadSeen[name] {
		return
	}
	if r.unreadSeen == nil {
		r.unreadSeen = map[string]bool{}
	}
	r.unreadSeen[name] = true
	r.unreadPics++
	if len(r.unreadNamed) >= maxUnreadPictures {
		return
	}
	why := "damaged"
	switch {
	case errors.Is(err, odpkg.ErrNotFound):
		why = "not in the package"
	case errors.Is(err, odpkg.ErrWrongPassword):
		why = "the password given does not match its checksum"
	case errors.Is(err, odpkg.ErrCipher):
		why = "encrypted in a way this version does not decrypt"
	case errors.Is(err, odpkg.ErrEncrypted):
		why = "encrypted, and no password was given"
	}
	r.unreadNamed = append(r.unreadNamed, UnreadPicture{Name: clean.Label(name), Why: why})
}

func (r *reader) readMember(name string) ([]byte, error) {
	rc, err := r.pkg.Open(name)
	if err != nil {
		return nil, err
	}
	defer rc.Close()
	var buf bytes.Buffer
	if _, err := io.Copy(&buf, rc); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// furnitureTable gives a table of a header or footer as one block of
// that kind: its rows as lines, its cells separated by tabs, with core's
// Lines, which says what the table's display reasons cover, and the
// table's location. What emit charged for the table stays charged: the
// text is no larger.
func furnitureTable(b gofastcore.Block, kind gofastcore.Kind) gofastcore.Block {
	var l blocktext.Lines
	l.AddTable(b.Table, b.DisplayWhole())
	text, spans, display := l.Finish()
	return gofastcore.Block{Kind: kind, Text: text, Spans: spans, Display: display, Loc: b.Loc}
}

// masterPages reads the headers and footers of the master pages in
// styles.xml. Each distinct one is kept once; one switched off
// (style:display="false") is kept, with the reason hidden.
func (r *reader) masterPages(part *gofastcore.Part) (headers, footers []gofastcore.Block) {
	if !r.pkg.Has("styles.xml") {
		return nil, nil
	}
	c, err := r.pkg.ScanBody("styles.xml", &r.s)
	defer func(m string) { r.member = m }(r.member)
	r.member = "styles.xml" // places in it are in it
	if err != nil {
		return nil, nil
	}
	defer c.Close()
	r.sc = style.Styles
	defer func() { r.sc = style.Content }()
	seen := map[string]bool{}
	s := &r.s
	inMasters := false
	for {
		k := r.next()
		if k == xmlscan.EOF {
			break
		}
		if k != xmlscan.Start || !r.alive() {
			continue
		}
		space, local := s.Space(), string(s.Local())
		switch {
		case space == ns.Office && local == "master-styles":
			inMasters = true
		case space == ns.Office && local == "body":
			return headers, footers // a flat file: the master pages came before
		case space == ns.Office && s.Depth() == 2:
			s.Skip() // the styles themselves, read by the style package
		case !inMasters:
		case (space == ns.Style || space == ns.LOExt) && (strings.HasPrefix(local, "header") || strings.HasPrefix(local, "footer")) && !strings.HasSuffix(local, "-style"):
			kind := gofastcore.KindHeader
			if strings.HasPrefix(local, "footer") {
				kind = gofastcore.KindFooter
			}
			var hidden gofastcore.Display
			if r.attr(ns.Style, "display") == "false" {
				hidden = gofastcore.DisplayHidden
			}
			var tmp []gofastcore.Block
			r.blocks(ctxt{hidden: hidden}, &tmp)
			for _, b := range tmp {
				switch {
				case b.Table != nil:
					// A table is one header or footer block, its rows as
					// lines of tab-separated cells (core's rule for
					// authors 6), as go-fast-ooxml and go-fast-msbin
					// give one.
					if b = furnitureTable(b, kind); b.Text == "" {
						continue
					}
				case b.Image == nil && !apart(&b) && b.Kind != gofastcore.KindThematicBreak:
					b.MarkerInText()
					b.Kind, b.Level, b.Ordered = kind, 0, false
					delete(b.Attrs, gofastcore.AttrStyle) // the kind is the place's, not the style's
				}
				key := b.Kind.String() + "\x00" + b.Text + "\x00" + b.Display.String()
				if b.Image == nil && !pictureText(&b) && seen[key] { // metafile.Texts leaves out the text of a picture given before
					r.budget.Return(cost(&b))
					continue
				}
				seen[key] = true
				if kind == gofastcore.KindHeader {
					headers = append(headers, b)
				} else {
					footers = append(footers, b)
				}
			}
		}
	}
	if err := s.Err(); err != nil && !r.stopped {
		r.noteFailure(part, "styles.xml", err)
	}
	return headers, footers
}
