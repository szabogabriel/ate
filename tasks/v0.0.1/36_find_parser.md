# 36 - Implement `find` options and query parsing

## Goal

Parse search predicates and resolve scopes safely.

## Implementation

- Support positive tags, `--any`, `--exclude`, ignore-case, scope, name, type, untagged, and history flags.
- Validate conflicting flags according to G10/G1.
- Define bare-query and filter-only behavior after G1/G10 approval.
- Resolve `--scope` as a literal storage-relative or working-directory-relative path.
- Prevent out-of-root scope resolution.

## Acceptance criteria

- [x] Positive/exclude tags, any, ignore-case, scope, name, type, untagged, include-deleted, and deleted flags parse.
- [x] Bare and filter-only find queries are supported.
- [x] Conflicts, repeated options, misplaced options, invalid types, and invalid tags are rejected.
- [x] Scope resolves through storage root and rejects missing or out-of-root targets.
