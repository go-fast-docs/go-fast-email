// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastemail_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"io"
	"os"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-email"
	"github.com/go-fast-docs/go-fast-email/internal/msgtest"
)

// corners writes a JPEG of w by h with red, green, blue and yellow in its
// corners, left to right and then down, whose EXIF data states the
// orientation v, none for 0.
func corners(t testing.TB, w, h, v int) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := jpeg.Encode(&b, drawn(w, h), nil); err != nil {
		t.Fatal(err)
	}
	var exif []byte
	if v > 0 {
		exif = []byte("\xFF\xE1\x00\x22Exif\x00\x00" + exifData(v))
	}
	return bytes.Join([][]byte{b.Bytes()[:2], exif, b.Bytes()[2:]}, nil)
}

// exifData is EXIF data that states the orientation v.
func exifData(v int) string {
	return "MM\x00*\x00\x00\x00\x08\x00\x01\x01\x12\x00\x03\x00\x00\x00\x01\x00" + string(rune(v)) + "\x00\x00\x00\x00\x00\x00"
}

// cornersPNG is corners for a PNG.
func cornersPNG(t testing.TB, w, h, v int) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, drawn(w, h)); err != nil {
		t.Fatal(err)
	}
	chunk := func(kind, p string) []byte {
		c := append(binary.BigEndian.AppendUint32(nil, uint32(len(p))), kind+p...)
		return binary.BigEndian.AppendUint32(c, crc32.ChecksumIEEE(c[4:]))
	}
	var before []byte
	if v > 0 {
		before = chunk("eXIf", exifData(v))
	}
	const at = 8 + 25 // the signature and the first chunk
	return bytes.Join([][]byte{b.Bytes()[:at], before, b.Bytes()[at:]}, nil)
}

func drawn(w, h int) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			i := 0
			if 2*x >= w {
				i = 1
			}
			if 2*y >= h {
				i += 2
			}
			img.SetRGBA(x, y, []color.RGBA{{220, 30, 30, 255}, {30, 200, 30, 255}, {30, 30, 220, 255}, {230, 230, 40, 255}}[i])
		}
	}
	return img
}

