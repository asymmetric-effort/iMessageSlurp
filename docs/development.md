# Development

## Prerequisites

- **Go 1.27.5**
- **Node.js** (for markdownlint-cli2)
- **checkmake** (`go install github.com/checkmake/checkmake/cmd/checkmake@latest`)
- **markdownlint-cli2** (`npm install -g markdownlint-cli2`)

## Make targets

| Target | Description |
|--------|-------------|
| `make all` | Run clean, lint, test, build |
| `make clean` | Remove `build/`, coverage artifacts |
| `make lint` | Run `go vet`, `markdownlint-cli2`, `checkmake` |
| `make test` | Run unit/integration tests with >=99% coverage enforcement |
| `make build` | Build `darwin/arm64` binary to `build/darwin,arm64/` |
| `make e2e` | Run end-to-end tests (builds binary, tests CLI against mock DB) |
| `make coverage-html` | Generate HTML coverage report |
| `make setup` | Configure git hooks (run once after clone) |

## Project structure

```text
iMessageSlurp/
├── cmd/                        Cobra CLI commands
│   ├── root.go                 Root command, persistent flags, path expansion
│   ├── export.go               Export subcommand with --contact/--all/--output
│   └── version.go              Version subcommand
├── internal/
│   ├── db/                     iMessage database access
│   │   ├── db.go               Reader interface, SQLiteReader (read-only open)
│   │   ├── models.go           Message, Handle, Chat, Attachment structs
│   │   └── queries.go          SQL queries against chat.db
│   ├── exporter/               PDF generation
│   │   ├── pdf.go              PDF builder with pdfCtx error accumulator
│   │   ├── formatter.go        Timestamp/sender/text formatting
│   │   └── fonts.go            Embedded DejaVu TTF fonts (go:embed)
│   ├── forensic/               Cryptographic integrity
│   │   ├── hash.go             SHA256 file/reader/bytes hashing
│   │   └── manifest.go         Export manifest (JSON chain of custody)
│   └── attachment/             Attachment file access
│       ├── reader.go           FileSystem interface, tilde expansion, MIME detection
│       └── errors.go           Typed errors (NotFound, PermissionDenied)
├── tests/e2e/                  End-to-end CLI tests
├── testdata/                   SQL fixtures for test databases
├── docs/                       Documentation
├── VERSION                     Semantic version (single source of truth)
├── Makefile                    Build, lint, test, clean targets
├── main.go                     Entry point (ldflags version injection)
└── go.mod                      Go module definition
```

## Architecture

### Interface-driven design

Three primary interfaces enable full testability:

- **`db.Reader`** — all database operations. Production uses `SQLiteReader`;
  tests use `mockReader` or in-memory test databases
- **`attachment.FileSystem`** — file read/stat operations. Production uses
  `OSFileSystem`; tests use mock implementations
- **`forensic.HashFileFunc`** — injectable hash function for testing
  finalize error paths

### Error accumulator pattern (pdfCtx)

The PDF generation uses a `pdfCtx` wrapper around `gopdf.GoPdf` that
accumulates the first error and short-circuits all subsequent operations.
This eliminates per-call error checking boilerplate while ensuring any
gopdf failure is captured and reported.

### Dependency injection for testing

Several package-level variables are overridable in tests:

| Variable | Package | Purpose |
|----------|---------|---------|
| `sqlOpen` | `internal/db` | Mock `sql.Open` failures |
| `configureDB` | `internal/db` | Mock pragma/configuration failures |
| `UserHomeDirFunc` | `internal/attachment` | Mock home directory resolution |
| `userHomeDir` | `cmd` | Mock home directory for path expansion |
| `HashFileFunc` | `internal/forensic` | Mock file hashing for finalize errors |

## Testing

### Test categories

| Category | Location | Build tag | Description |
|----------|----------|-----------|-------------|
| Unit | `*_test.go` in each package | none | Test individual functions in isolation |
| Integration | `cmd/export_integration_test.go` | none | Test export with real SQLite databases |
| Mock | `cmd/export_mock_test.go`, `db/queries_mock_test.go` | none | Test error paths via go-sqlmock and mock readers |
| E2E | `tests/e2e/export_test.go` | `e2e` | Build binary, run CLI, verify output |

### Running tests

```bash
make test          # Unit + integration + mock (with coverage)
make e2e           # End-to-end tests
go test ./...      # All tests without coverage enforcement
```

### Coverage

Coverage is enforced at >=99% (excluding `main.go` which is a trivial
entry point). The Makefile `test` target fails the build if coverage drops
below the threshold.

## Versioning

This project uses [semantic versioning](https://semver.org/). The version
is defined in the `VERSION` file at the repository root.

- Makefile reads `VERSION` and injects it via `-ldflags`
- Git tags must match the VERSION file (prefixed with `v`)
- The `version` subcommand and `--version` flag display the build version

To release a new version:

1. Update `VERSION` file
2. Commit: `git commit -am "Bump version to X.Y.Z"`
3. Tag: `git tag -a vX.Y.Z -m "vX.Y.Z — description"`
4. Push: `git push origin main --tags`

## Git hooks

A pre-commit hook is provided in `.githooks/` that runs `go vet` and the
full test suite (with coverage enforcement) before each commit. This catches
failures locally before they reach CI.

After cloning, activate the hooks:

```bash
make setup
```

This runs `git config core.hooksPath .githooks` to point git at the
committed hooks directory.

The pre-commit hook runs:

1. `go vet ./...`
2. `go test -race -coverprofile=... -covermode=atomic ./...`
3. Coverage threshold check (>=99%)

If any step fails, the commit is rejected.

## CI/CD

### GitHub Actions workflows

| Workflow | File | Triggers | Jobs |
|----------|------|----------|------|
| CI | `.github/workflows/ci.yml` | push/PR to main | lint → test → build + artifact upload |
| CodeQL | `.github/workflows/codeql.yml` | push/PR to main + weekly | Go security analysis |

### Dependabot

`.github/dependabot.yml` auto-updates:

- **gomod** dependencies (weekly)
- **github-actions** versions (weekly)
