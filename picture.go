// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastemail

import (
	"bytes"
	"crypto/sha256"
	"image"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"iter"
	"net/url"
	"strings"

	"github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-core/picture"
)

// storedPicture returns what the header of a PNG, JPEG or GIF image says,
// for picture.Marks.Place (one that begins as a JPEG or PNG does is read as
// one, whatever its media type, as browsers read it): its format, "" and no size
// where it cannot be read, its size in pixels, and the position that the
// EXIF data of a JPEG or PNG asks for, in which browsers show it. data is
// all of the picture, which a message has decoded in any case: so this has
// no limit on how far in that stands, as go-fast-html has, which reads the
// beginning alone where the data is not asked for.
func storedPicture(mediatype string, data []byte) (format string, width, height int, turn picture.Turn) {
	var decode func(io.Reader) (image.Config, error)
	switch {
	case bytes.HasPrefix(data, []byte{0xFF, 0xD8}):
		mediatype = "image/jpeg"
	case bytes.HasPrefix(data, []byte("\x89PNG\r\n\x1a\n")):
		mediatype = "image/png"
	}
	switch mediatype {
	case "image/png":
		format, decode = "png", png.DecodeConfig
	case "image/gif":
		format, decode = "gif", gif.DecodeConfig
	case "image/jpeg", "image/jpg", "image/pjpeg":
		format, decode = "jpeg", jpeg.DecodeConfig
	default:
		return "", 0, 0, 0
	}
	turn, _ = picture.Orientation(data)
	c, err := decode(bytes.NewReader(data))
	if err != nil || c.Width < 0 || c.Height < 0 {
		return "", 0, 0, turn
	}
	return picture.Format(format, c), c.Width, c.Height, turn
}

// cidPicture is the picture that has the ID made of a Content-ID: the hash
// of its bytes, and the number of the last message that has it.
type cidPicture struct {
	sum [sha256.Size]byte
	in  int
}

// attachedPicture is a picture whose ID is not ref, the address by which an
// HTML body of its message refers to it: it is shown otherwise than it is
// stored, or the picture of an earlier message of the mailbox has that ID.
// stored is its ID as it is stored.
type attachedPicture struct {
	ref, stored string
	img         *gofastcore.Image
}

// mailPictures are the pictures that one message has in reader.shown, and
// its embedded documents in the children of the document: each from the
// first up to the last, which is not one of them.
type mailPictures struct {
	shown, shownEnd int
	child, childEnd int
}

// mail notes the pictures of a message that has been read. Before it there
// were shown of reader.shown, and child children.
func (r *reader) mail(shown, child int) {
	if len(r.shown) > shown {
		r.mails = append(r.mails, mailPictures{shown, len(r.shown), child, len(r.doc.Children)})
	}
}

// pictures gives the pictures of the document their data as it shows them,
// each once, at the first block that shows it, and has the HTML bodies name
// them by the IDs they have.
func (r *reader) pictures() error {
	if r.opts.Images == gofastcore.ImagesData {
		d := picture.NewDelivery(r.ctx, r.opts.Workers)
		defer d.Close()
		for i := range r.doc.Parts {
			d.Part(&r.doc.Parts[i], &r.marks, nil)
		}
		d.End()
		if err := r.ctx.Err(); err != nil {
			return err
		}
	}
	if len(r.shown) == 0 {
		return nil
	}
	// An address is looked up in the message itself, then in the document:
	// a message of a mailbox can name a picture that an earlier one has.
	all := imageIDs{}
	for _, p := range r.shown {
		if p.stored == p.ref {
			all.add(p.ref, p.img.ID) // as it is stored, where it could not be made
		}
	}
	if len(r.mails) == 0 {
		r.mail(0, 0) // a single message
	}
	children, next := r.doc.Children, 0
	for _, m := range r.mails {
		own := imageIDs{}
		for _, p := range r.shown[m.shown:m.shownEnd] {
			own.add(p.ref, p.img.ID)
		}
		refer(children[next:m.child], []imageIDs{all})
		refer(children[m.child:m.childEnd], []imageIDs{own, all})
		next = m.childEnd
	}
	refer(children[next:], []imageIDs{all})
	return nil
}

// imageIDs are the IDs of the pictures of a message, by the addresses that
// its HTML has for them.
type imageIDs map[string]string

// add keeps the first picture of an address.
func (ids imageIDs) add(ref, id string) {
	if _, ok := ids[ref]; !ok {
		ids[ref] = id
	}
}

// refer gives the pictures that the HTML bodies among children show the IDs
// they have in the message, or the one it is embedded in: in holds those of
// each, the innermost first. One in the RTF body of an Outlook message is a
// document in that. The HTML of an embedded message can show the pictures
// of the message around it. A document of another kind has pictures of its
// own.
func refer(children []*gofastcore.Document, in []imageIDs) {
	if len(in) > maxDepthIDs {
		return
	}
	for _, d := range children {
		if d == nil {
			continue
		}
		switch d.Source.Format {
		case "eml", "msg", "mbox", "tnef":
			if len(d.Children) == 0 {
				continue
			}
			// Its HTML names these already as they are.
			own := imageIDs{}
			for img := range partImages(d) {
				own.add(img.ID, img.ID)
			}
			refer(d.Children, append([]imageIDs{own}, in...))
		case "html", "xhtml", "rtf":
			for img := range partImages(d) {
				if img.Data == nil && img.ID != "" {
					img.ID = lookUp(img.ID, in)
				}
			}
			refer(d.Children, in)
		}
	}
}

// maxDepthIDs bounds how far embedded messages are followed: the deepest
// that an extraction goes by default, and more.
const maxDepthIDs = 64

// partImages goes through the images of the parts of a document.
func partImages(d *gofastcore.Document) iter.Seq[*gofastcore.Image] {
	return func(yield func(*gofastcore.Image) bool) {
		for i := range d.Parts {
			for j := range d.Parts[i].Blocks {
				if img := d.Parts[i].Blocks[j].Image; img != nil && !yield(img) {
					return
				}
			}
		}
	}
}

// lookUp returns the ID of the picture that an HTML body refers to by ref,
// which is ref for one that no message has.
func lookUp(ref string, in []imageIDs) string {
	name := ref
	if len(ref) >= 4 && strings.EqualFold(ref[:4], "cid:") {
		name = "cid:" + ref[4:]
	}
	plain, err := url.PathUnescape(name)
	for _, ids := range in {
		if id, ok := ids[name]; ok {
			return id
		}
		// The address may have percent escapes (RFC 2392).
		if id, ok := ids[plain]; ok && err == nil {
			return id
		}
	}
	return ref
}
