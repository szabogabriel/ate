# 23 - Implement ignore-rule parsing and matching

## Goal

Create a Git-compatible ignore engine for stable-release scope.

## Implementation

- Discover directory-relative `.ateignore` files.
- Support comments, escaping, `*`, `?`, `**`, anchoring, directory-only rules, negation, and precedence.
- Apply excluded-parent behavior compatible with Git.
- Make ignore rules authoritative for explicit targets and future `--recursive`/`--autoload` operations.
- Defer malformed-rule policy until G5 approval.

## Acceptance criteria

- Fixtures compare key patterns against expected Git-compatible behavior.
- Nested precedence and negation are tested.
- Ignored records retain existing tags and assignments.
- [x] Root and nested `.ateignore` files are discovered and parsed.
- [x] Comments, escaped markers, negation, anchoring, directory-only rules, `*`, `?`, character classes, and `**` are covered.
- [x] Nested precedence and excluded-parent behavior are tested.
- [x] Traversal marks ignored observations and excludes `.ateignore` files themselves.
