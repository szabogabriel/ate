# 34 - Implement `ate tag` and `ate untag`

## Goal

Expose tag assignment and removal in the tag-first CLI contract.

## Implementation

- Parse tags first, then one or more targets.
- Support recursive tagging and untagging according to G11.
- Support `--autoload` for tagging after G11/G5 policy is approved.
- Respect ignore rules and storage boundaries.
- Do not infer success after mixed-target partial failure.

## Acceptance criteria

- Integration tests cover target expansion, directories, recursion, ignored targets, and missing targets.
- Directory tagging does not affect future children.
- Untag removes assignments but not tag definitions or user files.
- [x] `tag` and `untag` accept tag expressions before multiple targets.
- [x] Recursive tagging and untagging expand existing descendants safely.
- [x] `untag` removes assignments transactionally without deleting tag definitions or files.
- [x] Ignored, missing, unindexed, and incomplete targets are rejected or reported atomically.
- [x] Directory targets do not create implicit inheritance behavior.
