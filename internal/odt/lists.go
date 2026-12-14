package odt

import (
	"hash/fnv"
	"slices"
	"strconv"
	"strings"

	"github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-core/clean"
	"github.com/go-fast-docs/go-fast-core/numbering"
	"github.com/go-fast-docs/go-fast-core/xmlscan"
	"github.com/go-fast-docs/go-fast-odf/internal/ns"
	"github.com/go-fast-docs/go-fast-odf/internal/num"
	"github.com/go-fast-docs/go-fast-odf/internal/style"
)

// counters are the numbers of a list at each level.
type counters struct {
	n       [10]int
	started [10]bool
	// headed is a level that has a paragraph with no number of its own
	// (a list header's) and no item yet.
	headed [10]bool
}

// next counts an item at level (from 1), whose number starts at start.
//
// A level above it that has no item yet is passed over: the item is
// deeper than the list's first item of that level (its text:list-item
// holds only the list below). LibreOffice takes such a level as begun,
// with its first number, so that the item that comes at that level
// later has the second; ls gives the first number of each level. A
// level whose list header has paragraphs is not passed over: the header
// stands there, with no number, and the first item after it has the
// first.
func (c *counters) next(ls *style.ListStyle, level, start int) {
	i := min(max(level, 1), 10) - 1
	for j := range i {
		if ls != nil && !c.started[j] && !c.headed[j] {
			c.n[j] = ls.Level(j + 1).Start
			c.started[j] = true
		}
	}
	if !c.started[i] {
		c.n[i] = start
		c.started[i] = true
	} else {
		c.n[i]++
	}
	c.headed[i] = false
	for j := i + 1; j < 10; j++ {
		c.started[j], c.headed[j] = false, false
	}
}

// header says that a paragraph of a list header stands at level.
func (c *counters) header(level int) {
	i := min(max(level, 1), 10) - 1
	if !c.started[i] {
		c.headed[i] = true
	}
}

func (c *counters) restart(level, start int) {
	i := min(max(level, 1), 10) - 1
	c.n[i] = start - 1
	c.started[i] = true
	for j := i + 1; j < 10; j++ {
		c.started[j], c.headed[j] = false, false
	}
}

// listState carries numbering from one list to the next that continues
// it: by its identifier (text:continue-list), or as the list before of
// the same list style (text:continue-numbering).
type listState struct {
	byID    listMap
	byStyle listMap
}

func (l *listState) init() {
	l.byID.init()
	l.byStyle.init()
}

// maxListIDs bounds the list identifiers, and the list style names,
// remembered.
const maxListIDs = 1 << 14

// listMap holds the counters list identifiers or style names stand for,
// at most maxListIDs of them. Of the names not kept because it was full
// it keeps a hash (as many again), so that a list that continues one is
// known to have lost its numbering, and one that names a list there never
// was is not taken for one.
type listMap struct {
	m         map[string]*counters
	forgotten map[uint64]bool // hash -> missed and counted already
}

func (l *listMap) init() {
	l.m = map[string]*counters{}
	l.forgotten = map[uint64]bool{}
}

// get returns the counters key stands for, or nil; missed reports that
// key was not kept because the map was full (or, past what is kept of
// the names not kept, may not have been). A name not kept is missed
// once: what continues it after is the same list, counted already.
func (l *listMap) get(key string) (c *counters, missed bool) {
	if c := l.m[key]; c != nil {
		return c, false
	}
	if len(l.m) < maxListIDs {
		return nil, false
	}
	h := hashKey(key)
	said, ok := l.forgotten[h]
	switch {
	case ok && !said:
		l.forgotten[h] = true
		return nil, true
	case ok:
		return nil, false
	}
	return nil, len(l.forgotten) >= maxListIDs
}

// set records the counters key stands for. A key already there is
// updated; a new one past the bound is not kept, and its hash is.
func (l *listMap) set(key string, c *counters) {
	if _, ok := l.m[key]; ok || len(l.m) < maxListIDs {
		l.m[key] = c
		return
	}
	if h := hashKey(key); len(l.forgotten) < maxListIDs {
		if _, ok := l.forgotten[h]; !ok {
			l.forgotten[h] = false // not yet missed
		}
	}
}

func hashKey(s string) uint64 {
	h := fnv.New64a()
	h.Write([]byte(s))
	return h.Sum64()
}

// listCtx is a text:list being read.
type listCtx struct {
	style *style.ListStyle
	name  string
	depth int
	count *counters
}

