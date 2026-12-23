# iMessageSlurp

A forensically-sound tool to export macOS iMessage conversations to PDF.

## Overview

iMessageSlurp connects to the local macOS iMessage SQLite database and exports
conversations to PDF files with full forensic metadata. Each export includes
SHA256 hashes, timestamps, message GUIDs, and a chain-of-custody manifest
suitable for evidentiary use.

## Quick start

```bash
git clone https://github.com/asymmetric-effort/iMessageSlurp.git
cd iMessageSlurp
make build
./build/darwin,arm64/iMessageSlurp export --contact "+15551234567" --output ./export.pdf
```

## Documentation

- [Installation](docs/installation.md) — requirements, build instructions, Full Disk Access setup
- [Usage](docs/usage.md) — command reference, flags, examples
- [Forensic Integrity](docs/forensic-integrity.md) — SHA256 chain of custody, manifest format, verification
- [Development](docs/development.md) — project structure, architecture, testing, CI/CD, versioning
- [Known Limitations](docs/known-limitations.md) — HEIC, group chats, attributedBody, date filtering

## Key features

- Export single contact (`--contact`) or all contacts (`--all`)
- Read-only database access preserving forensic integrity
- PDF output with cover page, message history, and JSON manifest
- JPEG/PNG thumbnails embedded; binary files recorded with name, size, SHA256
- 100% unit test coverage with end-to-end CLI tests
- CI via GitHub Actions with CodeQL security scanning and Dependabot

## License

MIT License - Copyright (c) 2026 Asymmetric Effort LLC
