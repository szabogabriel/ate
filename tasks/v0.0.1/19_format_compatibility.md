# 19 - Implement format compatibility checks

## Goal

Distinguish compatible, older, incompatible, and newer storage formats.

## Implementation

- Read executable format support and storage config/schema versions.
- Refuse unsupported or inconsistent combinations before mutation.
- Support explicit dry-run upgrade planning only after G7 approval.
- Preserve config/database mismatch diagnostics.
- Do not silently migrate or repair metadata.

## Acceptance criteria

- [x] Unit tests cover supported, future, missing, failed, and inconsistent versions.
- [x] Incompatible formats produce no database or config mutation.
- [ ] `upgrade` dry-run planning remains deferred to migration framework work.
