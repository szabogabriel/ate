# ATE decision gates

Use this file to record owner decisions G1-G12. No gate should be marked approved until the owner explicitly approves it.

All gates below are approved on 2026-12-27. Acceptance evidence remains required before stable release.

| Gate | Status | Approved policy | Acceptance evidence |
|---|---|---|---|
| G1 | Approved | CLI, exit codes, output, confirmation, migrate/config, ordering, and batch policy defined below | Parser/failure matrix and process-level tests |
| G2 | Approved | Init, discovery, staging, interruption, and recovery policy defined below | Init/discovery/recovery fixtures |
| G3 | Approved | Race, symlink, hard-link, mount, remote, and path behavior defined below | Race and filesystem-boundary fixtures |
| G4 | Approved | Reconciliation scope, evidence, ambiguity, and incomplete-scan policy defined below | Identity and lifecycle transition fixtures |
| G5 | Approved | Ignore indexing, unreadable-rule, and batch behavior defined below | Git ignore integration matrix |
| G6 | Approved | Hash failure, symlinks, resources, and disabled verification behavior defined below | Hash and I/O failure fixtures |
| G7 | Approved | Upgrade sequence, backup, rollback, and downgrade policy defined below | Upgrade and rollback fixtures |
| G8 | Approved | INI, unknown keys, key case, coordination, and durability behavior defined below | INI and config coordination fixtures |
| G9 | Approved | SQLite journal, lock, retry, read-only, backup, and filesystem behavior defined below | SQLite concurrency and crash fixtures |
| G10 | Approved | Search case, Unicode, glob, scope, history, and output behavior defined below | Search truth table |
| G11 | Approved | Tag whitespace, rename, recursive untag, and batch behavior defined below | Tag normalization and batch fixtures |
| G12 | Approved | Linux amd64/local-filesystem development, release, executable, license, and artifact policy defined below | Platform and release support matrix |

## G1 — CLI precision and failure semantics

- Exit codes: conventional Unix-inspired, with dedicated codes: `0` success; `2` usage/argument error; `3` no matches; `4` partial failure; `1` general runtime/storage/database failure; `130` interrupted operation when detectable.
- Strictly reject unknown, repeated, conflicting, or misplaced options.
- Batch operations are all-or-nothing: validate every target and tag first; mutate nothing when one member is invalid.
- No matches return a successful command with no output and exit code `3` only for search-style no-match results.
- Search and reconciliation output is sorted by bytewise UTF-8 storage-relative path; use stable object-ID or action tie-breakers when paths collide.
- Text output escapes control characters and newlines with human-readable quoting.
- NUL-separated output is deferred.
- Support `--` to terminate options and also allow dash-prefixed operands without `--` only if they can be resolved safely as paths or tag arguments.
- Bare `ate find` lists all active indexed objects.
- `ate status` has no options; it supports an optional target and is always read-only.
- `ate migrate` supports `--dry-run` and `--reconcile`; no reconciliation is implied without `--reconcile`.
- `ate config` uses positional `key`, optional `value` forms: zero args list, one arg read, two args update.
- `tags` subcommands are namespaced explicitly: `ate tags rename ...` and `ate tags delete ...`; object names that resemble subcommands require an explicit path or `--operation` form when ambiguous.
- Destructive commands prompt on a TTY unless `--force` is supplied. In non-TTY environments, require `--force` or abort rather than prompting.
- JSON, null-separated output, and TQL remain deferred.

## G2 — Initialization, discovery and recovery

- Missing init target directories are rejected.
- Nested initialization is permitted.
- Stop at the nearest `.ate`; symlink or non-directory candidates are invalid and never fall back outward.
- Init creates config first and SQLite database second; staging is not an implicit automatic recovery mechanism.
- Interrupted partial initialization remains visible and is neither repaired nor overwritten automatically.
- `init --load` may leave a valid partial loaded state and reports reconciliation failures accurately.
- Metadata uses secure defaults: directory `0700` and files `0600`, subject to umask and platform support.
- Explicit recovery or overwrite behavior remains out of scope until a separate command or policy is approved.

## G3 — Filesystem races and boundaries

- Reject storage roots reached through symlinks and reject intermediate targets that escape the root.
- Abort reconciliation if traversal or hashing observes an unstable path.
- Hard links are represented as separate path objects; no shared identity merge is inferred.
- Stop at mount boundaries for stable release rather than traversing mount points/bind mounts.
- Inode/device hints on remote filesystems are weak hints only.
- Path identity is exact byte/spelling comparison, even on case-insensitive platforms.
- Concurrent replacement, rename, symlink swap, or directory removal aborts affected reconciliation without asserting a checksum or identity transfer.

## G4 — Reconciliation and incomplete scans

