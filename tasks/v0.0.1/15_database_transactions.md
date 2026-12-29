# 15 - Implement database transaction helpers

## Goal

Provide safe serialized read and write transactions.

## Implementation

- [x] Add read transactions and `BEGIN IMMEDIATE` write reservations.
- [x] Add transaction commit and rollback helpers with dedicated connections.
- [x] Translate locked, read-only, disk-full, interrupted, and other SQLite errors into typed diagnostics.
- [x] Add read/write callback helpers for plan preparation and application.
- [ ] Final G9 retry policy and journal recovery remain subject to owner approval.

## Acceptance criteria

- [x] Read transaction tests pass.
- [x] Commit and forced-rollback tests leave committed or unchanged state as expected.
- [x] Read-only databases reject write reservations.
- [x] Concurrent readers and competing writers are tested.
- [x] No application lock file is created.

## Implementation notes

- Added `internal/storage/transaction.go` with manual read/write transactions and typed `TransactionError` results.
- Added `internal/storage/transaction_test.go` using real SQLite temporary databases.
- Database pools permit separate connections for concurrent reads and writer reservations.