func (l *listCtx) ordered() bool {
	lv := l.style.Level(l.depth)
	return lv.Kind == 'n' && lv.Format != ""
}

// listStyle returns the list style that labels the item: its list's, or
// else its paragraph's; nil if there is none.
func (it *itemCtx) listStyle() *style.ListStyle {
	if it.list.style != nil {
		return it.list.style
	}
	return it.style
}

// useParagraph takes the list style the item's paragraph names, ps, when
// the item's list has none.
func (it *itemCtx) useParagraph(r *reader, ps *style.Resolved) {
	if it.list.style == nil && it.style == nil && ps.ListStyle != "" {
		it.style = r.set.List(r.sc, ps.ListStyle)
	}
}

// itemCtx is the list item whose first paragraph is being read.
type itemCtx struct {
	list *listCtx
	// style is the list style the paragraph's style names
	// (style:list-style-name), which labels the item when neither its
	// list nor a list around it has one (ODF 1.3 part 3, section 5.3.2),
	// or nil.
	style *style.ListStyle
	depth int
	start int // a start value the item sets, or -1
	label string
	cut   bool // the label was cut at the length of a label
	done  bool
}

// marker counts the item and returns its label. para is the name of the
// style of the paragraph the label stands before, whose language is that
// of a label made of a language's words (labelLanguage).
func (it *itemCtx) marker(r *reader, para string) (string, bool) {
	if it.done {
		lv := it.listStyle().Level(it.depth)
		return it.label, lv.Kind == 'n' && lv.Format != ""
	}
	it.done = true
	l := it.list
	ls := it.listStyle()
	if ls == nil {
		// No list style at all: an item with no label, rather than one
		// the file does not give.
		it.label = ""
		return "", false
	}
	lv := ls.Level(it.depth)
	switch lv.Kind {
	case 'b':
		it.label, it.cut = clean.LabelCut(lv.Bullet)
		if it.label == "" {
			it.label = "•"
		}
		return it.label, false
	case 'i':
		it.label = "•"
		return it.label, false
	case 'n':
		start := lv.Start
		if it.start >= 0 {
			l.count.restart(it.depth, it.start)
		}
		l.count.next(ls, it.depth, start)
		it.label, it.cut = clean.LabelCut(r.formatNumber(ls, l.count, it.depth, lv, para))
		return it.label, lv.Format != ""
	}
	// A list style with no style for the level: a plain bullet.
	it.label = "•"
	return it.label, false
}

// formatNumber writes the label of an item at depth, as the style gives
// it: the caller makes it a label. para is the name of the style of the
// paragraph the label stands before.
func (r *reader) formatNumber(ls *style.ListStyle, c *counters, depth int, lv style.ListLevel, para string) string {
	if lv.Format == "" {
		return lv.Prefix + lv.Suffix
	}
	first := max(depth-lv.DisplayLevels+1, 1)
	var parts []string
	for d := first; d <= depth; d++ {
		f := ls.Level(d)
		if d < depth && f.Format == "" {
			continue
		}
		i := min(d, 10) - 1
		n := c.n[i]
		if !c.started[i] {
			n = f.Start
		}
		format := f.Format
		if d == depth {
			format = lv.Format
		}
		parts = append(parts, r.number(n, format, f.LetterSync, para))
	}
	return lv.Prefix + strings.Join(parts, ".") + lv.Suffix
}

// number writes n in the numbering format a list style names
// (style:num-format), for a label before a paragraph of the style para.
//
// ODF defines five formats (ODF 1.3 part 3, section 19.500): 1, a, A, i
// and I. Any other value is a program's own, and the ones written here
// are those whose sequence is known for certain; each is written by
// go-fast-core's numbering, under the name Word gives the same sequence
// (coreFormat), so that a list has the same labels from an .odt as from
// the .docx, .doc or .rtf of the same document. The letters are written
// here: a, b, ..., z, then aa, ab, ac as ODF asks, which core has no
// format for, or aa, bb, cc where the style says style:num-letter-sync.
// That one is the sequence Office has and core writes (label.Letters,
// the same from 1 to 780, where Word's stops and core writes decimal);
// it is written here too, since ODF and LibreOffice set it no end.
//
// A format not known is written in decimal, which keeps the number if not
// its look, and is counted (r.fmtPending, labelWritten): the document says
// so in input.unread_content, once, naming each format.
func (r *reader) number(n int, format string, sync bool, para string) string {
	switch format {
	case "1", "":
		return strconv.Itoa(n)
	case "a", "A":
		if n <= 0 {
			return strconv.Itoa(n)
		}
		base := byte('a')
		if format == "A" {
			base = 'A'
		}
		if sync {
			ch := base + byte((n-1)%26)
			return strings.Repeat(string(ch), min((n-1)/26+1, maxLetters))
		}
		var b []byte
		for n > 0 && len(b) < maxLetters {
			n--
			b = append([]byte{base + byte(n%26)}, b...)
			n /= 26
		}
		return string(b)
	}
	if f := coreFormat(format); f != "" {
		lang := ""
		if f == "ordinal" || f == "cardinalText" || f == "ordinalText" {
			lang = r.labelLanguage(para)
		}
		return numbering.FormatNumberIn(n, f, lang)
	}
	r.fmtPending = append(r.fmtPending, format)
	return strconv.Itoa(n)
}

