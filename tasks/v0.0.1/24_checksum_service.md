# 24 - Implement SHA-256 checksum service

## Goal

Hash regular files incrementally and preserve checksum state.

## Implementation

- Stream files through SHA-256 without loading the whole file into memory.
- Hash new files and metadata-changed files according to the approved G6 policy.
- Reuse existing hashes when metadata reuse is explicitly permitted.
- Represent valid, absent, stale, and failed states distinctly according to G6.
- Implement `--verify` only for scoped reconciliation after G6 approval.

## Acceptance criteria

- [x] Empty, sparse, large, modified, canceled, missing, symlink, and directory fixtures are covered.
- [x] Regular files are streamed through incremental SHA-256 without whole-file memory loading.
- [x] Valid, absent, stale, and failed states are represented distinctly.
- [x] Existing hashes reuse matching metadata; `--verify` forces recalculation; disabled policy remains non-overridable.
