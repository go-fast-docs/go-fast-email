# Using the library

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
inside one, which is a TNEF stream too (see [Bodies](messages.md#bodies); media type
`application/ms-tnef`); an Outlook message attached to an Outlook
message, which is a storage of the same file, not a file of its own
(media type `application/vnd.ms-outlook`); a text/plain alternative
that does not give the message's blocks, read as the message's own
text/plain body is (format `txt`); and the parts of a delivery report,
a bounce's delivery status and the header of the message it returns
(`message/delivery-status`, `text/rfc822-headers` and their UTF-8 forms;
see [Bodies](messages.md#bodies)). All still go through
`ExtractChild`, so that the depth limit and the budgets apply, and what
they hold goes to `Child` in turn. An attached `.eml` (`message/rfc822`)
is not one of them: it goes to `Child` like any other attachment.

## Errors

The errors are listed at `Extractor.Extract`. When `Extract` fails because its input could not be read, `errors.Is` finds both `ErrMalformed` and the reader's own error; when the context is done, the error is the context's. The library sets no limit of time of its own: a program sets one by giving `Extract` a context with a deadline (`context.WithTimeout`), and a service that reads untrusted files must.
