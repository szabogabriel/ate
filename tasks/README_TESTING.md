# Go test conventions

## Commands

- Unit tests: `go test ./...`
- Build: `go build ./...`
- Race-focused tests when available: `go test -race ./...`

## Fixtures

- Use `t.TempDir()` for filesystem tests.
- Use real directories and files rather than mocked filesystem behavior.
- Keep tests independent of the process working directory.
- Capture and restore process state only inside tests that genuinely require it.

## Scope

- CLI parsing and dispatch tests belong in `internal/cli`.
- Storage, SQLite, reconciliation, and filesystem tests belong in `internal/storage` or dedicated subpackages.
- Integration tests should build or invoke the executable and capture stdout, stderr, and exit status.
