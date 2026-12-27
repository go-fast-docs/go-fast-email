# go-fast-email

Reads mail, mailboxes, Outlook messages, calendars and contact lists into structured documents: the headers, the text in its order, and each attachment as a document of its own. The library uses the standard library and go-fast-core only.

**Status: v0.18.0 (2026-12-27), on go-fast-core v0.19.0 (schema 0.5).** The module is before v1.0: a minor version may change the Go API. What changed in each release is in [CHANGELOG.md](CHANGELOG.md), and what is not yet released in [`changelog.d`](changelog.d).

## What it reads

| Files | |
|---|---|
| `.eml` | a message: every multipart kind, encoded headers, bodies and attachments |
| `.mbox` | a mailbox, a part for each message |
| `.msg` | an Outlook message, with what it says of an appointment, a task or a contact |
| `winmail.dat` | the attachment Outlook wraps others in (TNEF) |
| `.ics` | calendars: events, to-dos, journals |
| `.vcf` | contact lists |

[What is read](docs/formats.md) has the details and what is not read.

To read files of every format, archives among them, use [gofast](https://github.com/go-fast-docs/go-fast), the command and package that bring the libraries of the series together.

## Use it from Go

```sh
go get github.com/go-fast-docs/go-fast-email
```

```go
import (
	"github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-email"
)

doc, err := gofastemail.ExtractFile(ctx, "message.eml", nil)
if err != nil {
	return err
}
fmt.Println(doc.Markdown())
```

An HTML or RTF body and the attachments are handed to a function you give, `Options.Child`: the library itself reads no HTML. Without one they are listed, not read. See [Using the library](docs/library.md).

It needs Go 1.26 or later. The document is the same for every library of the series; [go-fast-core](https://github.com/go-fast-docs/go-fast-core) says what it holds.

## Use the command

```sh
go install github.com/go-fast-docs/go-fast-email/cmd/gofastemail@latest

gofastemail message.eml                       # JSON
gofastemail -format markdown message.msg
gofastemail inbox/ > messages.jsonl            # every message below a folder, one line each
```

| Option | |
|---|---|
| `-format` | `json` (the default), `markdown`, `html` or `text` |
| `-o FILE` | write to a file |
| `-parts 2-5` | only these messages of a mailbox, by number |
| `-images` | `meta` (the default): a block for each picture. `data`: the bytes too, in JSON. `files`: pictures saved to files that the output links to. `none`: no pictures |
| `-spans` | bold, italic and links as spans in JSON; Markdown and HTML have them anyway |
| `-exclude-notes` | leave out comments, deleted text and other notes |
| `-stored` | include what the file keeps but shows nowhere (text outside the parts of a message, comments of an HTML body) |
| `-children=separate` | write each embedded file as a document of its own |
| `-timeout 10s` | the longest one file may take (30 s by default) |

`gofastemail -h` lists every option, and [The command](docs/command.md) explains them.

## What to know first

- **A message is a part, its attachments are children.** Each attachment is in `Document.Children`, a document with its own blocks and places. The command reads HTML, RTF, text, tables and mail itself, and lists the rest; `gofast` reads attachments of every format.
- **An HTML-only message has its text in a child**, since the body is a document of its own.
- **A message can be cited** by its Message-ID, which every block carries in `Loc.Anchor`.
- **The format is told by the bytes**, never by the name.
- **Damage is a warning, not an error.** What can be read is returned, and `Warnings` say what could not.
- **Hidden content is given, and marked.** What the file declares not shown carries `Display`, and can be left out. Nothing is judged from how it looks.
- **Nothing is run and nothing is fetched**, and there is no OCR.

## Limits

What a file may cost is bounded, and a document that reaches a limit is cut there, with the warning `limit.exceeded`. By default a file and what is embedded in it may hold 256 MiB of text and 8 times the size of the file (`Limits.MaxTextBytes`) and decode to 2 GiB (`Limits.MaxDecodedBytes`); one message takes at most 256 MiB of memory for its bytes (`Extractor.MaxMessageBytes`). [Limits](docs/limits.md) lists the others. The library sets no limit of time: give `Extract` a context with a deadline where strangers send the files. [SECURITY.md](SECURITY.md) says what is promised about such files.

## Speed

In [the comparison of the series](https://github.com/go-fast-docs/go-fast/blob/main/bench/speed-2026-12-26/REPORT.md) (2026-12-26), reading the text of the messages took 0.23 s with one worker and 0.07 s with 24. Python's `email` took 0.30 and 0.07 s, Kreuzberg 0.70 and 0.24 s. [Speed and memory](docs/speed.md) has more, and how to trade memory for time.

## Documentation

- [Using the library](docs/library.md): options, embedded documents, errors
- [The command](docs/command.md)
- [What is read](docs/formats.md), format by format
- [Messages, mailboxes and Outlook items](docs/messages.md): headers, bodies, character sets
- [Calendars and contact lists](docs/calendars.md)
- [What the file declares](docs/display.md) about what is shown
- [Warnings](docs/warnings.md): every code and what it means
- [Limits](docs/limits.md)

The documentation of each function is on [pkg.go.dev](https://pkg.go.dev/github.com/go-fast-docs/go-fast-email).

## Licence

Apache License 2.0, see [LICENSE](LICENSE), with the credits to keep in [NOTICE](NOTICE). Releases up to v0.17.1 were published under the MIT License and stay under it. The licence does not cover the go-fast name and logo: [TRADEMARKS.md](https://github.com/go-fast-docs/go-fast/blob/main/TRADEMARKS.md) says what they may be used for.
