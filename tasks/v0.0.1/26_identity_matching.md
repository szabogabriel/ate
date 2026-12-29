# 26 - Implement conservative identity matching

## Goal

Preserve object identity and tags only with sufficiently reliable evidence.

## Implementation

- Combine path, filesystem hints, checksums, metadata, and replacement evidence according to G4.
- Detect copy versus move and file-versus-deleted-path replacement behavior.
- Report ambiguous candidates instead of automatically transferring tags.
- Define hard-link and inode-reuse handling only under G3/G4 policy.
- Keep the matching evidence matrix separately testable from database writes.

## Acceptance criteria

- Content modification preserves identity.
- Recognized moves preserve identity and tags.
- Copies and ambiguous replacements receive no unsupported tag inheritance.
- [x] Same path and type preserves object identity.
- [x] Unique filesystem hint supports move preservation.
- [x] Ambiguous hints and identical content do not transfer tags or identity.
- [x] Ignore/reactivate transitions preserve existing object IDs.
