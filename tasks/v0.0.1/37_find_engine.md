# 37 - Implement indexed-only search engine

## Goal

Execute deterministic metadata search without filesystem reconciliation.

## Implementation

- Implement AND, OR, exclusion, untagged, name, type, and scope predicates.
- Search active objects only unless history flags approve another state set.
- Return every matching object once.
- Convert stored root-relative paths to working-directory-relative output.
- Add approved Unicode, case-folding, glob, and ordering behavior.

## Acceptance criteria

- SQL and result tests cover truth-table combinations from G10.
- Deleted and ignored records follow the approved history policy.
- No filesystem rescan occurs during search.
- [x] Active-only metadata search is implemented without filesystem rescanning.
- [x] AND, OR, exclusion, untagged, name, type, and scope filters are implemented.
- [x] Results are deduplicated and sorted by storage-relative path.
- [x] Search output uses working-directory-relative paths.
- [x] Truth-table tests cover positive, excluded, untagged, scoped, name, and type predicates.
