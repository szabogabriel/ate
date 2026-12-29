# 09 - Implement nearest storage discovery

## Goal

Discover the nearest valid `.ate` directory while preserving G2 recovery semantics.

## Implementation

- [x] Walk upward from the working directory.
- [x] Stop at the first metadata candidate.
- [x] Distinguish valid, partial, invalid, inaccessible, and reserved unsupported candidates.
- [x] Do not fall back to an outer storage after finding an invalid nearer candidate.
- [x] Add context for the resolved storage root and discovery candidate.

## Acceptance criteria

- [x] Integration tests cover nearest-root selection and nested roots.
- [x] Invalid nearer metadata is reported and not silently repaired.
- [x] Discovery has no write side effects.
- [x] Partial metadata and symlink candidates are classified conservatively.

## Implementation notes

- Added `internal/storage/discovery.go` with `DiscoverStorage`, `Discovery`, `Candidate`, and `ErrStorageNotFound`.
- Added `internal/storage/discovery_test.go` using real temporary directories.
