# 11 - Implement INI configuration parsing

## Goal

Read and validate the `.ate/config` file.

## Implementation

- [x] Implement a dependency-free INI parser with storage and indexing section support.
- [x] Parse and validate UUID, timestamps, format version, and checksum booleans.
- [x] Preserve unknown key and section values in `Config.Extra`.
- [x] Distinguish protected metadata keys from editable keys.
- [x] Reject duplicates, malformed sections, invalid UTF-8, and keys outside sections.
- [ ] Final unknown-key and exact timestamp policy remains subject to G8 approval.

## Acceptance criteria

- [x] Unit tests cover valid config, missing keys, duplicates, malformed sections, CRLF, unknown keys, and protected keys.
- [x] Protected metadata is distinguishable from editable settings.
- [x] Config parsing and `ReadConfig` perform no filesystem mutation.

## Implementation notes

- Added `internal/storage/config.go` with typed config structures and `ParseConfig`.
- Added `internal/storage/config_read.go` with read-only `ReadConfig`.
- Added `internal/storage/config_test.go` using real temporary config files and parser fixtures.
