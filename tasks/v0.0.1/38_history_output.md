# 38 - Implement deleted-history search and output ordering

## Goal

Support deleted-history options and deterministic text output.

## Implementation

- Implement `--include-deleted` and `--deleted` according to G10.
- Exclude ignored records from ordinary and deleted-history selection unless G10 changes policy.
- Resolve historical paths that share names with active objects.
- Define output ordering and tie-breakers.
- Escape control characters and non-UTF-8 paths according to G1/G10.

## Acceptance criteria

- Tests cover active, deleted, ignored, and historical path reuse cases.
- Output order is stable across repeated runs.
- Null-separated output remains deferred unless G1 approves it.
- [x] `--include-deleted` returns active and deleted records; `--deleted` returns deleted records only.
- [x] Ignored records are excluded from ordinary and deleted-history selection.
- [x] Historical path reuse is supported with stable object-ID tie-breaking.
- [x] Search output is bytewise path-sorted and control characters are escaped.
