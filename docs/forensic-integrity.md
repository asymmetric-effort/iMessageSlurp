# Forensic Integrity

iMessageSlurp is designed to preserve the forensic validity of exported data
for use as evidence. Every export includes cryptographic verification,
chain-of-custody metadata, and read-only source handling.

## Read-only database access

The source iMessage database (`chat.db`) is opened with:

- **Read-only mode** (`?mode=ro` SQLite URI parameter)
- **`PRAGMA query_only = ON`** — prevents any write statements
- **`PRAGMA journal_mode = OFF`** — prevents creation of WAL or journal files

This guarantees that the export process never modifies the source evidence.

## SHA256 hash chain

Each export establishes a verifiable hash chain:

```text
Source DB SHA256
  └─► Attachment SHA256 (per file)
        └─► Export PDF SHA256
              └─► Manifest SHA256
```

1. **Source database hash** — computed immediately when the export begins,
   before any queries are executed
2. **Attachment hashes** — each attachment file is hashed as it is read
   during export
3. **Export PDF hash** — the completed PDF file is hashed after generation
4. **Manifest hash** — the JSON manifest itself is hashed and recorded on
   the final page of the PDF

## PDF structure

Each exported PDF contains:

### Cover page

- Tool name and version (semantic version + commit hash)
- Export timestamp in UTC
- Source database file path and SHA256 hash
- Source database file size
- Contact identifier
- Total message count
- Date range of exported messages
- Forensic warning banner: `FORENSIC EXPORT - DO NOT MODIFY`

### Message pages

Each message includes:

- **Timestamp** — Core Data nanosecond timestamp converted to human-readable
  format with timezone
- **Sender** — resolved contact identifier or "Me" for outbound messages
- **Text content** — full message text with Unicode preserved
- **Message GUID** — unique identifier from the iMessage database for
  cross-referencing
- **Attachment metadata** — for each attachment:
  - Filename and MIME type
  - File size (human-readable)
  - SHA256 hash
  - Embedded thumbnail (JPEG/PNG only)
  - For missing files: explicit notation that the file was not found at
    export time

Outbound messages ("Me") are visually distinguished with indentation and
color to aid readability.

### Manifest page

The final page contains the complete forensic manifest in JSON format:

```json
{
  "tool_version": "0.0.1",
  "tool_commit": "abc1234",
  "export_time": "2026-12-23T00:00:00Z",
  "source_db": {
    "type": "source_db",
    "path": "/Users/user/Library/Messages/chat.db",
    "sha256": "a1b2c3...",
    "size_bytes": 1048576
  },
  "contact": "+15551234567",
  "message_count": 42,
  "date_range": {
    "earliest": "2024-01-15T10:30:00Z",
    "latest": "2026-12-20T14:15:00Z"
  },
  "attachments": [
    {
      "type": "attachment",
      "path": "/Users/user/Library/Messages/Attachments/00/photo.jpg",
      "sha256": "d4e5f6...",
      "size_bytes": 102400
    }
  ],
  "attachment_warnings": [],
  "export_pdf": {
    "type": "export_pdf",
    "path": "./export.pdf",
    "sha256": "g7h8i9...",
    "size_bytes": 524288
  }
}
```

The SHA256 hash of the manifest JSON is printed below the manifest.

## Attachment handling

| Attachment type | Treatment |
|-----------------|-----------|
| JPEG / PNG | Embedded as thumbnail + metadata (name, size, SHA256) |
| HEIC / other images | Metadata only (name, size, SHA256) — no visual embed |
| Binary files | Metadata only (name, size, SHA256) |
| Missing files | Recorded with path and explicit "not found" notation |

When an attachment file is missing or unreadable, a warning is:

1. Printed to stderr during export
2. Recorded in the manifest's `attachment_warnings` array
3. Noted in the PDF with `[Attachment file not found at export time]`

## Verifying an export

To verify the integrity of an export after the fact:

1. Check the source database SHA256 matches the hash on the cover page
2. Check each attachment SHA256 against the manifest
3. Recompute the PDF's SHA256 and compare to the manifest's `export_pdf.sha256`
4. Recompute the manifest JSON's SHA256 and compare to the value on the last page
