# 30 - Integrate `init --load`

## Goal

Add optional initial reconciliation while preserving G2 failure policy.

## Implementation

- Parse `--load` in `init` only after G1/G2 approval.
- Create the initial storage then run shared reconciliation logic.
- Define whether reconciliation failure leaves an empty storage or rolls back.
- Do not silently claim a successful fully loaded storage after partial reconciliation.

## Acceptance criteria

- Tests cover successful initial load, ignored files, unreadable targets, and reconciliation failure.
- The approved G2 failure outcome is enforced.
- [x] `init --load` creates storage before running shared reconciliation.
- [x] Successful initial loads report reconciled status and plan actions.
- [x] Ignored files are retained as ignored lifecycle observations.
- [x] Partial scans apply confirmed observations and suppress uncertain deletion.
- [x] Partial reconciliation output is explicit rather than false full success.
- Normal `init` remains empty by default.
