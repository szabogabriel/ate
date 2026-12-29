# ATE — Code Review Findings

**Version:** 0.0.1  
**Repository:** https://github.com/szabogabriel/ate  
**Reviewed branch:** `main`  
**Review date:** 2026-12-29  
**Method:** Static source and test inspection; no executable or test suite was run.

## Objective

Improve correctness and reliability before wider adoption. Preserve ATE's fundamental guarantee: ATE manages metadata about user files and never modifies, moves, renames or deletes the files themselves.

The findings below are proposed work items, not authorization to change established behavior or architecture. Where semantics are ambiguous, obtain a decision before implementation.

## Summary

| ID | Priority | Finding |
|---|---|---|
| CR-001 | P0 | Multiple move matches for one stored identity |
| CR-002 | P0 | Same-path replacement can inherit unrelated tags |
| CR-003 | P1 | Technical tags become outdated |
| CR-004 | P1 | Recursive untag excludes directories |
| CR-005 | P1 | Autoload triggers storage-wide reconciliation |
| CR-006 | P2 | Search performs repeated database queries |
| CR-007 | P2 | Repository hygiene and release verification |

P0: metadata integrity; P1: correctness or unexpected side effects; P2: scalability and maintenance.

## CR-001 — Multiple move matches for one stored identity

