# ATE — Implementation roadmap

This checklist is ordered by dependency, not estimated effort. Checked design items mean requirements were agreed, not that code exists. Implementation items remain unchecked until verified in the actual repository. See [README.md](README.md) for the contract.

## Implementation status

Verified foundation work includes module entry-point setup, command parsing, help/version, discovery/root validation, INI parsing/writing, SQLite transactions, initial schema, real empty `ate init`, `ate config`, `ate info`, format compatibility checks, reconciliation/load/status/migrate, and a forward migration framework. `init --load` now performs initial reconciliation; tag persistence, search execution, upgrade, and remaining command families are not yet implemented.

Verified delivered functionality includes init/config/info/load/status/migrate/upgrade/tag/untag/tags/find/prune, reconciliation, ignore rules, checksums, migrations, SQLite locking, and process-level CLI tests. Remaining stable-release work is mainly deeper matrix/asset validation rather than baseline command implementation.

## 0. Completed design work

- [x] Name, purpose and non-invasive product boundary.
- [x] Go + SQLite; synchronous Git-like CLI; switch dispatch; standard flag parsing.
- [x] Portable `.ate/config` and `.ate/ate.db`, UUID and relative paths.
- [x] Nearest-root discovery, nested storage independence and strict boundaries.
- [x] Ignore semantics, object types and lifecycle states.
- [x] Reconciliation, incremental SHA-256, verification and explicit indexing.
- [x] Tag grammar, assignment, recursion, autoload, global management and search.
- [x] Historical metadata retention and pruning; no trash or deinit.
- [x] Explicit upgrades, relocation validation, config, info and status.
- [x] Concurrent readers and serialized writers without separate lock files.
- [x] Help/version conventions and future feature boundaries.
- [x] Go module initialization reported by owner (not independently verified).

## Decision-gate workflow

G1-G12 are resolved in `tasks/decision-gates.md` and summarized in README section 11-13. The policies are now the implementation baseline, but executable acceptance cases remain mandatory before stable release. No gate policy may be changed silently during implementation.

## 1. Repository foundation

- [x] Inspect existing module, source tree and tests; preserve existing work.
- [ ] Confirm module path, SQLite driver and dependency policy with owner.
- [ ] Confirm license before adding license text or publishing.
- [x] G1: Command contract approved 2026-12-27; executable parser/failure acceptance cases remain.
- [x] G12 (early): Linux amd64 and provisional Go/SQLite policy approved 2026-12-27.
- [x] Establish executable entry point, switch dispatcher, per-command flags, help and version.
- [x] Establish test conventions, temporary filesystem fixtures and build/test commands.

## 2. Storage and persistence

- [x] G2: Initialization/discovery/recovery policy approved 2026-12-27.
- [x] G8: INI validation and config/DB coordination policy approved 2026-12-27.
- [x] G9: SQLite journal, busy, locking, read-only, and backup policy approved 2026-12-27.
- [x] G7: Sequential upgrade, backup, rollback, and downgrade policy approved 2026-12-27.

- [x] Implement upward discovery, nearest-root selection and strict path validation.
- [x] Implement INI configuration parsing, UUID creation and protected metadata.
- [x] Confirm physical schema and migration strategy; implement initial SQLite schema and constraints.
- [x] Implement database access, transaction boundaries and writer serialization.
- [ ] Define safe config/database coordination and recovery before multi-file mutations.
- [x] Implement `init` (empty storage), overwrite refusal and failure cleanup.
- [x] Implement `config` using stored metadata.
- [x] Implement `info` using stored metadata.
- [x] Implement format compatibility checks.
- [x] Implement explicit `upgrade` / dry-run.
- [ ] Test discovery, nested roots, portability, malformed config, incompatible versions and concurrent access.

## 3. Filesystem discovery and reconciliation

- [x] G3: Race, symlink, hard-link, mount, case, and remote-filesystem policy approved 2026-12-27.
- [x] G5: Ignore applicability and batch policy approved 2026-12-27.
- [x] G6: Hash failure, symlink, resource, and verify policy approved 2026-12-27.
- [x] G4: Identity, lifecycle, scope, ambiguity, partial-scan, and plan policy approved 2026-12-27.
- [x] Add race and failure fixtures for filesystem observation: replacement, symlink swap, unstable observations and incomplete scans.
- [x] Add core preservation fixtures for regular files, directories, symlinks, hard links, and sparse files.

