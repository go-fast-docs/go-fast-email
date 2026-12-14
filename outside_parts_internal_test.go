package gofastemail

import (
	"bytes"
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/go-fast-docs/go-fast-core"
)

// A multipart body's preamble and epilogue are text no mail program
// shows. Where go-fast-core lists the stored kind for them, their notes
// are marked with it, so that Markdown and text leave them out unless
// stored data is asked for, and JSON keeps them; where it does not
// (go-fast-core v0.8.1), they are notes with no stored kind, since
// Validate refuses a kind core does not list.
func TestPreambleAndEpilogueAreStored(t *testing.T) {
	listed := slices.Contains(gofastcore.StoredKindNames(), storedOutsideParts)
	if markOutsideParts != listed {
		t.Fatalf("markOutsideParts is %v; go-fast-core lists %q: %v", markOutsideParts, storedOutsideParts, listed)
	}
	const msg = "From: a@example.com\nSubject: s\nContent-Type: multipart/mixed; boundary=b\n\n" +
		"This is a multi-part message in MIME format.\n--b\n\nThe body.\n--b--\nAfter the last part.\n"
	read := func(mark bool) *gofastcore.Document {
		t.Helper()
		defer func(was bool) { markOutsideParts = was }(markOutsideParts)
		markOutsideParts = mark
		doc, err := Extract(context.Background(), strings.NewReader(msg), int64(len(msg)), nil)
		if err != nil {
			t.Fatal(err)
		}
		return doc
	}
	notes := func(doc *gofastcore.Document) (out []string) {
		for _, b := range doc.Parts[0].Blocks {
			if b.Kind == gofastcore.KindNote {
				out = append(out, b.Attrs["type"]+" stored="+b.Attrs["stored"]+" display="+b.Display.String()+": "+b.Text)
			}
		}
		return
	}
	render := func(doc *gofastcore.Document, o *gofastcore.RenderOptions) string {
		t.Helper()
		var md, text bytes.Buffer
		if err := doc.WriteMarkdown(&md, o); err != nil {
			t.Fatal(err)
		}
		if err := doc.WriteText(&text, o); err != nil {
			t.Fatal(err)
		}
		return md.String() + "\x00" + text.String()
	}
	const preamble, epilogue = "This is a multi-part message in MIME format.", "After the last part."

	// Marked: out of Markdown and text, in with stored data asked for (all
	// of it, or this kind), and in the JSON either way.
	doc := read(true)
	want := []string{
		"mime_preamble stored=outside_parts display=: " + preamble,
		"mime_epilogue stored=outside_parts display=: " + epilogue,
	}
	if got := notes(doc); !slices.Equal(got, want) {
		t.Errorf("marked: notes %q, want %q", got, want)
	}
	if out := render(doc, nil); strings.Contains(out, preamble) || strings.Contains(out, epilogue) || strings.Count(out, "The body.") != 2 {
		t.Errorf("marked: Markdown and text %q", out)
	}
	for _, o := range []*gofastcore.RenderOptions{{Stored: true}, {StoredKinds: []string{storedOutsideParts}}} {
		if out := render(doc, o); strings.Count(out, preamble) != 2 || strings.Count(out, epilogue) != 2 {
			t.Errorf("marked, %+v: Markdown and text %q", o, out)
		}
	}
	if js, err := doc.AppendJSON(nil, nil); err != nil || !bytes.Contains(js, []byte(preamble)) || !bytes.Contains(js, []byte(epilogue)) ||
		bytes.Count(js, []byte(`"stored":"outside_parts"`)) != 2 {
		t.Errorf("marked: JSON %s (%v)", js, err)
	}

	// Not marked: as before, and valid for a core that does not list the
	// kind.
	doc = read(false)
	want = []string{"mime_preamble stored= display=: " + preamble, "mime_epilogue stored= display=: " + epilogue}
	if got := notes(doc); !slices.Equal(got, want) {
		t.Errorf("not marked: notes %q, want %q", got, want)
	}
	if out := render(doc, nil); strings.Count(out, preamble) != 2 || strings.Count(out, epilogue) != 2 {
		t.Errorf("not marked: Markdown and text %q", out)
	}
	// What the build gives is valid for its core.
	if err := read(listed).Validate(); err != nil {
		t.Errorf("with go-fast-core as built (kind listed: %v): %v", listed, err)
	}
}
