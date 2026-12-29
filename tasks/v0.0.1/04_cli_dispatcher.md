# 04 - Implement command dispatcher

## Goal

Create a small, testable command dispatch layer.

## Implementation

- Validate top-level command names before dispatch.
- Route aliases such as `help`, `--help`, `-h`, `version`, and `--version`.
- Keep command output and diagnostic handling separate.
- Return typed or structured errors suitable for exit-code mapping.
- Ensure unknown commands and missing arguments do not mutate storage.

## Acceptance criteria

- [x] Unit tests cover existing command dispatch, top-level help, version, and unknown commands.
- [x] Unknown commands return a useful error.
- [x] Dispatch remains independent of SQLite and filesystem packages.
- [x] `DispatchTo` accepts a writer for testable output.
