# ATE — Another Tag Extension

**Organize without moving.**

ATE is a portable, non-invasive semantic indexing and tagging tool for existing directory trees. It adds searchable metadata without requiring users to reorganize their files or adopt a proprietary filesystem.

> Status: partially implemented, with a substantial executable foundation. Implemented command families include `init`, `config`, `info`, `load`, `status`, `migrate`, `upgrade`, `tag`, `untag`, `tags`, `find`, `prune`, help, and version. The implementation includes SQLite storage, reconciliation, ignore rules, checksums, tagging/search, migrations, and process-level tests. Remaining stable-release work includes deeper fault/locking matrices, full Git-ignore compatibility, and release validation. Examples describe target and delivered behavior; task checklists remain authoritative for implementation coverage.

## 1. Principles

- ATE manages metadata about files, never the files themselves. It must not delete, move, rename or modify user files. Reading file content for indexing is permitted.
- Storages are independent, portable and self-contained. No central registry, daemon, watchdog or background synchronization is required.
- Operations are synchronous and explicitly initiated by users, in the spirit of Git.
- Preserve tags and identity whenever supported by reliable evidence; report ambiguity rather than silently transferring tags.
- Prefer simple, maintainable Go code, the standard library and minimal dependencies.
- GUI, central management and AI integrations are separate future consumers of the CLI, not core runtime requirements.

## 2. Technology and architecture

Go and SQLite are selected for implementation; the current SQLite package is `modernc.org/sqlite`. The normal executable is `ate`, with a thin `main` entry point and standard `flag.FlagSet` parsing. Keep command handling in `internal/cli`, configuration parsing/writing in `internal/config`, report aggregation in `internal/info`, and storage discovery, layout, SQLite, compatibility and migrations in `internal/storage`. Share reconciliation logic among `load`, `status` and `migrate`. Avoid speculative abstractions, event buses and CLI frameworks.

The SQLite driver, exact package layout and license are not yet selected. The agent must not assume a license or add unnecessary dependencies. A Go module has reportedly been initialized; inspect the actual repository before changing it.

## 3. Storage layout and discovery

```text
personal/
  .ate/
    config
    ate.db
  .ateignore
  documents/
    .ateignore
  photos/
```

`.ate/config` is Git-style INI; `.ate/ate.db` is the SQLite database. SQLite-generated journal files are permitted. No separate application lock file.

Discover storage by walking upward from the current working directory. Stop immediately at the first matching `.ate` storage. Never continue searching for an outer storage after a match. Nested storages are permitted and independently index overlapping content. A nested storage's `.ate` directory is ordinary content from the outer storage's perspective, subject to ignore rules. A storage's own metadata directory is excluded from its own index.

All indexed paths are relative to the storage root. Absolute and relative CLI targets are accepted, but anything outside the resolved storage is rejected. Prevent traversal outside the root through intermediate symbolic links as well as `..`. Index symbolic links themselves without following their targets. The current root is determined at runtime, not from a stored absolute path. Moving a complete storage preserves its UUID and metadata.

## 4. Configuration

Illustrative INI keys (exact spelling and serialization require confirmation where not established):

```ini
[storage]
    uuid = 550e8400-e29b-41d4-a716-446655440000
    name = Personal Archive
    createdAt = 2026-12-27T10:00:00Z
    createdWith = 0.1.0
    updatedWith = 0.1.0
    formatVersion = 1
    initializedPath = /original/path/personal
    lastKnownPath = /current/path/personal

[indexing]
    checksum.enabled = true
```

Record persistent UUID, creation date/version, format version, last upgrade version, original absolute initialization path, last known path and migration date when applicable. Absolute paths are informational only. Original identity and creation metadata are immutable through the CLI. Storage name and checksum policy are user-editable. `config` lists, reads and updates permitted settings; reject changes to protected metadata. Use safe atomic replacement where supported. Coordinate config changes with database writers; SQLite does not automatically make file changes transactional.

## 5. Index model

Index regular files, directories and symbolic links. Do not follow symlink targets during traversal. Exclude special objects such as sockets, devices and pipes.

Logical entities (physical DDL and exact field names are not finalized):

