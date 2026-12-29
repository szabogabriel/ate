# 07 - Implement the basic error and output contract

## Goal

Separate successful results from diagnostics and prepare exact exit handling.

## Implementation

- Use `stdout` for command results and `stderr` for diagnostics.
- Add a small result/diagnostic API to CLI handlers.
- Add consistent prefix and formatting for usage and runtime errors.
- Map errors to exit codes only after G1 is approved.
- Prevent success text after partial failure.

## Acceptance criteria

- [x] Unit tests verify stdout and stderr isolation.
- [x] Runtime failures do not claim success.
- [x] Main executable maps an error to exit status 1 and writes diagnostics to stderr.
- [x] Exact G1 exit-code matrix remains pending owner approval.
