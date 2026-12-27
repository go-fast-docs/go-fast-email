# Messages, mailboxes and Outlook items

How mail becomes parts, blocks and metadata.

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
  an HTML body alike (go-fast-core's documentation, Images). A JPEG or PNG whose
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
documentation, Text conventions): U+0080 is the euro sign, U+0092 the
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

## Mailboxes

A `From ` line separates messages where it begins the file or follows a
blank line. Where a message has a `Content-Length` header and the byte it
points to is the end of the file or the next `From ` line, the message ends
there (mboxcl2) and its body is taken as written. Otherwise a line that
begins with one or more `>` and then `From ` loses one `>` (mboxrd). An
mboxo file, which quotes only `From `, reads the same except that a line
that began `>From ` in the original loses its `>`: the two forms cannot be
told apart.
