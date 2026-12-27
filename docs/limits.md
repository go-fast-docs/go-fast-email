# Limits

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
