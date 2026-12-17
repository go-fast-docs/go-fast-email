package gofastemail

import (
	"bytes"
	"image"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"net/url"
	"strings"

	"github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-core/picture"
)

// storedPicture returns what the header of a PNG, JPEG or GIF image says,
// for picture.Marks.Place (one that begins as a JPEG or PNG does is read as
// one, whatever its media type, as browsers read it): its format, "" and no size
// where it cannot be read, its size in pixels, and the position that the
// EXIF data of a JPEG or PNG asks for, in which browsers show it.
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

// attachedPicture is a picture that has the ID ref where it is given as it
// is stored, the address by which an HTML body refers to it, and another
// one as it is shown.
type attachedPicture struct {
	ref string
	img *gofastcore.Image
}

// pictures gives the pictures of the document their data as it shows them,
// each once, at the first block that shows it.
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
	ids := map[string]string{}
	for _, p := range r.shown {
		ids[p.ref] = p.img.ID // as it is stored, where it could not be made
	}
	refer(r.doc.Children, ids, 0)
	return nil
}

// refer gives the pictures of the message that its HTML bodies show the IDs
// they have in the message: ids, by the address that a body refers to them
// by. One in the RTF body of an Outlook message is a document in that. A
// document of another kind has pictures of its own.
func refer(children []*gofastcore.Document, ids map[string]string, depth int) {
	for _, d := range children {
		if d == nil || depth > 2 {
			continue
		}
		switch d.Source.Format {
		default:
			continue
		case "html", "xhtml", "rtf":
		}
		for i := range d.Parts {
			for j := range d.Parts[i].Blocks {
				img := d.Parts[i].Blocks[j].Image
				if img == nil || img.Data != nil || len(img.ID) < 4 || !strings.EqualFold(img.ID[:4], "cid:") {
					continue
				}
				ref := "cid:" + img.ID[4:]
				id, ok := ids[ref]
				if u, err := url.PathUnescape(ref); !ok && err == nil {
					// The address may have percent escapes (RFC 2392).
					id, ok = ids[u]
				}
				if ok {
					img.ID = id
				}
			}
		}
		refer(d.Children, ids, depth+1)
	}
}
