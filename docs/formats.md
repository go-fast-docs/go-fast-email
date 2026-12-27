# What is read

| Format | State |
|---|---|
| `.eml` (RFC 5322, MIME) | Headers with RFC 2047 encoded words and RFC 2231 parameters; base64, quoted-printable, 7bit, 8bit, binary; every multipart kind; text/plain bodies as paragraphs, quotes and signature; HTML bodies, alternatives, attachments and attached messages handed to the caller's extractor |
| `.mbox` | mboxo, mboxrd and mboxcl2; one part per message, read one message at a time |
| `.msg` (MS-OXMSG) | Subject, sender, recipients, dates, transport headers, plain body; HTML body and compressed RTF body (MS-OXRTFCP) handed to the caller's extractor; attachments by value, attached messages (read recursively), OLE objects and attachments by reference listed; the details of a calendar item, a task, a contact or a contact list ([How an Outlook item maps](messages.md#how-an-outlook-item-maps)) |
| `winmail.dat` (MS-OXTNEF) | Inside a message or as a file: subject, message class, plain body; HTML and RTF bodies and attachments as for `.msg`, attached messages read recursively, the details of an Outlook item |
| `.ics` (RFC 5545, vCalendar 1.0) | Events, to-dos, journal entries, free/busy and availability: summary, details, descriptions and comments, alarms; Outlook's HTML description and inline attachments handed to the caller's extractor; every other property in attributes; byte offsets and UID on every block |
| `.vcf` (RFC 6350, 2426, vCard 2.1) | Each card: name, details with their types and Apple's labels, notes, inline photos and logos as images; every other property in attributes; byte offsets and UID on every block |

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
