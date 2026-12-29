# 45 - Reconcile documentation with implementation

## Goal

Make README and TODO describe delivered behavior without overclaiming it.

## Implementation

- Mark TODO implementation items only after executable verification.
- Document implemented command options and exact supported behavior.
- Remove or clearly label deviations and deferred features.
- Record gate decisions and acceptance-test references.
- Add build and test commands.

## Acceptance criteria

- Every checked TODO item has implementation and tests.
- README examples match real CLI behavior.
- Open gates are not described as accepted requirements.
- [x] README status is reconciled with executable command families and remaining stable-release work.
- [x] TODO reflects implemented init/load/status/migrate/upgrade/tag/tags/find/prune behavior.
- [x] Build and test commands are documented.
- [x] Deferred JSON/TQL and unresolved stable-release matrices remain clearly deferred.
