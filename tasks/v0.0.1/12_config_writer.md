# 12 - Implement safe configuration writes

## Goal

Support `config` updates safely and consistently with G8.

## Implementation

- [x] Add read-only listing and key lookup operations.
- [x] Allow only approved editable settings: `storage.name` and `indexing.checksum.enabled`.
- [x] Reject protected metadata changes and unknown keys.
- [x] Stage config data in the same directory, preserve file permissions, sync, and atomically rename.
- [ ] Full config/database coordination remains deferred to G8 and later database tasks.

## Acceptance criteria

- [x] Integration tests cover reads, updates, protected-key rejection, unknown keys, CRLF, permissions, and missing-config failure.
- [x] Failed writes leave the original config valid unless the filesystem itself fails during publication.
- [x] No config operation is accepted successfully after an invalid update or parse failure.

## Implementation notes

- Added `internal/storage/config_writer.go` with `ListConfigEntries`, `GetConfigValue`, `UpdateConfig`, and atomic replacement.
- Added `internal/storage/config_writer_test.go` using real temporary config files.
- Timestamp parsing now uses Go's RFC3339 parser.