**Source:** [internal/storage/reconciliation.go:137–183](https://github.com/szabogabriel/ate/blob/main/internal/storage/reconciliation.go#L137-L183)

The planner evaluates move candidates independently for each new path. A stored object selected for one move is not excluded from subsequent matches.

### Reproduction scenario

In a disposable initialized storage:

1. Create and index `old.txt`, then assign a user tag.
2. Rename it to `new.txt`.
3. Create a hard link with `ln new.txt another.txt`.
4. Run `ate load`.

Both observed paths share the original filesystem identity. The planner can produce two move actions targeting the same stored object ID, potentially leaving one path unindexed.

### Proposed resolution

Evaluate move matches globally. Require a one-to-one relationship between missing stored objects and new observed paths. Report ambiguous matches instead of choosing a destination based on iteration order. Do not silently transfer tags in ambiguous cases.

### Acceptance criteria

- [ ] A stored object ID cannot be the target of multiple move actions in one plan.
- [ ] One-to-many and many-to-one identity matches are reported as ambiguous.
- [ ] Ordinary unambiguous renames preserve object identity and user tags.
- [ ] Hard-link cases have deterministic, documented outcomes.
- [ ] Regression tests cover both planning and application.

## CR-002 — Same-path replacement can inherit unrelated tags

**Source:** [internal/storage/reconciliation.go:115–134](https://github.com/szabogabriel/ate/blob/main/internal/storage/reconciliation.go#L115-L134)

An existing path with the same object type is treated as an update without validating whether its filesystem identity has changed. A different file replacing an indexed file between scans can inherit its tags.

### Reproduction scenario

1. Create and index `report.pdf`, assigning `important`.
2. Create a different regular file at a temporary path.
3. Replace `report.pdf` with that file using a rename.
4. Run `ate load` and inspect object IDs and tag assignments.

### Proposed resolution

Distinguish ordinary edits from replacement using available identity evidence. A changed inode alone is not conclusive: atomic saves, filesystem migration and inode reuse complicate identity detection. Define the policy for these cases before implementation. Preserve historical metadata and avoid transferring tags when identity is ambiguous.

### Acceptance criteria

- [ ] In-place modifications preserve identity and tags.
- [ ] Confirmed unrelated replacements receive a new identity without inherited user tags.
- [ ] Historical entries retain their original assignments.
- [ ] Atomic-save, inode-reuse and storage-migration cases have documented behavior.
- [ ] Ambiguous identity changes are reported and tested.

## CR-003 — Technical tags become outdated

**Source:** [internal/storage/reconciliation.go:300–336](https://github.com/szabogabriel/ate/blob/main/internal/storage/reconciliation.go#L300-L336)

Technical tags are assigned during creation but are not refreshed during updates or moves. Renaming `photo.jpg` to `holiday.png` can leave obsolete `file.name`, `file.extension` and `mime-type` assignments.

### Proposed resolution

Either derive technical tags from indexed metadata or retain physical assignments with explicit provenance and refresh rules. This is a design decision requiring approval. Do not remove manually assigned tags accidentally.

### Acceptance criteria

- [ ] Renaming a file updates its searchable technical name and extension.
- [ ] Obsolete generated assignments no longer match active objects.
- [ ] MIME metadata follows the documented detection policy.
- [ ] User-defined tags survive refreshes and moves.
- [ ] Tests cover creation, modification, rename and extension removal.

## CR-004 — Recursive untag excludes directories

**Source:** [internal/tag/assignment.go:269–280](https://github.com/szabogabriel/ate/blob/main/internal/tag/assignment.go#L269-L280)

Recursive untagging filters out directory objects using `observed.Type != "directory"`, whereas recursive tagging includes them.

### Proposed resolution

Make recursive tag and untag target selection symmetric, including the selected directory and eligible descendants.

### Acceptance criteria

- [ ] Recursively tagging and then untagging a directory removes the requested assignments from the same eligible objects.
- [ ] Nested directories are included.
- [ ] Ignored objects remain excluded according to the existing policy.
- [ ] Unrelated tags and objects outside the scope remain unchanged.

## CR-005 — Autoload triggers storage-wide reconciliation

**Source:** [internal/tag/assignment.go:123–146](https://github.com/szabogabriel/ate/blob/main/internal/tag/assignment.go#L123-L146)

Autoload calls `RunReconciliation` with an empty target, which selects the entire storage. Tagging one unindexed file can therefore trigger unrelated updates, deletions and hashing.

### Proposed resolution

Limit autoload to explicitly selected targets and required descendants. Clarify transaction boundaries between autoload and tag assignment before changing batch failure behavior.

### Acceptance criteria

- [ ] Autoload indexes the requested eligible objects.
- [ ] Unrelated filesystem objects are not reconciled or hashed.
- [ ] Unrelated database records and assignments remain unchanged.
- [ ] Recursive autoload respects ignore rules.
- [ ] Failure and partial-success behavior matches the documented atomicity policy.

## CR-006 — Search performs repeated database queries

**Source:** [internal/search/engine.go:49–115](https://github.com/szabogabriel/ate/blob/main/internal/search/engine.go#L49-L115)

Search loads object rows and performs additional SQL queries per candidate for tag matching and other filters. This N+1-style approach may scale poorly for large archives. No performance benchmark was performed.

### Proposed resolution

Benchmark the current implementation first. Consider parameterized SQL with indexed joins or `EXISTS` predicates to move filtering into SQLite. Preserve existing search semantics and deterministic ordering.

### Acceptance criteria

- [ ] Establish repeatable benchmarks with representative index sizes.
- [ ] Preserve AND, OR, exclusion, scope, case and lifecycle semantics.
- [ ] Preserve deterministic output ordering.
- [ ] Avoid database round trips proportional to candidate count where practical.
- [ ] Compare performance and memory usage before and after changes.

## CR-007 — Repository hygiene and release verification

The reviewed tree contains `internal/cli/.ate/config`, `internal/cli/.ate/ate.db` and generated release artifacts under `dist/`. The configuration contains a local absolute initialization path. No `.gitignore` was found in the reviewed tree.

### Proposed resolution and acceptance criteria

- [ ] Remove accidentally tracked local ATE storage files from the source tree; preserve intentional test fixtures if needed.
- [ ] Review committed database contents for unintended disclosure. Removing a file from the current tree does not remove it from Git history.
- [ ] Add `.gitignore` rules for local storage, build outputs and temporary artifacts, with explicit exceptions for intentional fixtures.
- [ ] Publish generated binaries and checksums through GitHub Releases instead of committing routine build outputs.
- [ ] Add repository description and relevant topics.
- [ ] Reconcile outstanding TODO items with the release-gate report.
- [ ] Run `go test ./...`, `go test -race ./...` where supported, `go vet ./...` and the release build/checksum verification.
- [ ] Record actual results and any unsupported checks.

## Implementation order

1. Reproduce CR-001 and CR-002 with regression tests and resolve identity-policy ambiguities.
2. Fix CR-003, CR-004 and CR-005 with focused tests.
3. Address repository hygiene and run release verification.
4. Benchmark and optimize search separately; do not make speculative performance changes a prerequisite for an experimental release.

## General implementation constraints

- Preserve the non-invasive filesystem guarantee.
- Do not silently change documented CLI behavior or storage format.
- Do not introduce new dependencies without justification.
- Preserve user tags and historical metadata unless explicitly requested otherwise.
- Use disposable temporary storages for tests.
- Update documentation for approved behavioral changes.
- Report unresolved decisions, failed tests and remaining limitations.

## Review limitations

This document records findings from a static review of the GitHub `main` branch, not a pinned commit. Source line references may drift. The executable and tests were not run, and no repository changes were made. Reproduction scenarios and acceptance criteria are proposed verification steps, not evidence of executed tests. The priorities are reviewer recommendations. The same-path identity policy and technical-tag representation require explicit design decisions before implementation.
