# Known Limitations

## HEIC images

HEIC is the default photo format on modern iPhones. iMessageSlurp records
full metadata (filename, size, MIME type, SHA256 hash) for HEIC attachments
but does not embed them visually in the PDF.

**Reason**: Embedding HEIC would require a CGO-dependent image conversion
library, which conflicts with the pure-Go build requirement
(`modernc.org/sqlite` was chosen specifically to avoid CGO).

**Workaround**: The HEIC file's SHA256 hash in the manifest can be used to
verify the original file independently.

## Group chats

iMessageSlurp exports conversations by contact handle (1:1 conversations).
Messages in group chats are routed through the `chat_message_join` table
rather than directly through `handle_id`, so they may not appear in
single-contact exports.

**Planned**: A future `--chat` flag will support exporting by chat
identifier, covering group conversations.

## Rich text (attributedBody)

Some iMessage messages store styled content (bold, italic, mentions, inline
attachments) in the `attributedBody` column using Apple's NSAttributedString
typedstream binary format. When a message has `NULL` in the `text` column
but data in `attributedBody`, the export shows `(no text content)`.

**Planned**: Future versions will parse the typedstream format to extract
plain text from these messages.

## Date range filtering

There are currently no `--start-date` or `--end-date` flags. All messages
for a contact are exported. For large conversation histories, this may
produce very large PDF files.

**Planned**: Date range flags will allow scoping exports to specific
incident windows.

## Page numbers

PDF pages do not currently include page numbers in the footer. This may
make it harder for forensic reviewers to reference specific pages in reports.

## Platform support

Only `darwin/arm64` (macOS Apple Silicon) is supported. The iMessage
database is a macOS-specific artifact, so Linux/Windows support is not
applicable for live database access. However, the tool can process backup
copies of `chat.db` on any platform if cross-compilation is added.
