# 08 - Add path and storage-root types

## Goal

Centralize safe storage-root and relative-path operations.

## Implementation

- [x] Add a storage root type with absolute resolved root and declared relative-path operations.
- [x] Add lexical and resolved-path boundary checks.
- [x] Reject `..`, intermediate symlinks outside the root, and absolute targets outside the root.
- [x] Add working-directory-relative output conversion.
- [x] Reject a symlink root explicitly rather than silently canonicalizing it.

## Acceptance criteria

- [x] Unit tests cover `..`, sibling prefixes, absolute targets, and symlink components.
- [x] Tests cannot escape into a parent temporary directory.
- [x] Relative stored paths use `/` internally through `filepath.ToSlash`.

## Implementation notes

- Added `internal/storage/root.go` with `Root`, `ResolvedTarget`, `NewRoot`, `ResolveTarget`, and `WorkingRelative`.
- Added `internal/storage/root_test.go` using real temporary directories and symlinks.
