# ATE v0.0.1 code-review implementation status

Date: 2026-12-29

| Finding | Status | Result |
|---|---|---|
| CR-001 | Implemented | Move matching is now one-to-one; ambiguous stored identities are not reused for transfer. |
| CR-002 | Implemented | Same-path object replacements with differing concrete inode/device hints create a new identity and report ambiguity. |
| CR-003 | Implemented | Technical tags are refreshed on update, move, and reactivation; obsolete assignments are removed. |
| CR-004 | Implemented | Recursive untag includes directories and eligible descendants symmetrically. |
| CR-005 | Implemented | Autoload reconciliation is limited to missing selected scopes instead of the full storage. |
| CR-006 | Implemented | Search loads tags and scope types into indexed in-memory maps, avoiding per-candidate tag/scope SQL queries. |
| CR-007 | Implemented | Added `.gitignore`; removed tracked local `.ate` and generated `dist` artifacts. |

## Verification

- `go test ./...` passed.
- `go test -race ./...` passed.
- `go vet ./...` passed.
- Linux amd64 build passed.
- Release executable, LICENSE, and NOTICE SHA-256 checks passed.

Remaining stable-release work should be tracked in `TODO.md` and the release gate report.
