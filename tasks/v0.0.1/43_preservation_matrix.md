# 43 - Execute user-file preservation matrix

## Goal

Verify every command family leaves user files and metadata unmodified except where OS reads update atime.

## Implementation

- Reuse isolated fixtures for regular files, directories, xattrs/ACLs, hard links, symlinks, sparse files, and mount boundaries.
- Run success, dry-run, validation-failure, and interruption variants.
- Snapshot content, names, modes, ownership, mtimes, supported metadata, hard-link relationships, and symlink text.
- Distinguish external concurrent changes from ATE changes.

## Acceptance criteria

- No ATE operation changes user content, names, directories, permissions, ownership, supported metadata, or link relationships.
- Symlinks do not mutate external targets.
- Nested storage metadata is excluded only from the outer command's own comparison as approved by G12.
- Platform-dependent atime and unsupported metadata behavior is documented.

- [x] Regular files, directories, symlinks, hard links, and sparse files are snapshotted and verified.
- [x] Content, mode, size, mtime, link text, and inode/device identity remain unchanged across load/status/prune fixtures.
- [x] Reading symlinks and external targets does not mutate external content.
- [ ] Ownership, ACL/xattr, mount boundaries, and platform-atime variants remain platform-fixture work.
