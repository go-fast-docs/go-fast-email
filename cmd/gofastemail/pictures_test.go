package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"image"
	"image/jpeg"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// -images files, -spans and -emphasis, as every go-fast command has them:
// the picture attached to a message, and the one its HTML body shows,
// which is the same, lead to one file.
func TestPicturesAndFormatting(t *testing.T) {
	dir := t.TempDir()
	point := []byte("GIF89a\x01\x00\x01\x00\x00\x00\x00;")
	path := filepath.Join(dir, "m.eml")
	message := "From: a@example.org\nSubject: s\nMIME-Version: 1.0\nContent-Type: multipart/related; boundary=b\n\n" +
		"--b\nContent-Type: text/html; charset=utf-8\n\n<p>Un <b>mot</b> <a href=\"https://example.org\">lié</a> <img src=\"cid:p@x\" alt=\"un point\"></p>\n" +
		"--b\nContent-Type: image/gif\nContent-ID: <p@x>\nContent-Transfer-Encoding: base64\n\n" + base64.StdEncoding.EncodeToString(point) + "\n--b--\n"
	if err := os.WriteFile(path, []byte(message), 0o666); err != nil {
		t.Fatal(err)
	}
	file := fmt.Sprintf("%x", sha256.Sum256(point))[:32] + ".gif"
	command := func(args ...string) (string, string, int) {
		var out, errs bytes.Buffer
		code := run(context.Background(), append(args, path), &out, &errs)
		return out.String(), errs.String(), code
	}
	const text = "Un **mot** [lié](<https://example.org>)\n\n"
	for _, c := range []struct {
		args []string
		want string
	}{
		{nil, text + "<!-- image -->\nun point\n"},
		{[]string{"-emphasis=false"}, "Un mot [lié](<https://example.org>)\n\n<!-- image -->\nun point\n"},
		{[]string{"-spans=false"}, "Un mot lié\n\n<!-- image -->\nun point\n"},
		{[]string{"-images-dir", filepath.Join(dir, "p")}, "/p/" + file + ")\n"},
	} {
		out, errs, code := command(append(c.args, "-format", "markdown")...)
		if code != 0 || !strings.Contains(out, c.want) {
			t.Errorf("%q: status %d, %q, %s", c.args, code, out, errs)
		}
	}
	if _, errs, code := command("-format", "markdown", "-images", "files", "-o", filepath.Join(dir, "un rapport.md")); code != 0 {
		t.Fatal(errs)
	}
	md, err := os.ReadFile(filepath.Join(dir, "un rapport.md"))
	if err != nil || !strings.Contains(string(md), text+"![un point](un%20rapport.images/"+file+")") ||
		strings.Count(string(md), "](un%20rapport.images/"+file+")") != 2 {
		t.Errorf("%q, %v", md, err)
	}
	for _, d := range []string{"p", "un rapport.images"} {
		if b, err := os.ReadFile(filepath.Join(dir, d, file)); err != nil || !bytes.Equal(b, point) {
			t.Errorf("%s: %d bytes, %v", d, len(b), err)
		}
	}
	if out, errs, code := command("-images-dir", filepath.Join(dir, "p")); code != 0 || strings.Count(out, file+`"`) != 2 || strings.Contains(out, `"data"`) {
		t.Errorf("JSON: status %d, %s%s", code, out, errs)
	}
	// A picture that cannot be saved fails its document, which is not written.
	if err := os.Symlink(filepath.Join(dir, "gone", "away"), filepath.Join(dir, "lost")); err != nil {
		t.Skip("no symbolic links here:", err)
	}
	if out, errs, code := command("-format", "markdown", "-images-dir", filepath.Join(dir, "lost")); code != 1 || out != "" || !strings.Contains(errs, "a picture cannot be saved") {
		t.Errorf("status %d, %q, %s", code, out, errs)
	}
}

// A photograph attached to a message, which its EXIF data says to turn: the
// HTML body and the message both link to the one file, which is turned.
func TestPictureTurned(t *testing.T) {
	dir := t.TempDir()
	var b bytes.Buffer
	if err := jpeg.Encode(&b, image.NewGray(image.Rect(0, 0, 40, 20)), nil); err != nil {
		t.Fatal(err)
	}
	photo := b.String()[:2] + "\xFF\xE1\x00\x22Exif\x00\x00MM\x00*\x00\x00\x00\x08\x00\x01\x01\x12\x00\x03\x00\x00\x00\x01\x00\x06\x00\x00\x00\x00\x00\x00" + b.String()[2:]
	path := filepath.Join(dir, "m.eml")
	if err := os.WriteFile(path, []byte("From: a@example.org\nSubject: s\nMIME-Version: 1.0\nContent-Type: multipart/related; boundary=b\n\n"+
		"--b\nContent-Type: text/html; charset=utf-8\n\n<img src=\"cid:p%40x\" alt=\"une photo\" width=10>\n"+
		"--b\nContent-Type: image/jpeg\nContent-ID: <p@x>\nContent-Transfer-Encoding: base64\n\n"+base64.StdEncoding.EncodeToString([]byte(photo))+"\n--b--\n"), 0o666); err != nil {
		t.Fatal(err)
	}
	var out, errs bytes.Buffer
	if code := run(context.Background(), []string{"-format", "markdown", "-images-dir", filepath.Join(dir, "p"), path}, &out, &errs); code != 0 {
		t.Fatal(errs.String())
	}
	files, err := os.ReadDir(filepath.Join(dir, "p"))
	if err != nil || len(files) != 1 {
		t.Fatalf("%d files, %v", len(files), err)
	}
	f, err := os.Open(filepath.Join(dir, "p", files[0].Name()))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if cfg, err := jpeg.DecodeConfig(f); err != nil || cfg.Width != 20 || cfg.Height != 40 {
		t.Errorf("%d by %d, %v", cfg.Width, cfg.Height, err)
	}
	if strings.Count(out.String(), "/"+files[0].Name()+")") != 2 {
		t.Errorf("%s", out.String())
	}
}
