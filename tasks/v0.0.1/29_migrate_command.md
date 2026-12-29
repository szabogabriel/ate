# 29 - Implement `ate migrate`

## Goal

Validate relocated storage metadata against the filesystem without schema upgrade or file mutation.

## Implementation

- Discover the relocated storage and preserve UUID and initialization identity.
- Use shared reconciliation observations and reports.
- Implement optional reconciliation flags only after G1/G4/G8 approval.
- Define when relocation metadata is committed according to G4/G8.
- Keep `migrate` distinct from `upgrade`.

## Acceptance criteria

- Relocation tests preserve UUID and original initialization path.
- Migration does not move or change user files.
- Schema migration is never triggered implicitly.
- [x] Relocation reports UUID, original initialization path, and current relocated path.
- [x] UUID and original initialization path remain unchanged.
- [x] Plain migrate and `--dry-run` do not imply reconciliation or mutation.
- [x] `--reconcile` uses shared reconciliation and commits last-known path and migration date only after success.
- [x] `--dry-run` conflicts with `--reconcile`.
- [x] No schema migration or user-file mutation is triggered.
