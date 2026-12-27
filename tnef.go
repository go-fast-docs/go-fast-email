// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastemail

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"strings"

	"github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-core/rfc822"
	"github.com/go-fast-docs/go-fast-email/internal/tnef"
)

// isTNEF reports whether a part's media type is that of a TNEF stream
// (winmail.dat).
func isTNEF(mediatype string) bool {
	return mediatype == "application/ms-tnef" || mediatype == "application/vnd.ms-tnef"
}

// tnefChild hands a TNEF stream (winmail.dat) to ExtractChild, to be read
// by this library: Outlook puts the message's RTF body and its
// attachments there, and no other extractor reads it. It goes through
// ExtractChild so that the depth limit and the budgets apply.
func (r *reader) tnefChild(m *message, name, declared string, data []byte, listed, owned bool) {
	if data == nil || m.cut || len(data) < 4 || binary.LittleEndian.Uint32(data) != tnef.Signature {
		r.child(m, name, declared, data, listed, owned)
		return
	}
	const mime = "application/ms-tnef"
	parent := r.opts.Child
	o := *r.opts
	o.Child = func(ctx context.Context, _, _ string, _ io.ReaderAt, _ int64, co *gofastcore.Options) (*gofastcore.Document, error) {
		co.Child = parent
		return r.e.tnefDocument(ctx, data, co, owned)
	}
	d := o.ExtractChild(r.ctx, name, mime, bytes.NewReader(data), int64(len(data)))
	r.placeChild(m, d)
	m.children = append(m.children, len(r.doc.Children))
	r.doc.Children = append(r.doc.Children, d)
	if listed {
		label := name
		if label == "" {
			label = "(" + mime + ")"
		}
		m.attached = append(m.attached, gofastcore.ExpandLigatures(label))
	}
}

// tnefDocument reads a TNEF stream into a document of one part, of kind
// message: the subject as heading, the plain body as blocks, the HTML and
// RTF bodies and the attachments as embedded documents.
func (e *Extractor) tnefDocument(ctx context.Context, data []byte, opts *gofastcore.Options, owned bool) (*gofastcore.Document, error) {
	t, err := tnef.Parse(data)
	if err != nil {
		return nil, fmt.Errorf("gofastemail: %v: %w", err, gofastcore.ErrMalformed)
	}
	ctx, text := gofastcore.WithTextBudgetFor(ctx, opts.Limits, int64(len(data)))
	defer text.Close()
	ctx, dec := gofastcore.WithDecodeBudget(ctx, opts.Limits, DefaultMaxDecodedBytes)
	defer dec.Close()
	r := &reader{e: e, ctx: ctx, opts: opts, text: text, dec: dec, owned: owned}
	r.doc = gofastcore.New("tnef")
	r.doc.Source = gofastcore.Source{Format: "tnef", Name: opts.Name, MIME: "application/ms-tnef", Size: int64(len(data))}

	m := &message{inline: true, def: r.e.Charset}
	m.part.Kind, m.part.Number = gofastcore.PartMessage, 1
	if t.Damaged {
		m.warn(gofastcore.SeverityWarning, gofastcore.WarnInputRepaired, "the TNEF stream is damaged (cut short, a checksum that does not match, or properties that cannot be read); it is read as far as it goes")
	}
	if t.More {
		m.warn(gofastcore.SeverityError, gofastcore.WarnLimitExceeded, fmt.Sprintf("the TNEF stream has more than %d attachments or properties in a list; the rest are not read", tnef.MaxItems))
	}
	p := tnefProps(m, t.Props, e.maxMessage())
	if cp, ok := p.int32(pidMessageCodepage); ok {
		p.label = codepageLabel(cp)
	} else if t.Codepage != 0 {
		p.label = codepageLabel(int32(t.Codepage))
	}
	// The older attributes stand for the properties where these are absent.
	if _, ok := p.values[uint32(pidSubject)<<16|ptUnicode]; !ok && len(t.Subject) > 0 {
		p.values[uint32(pidSubject)<<16|ptString8] = t.Subject
	}
	if _, ok := p.values[uint32(pidBody)<<16|ptUnicode]; !ok && len(t.Body) > 0 {
		p.values[uint32(pidBody)<<16|ptString8] = t.Body
	}
	subject := m.line(p.str(pidSubject))
	r.head(m, subject, nil)
	md := &r.doc.Metadata
	md.Title = gofastcore.ExpandLigatures(subject)
	if _, ok := p.values[uint32(pidMessageClass)<<16|ptUnicode]; !ok && len(t.Class) > 0 {
		if _, ok := p.values[uint32(pidMessageClass)<<16|ptString8]; !ok {
			p.values[uint32(pidMessageClass)<<16|ptString8] = []byte(oldClass(string(t.Class)))
		}
	}
	if v := m.line(p.str(pidMessageClass)); v != "" {
		md.Extra = map[string]string{"message-class": v}
		r.outlookDetails(m, p, v)
	}
	if v := m.line(p.str(pidInternetMessageID)); v != "" {
		if md.Extra == nil {
			md.Extra = map[string]string{}
		}
		md.Extra["message-id"] = v
		m.id = messageID(v)
	}
	r.outlookBody(m, p)
	for _, a := range t.Attachments {
		if r.ctx.Err() != nil {
			break
		}
		ap := tnefProps(m, a.Props, e.maxMessage())
		ap.label = p.label
		if _, ok := ap.values[uint32(pidAttachData)<<16|ptBinary]; !ok && a.Data != nil {
			ap.values[uint32(pidAttachData)<<16|ptBinary] = a.Data
		}
		title, _ := rfc822.DecodeCharsetDefault(p.label, m.def, []byte(a.Title))
		r.outlookAttachment(m, ap, title, func(file string, listed bool) {
			// An attached message: an object whose data, after the
			// 16 bytes of its interface id, is a TNEF stream.
			obj, _ := ap.read(pidAttachData, ptObject)
			var inner []byte
			if len(obj) > 16 {
				inner = r.budget(m, obj[16:])
			}
			r.tnefChild(m, file, "application/ms-tnef", inner, listed, r.owned)
		})
	}
	r.tail(m, -1)
	r.doc.Parts = append(r.doc.Parts, m.part)
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return r.finish()
}