// maxLetters bounds the letters of a number written in letters.
const maxLetters = 64

// coreFormat names the format of go-fast-core's numbering (Word's numFmt
// names) that writes the sequence a style:num-format value stands for, or
// "" for a value with none known for certain.
//
// i and I are ODF's own. The others are the names LibreOffice gives its
// numbering types in a file: a name it chose ("01, 02, 03, ...", "1st"),
// or, for a type it chose none for, the first three numbers as that type
// writes them in English ("1st, 2nd, 3rd, ..."), so a type may have had
// both. Those mapped are the ones whose every number core writes as
// LibreOffice shows it:
//
//   - ordinal, cardinalText and ordinalText are LibreOffice's ordinal
//     numbers, cardinal numbers and ordinals in words, in the language
//     of the text they number (its NumberingType TEXT_NUMBER,
//     TEXT_CARDINAL and TEXT_ORDINAL): core writes them in French for a
//     French paragraph and in English for any other, and the words for
//     1 to 99 only, as for every library (numbering.FormatNumberIn);
//   - decimalZero is ARABIC_ZERO, at least two digits.
//
// Not mapped, because core has no format that writes the same sequence:
// three, four and five digits ("001, 002, 003, ..." and the others), and
// the East Asian formats, among them the circled numbers, which
// LibreOffice writes up to 50 and Word's decimalEnclosedCircle up to 20.
func coreFormat(format string) string {
	switch format {
	case "i":
		return "lowerRoman"
	case "I":
		return "upperRoman"
	case "1st", "1st, 2nd, 3rd, ...":
		return "ordinal"
	case "One", "One, Two, Three, ...":
		return "cardinalText"
	case "First", "First, Second, Third, ...":
		return "ordinalText"
	case "01, 02, 03, ...":
		return "decimalZero"
	}
	return ""
}

// labelLanguage returns the language of a label before a paragraph of
// the style para, as the file tags it ("fr-CA"), which decides how the
// formats made of a language's words or suffixes are written
// (numbering.FormatNumberIn): LibreOffice writes them in the language of
// the text they number. It is the first stated of: the paragraph's style
// (fo:language and fo:country of its text properties), the styles it
// inherits from, nearest first, the default paragraph style, and the
// document's language (dc:language in meta.xml). None stated is "", which
// is written in English, as go-fast-ooxml, go-fast-msbin and go-fast-rtf
// write a label whose language nothing states. The language of a span
// inside the paragraph is not the label's, and nothing is guessed from
// the text.
func (r *reader) labelLanguage(para string) string {
	if lang := r.set.ParaLanguage(r.sc, para); lang != "" {
		return lang
	}
	return r.docLang
}

// maxNamedFormats bounds the numbering formats not known that the
// document's warning names; numbers in any further one are counted
// together.
const maxNamedFormats = 8

// unknownFormat is a numbering format not known and how many numbers of
// labels given were written in decimal in its place.
type unknownFormat struct {
	format string
	n      int
}

