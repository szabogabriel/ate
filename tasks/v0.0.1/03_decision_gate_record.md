# 03 - Add gate decision and dependency records

## Goal

Create a traceable mechanism for owner decisions G1-G12.

## Implementation

- Add a decision record format listing gate ID, status, approved policy, date, owner, affected tasks, and acceptance tests.
- Link each gate G1-G12 to the implementation tasks that depend on it.
- Mark unresolved gates as open; do not infer approval from examples.
- Do not change product semantics merely to remove an open gate.

## Acceptance criteria

- [x] Every G1-G12 gate has an unambiguous status in `tasks/decision-gates.md`.
- [x] Gates remain open until explicitly approved.
- [ ] Each approved decision names executable acceptance coverage (pending owner decisions).