| Entity | Required information / purpose |
|---|---|
| Schema history | Applied schema versions, dates and migration outcome |
| Objects/files | Stable local ID, root-relative path, name, type, size, available timestamps, checksum, filesystem identity hints, indexing date, lifecycle state, deletion date where applicable |
| Tags | Stable ID, optional category, value, creation metadata |
| Assignments | Object ID and tag ID; unique pair; assignment metadata |

Use foreign keys and appropriate indexes for path lookup, tag identity and assignment lookup in both directions. Tag identity is the case-sensitive pair (category, value); uncategorized tags have no category. Checksums are not unique identifiers. Historical objects may share paths with newer objects; do not enforce unconditional path uniqueness across history. At most one active object per path. Preserve identity across reliably recognized moves and modifications. Exact DDL, timestamp availability, identity hint representation and optional index history remain implementation design questions.

### Lifecycle

| State | Meaning |
|---|---|
| ACTIVE | Indexed and not ignored |
| IGNORED | Previously indexed, now excluded by ignore rules |
| DELETED | Previously indexed, reliably determined missing |

All three retain metadata and tag assignments. Ordinary search includes active objects only. Deleted history is retained indefinitely until explicit `prune`. Ignored objects are not prune candidates. Reactivate previously ignored objects when rules change and identity can be established reliably. Report newly ignored objects during `load` and `status`.

## 6. Ignore rules

Support scattered `.ateignore` files with full Git ignore semantics as the stable-release goal: directory-relative patterns, inheritance, precedence, negation, `*`, `?`, character classes, `**`, anchoring, directory-only rules, comments and escaping. Early implementation subsets must be documented as incomplete, not presented as compatible.

Ignore rules are authoritative even for explicitly supplied targets and `--autoload`. No force override. Explicit ignored targets produce useful diagnostics. Change `.ateignore` to make exceptions. Never erase previously assigned tags merely because a rule changed.

## 7. Reconciliation and checksums

`load` performs full reconciliation within its scope: discover new objects, update changed metadata, identify reliable renames/moves, mark reliably missing objects deleted, and account for ignore-rule changes. Do not change unrelated out-of-scope records. No argument means the entire storage; `.` means the current directory. A single file or directory may be specified.

- Content modification preserves object identity and tags.
- Reliably recognized moves/renames preserve identity and tags.
- Copies receive new identities and no inherited tags.
- A new file at a deleted path receives a new identity unless reliably recognized as the original.
- Use paths, filesystem identity hints (e.g. device/inode where available), checksums and metadata as evidence. Identical content alone is not proof of identity. Report ambiguous matches.
- Permission failures, inaccessible directories and incomplete scans are not evidence of deletion.
- `--dry-run` previews reconciliation without persisting changes.

SHA-256 is the default checksum algorithm for regular files. Hash new files and files whose metadata indicates changed content; reuse existing hashes otherwise. `--verify` forces recalculation within the selected scope. Configuration may disable hashing; report/handle the resulting reduction in identification reliability. Metadata-based reuse is an optimization, not proof of unchanged content.

`status` is read-only reconciliation, sharing the implementation of `load --dry-run`. Mutating `load` operations report `(current/total) path — indexing` and reconciliation progress on stderr; TTYs use carriage returns, while redirected output uses newlines. `load --dry-run` stays silent on progress. `migrate` validates a relocated storage against the filesystem, preserves UUID and original initialization path, reports differences, and supports explicitly requested reconciliation in the future-state CLI. It does not physically move files. Exact migration flags and when relocation metadata is committed need confirmation.

## 8. Tag grammar

```text
tag-list := tag ("," tag)*
tag      := [category ":"] value
```

Categories are implicit and optional; no registration step. Commas and colons are reserved and cannot occur literally in category names or values. Hyphens, underscores and spaces are allowed. Empty categories and values are invalid. Trim surrounding whitespace and deduplicate repeated tags. Shell quoting handles spaces; no custom quote parser is needed.

`Italy`, `location:Italy` and `origin:Italy` are distinct. Matching is case-sensitive by default; `-i` / `--ignore-case` enables case-insensitive search matching without changing stored spelling. Exact Unicode folding is unresolved.