// labelWritten says what became of the label whose numbers were just
// written (number): with a block, that it was given with that block, and
// the numbers in formats not known are counted; with nil, that it was
// not given (the producer's own label stands in its place, or the
// paragraph is not given), and they are not.
func (r *reader) labelWritten(b *gofastcore.Block) {
	if len(r.fmtPending) == 0 {
		return
	}
	if b != nil {
		for _, f := range r.fmtPending {
			r.countFormat(f, 1)
		}
		if r.page != nil {
			// On a drawn page a label given may yet be taken off its
			// block (a title's, a speaker note's: labelRemoved), when
			// the shape or the notes page it is in has been read. The
			// labels kept are those of the shape or notes page being
			// read, and no more than maxPageLabels.
			if r.pageLabels == nil {
				r.pageLabels = map[labelAt][]string{}
			}
			if len(r.pageLabels) >= maxPageLabels {
				clear(r.pageLabels)
			}
			r.pageLabels[labelAt{b.Loc.Path, b.Loc.Offset}] = slices.Clone(r.fmtPending)
		}
	}
	r.fmtPending = r.fmtPending[:0]
}

// labelAt is where a block is: its stream and its offset there.
type labelAt struct {
	path   string
	offset int64
}

// maxPageLabels bounds the labels of a drawn page whose formats are
// remembered (labelWritten).
const maxPageLabels = 1 << 12

// labelRemoved takes back what labelWritten counted for the label of b,
// which is taken off the block and so not given.
func (r *reader) labelRemoved(b *gofastcore.Block) {
	if len(r.pageLabels) == 0 || b.Marker == "" {
		return
	}
	for _, f := range r.pageLabels[labelAt{b.Loc.Path, b.Loc.Offset}] {
		r.countFormat(f, -1)
	}
}

func (r *reader) countFormat(format string, n int) {
	for i := range r.unknownFormats {
		if r.unknownFormats[i].format == format {
			r.unknownFormats[i].n += n
			return
		}
	}
	if len(r.unknownFormats) < maxNamedFormats {
		r.unknownFormats = append(r.unknownFormats, unknownFormat{format, n})
		return
	}
	r.otherFormats += n
}

// unreadFormats adds to the content not read the numbers of labels
// written in decimal because their numbering format is not known, each
// format a kind of its own, named as the file names it.
func (r *reader) unreadFormats() {
	for _, u := range r.unknownFormats {
		name, _ := clean.Bounded(u.format, 64)
		r.unread = append(r.unread, gofastcore.Unread{N: u.n,
			One:  "label number in the numbering format \"" + name + "\" (written in decimal)",
			Many: "label numbers in the numbering format \"" + name + "\" (written in decimal)"})
	}
	r.unread = append(r.unread, gofastcore.Unread{N: r.otherFormats,
		One:  "label number in another numbering format not known (written in decimal)",
		Many: "label numbers in other numbering formats not known (written in decimal)"})
}

// list reads text:list.
func (r *reader) list(c ctxt, dst *[]gofastcore.Block) {
	if !r.enter() {
		r.flat(c, dst)
		return
	}
	defer r.leave()
	s := &r.s
	name := r.attr(ns.Text, "style-name")
	l := &listCtx{depth: 1}
	if c.list != nil {
		l.depth = c.list.depth + 1
		l.count = c.list.count
		l.name, l.style = c.list.name, c.list.style
		if name != "" {
			l.name, l.style = name, r.set.List(r.sc, name)
		}
	} else {
		l.name = name
		l.style = r.set.List(r.sc, name)
		cont := r.attr(ns.Text, "continue-list")
		var byID *counters
		missed := false
		if cont != "" {
			byID, missed = r.lists.byID.get(cont)
		}
		switch {
		case byID != nil:
			l.count = byID
		case r.attr(ns.Text, "continue-numbering") == "true":
			// The numbering of the list before is continued if its
			// numbering style is the same (ODF 1.3 part 3, section
			// 19.786). The list before of the same style is the one
			// continued, whatever lists of other styles stand between
			// them, as LibreOffice numbers it; with none, the list
			// starts its numbers, and never goes on from a list of
			// another style.
			var lost bool
			l.count, lost = r.lists.byStyle.get(name)
			missed = missed || lost
		}
		if missed {
			// The list it continues was not remembered: its numbering
			// starts again.
			r.lost(capListIDs, 1)
		}
		if l.count == nil {
			l.count = &counters{}
		}
		if id := r.attr(xmlscan.SpaceXML, "id"); id != "" {
			r.lists.byID.set(id, l.count)
		}
		r.lists.byStyle.set(name, l.count)
	}
	depth := s.Depth()
	for {
		r.spill(dst) // between items: a list may be most of a body
		k := r.next()
		if k == xmlscan.EOF || k == xmlscan.End && s.Depth() < depth {
			return
		}
		if k != xmlscan.Start || !r.alive() {
			continue
		}
		if s.Space() != ns.Text {
			r.blockAt(ctxt{hidden: c.hidden, list: l}, dst)
			continue
		}
		switch string(s.Local()) {
		case "list-item":
			start := -1
			if n, err := num.Atoi(strings.TrimSpace(r.attr(ns.Text, "start-value"))); err == nil && n >= 0 {
				start = n
			}
			r.item(c, l, &itemCtx{list: l, depth: l.depth, start: start}, dst)
		case "list-header":
			r.item(c, l, nil, dst)
		default:
			r.blockAt(ctxt{hidden: c.hidden, list: l}, dst)
		}
	}
}

