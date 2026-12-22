- **A file with something before its message is read.** A file that began
  with a blank line, as archives of mailing lists give them, or with a few
  lines of text (a note of the archive) was refused as "not an email
  message": 25 of 300 `.eml` files found on the web. The message, or the
  mailbox, is now read from where its header begins, within the first 32
  lines of text; the text before it is kept as paragraphs before the
  message, a `>` before a first `From` is passed over, and
  `input.repaired` (info) says so. A file with no header of a message is
  refused as before. Indented lines before the first header field were
  passed over with nothing said: they are kept and stated in the same way.
  - New `TestMessageNotAtTheStart` and `TestNoMessage`; the first failed
    before the change.
