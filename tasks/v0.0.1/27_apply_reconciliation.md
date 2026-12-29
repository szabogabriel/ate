# 27 - Apply reconciliation plans transactionally

## Goal

Persist reconciliation changes safely and atomically under G4/G9 rules.

## Implementation

- Reserve a write transaction before preparing mutations.
- Apply lifecycle transitions, metadata updates, and assignments through a single transaction boundary.
- Abort on incomplete observations or competing state changes approved by G4.
- Implement rollback and no-false-success behavior.
- Ensure dry-run performs no database or config writes.

## Acceptance criteria

- Transaction tests cover rollback, disk-full failure, and concurrent writers.
- Dry-run leaves database state unchanged.
- Partial failure never emits final success.
- [x] Reconciliation applies lifecycle and metadata changes through one write transaction.
- [x] Incomplete plans are refused before mutation.
- [x] Assignment-preserving update tests pass.
- [ ] Disk-full and competing-state injection remain for fault-injection task coverage.
