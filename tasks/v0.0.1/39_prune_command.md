# 39 - Implement `ate prune`

## Goal

Remove deleted object history safely.

## Implementation

- Add `--dry-run` preview behavior.
- Delete only deleted object metadata and assignments.
- Retain ignored objects and unused tag definitions.
- Preserve active objects and user files.
- Execute in a transaction and report exact counts deterministically.

## Acceptance criteria

- Tests cover deleted, ignored, active, and unused-tag records.
- Dry-run leaves database state unchanged.
- Prune never changes or deletes user files.
- [x] Deleted objects and assignments are counted and removed transactionally.
- [x] `--dry-run` uses read-only database access and leaves state unchanged.
- [x] Active and ignored objects are preserved.
- [x] Unused tag definitions are preserved.
- [x] User files are never touched.