When reconciliation creates a new regular-file object, ATE adds `mime-type:<MIME>`, `file.extension:<lowercase-extension>` (when present), and `file.name:<basename>` technical tags. Directories and symlinks do not receive file-content technical tags.

Tagging a directory affects that directory alone by default. `--recursive` / `-r` explicitly includes existing descendants for both tagging and untagging. No inheritance to future files or implicit changes on moving files. Unindexed targets are rejected by default with a hint to run `load` or use `--autoload`. This applies to recursive operations too. Ignore rules always apply.

Unused tags remain until explicitly deleted. Global rename rejects collisions unless `--merge` is specified; merging consolidates assignments without duplicates. Global deletion removes assignments, not files.

## 9. CLI contract

```text
ate <command> [subcommand] [options] [arguments]
```

Options must precede positional arguments within the command/subcommand. Support `--` to terminate option parsing. No external CLI framework. Paths supplied by users are interpreted relative to their working directory unless absolute. Search output paths are relative to the working directory, even when searching the entire storage.

### Initialization and configuration

```bash
ate init
ate init /path/to/documents
ate init --load /path/to/documents
ate config
ate config storage.name
ate config storage.name 'Personal Archive'
ate config indexing.checksum.enabled false
```

Initialize an empty index by default. `--load` explicitly requests initial indexing. Refuse to overwrite an existing storage. No `deinit` command: users can manually remove `.ate/` if desired, without changing their files or scattered ignore files.

### Index and storage information

```bash
ate load
ate load .
ate load photos/
ate load photo.jpg
ate load --dry-run photos/
ate load --verify photos/
ate status
ate status .
ate info
ate migrate
ate upgrade --dry-run
ate upgrade
```

`info` queries stored configuration and database statistics without scanning the tree: identity, root, creation/version metadata, last indexing information, object counts by type/state, tagged/untagged counts, tag and assignment counts, database size. `status` reports filesystem differences. Both `load` and `status` default to the whole storage.

### Tag assignment and management

```bash
ate tag holiday photo.jpg
ate tag 'holiday,location:Italy,2026' *.jpg
ate tag --recursive holiday photos/
ate tag --autoload holiday new-photo.jpg
ate untag holiday,2026 *.jpg
ate untag --recursive holiday photos/
ate tags
ate tags photo.jpg
ate tags rename holiday vacation
ate tags rename --merge holiday vacation
ate tags delete holiday
```

The tag list is the first positional argument, followed by one or more targets. This supersedes earlier file-first examples. `tags` lists global tags or tags on a specified object. The collision between subcommand names and filenames such as `rename` remains to be resolved.

### Search

```bash
ate find holiday
ate find holiday,location:Italy
ate find --any holiday,business
ate find --exclude business,work holiday
ate find -i location:italy
ate find --untagged
ate find --scope . holiday
ate find --name '*.pdf'
ate find --type directory
ate find --name '*.jpg' holiday
ate find --type file --untagged
ate find --include-deleted holiday
ate find --deleted holiday
```

Search the entire resolved storage by default; `--scope` restricts it. Search indexed metadata only, without rescanning. Positive tags are AND by default; `--any` changes them to OR. Exclude any object matching any excluded tag. Metadata filters combine with AND. Basic filename patterns and object-type filters are stable-release requirements. `--include-deleted` includes deleted history alongside active results; `--deleted` selects deleted history only. Ignored records are excluded from ordinary results. Exact pattern dialect, ignored-history query interface and conflicting flag combinations require clarification.

### Pruning

```bash
ate prune --dry-run
ate prune
```

Permanently remove deleted object metadata and its assignments only. Do not remove ignored objects, user files or unused tag definitions as a side effect. No trash, BLOB storage or file restoration.

### Help and version

```bash
ate
ate help
ate --help
ate -h
ate help tag
ate tag --help
ate tag -h
ate --version
ate version
```

Provide syntax, options and examples in command help. Version output identifies ATE and its executable version; build-time linker injection is a suitable implementation approach.

## 10. Versioning, safety and concurrency

Storage format version is independent of executable version. Record the original creation version permanently and last format-upgrade version separately. Maintain SQLite schema migration history. Upgrades are explicit via `upgrade`; `--dry-run` previews required migrations. Refuse incompatible newer formats and do not silently upgrade older formats. `migrate` means relocation validation, not schema upgrade.

