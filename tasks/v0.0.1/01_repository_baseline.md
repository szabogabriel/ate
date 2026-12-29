# 01 - Establish repository baseline

## Goal

Record the existing implementation, module settings, dependencies, commands, and test state before adding code.

## Implementation

- Verify `go.mod`, Go version, package structure, and existing source files.
- Inventory existing behavior for `init`, `load`, `tag`, `untag`, `find`, `help`, and `version`.
- Run `go test ./...` and `go build ./...` before changes.
- Document which behavior is placeholder-only and which behavior is already usable.
- List existing TODOs and FIXME-style comments.

## Acceptance criteria

- [x] A baseline report is added to `tasks/BASELINE.md`.
- [x] Existing work is preserved.
- [x] Baseline test and build results are reproducible; `go test ./...` and `go build ./...` passed.
