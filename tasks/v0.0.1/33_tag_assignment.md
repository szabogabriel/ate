# 33 - Implement tag assignment persistence

## Goal

Persist unique tag assignments for active objects.

## Implementation

- Create missing tag records and assignment records in one transaction.
- Reuse existing tag IDs by exact case-sensitive category/value identity.
- Reject unindexed, ignored, and missing targets according to G11/G5.
- Deduplicate mixed target expansion.
- Use no implicit directory inheritance.

## Acceptance criteria

- Tests cover new/existing tags, duplicate assignments, ignored targets, and unindexed targets.
- Assignments use foreign keys and preserve object IDs.
- Failed batches follow G1/G11 atomicity policy.
- [x] Missing tags and assignments are created in one write transaction.
- [x] Existing exact case-sensitive identities are reused.
- [x] Duplicate assignments do not create extra rows.
- [x] Unindexed targets are rejected unless `--autoload` reconciles them.
- [x] Ignored targets are rejected authoritatively.
- [x] Batch validation precedes mutation; mixed targets are deduplicated.
