# 14 - Create the initial SQLite schema

## Goal

Implement the first physical schema for storage metadata, objects, tags, assignments, and migration history.

## Implementation

- [x] Add a provisional physical schema with exact table names for schema history, objects, tags, and assignments.
- [x] Create foreign keys, tag identity indexes, assignment uniqueness, and lookup indexes.
- [x] Permit historical objects to share paths and enforce at most one active object per path.
- [x] Record initial schema version and migration outcome.
- [ ] Full migration and exact field policy remains subject to G4/G7/G9 approval.

## Acceptance criteria

- [x] Schema initialization creates a valid empty database in temporary fixtures.
- [x] Constraint tests cover duplicate active paths, historical paths, duplicate tags, duplicate assignments, and invalid foreign keys.
- [x] Schema history is readable and deterministic.

## Implementation notes

- Added `internal/storage/schema.go` with `InitializeSchema` and `SchemaHistory`.
- Added `internal/storage/schema_test.go` using real SQLite temporary databases.
- Current schema is provisional until G4/G7/G9 approval of exact field and migration semantics.