Permit concurrent readers and serialize modifying operations per storage using SQLite, without separate application lock files. Supported initial development and stable release assumptions are local writable Linux filesystems with reliable SQLite locking. Multi-host network mounts and unsupported NAS implementations have no write-safety guarantee.

Use stdout for results and stderr for diagnostics. Implemented exit codes are `0` success, `2` usage/argument error, `3` search no-match, `4` partial failure, `1` general runtime/storage failure, and `130` when interruption is detectable. Batch operations validate targets before mutation. JSON and TQL remain deferred.

## 11. Detailed operational contract and decision gates

The following gates expand the original requirements following a technical review. **Required** means an existing product guarantee or a safety invariant derived from it. G1-G12 were resolved by owner review on 2026-12-27. The authoritative policy is recorded in `tasks/decision-gates.md` and tracked in `TODO.md`; these policies still require executable acceptance coverage before stable release. Unrelated work may proceed, but no gate policy may be silently changed during implementation.

### G1 — CLI precision and failure semantics

The table is the currently agreed command surface (not a complete parser acceptance matrix). `target` is a filesystem path; `tags` is one comma-separated expression. Help is available for every command. Options precede positionals, including within subcommands.

| Command | Known options | Positional arguments / default |
|---|---|---|
| `init` | `--load` | 0–1 directory; current directory |
| `load` | `--dry-run`, `--verify` | 0–1 target; entire storage |
| `status` | Shared dry-run semantics; option parity open | 0–1 target; entire storage |
| `info` | None established | No arguments |
| `migrate` | Reconciliation flags open | Discovered storage; exact arguments open |
| `upgrade` | `--dry-run` | Discovered storage |
| `config` | None established | 0–2 arguments: key, value |
| `tag` | `--recursive` / `-r`, `--autoload` | tags, one or more targets |
| `untag` | `--recursive` / `-r`; autoload applicability to confirm | tags, one or more targets |
| `tags` | None established | 0–1 target, or subcommand |
| `tags rename` | `--merge` | old tag, new tag |
| `tags delete` | None established | one tag |
| `find` | `--any`, `--exclude`, `-i` / `--ignore-case`, `--untagged`, `--scope`, `--name`, `--type`, `--include-deleted`, `--deleted` | 0–1 tag list; filter-only queries supported; bare query behavior open |
| `prune` | `--dry-run` | Discovered storage |
| `help`, `version` | Help/version aliases in section 9 | help: optional command; version: none |

**Required:** Validate arguments before mutation; report failures accurately; stdout contains results and stderr diagnostics. Results and reconciliation plans must have a documented deterministic order. Dry runs do not persist ATE changes. No silent partial success. JSON remains deferred.

**Resolved acceptance pending:** The G1 policy is authoritative in `tasks/decision-gates.md`; exact exit codes, output, confirmation, migrate/config, ordering, and batch behavior require executable acceptance cases.

### G2 — Initialization, discovery and recovery

**Required:** `init` targets the explicitly supplied directory or current directory, not an automatically selected ancestor. Nested initialization is permitted. `--load` is an option on initialization, not an independent indexing scope. Never overwrite an existing valid storage. Do not silently overwrite or repair an incomplete or corrupt `.ate` directory, empty database, inaccessible config or unsupported format. Distinguish missing, invalid and inaccessible metadata. Never silently fall back to an ancestor when a nearer metadata candidate is invalid. No automatic destructive recovery.

**Resolved acceptance pending:** The G2 policy is authoritative in `tasks/decision-gates.md`; initialization, discovery, partial metadata, staging, interruption, and init-load recovery require executable fixtures.

### G3 — Filesystem races and boundaries

**Required:** Never follow indexed symlink targets or escape the storage through intermediate path components. A lexical path check alone is insufficient. Treat filesystem observations as potentially stale; revalidate identity evidence before applying changes where needed. A file changing during traversal or hashing must not produce a confidently asserted checksum or identity transfer. Inaccessible or unstable paths must not be interpreted as reliably missing. No claim of an atomic filesystem snapshot.

