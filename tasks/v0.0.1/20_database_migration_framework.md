# 20 - Implement schema migration framework

## Goal

Provide explicit versioned migrations and migration history.

## Implementation

- Store applied schema versions and migration outcomes.
- Support forward migrations only under the approved G7 compatibility policy.
- Add backup/staging and rollback hooks required by G7.
- Mark an interrupted migration as failed or recoverable rather than operational.
- Separate relocation migration from schema upgrade behavior.

## Acceptance criteria

- [x] Initial schema and synthetic forward migration work in tests.
- [x] Injected migration failure is recorded as failed schema history.
- [x] Config and database backup files can be staged under `.ate/backups/<version>/`.
- [ ] UUID and assignment preservation will be verified through real upgrade command integration.
