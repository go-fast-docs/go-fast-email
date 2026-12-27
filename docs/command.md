# The command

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
| `-exclude-notes[=kinds]` | in Markdown, HTML and text, leave out notes: comments, text that tracked changes removed, speaker's notes and the rest, or only the kinds named (`=comment,deletion`); JSON always has everything |
| `-children` (default true) | in Markdown, HTML and text, include embedded documents (attachments, members), each after a line naming it; -children=false leaves them out; `-children=separate` writes each embedded document, in every format, as a document of its own after its parent, its `source.origin` saying where it stands (in JSON, one line per document) |
| `-emphasis` (default true) | in Markdown and HTML, write bold, italic, struck out, code, superscript and subscript text as such, and in Markdown escape the characters of the text that would be read as markup within a line; `-emphasis=false` leaves both out and keeps the links |

`-spans` reports bold, italic and the like, and links, as spans; it is on for
Markdown and HTML, which write them, unless `-spans=false` is given. `-images files`
saves the pictures a file holds to files, which Markdown, HTML and JSON (`src`)
link to: in the folder `-images-dir` names, which stands for `-images files`,
or beside the output, `report.images` for `-o report.md`. A picture has one
file, named after its bytes, and nothing in the folder is ever replaced
(go-fast-core's documentation, Images). The HTML body of a message links to the file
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