- [x] Implement traversal for regular files, directories and symlinks; exclude special objects and own metadata.
- [x] Implement `.ateignore` parsing and matching, including nested precedence, negation, anchoring, directory-only rules, glob patterns and excluded-parent behavior.
- [x] Implement metadata extraction and incremental SHA-256; support disabled hashing and verification.
- [x] Implement race-resistant metadata extraction and bounded filesystem revalidation.
- [x] Implement reconciliation planning for new, modified, moved, missing and ignored objects.
- [x] Implement conservative identity matching and ambiguity diagnostics.
- [x] Implement scoped reconciliation and protection against false deletions on incomplete scans.
- [x] Implement transactional plan application; read-only dry-run is available by withholding application.
- [x] Implement `load`, `status`, and `init --load` using shared reconciliation logic.
- [x] Implement `migrate` relocation validation, `--dry-run`, and explicit `--reconcile` using shared reconciliation.
- [ ] Test copy vs move, replacement, duplicate content, permission failures, nested storages, ignored transitions and scoped operations.

## 4. Tagging

- [x] G11: Tag normalization, rename, untag, subcommand, and batch policy approved 2026-12-27.

- [x] Implement comma-separated tag parser, optional categories and validation.
- [x] Implement case-sensitive tag identity and assignment persistence.
- [x] Implement tag-first `tag` and `untag` with multiple targets.
- [x] Implement explicit recursion and `--autoload`, respecting ignore rules and boundaries.
- [x] Implement `tags` listing globally and per object.
- [x] Implement global rename, collision rejection, explicit merge and deletion.
- [ ] Test duplicate assignments, invalid tags, spaces, glob-expanded targets, ignored/unindexed targets and directory non-inheritance.

## 5. Search and history

- [x] G10: Search case, Unicode, glob, scope, history, ordering, and output policy approved 2026-12-27.

- [x] Implement `find` options and query parsing with scope resolution.
- [x] Implement indexed-only `find` execution with AND, OR, exclusion and untagged predicates.
- [x] Implement case-insensitive matching, scope, filename patterns and object-type filters.
- [x] Implement working-directory-relative search output and deleted-history options.
- [x] Implement `prune` and `prune --dry-run` with assignment cleanup only.
- [ ] Test search combinations, deleted/ignored isolation, historical path reuse and prune safety.

## 6. Stable-release validation

- [x] Resolve G1-G12 product decisions with owner on 2026-12-27; executable acceptance remains open.

- [ ] Verify every command's help, examples, argument ordering and diagnostics.
- [ ] Verify full Git ignore compatibility; document any remaining deviations before claiming stability.
- [ ] Test interrupted writes, rollback, concurrent processes and config/database recovery.
- [ ] Test representative large trees and NAS/local filesystem behavior; document supported locking assumptions and limitations.
- [ ] Execute README section 12 preservation matrix across every command family, including failure, dry-run and interruption: content, names, permissions, ownership, mtime, xattrs/ACLs, hard links, symlinks, sparse files and mount boundaries; document incidental atime and platform limits.
- [x] Add initialization, migration, config-publication, and transaction fault injection coverage.
- [ ] Run SQLite process contention, killed writer, hot journal, read-only and disk-full tests; verify supported local locking assumptions.
- [ ] Verify deterministic search and reconciliation output, exact exit codes and diagnostics against approved G1/G10 matrices.
- [x] G12 (release): Linux-only support, `ate` naming, Apache-2.0, notices, no self-upgrade, and checksum verification policy approved 2026-12-27.
- [x] Build Linux amd64 release artifact, bundle Apache-2.0/LICENSE and NOTICE, and verify SHA-256 checksums.
- [ ] Complete remaining G1-G12 acceptance evidence before stable-release declaration.

## 7. Cross-cutting open decisions and release gate audit

The detailed policies are in README.md G1-G12 and the authoritative decision register is in `tasks/decision-gates.md`. Approval tasks are placed before dependent implementation phases above.

- [ ] Confirm physical schema, exact field names, optional index history and identity hint representation (G4/G7/G9).
- [x] G1: Migration reconciliation flags resolved as `--dry-run` and `--reconcile`; relocation metadata timing remains in G4/G8.
- [x] G8: Exact INI key names and RFC3339 timestamp serialization are documented in the parser implementation.
- [x] G1: NUL-separated output deferred; prompts require TTY and non-TTY use requires `--force`.
- [ ] Audit all G1-G12 decisions for README updates and passing acceptance tests before declaring stable release.
- [ ] Verify no unresolved behavior is silently implemented as a product contract; document intentionally deferred features and limitations.

## 8. Future releases — do not implement prematurely

- [ ] JSON output and documented machine-readable schemas.
- [ ] Define TQL grammar and semantics, then implement parser and query execution.
- [ ] Advanced size/time/metadata filters.
- [ ] Separate GUI and centralized multi-storage management.
- [ ] AI integrations built on the CLI.

## Explicitly out of scope

Background daemon/watchdog, automatic indexing, automatic format upgrades, external-file indexing, forced ignore overrides, implicit tag inheritance, file deletion/moving/renaming, trash/BLOB storage, restoration and dedicated deinitialization command.

- [x] Add technical tags for newly indexed regular files: `mime-type`, `file.extension`, and `file.name`.

- [x] Reconciliation regression fixes cover one-to-many moves and same-path replacements.