// oldClass is the message class a class of the older mail program stands
// for in a TNEF stream's attribute ([MS-OXTNEF] 2.1.3.3.4), or class.
func oldClass(class string) string {
	switch strings.ToLower(class) {
	case "ipm.microsoft mail.note":
		return "IPM.Note"
	case "ipm.microsoft mail.read receipt":
		return "Report.IPM.Note.IPNRN"
	case "ipm.microsoft mail.non-delivery":
		return "Report.IPM.Note.NDR"
	case "ipm.microsoft schedule.mtgreq":
		return "IPM.Schedule.Meeting.Request"
	case "ipm.microsoft schedule.mtgrespp":
		return "IPM.Schedule.Meeting.Resp.Pos"
	case "ipm.microsoft schedule.mtgrespn":
		return "IPM.Schedule.Meeting.Resp.Neg"
	case "ipm.microsoft schedule.mtgrespa":
		return "IPM.Schedule.Meeting.Resp.Tent"
	case "ipm.microsoft schedule.mtgcncl":
		return "IPM.Schedule.Meeting.Canceled"
	}
	return class
}

// tnefFile reads a file that is a TNEF stream (a winmail.dat saved on its
// own), to at most the message limit.
func (r *reader) tnefFile(src io.ReaderAt, size int64) (*gofastcore.Document, error) {
	if !r.opts.Parts.Contains(1) {
		return nil, fmt.Errorf("gofastemail: %w", gofastcore.ErrNoPartsSelected)
	}
	n := min(size, r.e.maxMessage())
	data := make([]byte, n)
	if got, err := src.ReadAt(data, 0); int64(got) < n {
		return nil, r.unread(err)
	}
	doc, err := r.e.tnefDocument(r.ctx, data, r.opts, true) // data was made for it
	if err != nil {
		return nil, err
	}
	doc.Source.Size = size
	if size > n {
		doc.Parts[0].Warn(gofastcore.SeverityError, gofastcore.WarnLimitExceeded, fmt.Sprintf("TNEF stream of %d bytes read to %d (Extractor.MaxMessageBytes)", size, n))
	}
	return doc, nil
}

// tnefProps makes the property reader of an Outlook message from the
// properties of a TNEF stream.
func tnefProps(m *message, list []tnef.Prop, limit int64) *props {
	m.props++
	p := &props{values: map[uint32][]byte{}, lists: map[uint32][][]byte{}, names: map[named]uint16{}, fixed: map[uint32]uint64{}, limit: limit, m: m, serial: m.props}
	for _, pr := range list {
		id := pr.ID
		if id == 0 { // no property: an id not found is 0
			continue
		}
		if id >= 0x8000 {
			// Named: the ids are the writer's own. Those of the sets
			// read are numbered here in turn, so that no two are one.
			n := named{set: propSets[string(pr.Set)], lid: pr.LID, name: strings.ToLower(pr.Name)}
			if _, ok := p.names[n]; ok || n.set == 0 || len(p.names) >= 0x7FFF {
				continue
			}
			id = 0x8000 + uint16(len(p.names))
			p.names[n] = id
		}
		tag := uint32(id)<<16 | uint32(pr.Type)
		if pr.Values != nil {
			p.lists[tag] = pr.Values
			continue
		}
		switch pr.Type {
		case ptInt16, ptInt32, ptBool, ptTime, ptDouble:
			var v [8]byte
			copy(v[:], pr.Value)
			p.fixed[tag] = binary.LittleEndian.Uint64(v[:])
		default:
			p.values[tag] = pr.Value
		}
	}
	return p
}
