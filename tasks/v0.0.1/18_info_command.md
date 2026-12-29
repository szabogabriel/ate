# 18 - Implement `ate info`

## Goal

Report stored metadata and database statistics without filesystem scanning.

## Implementation

- Read storage identity, root, creation and format metadata, and last-known state.
- Count objects by type and lifecycle state.
- Count tagged and untagged active objects, tags, assignments, and database size.
- Keep the report deterministic and working-directory-independent.
- Require no reconciliation or tree traversal.

## Acceptance criteria

- [x] Empty and populated temporary storages produce correct counts.
- [x] `info` does not modify config or database state.
- [x] Output is deterministic and read-only.
