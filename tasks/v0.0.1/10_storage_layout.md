# 10 - Implement storage layout helpers

## Goal

Define `.ate/config`, `.ate/ate.db`, ignore-file, and metadata paths in one package.

## Implementation

- [x] Add constants for metadata directory, config, database, and ignore filenames.
- [x] Exclude the storage's own metadata directory from traversal.
- [x] Treat nested `.ate` directories as ordinary outer-storage content subject to ignore rules.
- [x] Add no lock-file implementation; SQLite handles write serialization in later tasks.
- [x] Add layout-only path helpers; staging and publication remain deferred to G2/G7/G8.

## Acceptance criteria

- [x] Layout tests cover portable storage paths and nested storage roots.
- [x] Traversal helpers classify the own metadata directory separately from nested metadata.
- [x] No separate lock-file API or file is created.

## Implementation notes

- Added `internal/storage/layout.go` with `Layout`, `NewLayout`, metadata, ignore, containment, and relative-path helpers.
- Added `internal/storage/layout_test.go` using real temporary directories.
- Updated discovery to reuse centralized metadata and database filename constants.
