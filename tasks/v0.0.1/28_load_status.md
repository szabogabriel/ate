# 28 - Implement `ate load` and `ate status`

## Goal

Expose reconciliation through `load`, read-only `status`, and scoped operations.

## Implementation

- Share reconciliation planning and applying logic between commands.
- Make `load` persist only after successful plan application.
- Make `status` and `load --dry-run` share read-only behavior.
- Implement `--verify` in `load` after G6 approval.
- Report ignored transitions and ambiguous identity matches.

## Acceptance criteria

- [x] Whole-storage, file, directory, dry-run, verify, and failed-scan behavior use the shared reconciliation runner.
- [x] `status` and `load --dry-run` use read-only database mode and do not apply plans.
- [x] `load` applies plans after successful traversal and checksum observation.
- [x] `init --load` performs initial reconciliation after storage creation.
- [x] Deterministic plan output reports ignored transitions and ambiguous identity matches.
