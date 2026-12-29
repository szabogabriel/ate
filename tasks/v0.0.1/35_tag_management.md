# 35 - Implement `tags` listing and global management

## Goal

List tags by scope and support global rename/delete operations.

## Implementation

- Implement global tag listing and tags-for-object listing.
- Implement `tags rename` and collision handling.
- Support `--merge` only after G11 policy approval.
- Implement `tags delete` by removing assignments without deleting user objects.
- Prevent collisions with G11/G1-approved filename/subcommand ambiguity rules.

## Acceptance criteria

- Tests cover duplicate assignment merging, rename collision, explicit merge, and last-assignment deletion.
- Tag definitions remain where assignments are removed until a definition is explicitly deleted.
- Global operations are deterministic and transactional.
- [x] Global and per-object tag listing are implemented deterministically.
- [x] Rename rejects exact-name collisions unless `--merge` is supplied.
- [x] Merge consolidates assignments without duplicates and removes the old definition.
- [x] Case-only rename remains a distinct exact identity.
- [x] Delete removes assignments and the explicitly deleted tag definition transactionally.
