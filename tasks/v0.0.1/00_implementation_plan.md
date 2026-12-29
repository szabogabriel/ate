# ATE implementation plan

This folder contains the implementation sequence. Tasks should be completed in filename order unless a task explicitly names a dependency.

## Working rules

- Treat `README.md` as the product contract and `TODO.md` as the roadmap.
- Do not silently resolve a G1-G12 review gate. Stop and ask the owner when a gate affects implementation.
- Inspect and preserve existing code; make small testable changes.
- Use Go unit tests for parsing and logic, and temporary-directory integration tests for filesystem behavior.
- Update the task checklist and documentation only after implementation has been verified.
- Put SQLite access behind a small package instead of spreading SQL through CLI handlers.
- Keep user files read-only: no ATE command may move, rename, delete, or edit them.

## Task groups

1. Baseline and CLI foundation: tasks 01-05
2. Storage, configuration, and SQLite: tasks 06-16
3. Discovery and reconciliation: tasks 17-24
4. Tagging and search: tasks 25-31
5. Concurrency, recovery, validation, and release: tasks 32-38
