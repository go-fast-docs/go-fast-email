# Calendars and contact lists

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