**Resolved acceptance pending:** The G3 policy is authoritative in `tasks/decision-gates.md`; race, symlink, hard-link, mount, case, and remote-filesystem behavior require executable fixtures.

### G4 — Reconciliation and incomplete scans

**Required:** Only mark an object deleted when absence is reliably established within the requested scope. Do not infer absence from skipped, ignored, unreadable or incompletely scanned subtrees. Never silently transfer tags on ambiguous evidence. Preserve unrelated out-of-scope records. Nested storage metadata remains ordinary content for the outer index, except its own metadata exclusion and applicable ignore rules. Treat a changing nested database as potentially unstable content, not a consistent backup.

**Resolved acceptance pending:** The G4 policy is authoritative in `tasks/decision-gates.md`; scope, evidence, ambiguity, partial scans, plan ordering, and transaction behavior require executable fixtures.

### G5 — Ignore semantics

**Required:** Full Git ignore semantics for stable release, including the rule that an excluded parent directory cannot be re-included merely by negating a descendant. Explicit targets, recursive tagging and autoload cannot override ignore rules. Previously indexed ignored objects retain tags and produce warnings on transition. No deletion inference from unreadable paths. Test directory-relative matching, nested precedence, escaped patterns, negation, symlinks, renamed directories and nested storages against Git behavior where applicable.

**Resolved acceptance pending:** The G5 policy is authoritative in `tasks/decision-gates.md`; ignore indexing, unreadable rules, nested precedence, and batch behavior require executable fixtures.

### G6 — Hashing and resource limits

**Required:** SHA-256 content hashes apply to regular files; do not read symlink targets or special objects to hash them. Do not store a failed or unstable read as a valid current checksum. Incremental reuse is not proof of content equality. Disabled hashing reduces identity evidence. Stream content rather than requiring memory proportional to file size.

**Resolved acceptance pending:** The G6 policy is authoritative in `tasks/decision-gates.md`; checksum failure, symlink metadata, resources, cancellation, and disabled verification require executable fixtures.

### G7 — Format upgrades and rollback

**Required:** Explicit upgrades only; refuse unsupported versions without mutation. Preserve UUID, user files and tag assignments across supported upgrades. Dry-run reports the planned changes. A failed upgrade must not be reported as successful or permit normal operation against inconsistent metadata.

**Resolved acceptance pending:** The G7 policy is authoritative in `tasks/decision-gates.md`; compatibility, sequential migration, backup, rollback, publication, and downgrade require executable fixtures.

### G8 — Configuration integrity

**Required:** Protected metadata cannot be edited through `config`; validate settings before applying them. Coordinate config changes with database writers and use safe replacement where supported. Do not assume a DB transaction makes config writes atomic. Inconsistent format metadata must not be silently accepted.

**Resolved acceptance pending:** The G8 policy is authoritative in `tasks/decision-gates.md`; INI unknown keys, duplicate keys, timestamps, coordination, mismatch recovery, and durability require executable fixtures.

### G9 — SQLite operational behavior

**Required:** Concurrent readers, serialized writers, no separate application lock file. Protect plan preparation and application against competing writers. Respect SQLite recovery requirements; never delete journal files blindly. Do not promise safe access on filesystems without reliable SQLite locking. Read-only operations must not silently perform application mutations; SQLite recovery may itself require writable access.

**Resolved acceptance pending:** The G9 policy is authoritative in `tasks/decision-gates.md`; journal, busy timeout, retry, recovery, live backup, and local-filesystem assumptions require executable fixtures.

### G10 — Search determinism

**Required:** Indexed-only search; root-relative stored paths and working-directory-relative output; case-sensitive tags by default; AND/OR/exclusion and metadata filters as in section 9. Return each matching object once, even when multiple predicates match; historical objects may legitimately share paths. Ignored records are not deleted records and must not be included by deleted-history flags merely because they are inactive.

**Resolved acceptance pending:** The G10 policy is authoritative in `tasks/decision-gates.md`; Unicode, case, globs, scope, history, truth tables, and output escaping require executable fixtures.

### G11 — Tag management precision

**Required:** Existing tag grammar and case-sensitive identity; no empty category/value; comma and colon reserved; preserve spelling; unique assignments; no implicit inheritance; unused tags retained; explicit merge on rename collision. Duplicate target expansion must not create duplicate assignments.