- Directory targets reconcile the directory and all descendants.
- Missing deletion inference is limited to fully observed scopes; never infer deletion from unreadable or skipped subtrees.
- Confirmed parts may be committed when a scan is partial, while uncertain deletion/identity work is excluded and reported.
- Cross-scope moves are not matched outside the selected scope.
- Evidence precedence: reliable filesystem identity, then path evidence, then checksum and metadata; identical content alone is never proof.
- Ambiguous matches use a conservative best-match policy only when it exceeds the approved future confidence threshold.
- Without an approved threshold implementation, ambiguous candidates are reported and no tags are transferred.
- Plan ordering is storage-relative lexicographic; transaction application preserves plan integrity and aborts on incomplete observations.

## G5 — Ignore semantics

- `.ateignore` files are never indexed.
- Unreadable or malformed ignore-rule files abort traversal for the affected scope.
- Ignored targets and ignored descendants participate in all-or-nothing batches.
- Rules changing during traversal follow G3 race abort behavior.
- Full Git ignore behavior remains the stable-release goal, including nested precedence and excluded-parent semantics.

## G6 — Hashing and resource limits

- Hash failure prevents object creation/update for that observation.
- Symlinks store link text and metadata but are never followed or hashed as target content.
- SHA-256 streaming has no stable-release file-size limit and supports cancellation.
- If checksum policy is disabled, `--verify` reports disabled hashing and continues according to approved metadata-only behavior rather than overriding config.
- Failed, stale, and absent checksum states are never asserted as valid current hashes.

## G7 — Format upgrades and rollback

- Use sequential schema migrations.
- Before migration, preserve config and database in `.ate/backups/<version>/`.
- Interrupted upgrades automatically roll back from the backup on the next run.
- Newer storage formats and downgrades are always rejected.
- Upgrade dry-run reports planned migrations without mutation.
- Supported older version compatibility remains part of the G7 acceptance matrix rather than inferred by the migration framework.

## G8 — Configuration integrity

- Unknown keys and sections are preserved, warn, and remain non-executable.
- INI key and section names are case-sensitive.
- Duplicate keys or sections are rejected immediately.
- Comments and CRLF are accepted; exact round-trip formatting is not guaranteed except CRLF is preserved when feasible.
- Timestamps use RFC3339; UUID, format version, booleans, and required fields are validated.
- Config writes revalidate config/database consistency afterward; they do not assume cross-file atomicity.
- Config/database mismatch aborts mutation and normal operation until explicitly resolved.
- Atomic replacement syncs staged file data and, where supported, the containing directory.
- G8 exact recovery still requires a crash-consistency acceptance matrix for publication failures.

## G9 — SQLite operational behavior

- Use pure-Go `modernc.org/sqlite` provisionally until G9 verification completes.
- Use SQLite DELETE journal mode.
- Busy timeout is 5 seconds; do not retry automatically after the timeout.
- Read-only operations refuse a database that requires hot-journal recovery.
- Stable support is limited to local writable filesystems; no multi-host network write guarantee.
- Never copy or back up a live database; require a quiescent storage.
- No separate application lock file is used.
- Live writer conflicts use immediate write reservations and typed busy diagnostics.

## G10 — Search determinism

- Search is indexed-only and active objects are the default.
- Tag matching is case-sensitive by default.
- Unicode text is preserved without NFC/NFD normalization.
- `--ignore-case` uses the approved search-time case policy without changing stored spelling.
- `--name` uses a Git-style glob subset: `*`, `?`, character classes, and `**`.
- Directory scopes include the directory and descendants; file scopes include only the file.
- Ordinary and `--deleted` searches exclude ignored objects; ignored-history access is deferred.
- Non-UTF-8 paths preserve filesystem bytes where supported and use escaped text output.
- Literal scope metacharacters are treated as filesystem paths, not glob expressions.
- Conflicting positive/negative/history/type/name flags follow an executable truth table without duplicate results.

## G11 — Tag management precision

- Trim surrounding whitespace in category and value; preserve internal whitespace.
- Category and value renames replace complete tag identities.
- Case-only renames are allowed as distinct identities when the exact new identity does not exist.
- Dash-prefixed tags are passed through shell quoting or `--`; reserved positional words use `--operation`/explicit path forms when ambiguous.
- Recursive untag affects indexed active descendants only.
- `untag --autoload` is not supported.
- Tagging and untagging batches are all-or-nothing.
- Deleting the last assignment does not delete the tag definition.

## G12 — Platform, packaging and release support

- Initial development platform: Linux amd64.
- Stable release initial support: Linux amd64 and local writable filesystems only.
- Executable name: `ate`.
- No self-upgrade mechanism.
- License: Apache-2.0.
- Bundle third-party licenses and NOTICE information.
- No reproducible-build claim for stable release.
- Release verification uses SHA-256 checksums only; signing is deferred.
- Cross-platform portability is not claimed until tested on additional platforms.

Implementation must not infer approval from README examples or task filenames. These decisions require executable acceptance coverage before stable release.
