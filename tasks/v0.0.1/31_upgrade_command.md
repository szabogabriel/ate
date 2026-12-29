# 31 - Implement `ate upgrade`

## Goal

Run explicit storage format upgrades with dry-run support.

## Implementation

- Check format compatibility before planning changes.
- Add `--dry-run` to report migrations without mutating config or database.
- Execute only approved sequential migrations.
- Coordinate config publication and schema history.
- Refuse unsupported or inconsistent formats.

## Acceptance criteria

- Dry-run leaves config and database unchanged.
- Supported upgrades preserve UUID and assignments.
- Injected failures follow G7 recovery behavior and are not reported as success.
- [x] Upgrade checks config/schema compatibility before planning or mutation.
- [x] `--dry-run` reports no migrations and leaves config/database unchanged.
- [x] Upgrade runner creates `.ate/backups/<version>/` before applying planned migrations.
- [x] Successful migrations preserve object IDs and assignments in migration tests.
- [ ] Future older-format migrations require an approved migration chain and final rollback integration.
