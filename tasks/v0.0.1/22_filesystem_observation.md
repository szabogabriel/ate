# 22 - Add race-resistant filesystem observations

## Goal

Capture file metadata and identity hints without making stale observations authoritative.

## Implementation

- Record type, size, available timestamps, and platform filesystem hints.
- Open and revalidate files when metadata may have changed.
- Record observation completeness and uncertainty.
- Implement G3-approved revalidation and bounded retry behavior.
- Do not silently transfer identity after replacement or symlink swap.

## Acceptance criteria

- Tests cover concurrent rename, replacement, symlink swap, directory removal, and hard-link changes.
- A changing file is not reported with a confidently asserted checksum or identity transfer.
- Unstable observations produce warnings or retry according to G3.
- [x] Observations record type, size, timestamps, platform device/inode hints, and symlink link text.
- [x] Regular files are opened and revalidated against lstat snapshots.
- [x] Symlinks are re-read and identity-revalidated after bounded retries.
- [x] Replacement and symlink swap tests confirm the new observed identity without asserting stale identity.
