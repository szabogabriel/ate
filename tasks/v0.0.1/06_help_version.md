# 06 - Replace help and version placeholders

## Goal

Implement stable help and executable version output.

## Implementation

- Add top-level help and command-specific help.
- Support `ate help <command>` and `ate <command> --help` / `-h`.
- Add build-time linker variables for executable version data.
- Document syntax, options, examples, and positional arguments.
- Ensure help and version commands perform no storage discovery or mutation.

## Acceptance criteria

- [x] Top-level and command-specific help are implemented.
- [x] `ate help <command>` and `ate <command> --help|-h` are supported.
- [x] Help output uses stdout and unknown help targets return an error.
- [x] Version output uses linker-variable-ready `cli.Version` metadata.
