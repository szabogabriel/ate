# 16 - Implement `ate init`

## Goal

Initialize an empty or initially loaded storage without overwriting existing metadata.

## Implementation

- Resolve the explicit target or current directory, not an ancestor.
- Implement G2-approved discovery-candidate and interruption behavior.
- Create and validate config and database through the approved staging protocol.
- Refuse existing valid, corrupt, incomplete, or inaccessible `.ate` candidates.
- Implement `--load` only after reconciliation and init-failure policy are ready.

## Acceptance criteria

- [x] Empty init creates config and database and refuses overwrite.
- [ ] Nested init and invalid nearer roots are handled according to G2.
- [ ] Injected failures leave no false successful initialization or unapproved partial storage.
