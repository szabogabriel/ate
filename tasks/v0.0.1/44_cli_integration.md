# 44 - Run CLI integration tests

## Goal

Verify command help, dispatch, exit behavior, output, and end-to-end flows.

## Implementation

- Build a temporary executable and run real process-level tests.
- Cover init/load/status/tag/untag/find/prune/config/upgrade/migrate/help/version.
- Capture stdout, stderr, exit status, and database/config state.
- Verify no partial success after mixed valid/invalid targets.
- Match all approved G1 parser and diagnostic cases.

## Acceptance criteria

- End-to-end acceptance tests pass.
- Results and reconciliation plans use approved deterministic ordering.
- Diagnostics distinguish usage, storage, filesystem, and database failures.
- [x] Temporary executable process tests cover init, find no-match, unknown-command, stdout, stderr, and exit status.
- [x] Unknown commands and positional usage errors use exit code 2.
- [x] Search no-match results use exit code 3 with no diagnostics or stdout.
- [x] Mixed tag target validation remains batch-atomic before mutation.
