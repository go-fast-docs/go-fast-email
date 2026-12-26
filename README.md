# go-fast-email

Extracts email (`.eml`, `.mbox`, Outlook `.msg`, TNEF `winmail.dat`),
calendars (`.ics`) and contact lists (`.vcf`) into the shared go-fast
document model,
[`gofastcore.Document`](https://github.com/go-fast-docs/go-fast-core).
The library uses the standard library and go-fast-core only; its command
also uses go-fast-html and go-fast-rtf.

**Speed and memory.** Messages are small, so the heap stays small and Go's garbage collector runs often. Memory can be traded for speed with `GOGC` in the environment (or `debug.SetGCPercent` in a program); the command and the library keep Go's default, 100. In [the comparison of the series](https://github.com/go-fast-docs/go-fast/blob/main/bench/speed-2026-12-26/REPORT.md) (2026-12-26, gofast v0.16.0), reading the text of the messages of its second set took 0.23 s with one worker and 0.07 s with 24; Python's `email` took 0.30 and 0.07 s, mail-parser 0.29 and 0.08 s, Kreuzberg 0.70 and 0.24 s. The 600 messages of [the comparison of the series](https://github.com/go-fast-docs/go-fast/blob/main/bench/speed-2026-12-25/REPORT.md) (47 MB), each read from disk and written as Markdown by one process (its wall time and peak memory, the median of 5 runs; measured with v0.16.0, in gofast v0.15.0, on 2026-12-25):

| `GOGC` | One worker | Peak | 24 workers | Peak |
|---|---|---|---|---|
| 100 (default) | 0.49 s | 81 MB | 0.13 s | 253 MB |
| 200 | 0.45 s | 114 MB | 0.12 s | 364 MB |
| 400 | 0.43 s | 163 MB | 0.12 s | 362 MB |

**Large messages.** A message's bytes are let go as soon as nothing still to be read is in them, text that needs no cleaning is not copied to be cleaned, and the command writes the JSON as it goes, never whole. The command on one message of about 100 MiB, its peak heap (the heap's objects, in use or not yet collected, sampled every 0.1 ms) and the process's peak resident size, median of 5 runs (`GOMAXPROCS=2`, Go's default `GOGC`; v0.12.0, then this release; measured on 2026-12-10):

| Message | Text: heap | Resident | JSON: heap | Resident |
|---|---|---|---|---|
| Plain text body (English, ASCII) | 702.4 to 428.0 MiB | 719.1 to 556.3 MiB | 788.5 to 428.1 MiB | 921.6 to 556.3 MiB |
| Plain text body (French, UTF-8) | 598.7 to 544.5 MiB | 728.8 to 605.0 MiB | 878.4 to 544.5 MiB | 933.0 to 604.4 MiB |
| 75 MiB of text in a base64 attachment | 521.4 to 312.4 MiB | 586.4 to 391.5 MiB | 762.1 to 312.4 MiB | 823.2 to 349.2 MiB |
| Attached message with a plain text body | 702.4 to 428.0 MiB | 715.3 to 556.5 MiB | 788.5 to 428.1 MiB | 918.9 to 556.2 MiB |
| HTML body | 1,741.8 to 1,534.4 MiB | 1,936.3 to 1,797.4 MiB | 1,895.0 to 1,534.4 MiB | 2,182.6 to 1,797.8 MiB |

Markdown's figures are text's to within 3 MiB, but for two that vary from run to run: the base64 attachment's resident size with this release (347.8 MiB), and the HTML body's (heap 1,634.4 to 1,644.3 MiB, resident 1,893.7 to 1,838.8 MiB). The HTML body is read by go-fast-html, whose own memory is most of it. On the 7,551 messages above nothing changes: the median peak resident size of 10 runs is 22.0 MB with v0.12.0 and 22.4 MB with this release with one worker, 45.0 and 42.9 MB with 24.

**Status: v0.17.0 (2026-12-26), on go-fast-core v0.15.3 (schema 0.5).** The changes are in
[`CHANGELOG.md`](CHANGELOG.md). Changes not yet released are in [`changelog.d`](changelog.d), one file for each.

| Format | State |
|---|---|
| `.eml` (RFC 5322, MIME) | Headers with RFC 2047 encoded words and RFC 2231 parameters; base64, quoted-printable, 7bit, 8bit, binary; every multipart kind; text/plain bodies as paragraphs, quotes and signature; HTML bodies, alternatives, attachments and attached messages handed to the caller's extractor |
| `.mbox` | mboxo, mboxrd and mboxcl2; one part per message, read one message at a time |
| `.msg` (MS-OXMSG) | Subject, sender, recipients, dates, transport headers, plain body; HTML body and compressed RTF body (MS-OXRTFCP) handed to the caller's extractor; attachments by value, attached messages (read recursively), OLE objects and attachments by reference listed; the details of a calendar item, a task, a contact or a contact list (How an Outlook item maps, below) |
| `winmail.dat` (MS-OXTNEF) | Inside a message or as a file: subject, message class, plain body; HTML and RTF bodies and attachments as for `.msg`, attached messages read recursively, the details of an Outlook item |
| `.ics` (RFC 5545, vCalendar 1.0) | Events, to-dos, journal entries, free/busy and availability: summary, details, descriptions and comments, alarms; Outlook's HTML description and inline attachments handed to the caller's extractor; every other property in attributes; byte offsets and UID on every block |
| `.vcf` (RFC 6350, 2426, vCard 2.1) | Each card: name, details with their types and Apple's labels, notes, inline photos and logos as images; every other property in attributes; byte offsets and UID on every block |

## Using it

```go
import (
    "github.com/go-fast-docs/go-fast-core"
    "github.com/go-fast-docs/go-fast-email"
)

doc, err := gofastemail.ExtractFile(ctx, "message.eml", nil)
doc, err := gofastemail.Extract(ctx, readerAt, size, &gofastcore.Options{Child: myDispatcher})
fmt.Println(doc.Markdown())
```

The format is decided from the bytes, never from the name: a file that
begins (after a byte order mark and white space, in any case, perhaps
with a group such as `home.` before it) `BEGIN:VCARD` is a contact list
(`vcf`), and one that begins `BEGIN:` with `VCALENDAR` or a component a
calendar holds (`VEVENT`, `VTODO`, `VJOURNAL`, `VFREEBUSY`,
`VAVAILABILITY`, `VTIMEZONE`: events exported without their calendar) a
calendar (`ics`); a compound file is an Outlook message, a file that begins `From ` is a mailbox, a file that
begins with the TNEF signature is a winmail.dat (format `tnef`), a file
that begins with a header field is a message. Archives of mailing lists
and news also give files with something before their message, and those
are read, with `input.repaired` (info): blank lines, a `>` before a first
`From`, or up to 32 lines of text (a note of the archive), which are kept
as paragraphs before the message. After text, only lines that are a
message's header begin it: two fields that messages have, one of them
`From`, `Received`, `Return-Path`, `Message-ID`, `MIME-Version`,
`Delivered-To` or `Newsgroups`. A file with no header is not a message
(`ErrMalformed`).

**Extractors do not import each other.** Every attachment, every attached
message, and every HTML or RTF body is handed to `Options.Child` through
`opts.ExtractChild` (with the exceptions below), and the result is
appended to `Document.Children`. Without a `Child` function each is listed
with its name and size and a `child.not_extracted` warning (severity
warning: its content is left out; an Outlook
attachment's data is then not read; its size is the stream's). The media
type given to the dispatcher is the part's `Content-Type` value; for text
it carries the charset parameter (`text/html; charset=iso-8859-1`), which
the child's extractor needs.