// cornersOf returns the colours in the corners of a picture, as letters,
// and its size.
func cornersOf(t testing.TB, data []byte) string {
	t.Helper()
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	s := ""
	for _, p := range []image.Point{{2, 2}, {w - 3, 2}, {2, h - 3}, {w - 3, h - 3}} {
		r, g, b, _ := img.At(p.X, p.Y).RGBA()
		s += string("?brmgcyw"[r>>15<<1|g>>15<<2|b>>15])
	}
	return fmt.Sprintf("%s %dx%d", s, w, h)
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

func wrapped(data []byte) string {
	s := base64.StdEncoding.EncodeToString(data)
	for i := 76; i < len(s); i += 77 {
		s = s[:i] + "\n" + s[i:]
	}
	return s
}

// withPicture is a message of each kind that shows a picture, twice but for
// one. id is that of the picture as it is stored, "" for a hash.
var withPicture = []struct {
	name, id string
	times    int
	file     func(data []byte) string
}{
	{"a message", "cid:p@x", 2, func(data []byte) string {
		part := "--r\nContent-Type: image/jpeg\nContent-ID: <p@x>\nContent-Transfer-Encoding: base64\n\n" + wrapped(data) + "\n"
		return "From: a@example.com\nContent-Type: multipart/related; boundary=r\n\n--r\nContent-Type: text/html\n\n<img src=\"cid:p@x\">\n" + part + part + "--r--\n"
	}},
	{"a picture with no Content-ID, called a PNG", "", 1, func(data []byte) string {
		return "From: a@example.com\nContent-Type: image/png\nContent-Transfer-Encoding: base64\n\n" + wrapped(data) + "\n"
	}},
	{"a mailbox", "cid:p@x", 2, func(data []byte) string {
		m := "From x\nSubject: s\nContent-Type: image/jpeg\nContent-ID: <p@x>\nContent-Transfer-Encoding: base64\n\n" + wrapped(data) + "\n\n"
		return m + m
	}},
	{"an Outlook message", "cid:p@x", 2, func(data []byte) string {
		a := msgtest.Attachment{Props: []msgtest.Prop{{ID: 0x3705, Value: int32(1)}, {ID: 0x3707, Value: "p.jpg"}, {ID: 0x370E, Value: "image/jpeg"},
			{ID: 0x3712, Value: "p@x"}, {ID: 0x7FFE, Value: true}, {ID: 0x3701, Value: data}}}
		return string(msgtest.Build(msgtest.Msg{Props: []msgtest.Prop{{ID: 0x0037, Value: "Subject"}, {ID: 0x1000, Value: "Body."}}, Attachments: []msgtest.Attachment{a, a}}))
	}},
	{"a contact", "", 2, func(data []byte) string {
		s := base64.StdEncoding.EncodeToString(data)
		return "BEGIN:VCARD\nVERSION:3.0\nFN:A\nPHOTO;ENCODING=b;TYPE=JPEG:" + s + "\nLOGO;ENCODING=b;TYPE=JPEG:" + s + "\nEND:VCARD\n"
	}},
}

// checkPictures checks the pictures of one message of each kind that holds
// data: each has the ID of the picture as it is stored and suffix after it,
// the size w by h, and data the first time, which check looks at. Without
// data they are the same.
func checkPictures(t *testing.T, data []byte, suffix string, w, h int, check func(name string, got []byte)) {
	t.Helper()
	for _, c := range withPicture {
		file := c.file(data)
		doc := extract(t, file, &gofastcore.Options{Images: gofastcore.ImagesData})
		with, without := images(doc), images(extract(t, file, nil))
		if len(with) != c.times || len(without) != c.times {
			t.Fatalf("%s: %d and %d images, want %d", c.name, len(with), len(without), c.times)
		}
		for i, img := range with {
			id := c.id + suffix
			if c.id == "" {
				if id = img.ID; !strings.HasPrefix(id, "sha256-") || strings.TrimSuffix(id, suffix) != id[:7+24] {
					t.Errorf("%s: %s, want a hash and %q", c.name, id, suffix)
				}
			}
			if m := without[i]; img.ID != id || img.Width != w || img.Height != h || m.ID != id || m.Width != w || m.Height != h || m.Data != nil {
				t.Errorf("%s: %s %dx%d, without data %s %dx%d; want %s %dx%d", c.name, img.ID, img.Width, img.Height, m.ID, m.Width, m.Height, id, w, h)
			}
			if i > 0 {
				if img.Data != nil {
					t.Errorf("%s: its data again", c.name)
				}
				continue
			}
			check(c.name, img.Data)
		}
		if hasWarning(doc, gofastcore.WarnImageAsStored) {
			t.Errorf("%s: %v", c.name, partWarnings(doc))
		}
	}
}

// TestPictureAsShown: a JPEG or PNG attached to a message is given as a browser
// shows it, turned by the orientation that its EXIF data states, in each
// kind of message. One that is upright is the file's own bytes.
func TestPictureAsShown(t *testing.T) {
	for v, want := range []struct{ suffix, corners string }{
		{"", ""}, {"", ""}, {"-m", "gryb 64x32"}, {"-r180", "ybgr 64x32"}, {"-m180", "byrg 64x32"},
		{"-m270", "rbgy 32x64"}, {"-r90", "bryg 32x64"}, {"-m90", "ygbr 32x64"}, {"-r270", "gyrb 32x64"},
	} {
		w, h := 64, 32
		if v > 4 {
			w, h = h, w
		}
		for _, data := range [][]byte{corners(t, 64, 32, v), cornersPNG(t, 64, 32, v)} {
			checkPictures(t, data, want.suffix, w, h, func(name string, got []byte) {
				if want.suffix == "" {
					if !bytes.Equal(got, data) {
						t.Errorf("%d, %s: other bytes than those of the file", v, name)
					}
				} else if shown := cornersOf(t, got); shown != want.corners || bytes.Contains(got, []byte("Exif")) || bytes.Contains(got, []byte("eXIf")) {
					t.Errorf("%d, %s: %s, want %s", v, name, shown, want.corners)
				}
			})
		}
	}
}

// TestPictureInks: a JPEG of four inks is given as an RGB JPEG, with the ID
// it has as it is stored.
func TestPictureInks(t *testing.T) {
	data, err := os.ReadFile("testdata/cmyk.jpg")
	if err != nil {
		t.Fatal(err)
	}
	checkPictures(t, data, "", 23, 17, func(name string, got []byte) {
		cfg, format, err := image.DecodeConfig(bytes.NewReader(got))
		if err != nil || format != "jpeg" || cfg.ColorModel != color.YCbCrModel || cfg.Width != 23 || cfg.Height != 17 {
			t.Errorf("%s: a %s of %d by %d, %v", name, format, cfg.Width, cfg.Height, err)
		}
	})
}

// TestPictureInBody: the picture that an HTML body shows has the ID of the
// one attached to the message, as that is given: turned, or as it is stored
// where it could not be turned. A picture of the body that is no attached
// one keeps its ID, and so do those of a message attached to this one.
func TestPictureInBody(t *testing.T) {
	const body = `<img src="cid:p%201@x" width=5>`
	child := func(ctx context.Context, name, mime string, r io.ReaderAt, size int64, opts *gofastcore.Options) (*gofastcore.Document, error) {
		if strings.HasPrefix(mime, "message/") {
			return gofastemail.Extract(ctx, r, size, opts)
		}
		// What go-fast-html and go-fast-rtf give: for RTF, the HTML in it
		// is a document in that.
		html := gofastcore.New("html")
		html.Source.Format = "html"
		p := gofastcore.Part{Kind: gofastcore.PartBody, Number: 1}
		for _, id := range []string{"cid:p%201@x", "CID:p 1@x", "cid:other@x", "p 1@x"} {
			p.Blocks = append(p.Blocks, gofastcore.Block{Kind: gofastcore.KindImage, Image: &gofastcore.Image{ID: id, Width: 5}})
		}
		html.Parts = append(html.Parts, p)
		if mime == "application/rtf" {
			rtf := gofastcore.New("rtf")
			rtf.Source.Format = "rtf"
			rtf.Parts = append(rtf.Parts, gofastcore.Part{Kind: gofastcore.PartBody, Number: 1, Blocks: []gofastcore.Block{}})
			rtf.Children = append(rtf.Children, html)
			return rtf, nil
		}
		return html, nil
	}
	good := corners(t, 64, 32, 6)
	for _, data := range [][]byte{good, good[:bytes.Index(good, []byte{0xFF, 0xDA})+20]} {
		want := "cid:p 1@x-r90"
		if len(data) < len(good) {
			want = "cid:p 1@x"
		}
		inner := "Subject: i\nContent-Type: image/jpeg\nContent-ID: <p 1@x>\nContent-Transfer-Encoding: base64\n\n" + wrapped(corners(t, 64, 32, 3)) + "\n"
		eml := "From: a@example.com\nContent-Type: multipart/related; boundary=r\n\n--r\nContent-Type: text/html\n\n" + body + "\n" +
			"--r\nContent-Type: image/jpeg\nContent-ID: <p 1@x>\nContent-Transfer-Encoding: base64\n\n" + wrapped(data) + "\n" +
			"--r\nContent-Type: message/rfc822\n\n" + inner + "--r--\n"
		msg := msgtest.Build(msgtest.Msg{Props: []msgtest.Prop{{ID: 0x0037, Value: "Subject"}, {ID: 0x1009, Value: rtfLiteral("{\\rtf1 " + body + "}")}},
			Attachments: []msgtest.Attachment{{Props: []msgtest.Prop{{ID: 0x3705, Value: int32(1)}, {ID: 0x3707, Value: "p.jpg"}, {ID: 0x370E, Value: "image/jpeg"},
				{ID: 0x3712, Value: "p 1@x"}, {ID: 0x7FFE, Value: true}, {ID: 0x3701, Value: data}}}}})
		for name, file := range map[string]string{"eml": eml, "msg": string(msg)} {
			doc := extract(t, file, &gofastcore.Options{Images: gofastcore.ImagesData, Child: child})
			own := images(doc)
			if len(own) != 1 || own[0].ID != want || own[0].Data == nil {
				t.Fatalf("%s: %+v, want %s", name, own, want)
			}
			html := doc.Children[0]
			if name == "msg" {
				html = html.Children[0]
			}
			var got []string
			for _, img := range images(html) {
				if got = append(got, img.ID); img.Width != 5 {
					t.Errorf("%s: the size the page gives is now %d", name, img.Width)
				}
			}
			wantIDs := []string{want, want, "cid:other@x", "p 1@x"}
			if want == "cid:p 1@x" {
				wantIDs[0], wantIDs[1] = "cid:p 1@x", "cid:p 1@x"
			}
			equal(t, name, got, wantIDs)
			if name == "eml" {
				if in := images(doc.Children[len(doc.Children)-1]); len(in) != 1 || in[0].ID != "cid:p 1@x-r180" {
					t.Errorf("the message attached: %+v", in)
				}
			}
		}
	}
}

// shownIn reads the files with an HTML reader that gives the pictures their
// addresses as IDs, as go-fast-html does.
func shownIn(ctx context.Context, name, mime string, r io.ReaderAt, size int64, opts *gofastcore.Options) (*gofastcore.Document, error) {
	if strings.HasPrefix(mime, "message/") || mime == "application/mbox" {
		return gofastemail.Extract(ctx, r, size, opts)
	}
	b, _ := io.ReadAll(io.NewSectionReader(r, 0, size))
	html := gofastcore.New("html")
	html.Source.Format = "html"
	p := gofastcore.Part{Kind: gofastcore.PartBody, Number: 1, Blocks: []gofastcore.Block{}}
	for _, s := range strings.Split(string(b), `src="`)[1:] {
		id, _, _ := strings.Cut(s, `"`)
		p.Blocks = append(p.Blocks, gofastcore.Block{Kind: gofastcore.KindImage, Image: &gofastcore.Image{ID: id}})
	}
	html.Parts = append(html.Parts, p)
	return html, nil
}

// bodyIDs returns the IDs of the pictures that the HTML bodies of a document
// show, its embedded messages' included, in order.
func bodyIDs(doc *gofastcore.Document) (ids []string) {
	for _, c := range doc.Children {
		if c.Source.Format == "html" {
			for _, img := range images(c) {
				ids = append(ids, img.ID)
			}
		}
		ids = append(ids, bodyIDs(c)...)
	}
	return ids
}

// related is a message with an HTML body that shows src, and more parts.
func related(boundary, src string, parts ...string) string {
	s := "From: a@example.com\nSubject: s\nContent-Type: multipart/related; boundary=" + boundary + "\n\n--" + boundary + "\nContent-Type: text/html\n\n"
	s += `<img src="` + src + `">` + "\n"
	for _, p := range parts {
		s += "--" + boundary + "\n" + p + "\n"
	}
	return s + "--" + boundary + "--\n"
}

func attached(cid string, data []byte) string {
	return "Content-Type: image/jpeg\nContent-ID: <" + cid + ">\nContent-Transfer-Encoding: base64\n\n" + wrapped(data)
}

// TestPictureInEmbeddedMail: the HTML of an embedded message that shows a
// picture of the message around it names it by the ID it has there, unless
// the embedded one attaches a picture of that address itself.
func TestPictureInEmbeddedMail(t *testing.T) {
	const mail = "Content-Type: message/rfc822\n\n"
	turned, other, plain := corners(t, 64, 32, 6), corners(t, 64, 32, 3), corners(t, 64, 32, 0)
	for name, c := range map[string]struct {
		file string
		want []string
	}{
		"the outer one's":        {related("o", "cid:p@x", attached("p@x", turned), mail+related("i", "cid:p%40x")), []string{"cid:p@x-r90", "cid:p@x-r90"}},
		"two deep":               {related("o", "cid:p@x", attached("p@x", turned), mail+related("i", "cid:q@x", mail+related("j", "cid:p@x"))), []string{"cid:p@x-r90", "cid:q@x", "cid:p@x-r90"}},
		"its own, turned":        {related("o", "cid:p@x", attached("p@x", turned), mail+related("i", "cid:p@x", attached("p@x", other))), []string{"cid:p@x-r90", "cid:p@x-r180"}},
		"its own, as stored":     {related("o", "cid:p@x", attached("p@x", turned), mail+related("i", "cid:p%40x", attached("p@x", plain))), []string{"cid:p@x-r90", "cid:p@x"}},
		"that of the middle one": {related("o", "cid:p@x", attached("p@x", turned), mail+related("i", "cid:p@x", attached("p@x", plain), mail+related("j", "cid:p@x"))), []string{"cid:p@x-r90", "cid:p@x", "cid:p@x"}},
		"a name like a turned one's": {related("o", "cid:p@x-r90", attached("p@x-r90", plain), mail+related("i", "cid:p@x", attached("p@x", turned))),
			[]string{"cid:p@x-r90-r0", "cid:p@x-r90"}},
	} {
		for _, mode := range []gofastcore.ImageMode{gofastcore.ImagesMeta, gofastcore.ImagesData} {
			equal(t, name, bodyIDs(extract(t, c.file, &gofastcore.Options{Images: mode, Child: shownIn})), c.want)
		}
	}
}

// TestPictureOfItsOwnMail: where messages of a mailbox give one Content-ID
// to different pictures, the HTML of each shows its own. A message that
// attaches none of that address shows the one that an earlier message has.
func TestPictureOfItsOwnMail(t *testing.T) {
	turned, other, plain := corners(t, 64, 32, 6), corners(t, 64, 32, 3), corners(t, 64, 32, 0)
	grey := corners(t, 32, 64, 0)
	mbox := func(mails ...string) string {
		s := ""
		for _, m := range mails {
			s += "From a@b Mon Jan  1 00:00:00 2024\n" + m + "\n"
		}
		return s
	}
	for name, file := range map[string]string{
		"all turned":   mbox(related("o", "cid:p@x", attached("p@x", turned)), related("o", "cid:p%40x", attached("p@x", other)), related("o", "cid:p@x", attached("p@x", turned))),
		"one turned":   mbox(related("o", "cid:p@x", attached("p@x", plain)), related("o", "cid:p@x", attached("p@x", turned)), related("o", "cid:p@x", attached("p@x", plain))),
		"none turned":  mbox(related("o", "cid:p@x", attached("p@x", plain)), related("o", "cid:p@x", attached("p@x", grey))),
		"two of one":   mbox(related("o", "cid:p@x", attached("p@x", plain)), related("o", "cid:p@x", attached("p@x", grey), attached("p@x", turned)), related("o", "cid:p@x", attached("p@x", plain), attached("p@x", grey))),
		"from earlier": mbox(related("o", "cid:p@x", attached("p@x", turned)), related("o", "cid:q@x", attached("q@x", other)), related("o", "cid:p@x")),
	} {
		for _, mode := range []gofastcore.ImageMode{gofastcore.ImagesMeta, gofastcore.ImagesData} {
			doc := extract(t, file, &gofastcore.Options{Images: mode, Child: shownIn})
			var want []string
			for _, p := range doc.Parts {
				own := images(&gofastcore.Document{Parts: []gofastcore.Part{p}})
				if len(own) == 0 { // the last of "from earlier"
					own = images(doc)
				}
				want = append(want, own[0].ID)
			}
			equal(t, name, bodyIDs(doc), want)
		}
	}
	// The mailbox attached to a message, and a message in one of it.
	inner := mbox(related("o", "cid:p@x", attached("p@x", plain)), related("o", "cid:p@x", attached("p@x", turned), "Content-Type: message/rfc822\n\n"+related("i", "cid:p@x")))
	ids := bodyIDs(extract(t, inner, &gofastcore.Options{Child: shownIn}))
	if len(ids) != 3 || ids[0] != "cid:p@x" || !strings.HasSuffix(ids[1], "-r90") || ids[2] != ids[1] {
		t.Errorf("%q", ids)
	}
}

// TestPictureAsStored: a picture that cannot be made as it is shown is
// given as the message holds it, with the ID and the size of that, and the
// part says so.
func TestPictureAsStored(t *testing.T) {
	data := corners(t, 64, 32, 6)
	scan := bytes.Index(data, []byte{0xFF, 0xDA})
	for _, c := range []struct {
		name   string
		data   []byte
		w, h   int
		why    string
		limit  int64
		limits bool
	}{
		{"cut short", data[:scan+20], 64, 32, "the data of 2 images is not as the document shows them; of the first: the document turns or mirrors it, and it is not decoded: ", 0, false},
		{"no header", data[:60], 0, 0, "the document turns or mirrors it, and its format is not decoded here: image/jpeg", 0, false},
		{"no room", corners(t, 160, 80, 6), 160, 80, "and it is not decoded: decoding it would take more than the limits allow", 40000 / gofastcore.PictureWork, true},
	} {
		doc := extract(t, withPicture[0].file(c.data), &gofastcore.Options{Images: gofastcore.ImagesData, Limits: gofastcore.Limits{MaxDecodedBytes: c.limit}})
		got := images(doc)
		if len(got) == 0 || !bytes.Equal(got[0].Data, c.data) {
			t.Fatalf("%s: %d images", c.name, len(got))
		}
		for _, img := range got {
			if img.ID != "cid:p@x" || img.Width != c.w || img.Height != c.h {
				t.Errorf("%s: %s %dx%d", c.name, img.ID, img.Width, img.Height)
			}
		}
		said := ""
		for _, w := range doc.Parts[0].Warnings {
			if w.Code == gofastcore.WarnImageAsStored {
				said = w.Message
			}
		}
		if !strings.Contains(said, c.why) || hasWarning(doc, gofastcore.WarnLimitExceeded) != c.limits {
			t.Errorf("%s: %v", c.name, doc.Parts[0].Warnings)
		}
	}
}

// TestPictureNames: a picture whose Content-ID ends as the ID of a turned
// one does is another picture.
func TestPictureNames(t *testing.T) {
	part := func(id string, data []byte) string {
		return "--r\nContent-Type: image/jpeg\nContent-ID: <" + id + ">\nContent-Transfer-Encoding: base64\n\n" + wrapped(data) + "\n"
	}
	other := corners(t, 40, 40, 0)
	src := "From: a@example.com\nContent-Type: multipart/mixed; boundary=r\n\n" + part("p", corners(t, 64, 32, 6)) + part("p-r90", other) + "--r--\n"
	for _, mode := range []gofastcore.ImageMode{gofastcore.ImagesMeta, gofastcore.ImagesData} {
		got := images(extract(t, src, &gofastcore.Options{Images: mode}))
		if len(got) != 2 || got[0].ID != "cid:p-r90" || got[1].ID != "cid:p-r90-r0" || mode == gofastcore.ImagesData && !bytes.Equal(got[1].Data, other) {
			t.Errorf("%+v", got)
		}
	}
}

// TestPictureAnyWorkers: many pictures are the same, each with its data in
// the same block, and so are the warnings, for any number of workers and
// under any limit.
func TestPictureAnyWorkers(t *testing.T) {
	var body strings.Builder
	for i := range 20 {
		data := corners(t, 40+i%5, 30, 1+i%8)
		if i%5 == 4 {
			data = data[:len(data)-200]
		}
		fmt.Fprintf(&body, "--r\nContent-Type: image/jpeg\nContent-Transfer-Encoding: base64\n\n%s\n", wrapped(data))
	}
	file := "From: a@example.com\nContent-Type: multipart/mixed; boundary=r\n\n" + body.String() + "--r--\n"
	for _, limit := range []int64{0, 60_000, 30_000, 12_000} {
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

// TestPictureInLastPart: a picture of the last message, which is still
// being made when all is read, is there as the document shows it.
func TestPictureInLastPart(t *testing.T) {
	file := "From x\nSubject: s\n\na\n\nFrom y\nSubject: s\nContent-Type: image/jpeg\nContent-Transfer-Encoding: base64\n\n" + wrapped(corners(t, 1200, 900, 8)) + "\n"
	for _, workers := range []int{1, 4} {
		got := images(extract(t, file, &gofastcore.Options{Images: gofastcore.ImagesData, Workers: workers}))
		if len(got) != 1 || got[0].Data == nil {
			t.Fatalf("%d workers: %d images", workers, len(got))
		}
		if shown := cornersOf(t, got[0].Data); shown != "gyrb 900x1200" {
			t.Errorf("%d workers: %s", workers, shown)
		}
	}
}

// TestPictureAsShownCancelled: the end of the context while a picture is
// turned ends the reading.
func TestPictureAsShownCancelled(t *testing.T) {
	src := withPicture[0].file(corners(t, 800, 600, 6))
	opts := &gofastcore.Options{Images: gofastcore.ImagesData, Workers: 1}
	ctx := &countedContext{Context: t.Context(), after: 1 << 30}
	if _, err := gofastemail.Extract(ctx, strings.NewReader(src), int64(len(src)), opts); err != nil {
		t.Fatal(err)
	}
	// The last looks are those of the writing of the picture.
	for _, left := range []int64{3, 10} {
		ended := &countedContext{Context: t.Context(), after: ctx.n.Load() - left}
		if _, err := gofastemail.Extract(ended, strings.NewReader(src), int64(len(src)), opts); !errors.Is(err, context.Canceled) {
			t.Errorf("ended %d looks before the end: %v", left, err)
		}
	}
}

// countedContext ends after a number of looks at it (Err).
type countedContext struct {
	context.Context
	n     atomic.Int64
	after int64
}

func (c *countedContext) Err() error {
	if c.n.Add(1) > c.after {
		return context.Canceled
	}
	return nil
}
