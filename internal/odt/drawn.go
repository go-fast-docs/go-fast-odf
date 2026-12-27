// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package odt

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"slices"

	"github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-core/metafile"
	"github.com/go-fast-docs/go-fast-core/picture"
	"github.com/go-fast-docs/go-fast-odf/internal/odpkg"
)

// look is what reading a picture gave besides its blocks (imageAt).
type look struct {
	given bool              // its image block is the first of them
	id    string            // the ID of the picture as it is stored
	drawn *metafile.Info    // of a drawing of Windows (WMF, EMF), what was read
	note  *gofastcore.Block // the text it draws, nil for none
}

// embedded is the file that an object of a frame holds: its number in
// Document.Children, 0 for none, and whether it can be expected to be read
// (Options.ReadsChild).
type embedded struct {
	number int
	reads  bool
}

// tell puts the note with the text that a drawing draws at index at of dst,
// with the display reasons of the frame it is in, and counts what could not
// be read of it. The text of an embedded file that is read is in the file,
// and is not given again from its picture, but for the label of an icon.
func (r *reader) tell(c ctxt, l look, of embedded, at int, dst *[]gofastcore.Block) {
	if of.reads && (l.drawn == nil || !l.drawn.Icon) || r.stopped {
		return
	}
	r.drawings.Add(l.id, l.drawn)
	if l.note != nil {
		whole(l.note, c.hidden)
		*dst = slices.Insert(*dst, at, *l.note) // charged by metafile.Texts (Read)
	}
}

// drawnNote places b, a block that shows the drawing of Windows with the
// given ID, and returns the note with the text that the drawing draws, nil
// where it draws none (metafile.Info.Place).
func (r *reader) drawnNote(drawn *metafile.Info, b *gofastcore.Block, id string, c picture.Cut, t picture.Turn) *gofastcore.Block {
	note, ok := drawn.Place(r.marks, b, id, c, t)
	if !ok {
		return nil
	}
	return &note
}

// drawn reads what a picture draws that is a drawing of Windows, once for
// each id. Its bytes tell that it is one: many have a name with no
// extension, or with that of another format. It is nil where the picture is
// none, or cannot be read. data is the picture, or nil for the one in the
// member id, of which only the head is read where it is no such drawing.
func (r *reader) drawn(id string, data []byte) *metafile.Info {
	info, err := r.files.Read(r.ctx, id, func() ([]byte, error) {
		if data != nil {
			return data, nil
		}
		rc, err := r.pkg.Open(id)
		if err != nil {
			return nil, limitOnly(err)
		}
		defer rc.Close()
		var buf bytes.Buffer
		if _, err := io.CopyN(&buf, rc, 64); err != nil && err != io.EOF {
			return nil, limitOnly(err)
		}
		if _, err := metafile.Read(r.ctx, buf.Bytes()); err == metafile.ErrFormat {
			return nil, nil
		}
		if _, err := io.Copy(&buf, rc); err != nil {
			return nil, err
		}
		return buf.Bytes(), nil
	})
	if err != nil {
		r.notRead(id, err)
	}
	return info
}

// limitOnly returns err where a limit gave it, and nil for any other: a
// picture that cannot be opened is not known to be a drawing, and nothing is
// said of it where its data is not asked for.
func limitOnly(err error) error {
	if errors.Is(err, odpkg.ErrBudget) || errors.Is(err, odpkg.ErrWork) {
		return err
	}
	return nil
}

// notRead says that the picture in the member name could not be read, for
// err.
func (r *reader) notRead(name string, err error) {
	switch {
	case errors.Is(err, odpkg.ErrBudget):
		r.lost(capPictures, 1)
	case errors.Is(err, odpkg.ErrWork):
		r.lost(capPictureKeys, 1)
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		// The reading stops with the context's error.
	default:
		r.unreadPicture(name, err)
	}
}

// inlineID identifies a picture held in a flat file by its content, so that
// equal pictures have equal IDs.
func inlineID(data []byte) string {
	sum := sha256.Sum256(data)
	return "inline-" + hex.EncodeToString(sum[:8])
}

// pictureText reports whether b is the text drawn in a picture.
func pictureText(b *gofastcore.Block) bool {
	return b.Kind == gofastcore.KindNote && b.Attrs[gofastcore.AttrNoteType] == gofastcore.NotePictureText
}