**Resolved acceptance pending:** The G11 policy is authoritative in `tasks/decision-gates.md`; whitespace, renames, reserved arguments, subcommands, recursive untag, and batch atomicity require executable fixtures.

## 12. User-file preservation test matrix

The non-invasive guarantee is a release gate. Compare fixtures before and after each command, including dry runs, failures and interruptions. Exclude only the current storage's own ATE metadata from the user-file comparison. Nested metadata is ordinary content to the outer storage. Reads can legitimately update access times through OS behavior; do not promise unchanged atime or attempt to restore it by writing user metadata. Concurrent external changes must be distinguished from ATE changes.

| Fixture / condition | Verify |
|---|---|
| Regular files and directories | Content checksums, names, tree structure, mode, ownership, mtime and supported metadata |
| Extended attributes / ACLs | No ATE-induced changes where supported |
| Hard links | Link relationships, link counts and content preserved |
| Symlinks and external targets | Link text unchanged; no traversal or mutation of external targets |
| Sparse and large files | Logical content and sparse allocation preserved; bounded resource use |
| Mount boundaries / bind mounts | Approved boundary policy; no unauthorized traversal or mutation |
| Read-only and restricted trees | Meaningful failure or approved read-only behavior; no false deletion |
| Interrupted commands / injected failures | No user-file changes; DB/config recover according to approved protocol |
| Nested storages | Outer commands do not modify inner metadata; own metadata changes only as intended |

Run the matrix across all command families and supported platform/filesystem combinations. Use isolated fixtures and controlled failure injection; record platform-dependent metadata limitations rather than claiming untested guarantees.

## 13. Platform, packaging and release support (G12)

**Required:** Publish an explicit support matrix before stable release. Do not claim portability across untested operating systems, filesystem classes or SQLite configurations. Preserve the relative-path storage design and document safe relocation of a quiescent storage. Release artifacts must be verifiable and match the documented version.

**Resolved acceptance pending:** The G12 policy is authoritative in `tasks/decision-gates.md`; Linux amd64/local-filesystem support, license/notices, artifact naming, and checksum verification require executable release evidence.

## 14. Future features (not initial stable requirements)

- Structured JSON output for integrations.
- TQL (Tag Query Language), e.g. `ate find --tql '(holiday OR business) AND location:Italy'`; grammar and semantics not yet defined.
- Advanced metadata filters such as size and timestamp ranges.
- Independent GUI, centralized multi-storage management and AI integrations.

Null-separated path output was proposed but not explicitly accepted; treat as undecided, not a requirement. No daemon or file-mutating features are planned for the core.

## 15. Build and test

```bash
make test
make build
make install
make release
make checksums
go test ./...
go build ./...
```

`make install` installs the `ate` executable under `~/.local/bin`.

## 16. Coding-agent instructions and acceptance criteria

Treat this document as the product contract and TODO.md as the implementation sequence. Inspect existing code before making changes. Implement small testable increments, update the checklist only after verification, and keep documentation consistent. Ask the owner about unresolved behavior before implementing it; do not silently choose semantics, dependencies or licenses. Prefer temporary-directory integration tests and real SQLite tests over mocks of filesystem behavior.

Acceptance tests must demonstrate: empty initialization and overwrite refusal; nearest-root discovery and independent nested storages; portability after relocation; root-boundary and symlink safety; Git-compatible ignore semantics; incremental and verified hashing; scoped reconciliation without false deletions; reliable identity preservation and ambiguous-match reporting; tag grammar, recursion, autoload and case behavior; search filters and relative output; ignored/deleted history and safe prune; explicit upgrades; concurrent readers and serialized writers; read-only dry runs; and preservation of user file content and locations throughout. Test failure paths and interrupted operations, not just happy paths.

See [TODO.md](TODO.md) for implementation order and open decisions.

Preservation fixtures verify content, names, modes, mtimes, hard-link identities, symlink text, and sparse-file observations across reconciliation/status/prune. Ownership, ACL/xattr, mount, and atime behavior are platform-dependent and not guaranteed beyond local Linux ext4/tmpfs-style test support.
