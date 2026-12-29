# 41 - Add initialization and upgrade fault injection

## Goal

Verify recovery from interrupted config, database, and schema operations.

## Implementation

- Inject failures between config creation and database publication.
- Inject failures during schema migration and config publication.
- Test interrupted journal recovery, killed processes, disk-full writes, and permissions.
- Verify recovery or explicit unusable-state reporting.
- Ensure no false success or automatic destructive repair.

## Acceptance criteria

- Every G2/G7/G8 publication boundary has an injected-failure test.
- Retry behavior is deterministic and documented.
- Partial metadata is never silently accepted as a valid storage.
- [x] Init config and database publication boundaries support deterministic injected faults and cleanup.
- [x] Migration failure injects before schema mutation and records failed migration state.
- [x] Config publication can be faulted before atomic rename and leaves original config valid.
- [x] Disk-full, lock, read-only, and interrupted transaction errors are typed.
- [x] Fault hooks are test-only and no automatic destructive repair is performed.
