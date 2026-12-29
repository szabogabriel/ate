# 17 - Implement `ate config`

## Goal

Expose approved config listing, reading, and updating behavior.

## Implementation

- Support zero, one, or two arguments according to G1/G8.
- List config values deterministically for no arguments.
- Read one key for one argument.
- Update one editable key for two arguments.
- Reject protected metadata and unknown keys according to policy.
- Report database/config coordination failures accurately.

## Acceptance criteria

- [x] List config values deterministically for no arguments.
- [x] Read one key for one argument.
- [x] Update editable keys for two arguments.
- [x] Reject protected metadata and unknown keys.
- [x] Verify config does not scan user files.
