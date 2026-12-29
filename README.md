# ATE — Another Tag Extension

**Organize without moving.**

ATE is a local semantic index and tagging tool for existing directory trees. It keeps searchable metadata under `.ate/` while files remain in place.

## Quick start

```bash
mkdir -p ~/archive
cd ~/archive
ate init
ate load
ate tag 'holiday,location:Italy' photos/*.jpg
ate find holiday
ate find --scope photos --name '*.jpg' location:Italy
ate info
```

ATE indexes files explicitly. Run `ate load` after adding, moving, changing, or deleting files.

## Install

Requires Go 1.24 or later.

```bash
go install github.com/szabogabriel/ate@latest
```

To build and install from a source checkout:

```bash
make build
make install
```

The install target places `ate` in `~/.local/bin` by default. Make sure that directory is on `PATH`.

## Create a storage

```bash
ate init
ate init --load
ate init /path/to/archive
ate init --load /path/to/archive
```

`ate init` creates `.ate/config` and `.ate/ate.db` but does not index files. `ate init --load` creates and indexes the storage immediately.

A storage is discovered by walking upward from the current directory. The first `.ate` directory found is used. Storages may be nested.

```text
archive/
  .ate/
    config
    ate.db
  photos/
  documents/
  .ateignore
```

Remove `.ate/` manually to remove the ATE index. This does not change indexed files.

## Load and progress

```bash
ate load
ate load .
ate load photos/
ate load photo.jpg
ate load --dry-run photos/
ate load --verify photos/
ate status
ate status photos/
```

Without a target, `load` scans the entire storage. A target can be a file or directory relative to the storage root.

- `--dry-run` previews changes without saving them.
- `--verify` recalculates checksums instead of trusting cached metadata.
- `status` performs read-only reconciliation reporting.

Mutating loads write reconciliation progress to stderr:

```text
(1/12) photos/a.jpg — indexing
(12/12) — complete
```

The reconciliation plan remains on stdout. On an interactive terminal, progress updates in place; when output is redirected, it prints one line per event. `--dry-run` is silent on progress.

## Tag files

Tag grammar:

```text
tag-list := tag ("," tag)*
tag      := [category ":"] value
```

Examples:

```bash
ate tag holiday photo.jpg
ate tag 'holiday,location:Italy,2026' photos/*.jpg
ate tag --recursive holiday photos/
ate tag --autoload holiday new-photo.jpg
ate untag holiday photo.jpg
ate untag --recursive holiday photos/
```

Tags are case-sensitive and the category/value pair is the tag identity. `Italy`, `location:Italy`, and `origin:Italy` are separate tags. The tag list comes before target paths.

Tagging a directory affects that directory only unless `--recursive` is used. Recursive operations include existing descendant files and directories.

Each new regular-file object also receives technical tags:

- `mime-type:<MIME>`
- `file.extension:<lowercase-extension>` when present
- `file.name:<basename>`

Technical tags are refreshed when a file is indexed again or recognized as moved or modified.

## Manage tags

```bash
ate tags
ate tags photo.jpg
ate tags rename holiday vacation
ate tags rename --merge holiday vacation
ate tags delete holiday
```

`ate tags` lists all tags. Adding a file path lists tags assigned to that object.

Renaming a tag to an existing tag rejects the operation unless `--merge` is used. Deleting a tag removes its assignments, not any files.

## Search

Search uses the local index, not a live filesystem scan:

```bash
ate find holiday
ate find holiday,location:Italy
ate find --any holiday,business
ate find --exclude business,work holiday
ate find -i location:italy
ate find --untagged
ate find --scope photos holiday
ate find --name '*.pdf'
ate find --type directory
ate find --name '*.jpg' holiday
ate find --type file --untagged
ate find --include-deleted holiday
ate find --deleted holiday
```

Positive tags use AND matching by default. `--any` makes positive tags use OR matching. `--exclude` excludes objects matching any excluded tag. `--scope` restricts the search to a relative directory or file. `--name` uses a shell-style filename pattern.

Use `ate find -h` for all search options.

## Locate an external file

```bash
ate locate ~/Downloads/report.pdf
ate locate /mnt/incoming/photo.jpg
```

`locate` compares one regular file outside the storage against active indexed files. It uses checksum first, then filename, size, and modification time to rank matches. The command prints absolute vault paths and the evidence that matched.

When several files receive the strongest score, all strongest matches are printed. `locate` does not modify, copy, move, or tag the external or indexed file.

## Ignore rules

Create `.ateignore` files to exclude files and directories from indexing:

```gitignore
*.tmp
build/
/private/**
!private/keep.txt
```

Ignore rules may be placed in the storage root or nested directories. Nested rules apply relative to their directory and inherit from parent directories. Negation rules may restore an excluded path unless their parent directory is excluded.

Ignored objects are not returned by ordinary searches. Changing ignore rules does not remove existing tags.

## Configuration

```bash
ate config
ate config storage.name
ate config storage.name 'Personal Archive'
ate config indexing.checksum.enabled false
```

Configuration is stored in `.ate/config` as Git-style INI. Protected storage metadata cannot be changed through `ate config`.

## Information, pruning, and maintenance

```bash
ate info
ate prune --dry-run
ate prune
ate migrate
ate upgrade --dry-run
ate upgrade
```

`ate info` reports storage metadata and object/tag counts without scanning the filesystem.

`ate prune` permanently removes deleted object history and its assignments. It does not prune ignored objects, unused tag definitions, or user files.

`ate migrate` validates a relocated storage and reports differences; it does not move files. `ate upgrade --dry-run` previews database migrations, and `ate upgrade` applies them explicitly.

## Other commands

```bash
ate help
ate help tag
ate tag --help
ate find --help
ate locate --help
ate --version
```

Options must appear before positional arguments. Use `--` to end option parsing.

## Safety and limitations

- ATE never moves, renames, edits, or deletes user files.
- Reading file content for indexing and checksums is allowed.
- `locate` is the explicit exception that reads a user-specified file outside the indexed vault.
- Operations are synchronous and explicitly initiated.
- Storage metadata is local under `.ate/`.
- Symlinks are indexed as objects and are not followed.
- Identical content alone does not prove that an object has moved.
- Permission failures and incomplete scans are not treated as deletions.
- Local writable Linux filesystems are the primary supported environment.
- JSON output and a TQL query language are not available.

## Development

```bash
go test ./...
go build ./...
make test
make build
make release
make checksums
```

The main executable is in `main.go`; CLI handling is under `internal/cli/`, reconciliation and storage under `internal/storage/`.
