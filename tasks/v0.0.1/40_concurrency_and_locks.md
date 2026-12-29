# 40 - Validate concurrency and SQLite locking

## Goal

Prove concurrent readers and serialized writers under G9 assumptions.

## Implementation

- Test competing reads and writes in separate processes.
- Add approved busy timeout and retry behavior.
- Test killed writers, locked databases, hot journals, read-only databases, and disk-full states.
- Document which filesystem and multi-host configurations are supported.
- Never use a separate application lock file.

## Acceptance criteria

- Concurrent process tests pass or produce approved locked diagnostics.
- State remains consistent after killed writers and interruptions.
- Unsupported network and filesystem behavior is documented rather than promised.
- [x] Concurrent reader and writer transactions are tested.
- [x] Competing write reservations produce typed busy/lock diagnostics.
- [x] Read-only databases reject write reservations.
- [x] Rollback and killed-writer-style interruption leave no inserted row.
- [x] Writable databases enforce SQLite DELETE journal mode.
- [x] Local-filesystem support is documented; unsupported multi-host network mounts are not guaranteed.
