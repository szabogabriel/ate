# 21 - Implement scoped filesystem traversal

## Goal

Discover regular files, directories, and symlinks safely within a storage scope.

## Implementation

- Support no target, `.`, one file, and one directory according to G1/G2.
- Resolve the root and each target without following symlinks outside the storage.
- Record symlinks themselves without following targets.
- Exclude special objects and the current storage's own metadata directory.
- Mark traversal failure separately from confirmed absence.

## Acceptance criteria

- [x] Tests cover files, directories, symlinks, nested roots, metadata exclusion, and missing targets.
- [x] Final symlinks are observed without following targets; intermediate external symlinks are rejected.
- [x] Traversal failures are reported as incomplete rather than confirmed absence.