// item reads text:list-item (it set) or text:list-header (it nil: no
// label).
func (r *reader) item(c ctxt, l *listCtx, it *itemCtx, dst *[]gofastcore.Block) {
	s := &r.s
	inner := ctxt{hidden: c.hidden, list: l}
	first := true
	var given string // a text:number the item carries
	var givenCut bool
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
		case space == ns.Text && local == "number":
			v, _ := clean.String(s.AppendText(nil), clean.Prose)
			given, givenCut = clean.LabelCut(v)
		case space == ns.Text && (local == "p" || local == "h"):
			var use *itemCtx
			if first {
				first = false
				if it != nil {
					use = it
					ps := r.paraStyle()
					use.useParagraph(r, &ps)
					if given != "" {
						use.marker(r, "") // counted all the same
						r.labelWritten(nil)
						use.label, use.cut = given, givenCut
					}
				} else {
					use = &itemCtx{list: l, depth: l.depth, done: true}
					l.count.header(l.depth)
				}
			}
			r.paragraph(inner, local == "h", use, dst)
		case space == ns.Text && local == "list":
			r.list(inner, dst)
		default:
			r.blockAt(inner, dst)
		}
	}
}

// numberedParagraph reads text:numbered-paragraph (ODF 1.2): a paragraph
// numbered as an item of a list at text:level.
func (r *reader) numberedParagraph(c ctxt, dst *[]gofastcore.Block) {
	s := &r.s
	name := r.attr(ns.Text, "style-name")
	level := 1
	if n, err := num.Atoi(strings.TrimSpace(r.attr(ns.Text, "level"))); err == nil && n > 0 {
		level = min(n, 10)
	}
	id := r.attr(ns.Text, "list-id")
	var count *counters
	if id != "" {
		var missed bool
		if count, missed = r.lists.byID.get(id); missed {
			r.lost(capListIDs, 1)
		}
	}
	if count == nil {
		count = &counters{}
		if id != "" {
			r.lists.byID.set(id, count)
		}
	}
	l := &listCtx{style: r.set.List(r.sc, name), name: name, depth: level, count: count}
	it := &itemCtx{list: l, depth: level, start: -1}
	if n, err := num.Atoi(strings.TrimSpace(r.attr(ns.Text, "start-value"))); err == nil && n >= 0 {
		it.start = n
	}
	var given string
	var givenCut bool
	depth := s.Depth()
	for {
		k := r.next()
		if k == xmlscan.EOF || k == xmlscan.End && s.Depth() < depth {
			return
		}
		if k != xmlscan.Start {
			continue
		}
		switch {
		case s.Space() == ns.Text && string(s.Local()) == "number":
			v, _ := clean.String(s.AppendText(nil), clean.Prose)
			given, givenCut = clean.LabelCut(v)
		case s.Space() == ns.Text && (string(s.Local()) == "p" || string(s.Local()) == "h"):
			ps := r.paraStyle()
			it.useParagraph(r, &ps)
			if given != "" {
				it.marker(r, "")
				r.labelWritten(nil)
				it.label, it.cut = given, givenCut
			}
			r.paragraph(c, string(s.Local()) == "h", it, dst)
		default:
			r.blockAt(c, dst)
		}
	}
}

// outlineMarker counts a heading at level and returns its number, if the
// outline style numbers headings.
func (r *reader) outlineMarker(level int, para string) (string, bool) {
	ls := r.set.Outline()
	if ls == nil {
		return "", false
	}
	lv := ls.Level(level)
	if lv.Kind != 'n' {
		return "", false
	}
	r.outline.next(nil, level, lv.Start)
	if lv.Format == "" {
		return clean.LabelCut(lv.Prefix + lv.Suffix)
	}
	return clean.LabelCut(r.formatNumber(ls, &r.outline, level, lv, para))
}
