# 13 - Select and integrate SQLite access

## Goal

Settle the Go SQLite dependency and establish a database package.

## Implementation

- [x] Add a provisional pure-Go SQLite driver compatible with the Go 1.24.2 floor.
- [x] Pin `modernc.org/sqlite v1.39.1` pending G9/G12 owner approval.
- [x] Add `internal/storage` database-open and close operations.
- [x] Validate database path, parent directory, symlinks, regular files, and read-only requirements.
- [ ] Final CGO, journal, locking, busy timeout, and filesystem policy remains gated by G9/G12.

## Acceptance criteria

- [x] A temporary SQLite database opens, supports queries and writes, and closes.
- [x] Read-only mode rejects writes.
- [x] Missing database, missing parent, directory, symlink, and unsupported-mode paths are rejected meaningfully.
- [x] Dependency policy is recorded in `go.mod` and this task.

## Implementation notes

- Added `internal/storage/database.go` using `database/sql` and `modernc.org/sqlite`.
- Added `internal/storage/database_test.go` for real SQLite integration behavior.
- Current provisional settings enable foreign keys and a 5-second busy timeout, but final G9 locking policy is not claimed.