Four kinds of embedded document are read by this library itself, with
or without a `Child` function, and `Child` is not called for them: a
winmail.dat that begins with the TNEF signature, and a message attached
inside one, which is a TNEF stream too (see Bodies below; media type
`application/ms-tnef`); an Outlook message attached to an Outlook
message, which is a storage of the same file, not a file of its own
(media type `application/vnd.ms-outlook`); a text/plain alternative
that does not give the message's blocks, read as the message's own
text/plain body is (format `txt`); and the parts of a delivery report,
a bounce's delivery status and the header of the message it returns
(`message/delivery-status`, `text/rfc822-headers` and their UTF-8 forms;
see Bodies below). All still go through
`ExtractChild`, so that the depth limit and the budgets apply, and what
they hold goes to `Child` in turn. An attached `.eml` (`message/rfc822`)
is not one of them: it goes to `Child` like any other attachment.

`cmd/gofastemail` prints JSON, Markdown, HTML or text:

```
go run ./cmd/gofastemail -format markdown message.eml
```

The library itself reads no HTML, RTF or other format of a body or
attachment: a program passes its own `Options.Child`. The command passes
one that reads, as children:

| Media type | Read by |
|---|---|
| `message/rfc822`, `message/global`, `application/vnd.ms-outlook` | this library (attached messages) |
| `text/calendar`, `application/ics`, `text/x-vcalendar`, `text/vcard`, `text/x-vcard`, `text/directory` | this library (calendars, such as an invitation's `text/calendar` alternative, and contact lists); the part's `charset` parameter is the child's `Extractor.Charset`, the set of values with no `CHARSET` of their own |
| `text/html` | go-fast-html, format `html` |
| `application/xhtml+xml` | go-fast-html, format `xhtml` (a self-closing tag such as `<script/>` closes its element) |
| `text/markdown` | go-fast-html, format `md` |
| `text/plain` (attachments) | go-fast-html, format `txt` |
| `text/csv`, `text/tab-separated-values` | go-fast-html, format `csv` or `tsv`; the parameter `header=present` (RFC 4180) makes the first row a header row |
| `application/x-ipynb+json` | go-fast-html, format `ipynb` (Jupyter notebooks) |
| `application/epub+zip` | go-fast-html, format `epub` |
| `application/json`, `application/x-ndjson`, `application/jsonl`, `application/geo+json` | go-fast-html, format `json` (JSON and JSON Lines) |
| `application/yaml`, `application/x-yaml`, `text/yaml`, `text/x-yaml` | go-fast-html, format `yaml` |
| `multipart/related`, `application/x-mimearchive` | go-fast-html, format `mht` (a web page saved as one file) |
| `application/x-subrip`, `text/srt`, `text/vtt` | go-fast-html, format `srt` or `vtt` (subtitles) |
| `application/rtf`, `text/rtf` (including the decompressed RTF body of a `.msg`) | go-fast-rtf |

The `charset` parameter the message gives a text part (from its
`Content-Type`, or `PR_INTERNET_CPID` in a `.msg`) goes to go-fast-html as
`Extractor.Charset`, the transport-layer encoding: it wins over a
`<meta>` declaration and loses only to a byte order mark. It applies to
HTML, XHTML, Markdown, plain text, CSV, TSV, JSON, YAML and subtitles; a notebook is JSON, in UTF-8,
and an EPUB's chapters and a saved page's parts declare their own. An attachment that declares no
set is left to go-fast-html, which reads a `<meta>` declaration and
otherwise recognises the set from the bytes where one is certain; where it
cannot (`gofasthtml.ErrEncodingUnknown`), the command's `-charset`, if
given, is used, and otherwise the attachment is listed with
`child.unsupported` and a message that says to give it.

An attachment declared `application/octet-stream`, or with no type (as
Outlook keeps many), is read by the extension of its name: `.eml`,
`.msg`, `.htm`, `.html`, `.xhtml`, `.txt`, `.md`, `.rtf`, `.csv`, `.tsv`,
`.tab`, `.ipynb`, `.epub`, `.json`, `.jsonl`, `.ndjson`, `.jsonlines`,
`.geojson`, `.jsonc`, `.yaml`, `.yml`, `.mht`, `.mhtml`, `.srt`, `.vtt`,
`.webvtt`, `.ics`, `.ifb`, `.vcs`, `.vcf` and `.vcard` as the types above. A declared type is never second-guessed.

Every other attachment is listed with its name and size
(`child.unsupported`): the umbrella command `gofast` of
[go-fast](https://github.com/go-fast-docs/go-fast) reads mail with attachments
of other formats. Core's depth limit applies. Only `cmd/gofastemail`
imports go-fast-html and go-fast-rtf; the library package imports core
and the standard library only, and a test checks that.

The command takes files and directories. A directory stands for the files
in it and below it with the extension `.eml`, `.mbox`, `.mbx`, `.msg`,
`.ics`, `.ifb`, `.vcs`, `.vcf` or `.vcard`; a
file named on the command line is read whatever its name, so a
winmail.dat is read when it is named. With one input the JSON is
indented; with several, each document is one line of JSON, and in
Markdown, HTML and text a line naming the file comes before each document.
The JSON is written as it goes (go-fast-core's `Document.WriteJSON`),
never held whole beside the document.
Only the documents go to standard output. A document with warnings of
severity error, its own or those of its embedded documents (an
attachment that could not be read carries `child.failed` on the embedded
document), is named on standard error with their codes
(`mail.eml: warnings: child.failed`). The exit
status is 1 if an input could not be read, 2 for a usage error; an
attachment that could not be read, or is listed only, does not change
it.

| Flag | Effect |
|---|---|
| `-format` | `json` (the default), `markdown`, `html` or `text` |
| `-o file` | write to the file instead of standard output |
| `-images` | sets `Options.Images`: `meta` (the default: a block for each picture, with its place, size and alternative text, which is its description), `data` (their bytes too, in JSON), `files` (saved to files, see below) or `none` (no block for a picture; its alternative text is kept as a note); see image/\* under Bodies. It reaches the extractors of embedded documents too, so the pictures of a body or attachment handed to go-fast-html or go-fast-rtf follow it |
| `-images-dir DIR` | the folder pictures are saved to, which stands for `-images files` |
| `-spans` | sets `Options.Spans`: report bold, italic and the like, and links, as spans. This library reads no formatting and its own blocks have no spans; the option reaches the bodies and attachments the command hands to go-fast-html and go-fast-rtf (HTML, RTF and the other formats they read), whose blocks then have them. On for Markdown and HTML, see below |
| `-parts n`, `-parts a-b` | read only these messages, by number (a mailbox's messages count from 1) |
| `-charset` | sets `Extractor.Charset`: the character set of text that declares none and is not UTF-8, used instead of the one recognised from its bytes; also for an HTML, text or CSV attachment whose set go-fast-html cannot determine |
| `-password` | sets `Options.Password`, which reaches every extractor the command runs, those of embedded documents included; none of the formats the command reads (this library, go-fast-html, go-fast-rtf) uses it today |
| `-max-message-bytes` | `Extractor.MaxMessageBytes`: bytes of one message held in memory (0: the default, 256 MiB; -1: no limit) |
| `-max-decoded-bytes` | `Limits.MaxDecodedBytes`: bytes of the parts decoded or read from a file and the files embedded in it (0: the default, 2 GiB; -1: no limit) |
| `-max-text-bytes` | `Limits.MaxTextBytes`: bytes of text a document and the files embedded in it may hold (0: the default, 256 MiB and 8 times the size of the file; -1: no limit) |
| `-timeout` | the longest one file may take, with the files embedded in it (a duration such as `10s`; 30s by default, `0` for no limit): one that takes longer fails with a line that names it and the limit, nothing of it is written, and the next is read. The default comes from measurement: on a Raspberry Pi 4 with 2 GB the slowest legitimate file that fitted in its memory took 23.8 s beside other work; a PDF report of 423 MB, read there with `GOMEMLIMIT=1000MiB`, took 36.7 s and needs a longer `-timeout` on such a board. |
| `-quiet` | say nothing on standard error about documents that were read; failures are still reported |
| `-version` | print the version and exit |

It also has the render flags every go-fast command has. They change
Markdown, HTML and text only; JSON always has everything.

| Flag | Effect |
|---|---|
| `-furniture` | in Markdown, HTML and text, include running headers and footers |
| `-stored[=kinds]` | in Markdown, HTML and text, include stored data (data the file keeps but shows nowhere): all of it (alone, `=true` or `=all`), or with =kinds only those kinds (`=markup_comment`, `=field_code,macro`; comma or `+`), wherever they are; `=false` or `=` turns it off, and a name that is not a kind is an error listing the kinds |
| `-part-markers` | in Markdown, HTML and text, put a line before each part saying which part it is (here, each message) |
| `-loc-markers` | in Markdown, HTML and text, put a line before each block that has a place giving its part and its place as the JSON's `loc` gives them (`<!-- loc body 1 offset=1234 length=310 -->` in Markdown, `[loc ...]` in text); in HTML these are data attributes of the block's element |
| `-fragment` | in HTML, write one `<article>` to put into another page, not a page of its own |
| `-exclude-display[=reasons]` | in Markdown, HTML and text, leave out what the file declares not displayed: all of it (alone, `=true` or `=all`), or only the reasons named (`=hidden`, `=no_ink`, `=hidden,no_ink`); `=false` or `=` turns it off, and any other value is an error |
| `-children` (default true) | in Markdown, HTML and text, include embedded documents (attachments, members), each after a line naming it; -children=false leaves them out; `-children=separate` writes each embedded document, in every format, as a document of its own after its parent, its `source.origin` saying where it stands (in JSON, one line per document) |
| `-emphasis` (default true) | in Markdown and HTML, write bold, italic, struck out, code, superscript and subscript text as such, and in Markdown escape the characters of the text that would be read as markup within a line; `-emphasis=false` leaves both out and keeps the links |

`-spans` reports bold, italic and the like, and links, as spans; it is on for
Markdown and HTML, which write them, unless `-spans=false` is given. `-images files`
saves the pictures a file holds to files, which Markdown, HTML and JSON (`src`)
link to: in the folder `-images-dir` names, which stands for `-images files`,
or beside the output, `report.images` for `-o report.md`. A picture has one
file, named after its bytes, and nothing in the folder is ever replaced
(go-fast-core's README, Images). The HTML body of a message links to the file
of a picture attached to the message (`cid:`). A picture with no file and no
address of the web is the comment `<!-- image -->` in Markdown, with its
alternative text on the next line, as a link where the picture stands in one.

This library itself produces no running headers, stored part or display
reason, and of the stored kinds `outside_parts` alone; the other flags
matter for documents that carry them, such as an HTML body read by
go-fast-html. With `-children`, core renders each child after
the message's own parts, depth first, after a line naming it
(`[child 1: report.rtf]` in text, `<!-- child 1: report.rtf -->` in
Markdown); an HTML-only message's text is therefore in its child.

The kinds `-stored` accepts are core's `gofastcore.StoredKindNames()`,
which include those go-fast-html (`manifest_item`, `stylesheet`) and
go-fast-rtf (`custom_property`) write. This library writes one,
`outside_parts` (`gofastcore.StoredOutsideParts`): the text a multipart
body holds outside its parts (the MIME preamble and epilogue, such as
"This is a multi-part message in MIME format."), which no mail program
shows. Its notes have `Attrs["stored"] = "outside_parts"`, and Markdown
and text leave them out unless `-stored` or `-stored=outside_parts` is
given. JSON has the notes either way.
An HTML body's `<!-- comments -->` are stored `markup_comment` by
go-fast-html: left out by default, shown with `-stored=markup_comment` or
`-stored`. HTML that an Outlook message keeps
encapsulated in RTF is handed on by go-fast-rtf as a `body.html` child,
and its text comes from there.

## How a message maps

Every message is a part of kind `message`. An `.eml` or `.msg` is a
document of one part; a mailbox has a part for each message, numbered by
its place in the file. A part's `Name` is the subject. Its blocks are:

1. A `heading` of level 1 with the subject.
2. A `paragraph` with `Attrs["role"] = "headers"`: the headers a mail
   program shows, one per line (`From`, `To`, `Cc`, `Bcc`, `Date`), and a
   line `Attachments: ...` with the names of the attachments a mail
   program lists. `Attrs["children"]` lists, comma separated, the indexes
   in `Document.Children` of every document that came from this message,
   which is how the children of a mailbox's messages are told apart.
3. In a mailbox only: a `note` with `Attrs["type"] = "headers"` holding
   every other header (and the `From ` line).
4. The body.

Every block of a message has `Loc.Anchor` = its `Message-ID` without the
angle brackets (`<a1@example.com>` gives `a1@example.com`), which names
the message wherever it is kept, when it has one: the header, or an
Outlook message's or TNEF stream's `PR_INTERNET_MESSAGE_ID` (or its
transport headers). An identifier longer than 2,048 bytes, a calendar's
`UID` too, is not given, with `limit.exceeded`.

In an `.eml` or `.mbox` file, every block also has `Loc.Offset` and
`Loc.Length`: the bytes of the file it came from, so that it can be found
and shown there. In an Outlook message (`.msg`), a block of the plain body
has the bytes of the body's stream: `Loc.Path` is the stream's path in the
compound file, as the file names it (`__substg1.0_1000001F`, or under an
embedded message's storage), and `Loc.Offset`/`Length` its bytes there
(UTF-16, or the message's code page), through the character set and the
cleaning as for a MIME body. A body read from a TNEF stream (`winmail.dat`),
is not placed. A control character in the name of a storage is written
escaped in `Loc.Path`, as go-fast-core's `PathEscape` does (`%01`), and
`PathUnescape` gives the name back; a name with none is as the file has it.

- A block of a text body: from the start of its first line to the end of
  its last, line break left out, as the body is written. Through its
  transfer encoding (a byte written `=E9` in quoted-printable is its three
  bytes; in base64, the characters that hold the block's bits), its
  character set and the cleaning, with go-fast-core's maps
  (`rfc822.NewTransferMap`, `rfc822.DecodeCharsetMap`, `clean.StringMap`);
  quote marks and the soft breaks of `format=flowed` are inside the span.
- The heading: the `Subject` field, from its name to the end of its last
  line. The headers block: the fields it shows, from the first to the last
  of them (the `Attachments:` line is not a field). In a mailbox, the
  headers note: from the message's `From ` line to the last field it holds.
- A picture shown in the message: its part's body as written. A
  multipart body's preamble and epilogue: their bytes.
- In a mailbox, where `>From ` quoting was undone, the offsets are those of
  the file, the quoting `>` left out.

A TNEF stream has none, and of an Outlook message only the plain body's
blocks are placed (in its stream, above): the heading, the headers block
and pictures have none, since their streams are not bytes of the file in
order. An HTML body, and every other part handed on, is a document of its
own, whose offsets are into the part as given to it. Each embedded
document's `Source.Origin` gives the message's part and, where it is
known, where the document stands in it: a MIME part's body as written
(`Loc.Offset`/`Length`), an Outlook attachment's storage in the compound
file (`Loc.Path`, as `__attach_version1.0_#00000000`). The block of a
picture the message shows names its document in `Attrs["child"]`, its
number among the document's children.

For a single message (`.eml`, `.msg`), `Metadata` has the subject as
`Title`, the From header as the one entry of `Authors`, the date as
`Created`, and every header in `Extra` under its lowercase name (a header
given more than once has its values joined by `\n`). For `.msg`, `Extra`
holds the transport headers Outlook keeps, `message-class` and
`message-id`; for a TNEF stream, `message-class` and `message-id`.

The `Date` header is read as RFC 5322 writes it (section 3.3, and the
obsolete forms of section 4.3), and `Created` keeps the offset it gives.
The result does not depend on the machine's time zone: a zone given by
name is read only where the RFC defines the name, at the offset the RFC
gives it (`UT` and `GMT` +0000, `EST` -0500, `EDT` -0400, `CST` -0600,
`CDT` -0500, `MST` -0700, `MDT` -0600, `PST` -0800, `PDT` -0700), or
where it is `UTC` (+0000: not in the RFC's list, but a name with one
meaning), in any case of letters, and the military zones of one letter
(`A` to `I`, `K` to `Z`) as +0000, as the RFC says of them. A date with
any other zone name (`CET`, `BST`, `IST`: names whose offset depends on
where they are used; `GMT+1` and the like, which as the name of a zone
is also an hour behind UTC), with no zone, or in another form
(`14/12/2026 10:00`, `2026-12-14T10:00:00Z`) is not read: `Created` is
left empty, the value stays as written in `Extra["date"]` and in the
headers block, and the message carries `input.repaired` (info), in the
words go-fast-ooxml and go-fast-pdf use for a date they cannot read. In a
mailbox the metadata is the file's and no message's `Date` is read; an
Outlook message's date is a property stored in UTC.

### Bodies

- **text/plain** becomes blocks. Paragraphs are separated by blank lines;
  a line break inside a paragraph is kept as `\n`, since in plain-text
  mail the line breaks are what the reader sees. `format=flowed` (RFC
  3676) is joined, with space-stuffing and `delsp` undone. Lines quoted
  with `>` are `quote` blocks whose `Level` is the depth of quoting. The
  signature, after a line `-- `, is kept as paragraphs with
  `Attrs["role"] = "signature"`. A line `--` without the space after it
  is taken as the separator too, as mail programs and gateways that
  strip the space at a line's end leave it: the first line that is `-- `
  or `--` and is not quoted begins the signature, and the line itself
  gives no block. The same rule runs wherever text is read as a plain
  body: on a calendar's `DESCRIPTION` and `COMMENT` and a contact's
  `NOTE` too. A text/plain part with `Content-Disposition:
  inline` after the first is extracted the same way.
- **text/html** goes to `ExtractChild`.
- **multipart/alternative**: the first text/plain alternative gives the
  blocks; every other alternative goes to `ExtractChild` (another
  text/plain one is read by this library, as the body is, into an
  embedded document of format `txt` with one part of kind `body`:
  quotes, the signature and `format=flowed` are read in every
  text/plain that is not an attachment), and the part
  carries `email.alternatives`, since a mail program may show the HTML
  instead and it can say something else. Without a text/plain alternative
  each alternative is an embedded document only.
- **image/\*** parts a mail program shows in the message (not
  `Content-Disposition: attachment`, and not inside an alternative that
  does not give the blocks), and Outlook attachments of an image type
  left out of the attachment list (`PR_ATTACHMENT_HIDDEN`: pictures shown
  in the body), are `image` blocks at their
  place, unless `Options.Images` is `ImagesNone` (below). The block's text is the
  `Content-Description`, `Attrs["name"]` the file name, `Image.ID`
  `cid:` and the `Content-ID` without its angle brackets
  (`PR_ATTACH_CONTENT_ID` for Outlook), the address an HTML body refers
  to the picture by, so that the picture go-fast-html gives in the HTML
  child has the same ID (as in MHTML; one longer than 2,048 bytes is
  `sha256:` and a hash of it, as there); without a Content-ID, or where
  the document gave that ID to other bytes (in a mailbox), `sha256-` and
  24 hex digits of the bytes' SHA-256. The picture in the HTML child has
  that ID then too: an address is that of a picture of the message
  itself, else of the message it is embedded in, or of an earlier one of
  the mailbox. Then the pixel size read
  from the header of a PNG, JPEG or GIF, and with `ImagesData` the bytes,
  at the first block that shows the picture: those attached, but for
  two kinds of picture (next). Each is an embedded document as well.

  A picture is given as a browser shows it, and go-fast-html gives one in
  an HTML body alike (go-fast-core's README, Images). A JPEG or PNG whose
  EXIF data states how it is to be turned, as cameras write it, is given turned or
  mirrored so: `Image.ID` has the position after it (`cid:p@x-r90`) and
  `Width` and `Height` are those of the picture as it is shown, with
  `ImagesMeta` too. The picture that go-fast-html gives in the HTML child
  has that ID as well, and the size the page gives it; `image-orientation`
  in the HTML is not followed for an attached picture. A JPEG of four
  inks (CMYK) is given as an RGB JPEG, with the same ID. A JPEG is written
  at quality 92, and what is written no longer states an orientation. One
  that cannot be decoded, or that a limit leaves no room for, is given as
  it is attached, with `image.as_stored`. Pictures are made several at a
  time, with `Options.Workers` as many at most (all the CPUs by default),
  and the document is the same with any number.

  With `ImagesNone` there are no `image` blocks, and a picture's
  description is kept, as go-fast-core has it for an image's alternative
  text: a `note` where the `image` block would stand, with the same
  location, its text the `Content-Description` (cut at the same 4,096
  bytes), `Attrs["type"] = "attribute"` and `Attrs["attribute"] =
  "Content-Description"`, the header field's name as RFC 2045 writes it.
  A picture with no `Content-Description`, or an empty one, gives no
  note. The `Content-Description` is the only text of a picture this
  library reads: an Outlook attachment and a contact's photo or logo
  have none, so they give nothing with `ImagesNone`; the `alt` of a
  picture in an HTML body is read by the HTML child's extractor. The
  pictures are embedded documents as with images on.
- **multipart/related** (RFC 2387): the parts its root (the part the
  `start` parameter names, else the first) refers to by `cid:` in its
  HTML are the page's resources: extracted as embedded documents and not
  named on the `Attachments:` line, as a mail program shows them in the
  page and not as attachments. A part the HTML does not refer to, or one
  with `Content-Disposition: attachment`, is named there. A `cid:`
  address refers to the part whose `Content-ID` it is, exactly, once its
  percent escapes are undone (RFC 2392), as go-fast-html reads a saved
  web page: `cid:logo10@x` does not refer to a part `<logo1>`, and
  `cid:photo%201@x` refers to `<photo 1@x>`. The addresses are taken
  from the HTML as it is written, each to the end of the attribute value
  it is in (the matching quote, else white space or `>`; the `)` of a
  style sheet's `url( )`); character references in an address (`&#64;`)
  are not decoded, where go-fast-html, which reads the page's elements,
  decodes them. The HTML is read once for this, however many parts the
  body has.
- **winmail.dat** (`application/ms-tnef`, or a part of that name, that
  begins with the TNEF signature; [MS-OXTNEF]) is where Outlook puts a
  message's RTF body and its attachments. It is read by this library,
  through `ExtractChild` all the same (so the depth limit and budgets
  apply), into an embedded document of format `tnef`: one `message`
  part with the subject as heading and the plain body (`PR_BODY`, or the
  old `attBody` in its code page) as blocks; the HTML and compressed RTF
  bodies, the attachments and attached messages (read recursively) as its
  own embedded documents, as for an Outlook message. The message class
  is `PR_MESSAGE_CLASS`, or the older attribute `attMessageClass`, its
  older names given as those they stand for
  (`IPM.Microsoft Schedule.MtgReq` is `IPM.Schedule.Meeting.Request`).
- **Delivery reports** (`multipart/report`, RFC 6522; a bounce): the
  delivery status (`message/delivery-status`, RFC 3464, and
  `message/global-delivery-status`, RFC 6533) and the header of the
  message returned (`text/rfc822-headers`, and `message/global-headers`)
  are read by this library, through `ExtractChild` all the same, each
  into an embedded document of format `eml` with one `message` part,
  its media type the part's. The header returned is read as a message's
  header is: the subject is the heading, the headers a mail program
  shows are the `headers` block, every field is in the metadata. The
  delivery status, groups of fields separated by blank lines (the
  report's, then each recipient's), gives a paragraph a group, one
  `Name: value` a field (unfolded and decoded, as the headers note
  writes them; a field with no value as `Name:`), its `Loc` the group's
  fields; every field is in `Metadata.Extra` by its name in lowercase,
  the values of a name given in several groups joined by `\n` in order.
  A line in it that is not a field is kept as text, with what follows it
  to the next blank line, as a paragraph of its own, and the part
  carries `input.repaired` (info). Each is named on the `Attachments:` line as
  any `message/` part, or a `text/` part with a name, is. An attachment
  of an Outlook message or of a TNEF stream whose media type
  (`PR_ATTACH_MIME_TAG`) is one of these four is read in the same way,
  giving what the same bytes give in a MIME message, its `Loc` offsets
  in the attachment's data, and is named on the `Attachments:` line as
  any attachment is.
- **message/rfc822** and every other part go to `ExtractChild`, named by
  their `filename` or `name` parameter.
- **Outlook:** `PR_BODY` gives the blocks; `PR_HTML` (as `text/html`, with
  the charset of `PR_INTERNET_CPID`) and `PR_RTF_COMPRESSED`, decompressed,
  (as `application/rtf`) go to `ExtractChild`, with `email.alternatives`
  when there is more than one. A compressed RTF body that is cut short
  (its stream has fewer bytes than its header states, or ends before the
  size of RTF its header states) is handed on as far as it goes, and the
  message carries `input.repaired` with the bytes there and the bytes
  stated; go-fast-rtf says of the RTF itself that it ends inside a
  group.

### Character sets

Character sets are decoded by go-fast-core's `charset`, the series' shared
decoder, in headers, encoded words, text/plain bodies and the 8-bit
strings of `.msg` and TNEF by their code page: UTF-8 and UTF-16, the
WHATWG Encoding Standard's single-byte encodings (windows-874, windows-1250
to 1258, Mac OS Roman, ISO-8859-2 to 16, KOI8-R, KOI8-U, IBM866,
x-mac-cyrillic), the DOS code pages 437 and 850 (`ibm437`, `cp850`, ...),
Shift_JIS (code page 932), GBK and GB2312 (936), EUC-KR
(949), Big5 (950, with the HKSCS pairs 950 leaves undefined), GB18030,
EUC-JP and ISO-2022-JP, by the Encoding Standard's labels and the names
mail programs use (`cp1251`, `latin9`, ...). ISO-8859-1, ISO-8859-9 and
ISO-8859-11 (TIS-620) are decoded as windows-1252, windows-1254 and
windows-874, as the Encoding Standard does. Two readings are mail's own:
text labelled US-ASCII, or not labelled, that is valid UTF-8 is read as
UTF-8, and `utf-16` without a byte order mark is big-endian (RFC 2781).

Where a set leaves a byte or a pair undefined, the decoding is the
Encoding Standard's: a byte 0x80 to 0x9F a single-byte code page leaves
undefined is the code point of the same value (0x81 in windows-1252 is
U+0081), which in text follows the rule for U+0080 to U+009F below; any other byte or pair that
makes no character, and a lead byte at the end of the text, are U+FFFD
with a `text.unmapped_glyphs` warning that names the set. A character set
that is not decoded (UTF-7, ...) is not guessed at: bytes outside ASCII
become U+FFFD with the same warning (none when the text is all ASCII,
since then nothing is lost). The tables' sources are in go-fast-core's
NOTICE.

**A code point from U+0080 to U+009F is read as the windows-1252
character of its value**, as in every go-fast library (go-fast-core's
README, Text conventions): U+0080 is the euro sign, U+0092 the
apostrophe, U+0085 the ellipsis, which is text and not white space or a
line end, and the five windows-1252 leaves undefined (U+0081, U+008D,
U+008F, U+0090, U+009D) are U+FFFD; none is removed. Text has one when
it is written as the code point itself (in UTF-8 or UTF-16, a `.msg`'s
strings among them), or when a byte decodes to one: the undefined bytes
above, and 0x80 to 0x9F in a set that has no characters there, such as
ISO-8859-2. The bytes 0x80 to 0x9F of text declared
windows-1252 or ISO-8859-1 are windows-1252 characters as decoded, and
no such code points. `text.c1_read_as_windows_1252` gives the counts.

In a `.msg`, 8-bit strings are read in `PR_MESSAGE_CODEPAGE`, else in
`PR_INTERNET_CPID`. When that is UTF-8 and a string is not valid UTF-8,
or is ISO-2022-JP and a string has a byte past ASCII, which that set does
not have, it is read in the ANSI code page of the message's locale
(`PR_MESSAGE_LOCALE_ID`, by primary language: windows-1250 to 1258, 874,
Shift_JIS for Japanese, EUC-KR for Korean; for Chinese by region, Big5 or
GBK), as Outlook writes them.

## Content lines (calendars and contact lists)

Both formats are read by one parser of content lines (RFC 5545 section
3.1, RFC 6350 section 3.2, and vCard 2.1 and vCalendar 1.0 as phones and
Outlook write them):

- Lines end with CRLF, LF or CR. A line end followed by one space or tab
  is removed (unfolding). A quoted-printable value (vCard 2.1, vCalendar
  1.0) continues across a line that ends with `=` (a soft line break),
  except onto a line that begins `BEGIN:` or is `END:` and the name of an
  open component (in any case): phone exporters end a value with `=`, and
  that line ends the value instead (counted as `input.repaired`).
- `[group.]NAME[;PARAM=value[,value]...]:value`; names in any case;
  quoted parameter values; RFC 6868 caret escapes; vCard 2.1 parameters
  without a name (`TEL;CELL;PREF`) are TYPE values, and
  `QUOTED-PRINTABLE`, `BASE64`, `B`, `7BIT` and `8BIT` written that way are
  the ENCODING.
- `ENCODING=QUOTED-PRINTABLE` and `ENCODING=B`/`BASE64` are decoded within
  the decode budget; `CHARSET=` is the value's character set. A value
  without one that is not UTF-8 is read as a message's text that declares
  none (`Extractor.Charset`, else the set the bytes are certainly in, with
  `text.encoding_detected`).
- TEXT values are unescaped (`\\`, `\;`, `\,`, `\n`, `\N`); `N`, `ADR`,
  `ORG` and `GENDER` are split at unescaped `;`, lists (`CATEGORIES`,
  `NICKNAME`, the components of `N`) at unescaped `,`, always before
  unescaping, so an escaped separator is content (`N:O\,Brien;Pat` is
  `Pat O,Brien`).
- Recovery, each reported once per document with a count as
  `input.repaired` (info): an `END` that matches no open component is
  skipped; a component with no `END` ends where the component around it
  ends, or at the end of the file; a line that is not a content line (no
  colon, or no name before it, as Outlook writes a description with bare
  line breaks) continues the value of the property before it, joined with
  a line break.

## How a calendar maps

A calendar is one part of kind `body` (`Options.Parts` selects part 1 only,
as for an `.eml`). `Metadata.Title` is `X-WR-CALNAME`,
`Metadata.Application` is `PRODID`, and every other property of
`VCALENDAR` is in `Extra` under its lowercase name (a repeated name has
its values joined by `\n`). `Extra["timezones"]` holds the `TZID` of each
`VTIMEZONE`; nothing else of a time zone is read (its properties and its
`STANDARD` and `DAYLIGHT` components are rules for computing times).

Each `VEVENT`, `VTODO`, `VJOURNAL`, `VFREEBUSY`, `VAVAILABILITY` (and any
other component of the calendar), in file order, then the components
nested in it other than alarms (`AVAILABLE`), gives:

1. A `heading` of level 1: `SUMMARY`.
2. A `paragraph` of details, one `Label: value` line each, in this order:
   `Start` (DTSTART), `End` (DTEND), `Due`, `Duration`, `Completed`,
   `Repeats` (RRULE as written, several joined by `; `), `Location`,
   `Organizer`, `Attendees` (joined by `, `), `Status`, `Categories`,
   `URL`, `Free/busy`, and an `Alarm` line per `VALARM` (its `TRIGGER` as
   written, then its `DESCRIPTION` or `SUMMARY`). A person is
   `CN <address>`, or the address, without `mailto:`. Dates are ISO 8601:
   `20261125T100000Z` is `2026-11-25T10:00:00Z`, a local time with a TZID
   is `2026-11-25T10:00:00 (Europe/Paris)`, a DATE is `2026-11-25`; a
   value that does not parse stays as written. A line `Attachments: ...`
   names the inline attachments.
3. `DESCRIPTION` and `COMMENT`, each in file order, as paragraphs split at
   blank lines with their line breaks kept, as a plain body: quoted
   lines and the signature separator (a line `-- ` or `--`) are read in
   them as in a message's text, so what follows such a line has
   `Attrs["role"] = "signature"`.
4. Embedded documents: `X-ALT-DESC;FMTTYPE=text/html` (Outlook's HTML
   description) as `text/html; charset=utf-8`, with `email.alternatives`
   when there is a DESCRIPTION too; an `ATTACH` with inline data, named by
   `X-FILENAME` or `FILENAME`, of type `FMTTYPE` or
   `application/octet-stream`. An `ATTACH` given by a URI is
   `input.external_reference` (nothing is fetched).

The first block of a component carries in `Attrs` every property not
used above, under its lowercase name, as written after unescaping (a
repeated name joined by `\n`; base64 data as written): `uid`, `dtstamp`,
`exdate`, `x-...`, an `ATTACH` URI, an empty value. A grouped property
keeps its group in its key (`item1.x-abrelatednames`), so it lines up
with the group's other properties (`item1.x-ablabel`). A `VALARM`'s
properties other than those used in its line are there as
`alarm.<name>` (`alarm.action`). `Attrs["component"]` is the component's
kind (`vevent`), and `Attrs["children"]` the indexes in
`Document.Children` of the documents that came from it. A property whose
key would be one of the library's own (`component`, `children`, and in
`Extra` `cards` and `timezones`) is kept under `property.` and its key
(`property.component`).

Every parameter of every property, used in the text or not, is there
too, under the property's key, a dot and the parameter's lowercase name:
`attendee.partstat`, `attendee.cn`, `dtstart.tzid`,
`x-apple-structured-location.x-address`, `adr.label`,
`alarm.trigger.related`. Several values of one parameter are joined by
`,` as written, a parameter given more than once (two attendees) by
`\n`; values are as the parameter gives them, with RFC 6868's `^n`, `^^`
and `^'` decoded. `ENCODING` and `CHARSET` (instructions for decoding)
are not kept, nor a card's `TYPE` values written in its details line.
The parameters of a calendar's own properties are in `Extra` the same
way.

Every block has `Loc.Anchor` = the component's `UID`, and
`Loc.Offset`/`Length` = the bytes it came from: the heading, `SUMMARY`'s
line(s); the details, the component from `BEGIN` to `END`; a paragraph,
its `DESCRIPTION`'s or `COMMENT`'s lines.

The heading is the first `SUMMARY` that is not empty; an empty one is in
the attributes. A component whose only text is an embedded document (an
HTML description, inline attachments) gets its details paragraph with
the line `Attachments: ...`, the HTML description named `(text/html)`,
so its attributes and `Attrs["children"]` have a block.

A component with no text at all (no summary, no details, no description,
no attachment, no HTML description) gives no block, so its attributes
have no place: such
components are counted in one `email.component_without_text` warning
(severity warning: their properties are left out of the output) with
their kinds. The part has `part.no_text` only when the whole
calendar gives no block.

## How a contact list maps

A contact list is one part of kind `body`. `Metadata` takes nothing from
the cards (a file holds many people); `Extra["cards"]` is their number,
and a property outside any card is in `Extra` too. Each `VCARD`, in file
order (a card nested in one, a vCard 2.1 `AGENT`, after it), gives:

1. A `heading` of level 1: `FN`; without it, the components of `N` in
   the order prefix, given, additional, family, suffix; without either,
   the first component of `ORG`.
2. A `paragraph` of details, one `Label: value` line each, in this order:
   `Organization` (ORG's components joined by `, `), `Title`, `Role`,
   `Nickname`, `Email`, `Phone` (TEL), `Address` (ADR's non-empty
   components joined by `, `), `URL`, `Birthday`, `Anniversary`, `Gender`,
   `Categories`, `IMPP`. TYPE values follow in parentheses, lowercase
   (`Phone: +33 1 23 45 67 89 (cell, pref)`); Apple's label of a group
   (`item1.X-ABLabel:_$!<Mobile>!$_`) counts as a TYPE (`mobile`), a label
   of the user's own as written.
3. `NOTE`: paragraphs, as a calendar's DESCRIPTION.
4. `PHOTO` and `LOGO` with inline data (base64, or a `data:` URI): an
   `image` block as a message's inline picture (ID from the bytes, pixel
   size, the bytes with `ImagesData`; no block with `ImagesNone`, and no
   note either: a vCard gives a picture no text). Given by a
   URI: `input.external_reference`, and the URI in the attributes.

Every other property (`uid`, `rev`, `prodid`, `version`, `key`, `n` when
FN is the heading, `x-...`; a grouped one under its group,
`item1.x-abrelatednames`, beside its `item1.x-ablabel`), and every
parameter (`adr.label`, `tel.pref`; TYPE values not in the details
line), is in the attributes of the card's first block as for a
calendar, with `Attrs["component"] = "vcard"`;
`Loc.Anchor` and `Loc.Offset`/`Length` as for a calendar (the details
paragraph spans the card).

## How an Outlook item maps

A calendar item (an appointment, a meeting request, response or
cancellation, a changed occurrence of a repeated one), a task, a contact
or a contact list, in a `.msg` or a TNEF stream, is a message, known by its
message class (`IPM.Appointment`, `IPM.Schedule.Meeting.*`,
`IPM.OLE.CLASS.{00061055-0000-0000-C000-000000000046}`, `IPM.Task`,
`IPM.TaskRequest.*`, `IPM.Contact`, `IPM.DistList`). It is read as one,
and its details are a `paragraph` after the headers, one `Label: value`
line each, with `Attrs["component"]` = `calendar_item`, `task`, `contact`
or `contact_list`. The labels are those of a calendar and a contact list
where they have one. What the item does not hold has no line.

- **Calendar item:** `Start`, `End`, `Time zone` (as the file names it,
  where it does not hold its rules), `Proposed start`, `Proposed end`,
  `Repeats`, `Repeats until`, `Not on` (occurrences cancelled), `Changed`
  (the occurrence, then `to` and its new start if it was moved),
  `Location`, `Status` (`cancelled`), `Response` (`accepted`,
  `tentative`, `declined`), `Show as` (`free`, `tentative`, `busy`,
  `out of office`, `working elsewhere`), `Categories`, `Companies`,
  `Billing`, `Mileage`, `Alarm`. The organiser and those invited are the
  message's `From`, `To` and `Cc`.
  A time is given in the zone whose rules the item holds, with its
  distance from UTC and the name Windows has for the zone:
  `2026-03-08T01:30:00-05:00 (Eastern Standard Time)`; in UTC without
  them. The start and the end of an item of whole days are dates, the end
  the day after the last, as in a calendar (`DTEND`); without the zone's
  rules they are times in UTC, followed by `(all day)`.
  `Repeats` is the file's own description, in the language of who wrote it
  (`every Monday and Thursday from 10:30 PM to 11:00 PM`), or, where it has
  none, the pattern written as an `RRULE`
  (`FREQ=WEEKLY;BYDAY=FR;UNTIL=20231231`). The dates of the occurrences are
  in the item's own time zone. The changed ones are attached messages, with
  details of their own.
- **Task:** `Start`, `Due`, `Completed`, `Repeats`, `Not on`, `Changed`,
  `Status` (`not started`, `in progress`, `completed`,
  `waiting on someone else`, `deferred`), `Complete` (per cent), `Owner`,
  `Assigned by`, `Estimated work`, `Actual work` (minutes), `Categories`,
  `Companies`, `Billing`, `Mileage`, `Alarm`. A date is one where the file
  has midnight, else the time as it has it, in UTC.
- **Contact:** `Name` (where it is not the subject), `Organization`
  (company, department), `Title`, `Nickname`, `Email` (three),
  `Phone` with its kind (`+33 1 23 45 67 89 (work)`; `work, fax`),
  `Address` with its kind (`work`, `home`, `other`): as the file has it
  written out, its lines joined by `, `, then the street, city, state,
  postal code and country it holds beside it and that are not in it;
  `URL`, `Birthday`, `Anniversary`, `Gender`, `IMPP`, `Profession`,
  `Office`, `Manager`, `Assistant`, `Spouse`, `Children`, `Hobbies`,
  `Referred by`, `Account`, `Customer ID`, `Government ID`,
  `User field 1` to `4`, `Categories`, `Companies`, `Billing`, `Mileage`.
- **Contact list:** a `Member` line each, `Name <address>`; `Categories`,
  `Companies`, `Billing`, `Mileage`.

A number the format gives no word for is given as it is (`Status: 9`).

## What the file declares

The go-fast libraries report what a file declares about the display of
its content (`Display`: `hidden`, `no_ink`); they do not judge whether
text is visible or harmful, and the absence of a reason says nothing
about either. Threat detection is outside these libraries.

**This library reports no display reason.** Email declares none of its
own:

- Headers a mail program does not show (`X-*`, `Received`, `Reply-To`,
  `Message-ID`, the MIME headers, Outlook's transport headers), the MIME
  preamble and the epilogue are not unshown content: they keep their
  provenance. Headers are in `Metadata.Extra` (a single message) or a
  `note` of type `headers` (a mailbox); the preamble and epilogue are
  `note`s of type `mime_preamble` and `mime_epilogue`. Whatever their
  length or content. (Being stored data, as the preamble and epilogue
  are, see `-stored` above, is no display reason either.)
- A text/plain body declares nothing about display.
- HTML and RTF bodies, and every attachment, go to `ExtractChild`; their
  extractor reports what their format declares.
- `PR_ATTACHMENT_HIDDEN` (Outlook, TNEF) sets no reason: it leaves an
  attachment out of the attachment list, usually a picture shown in the
  body. The attachment is extracted, and not named on the `Attachments:`
  line.
- An alternative body that is not the text/plain one is an embedded
  document; `email.alternatives` on the part says the message has
  alternatives, since a mail program may show the other one.

Colour, size, position, overlap and the length of unshown data are not
judged. Characters are kept as they are, within core's text conventions:
zero-width characters, Unicode tag characters, bidirectional controls and
variation selectors are in the text of headers, metadata, notes and
bodies unchanged.

## Warnings

Warnings state facts about extraction (damage, limits, unsupported
features); none is about unshown content. As go-fast-core's README asks,
a code is raised once per message (or calendar, or contact list), with
`limit.exceeded` the exception: one for each bound reached. A warning
that can be given for many values (character sets, transfer encodings,
media types, places outside the message, sets of alternatives) gives the
number of distinct values and the first eight (for places outside the
message, the number of places: see below); a bound that cuts many items
is reported with their number. Where one code stands for events of
several kinds (a header repaired and a multipart body with no closing
boundary), its message names each, numbered: `(1) ...; (2) ...`, and its
severity is the highest of theirs.

| Code | When |
|---|---|
| `email.alternatives` (warning) | The message has alternative bodies |
| `text.unmapped_glyphs` | A character set not decoded, bytes not valid in the one declared, or bytes outside ASCII in text that declares no set and whose set is not certain |
| `text.encoding_detected` | Text that declares no character set (or US-ASCII) and is not UTF-8 was read in the set recognised from its bytes, which the message names; one warning per message, listing the sets when there are several |
| `text.control_characters_removed` | Control characters with no meaning as text (the C0 controls and U+007F) were removed from the message (info), after decoding: "2 control characters with no meaning as text were removed from the message". Tab and line ends are not counted, nor is a code point from U+0080 to U+009F, which is not removed (next row). Counted in every text the document gives: the body (text/plain, an Outlook body, the preamble and epilogue), the header fields and the mailbox's `From ` line, the names of attachments, the descriptions of pictures, the properties and parameters of a calendar or a contact. Each is counted once, though the metadata and a block both give it, and only as far as it is given: not what a bound or the limit on text leaves out, nor a name given nowhere. The text of a warning and a media type are not counted. An HTML, RTF or other body handed to `ExtractChild` is counted by its extractor, on its own document. The message names what was read: "the message", "the calendar", "the contact list", "the text", "the delivery report". Terminal colour codes in build logs are the usual source: their ESC is removed |
| `text.c1_read_as_windows_1252` | Code points from U+0080 to U+009F were read as the windows-1252 characters of their values, and those of the five values windows-1252 leaves undefined were replaced by U+FFFD (Character sets, above; warning: the text is one of two ways the input can be read). Counted in the same texts as the row above, and the message names what was read in the same way, in go-fast-core's words (`C1ReadAsWindows1252Message`): "3 characters in the range U+0080 to U+009F in the message were read as the windows-1252 characters they stand for (U+0080, for example, as the euro sign); 1 more with no windows-1252 character was replaced by U+FFFD" |
| `input.repaired` | Blank lines or text before the header of a file's message (info; What is read, above); a header section ended by a line that is not a header; a `Date` header that is not a date that can be read, kept as written in `Metadata.Extra["date"]` (info; a single message); lines of a delivery status report that are not header fields, read as text (info); a multipart body without closing boundary or without any boundary; base64 with characters outside its alphabet; a part whose transfer encoding is not base64, quoted-printable, 7bit, 8bit or binary, read as it is (severity warning: its text may be wrong); an unreadable compressed RTF body; a compressed RTF body cut short, read as far as it goes (the stream has fewer bytes than the compressed size its header states, or gives fewer bytes of RTF than the raw size it states; the message gives both counts; severity warning); a damaged TNEF stream (cut short, a wrong checksum, an unreadable property list); an Outlook compound file whose short streams cannot be read (the properties in them are missing; severity error); an Outlook property stream the compound file cannot give in full, as one that states more bytes than the file has or whose sectors lie past the file's end (what cannot be read is missing; severity error; the streams named by their paths, once per part); in a calendar or contact list, an unmatched `END`, a missing `END`, lines that are not content lines (see Content lines) |
| `input.external_reference` | An Outlook attachment by reference names a file outside the message; a `message/external-body` part names content elsewhere (its URL or file is in the message; nothing is fetched); a calendar's `ATTACH` or a card's `PHOTO` or `LOGO` is given by a URI. Worded by go-fast-core's `ExternalReferenceMessage`, as in every go-fast library (each format has one of the three kinds): `1 reference to a file or address outside the document (an attachment's path: "C:\\a.doc"); nothing was fetched`, or `2 references to files or addresses outside the document (attachments' paths: "C:\\a.doc"; "C:\\b.doc"); nothing was fetched`. The number is of places, as core's README counts them: each attachment, part or property that refers outside counts, the same path or address given twice counting twice; the first eight distinct values are named, followed by "and others" when there are more. The count has no bound |
| `image.as_stored` (warning) | With `ImagesData`, a JPEG or PNG that a browser shows turned or mirrored, or a JPEG of four inks, is given as it is attached, as it is damaged, or a limit leaves no room for it |
| `input.unread_content` | A part of the details of an Outlook item (How an Outlook item maps, above) that cannot be read: how a calendar item or a task repeats, in a pattern of another calendar than the Gregorian, counted from the day a task was done, or that does not hold together ("1 calendar item's repetition"); the members of a contact list that are only pointed to in an address book the file does not hold ("2 contact list members"); or all that is in named properties, in a file that has some and does not say which they are ("1 calendar item's time and place", "1 task's dates and status", "1 contact's details", "1 contact list's members"). Worded by go-fast-core's `UnreadContentMessage` as in every go-fast library |
| `limit.exceeded` (error) | Any limit below, and the fixed bounds after it |
| `part.no_text` (info) | A message, calendar, contact list or delivery status report with no text at all: nothing is missing from the output |
| `email.component_without_text` (warning) | Components of a calendar or contact list with no text give no block, so their properties are not in the output; the count and the kinds |

## Errors

The errors are listed at `Extractor.Extract`. When `Extract` fails because its input could not be read, `errors.Is` finds both `ErrMalformed` and the reader's own error; when the context is done, the error is the context's. The library sets no limit of time of its own: a program sets one by giving `Extract` a context with a deadline (`context.WithTimeout`), and a service that reads untrusted files must.

## Limits

| Limit | Default | What happens |
|---|---|---|
| `Limits.MaxInputBytes` | 16 GiB | `ErrLimitExceeded` |
| `Limits.MaxDecodedBytes` | 2 GiB, shared with embedded documents; in an Outlook message, every byte read from a property stream counts, since streams can share sectors | Later parts are listed, not read |
| `Limits.MaxTextBytes` | core's: 256 MiB and 8 times the size of the file, shared with embedded documents; each message of a mailbox takes `BlockCost` | The part is cut; its later embedded documents are listed, not read (an Outlook attachment's data is not read either: it is listed with its size); later messages of a mailbox are not read |
| `Limits.MaxParts` | 1,000,000 messages in a mailbox | The first are read |
| `Limits.MaxDepth` | core's 4 | Deeper documents are listed, with `limit.exceeded` (an Outlook attachment's data is then not read: it is listed with its size) |
| `Extractor.MaxMessageBytes` | 256 MiB held in memory for one message | The message, or an Outlook property, is read to that length |
| `Extractor.MaxHeaderBytes` | 1 MiB per header section | The section is cut |
| `Extractor.MaxMIMEDepth` | 32 nested multiparts | Deeper ones are not read |
| `Extractor.MaxMIMEParts` | 10,000 MIME parts per message | The rest are not read |

A message is held in memory, with at most one decoded part beside it. A
message of more than 8 MiB (a smaller one is read into a buffer reused
from one message to the next) is let go as soon as nothing still to be
read is in it: once its last part is decoded from base64 or
quoted-printable and handed on, or once a text body is decoded into
text, so that it is not held beside the text or the part. A text body
whose blocks' places are found through its bytes as written (one in
quoted-printable or base64, or in a character set other than UTF-8)
holds them until the places are found. Text that needs no cleaning is
not copied to be cleaned. A
message embedded in another (`message/rfc822`), when the child extractor
hands this library the reader it was given, is read where it is, in the
bytes of the message it is in or of its decoded part, not copied again. A mailbox is scanned a line at a time and read one message
at a time.

Fixed bounds on what goes into the output, each reported with
`limit.exceeded` (severity error), once per bound and message with a
count, where it cuts:

- A part name, made from the subject: 4,096 bytes, cut on a character
  boundary (the heading has the subject in full).
- An attachment's file name, which is also the name of its embedded
  document: 4,096 bytes. A longer one is cut in the middle; its extension
  is kept.
- RFC 2231 pieces numbered above 999, of the parameters this library
  reads, are not read.
- An encoded word: 4,096 bytes of encoded text and a character set name
  of 100 bytes. A longer one is left as written.
- A mailbox `From ` line: its first 1,024 bytes in the headers note, of
  the line as written and of its text, which can be longer.
- An image description: 4,096 bytes.
- The character set name passed on in the media type of an embedded
  document: 63 bytes (the longest registered name is 45). A longer one is
  not passed on.
- Outlook messages: 10,000 recipients and 10,000 attachments; 65,536
  entries in the property stream of a message, recipient or attachment
  (the fixed-length values past them, such as dates, numbers and flags,
  are not read); and the bounds of a header section for the transport
  headers. A compound file with more than 262,144 directory entries is
  refused with `ErrLimitExceeded`.
- TNEF streams: 10,000 attachments, and 10,000 properties in a list, with
  10,000 values of those that have several. In an Outlook message, 10,000
  values of one property.
- Calendars and contact lists (held in memory whole, up to
  `Extractor.MaxMessageBytes`): components nest at most 32 deep
  (`MaxComponentDepth`; deeper ones are skipped with what is in them); a
  content line, unfolded, is cut at 1 MiB (`MaxContentLineBytes`, which
  also bounds an inline photo or attachment); one component, and the
  calendar's own properties, hold at most 100,000 properties and nested
  components (`MaxComponentItems`; a `VCALENDAR` nested inside an event
  is one of the event's components, counted with it). The attributes of a component count
  in the text budget.

Bounds on data used only inside the library, which lose nothing that
would be in the output and need no warning:

- Parameters of a header: past the 64th only `boundary`, `start`,
  `charset`, `name`, `filename`, `format`, `delsp`, `access-type`, `url`
  and `site` are read (to the end of the header); the others are not used.
- Quote depth: 64. Deeper quoting is a quote of depth 64 with the `>`
  marks beyond it kept in its text.
- Telling a message from other input: the first 64 KiB are looked at for
  a header field.
- Reading a mailbox: 64 KiB at a time; a longer line is read in pieces.
- Warnings themselves (they describe the output, they are not content):
  a warning for many values names the first 8 and counts up to 10,000
  distinct values (places outside the message are counted without a
  bound, each place once); a character set name, transfer encoding or access type
  quoted in a warning is cut to 64 bytes, the list of alternative
  bodies to 512, and a URL or path of content outside the message to
  4,096 (with a note of the cut in the warning).

## Mailboxes

A `From ` line separates messages where it begins the file or follows a
blank line. Where a message has a `Content-Length` header and the byte it
points to is the end of the file or the next `From ` line, the message ends
there (mboxcl2) and its body is taken as written. Otherwise a line that
begins with one or more `>` and then `From ` loses one `>` (mboxrd). An
mboxo file, which quotes only `From `, reads the same except that a line
that began `>From ` in the original loses its `>`: the two forms cannot be
told apart.

## Not read

- S/MIME and PGP: signed and encrypted parts are embedded documents for the
  caller's dispatcher; nothing is verified or decrypted.
- uuencoded attachments inside text bodies, `message/partial`, and
  `message/external-body` (passed on as embedded documents, never fetched).
- Outlook named properties (`__nameid_version1.0`) and multi-valued
  properties other than those of the items above (fields a user added,
  the flags and categories of a mail, a contact's name in phonetic
  script), and the CRC of compressed RTF.
- Character sets other than those above (UTF-7, ...).
- Byte offsets (`Loc.Offset`) for the blocks of a TNEF stream, and for an
  Outlook message's blocks other than its plain body's, whose streams are
  not bytes of the file in order.
