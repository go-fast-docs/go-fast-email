# What the file declares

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
  are, see `-stored` in [The command](command.md), is no display reason either.)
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
