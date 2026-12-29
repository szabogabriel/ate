# 02 - Add Go test infrastructure

## Goal

Create repeatable unit and integration test conventions.

## Implementation

- Add package-level test files for CLI and storage packages.
- Use `t.TempDir()` for filesystem fixtures.
- Add helpers for creating files, directories, symlinks, nested storages, and ignore files.
- Add helpers for invoking CLI commands and capturing stdout/stderr.
- Document standard build/test commands in a repository file.

## Acceptance criteria

- [x] `go test ./...` passes.
- [x] Test conventions are documented in `tasks/README_TESTING.md`.
- [x] Temporary-directory and real-filesystem conventions are specified.
- [x] CLI unit tests capture stdout and verify success/error separation.
