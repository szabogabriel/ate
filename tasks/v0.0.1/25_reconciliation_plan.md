# 25 - Build reconciliation plans

## Goal

Convert filesystem observations and ignore decisions into a deterministic reconciliation plan.

## Implementation

- Detect new, modified, moved, missing, ignored, and newly active objects.
- Preserve unrelated out-of-scope records.
- Distinguish uncertain absence from confirmed absence.
- Share the plan-building implementation with `load`, `status`, and future `migrate` reconciliation.
- Use G4-approved ordering and ambiguity reporting.

## Acceptance criteria

- [x] Unit coverage includes create, update, ignore, delete, move, and incomplete-scope plans.
- [x] Identical content alone is not used as identity evidence.
- [x] Plan items and ambiguity diagnostics use deterministic storage-relative ordering.
