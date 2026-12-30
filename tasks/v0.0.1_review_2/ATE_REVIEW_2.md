# ATE — Reconciliation and indexing performance review

## Background

During testing on a large filesystem, `ate load` appears to become stuck during the reconciliation phase. The process continues consuming approximately 100% CPU, but the progress indicator does not advance.

A static review of the implementation identified several bugs, performance bottlenecks and misleading progress indicators.

The goal is to improve performance, scalability and observability without changing ATE's fundamental architecture or compromising data integrity.

## 1. Missing reconciliation progress reporting

**Priority:** High  
**Type:** Bug / usability  
**Affected files:**
- `internal/storage/load_status.go`
- `internal/storage/reconciliation.go`
- `internal/cli/progress.go`

### Problem

`RunReconciliation()` reports progress before and after calling `ApplyReconcilePlan()`.

However, `ApplyReconcilePlan()` does not report progress while processing individual reconciliation items.

Consequently, the CLI displays zero completed items throughout the entire database write transaction, making the application appear frozen.

### Required changes

- Pass a progress callback into `ApplyReconcilePlan()`.
- Report progress as reconciliation items are processed.
- Include the current item, total item count, action and path where appropriate.
- Throttle terminal rendering to avoid excessive output and performance degradation.
- Distinguish processing completion from successful transaction commit.
- Preserve progress output on stderr and command results on stdout.

### Acceptance criteria

- Progress advances during large database transactions.
- The user can distinguish active processing from a stalled operation.
- Successful completion is reported only after the transaction commits.
- Progress reporting does not significantly degrade performance.

## 2. Broken checksum caching

**Priority:** Critical  
**Type:** Bug  
**Affected files:**
- `internal/storage/load_status.go`
- `internal/storage/reconciliation.go`
- `internal/storage/checksum.go`

### Problem

`ChecksumForObservation()` determines whether an existing checksum can be reused by comparing file size, modification time and filesystem identity.

However, `findStoredChecksum()` does not populate `ChecksumRecord.ModTime`.

Additionally, `StoredObject` does not currently contain modification time, and `StoredActiveObjects()` does not retrieve it from the database.

Consequently, the modification-time comparison normally fails, causing unchanged files to be hashed again during every load.

This is particularly expensive for large files, network-mounted storage and NAS devices.

### Required changes

- Add modification time to `StoredObject`.
- Retrieve modification time in `StoredActiveObjects()`.
- Populate `ChecksumRecord.ModTime`.
- Only reuse a checksum if it is non-empty, valid and satisfies the existing metadata comparison policy.
- Preserve forced checksum recalculation through `--verify`.
- Ensure files without previously calculated checksums are handled correctly when checksum calculation is enabled.

### Acceptance criteria

- Initial indexing calculates checksums.
- Subsequent loads reuse checksums for unchanged files.
- Modified files receive new checksums.
- `--verify` forces checksum recalculation when checksum calculation is enabled.
- Missing checksums are not treated as valid cached checksums.
- Regression tests cover all these scenarios.

## 3. Quadratic checksum lookup complexity

**Priority:** Critical  
**Type:** Performance  
**Affected file:** `internal/storage/load_status.go`

### Problem

`findStoredChecksum()` performs a linear search through all stored objects for every observed regular file.

For N observed files and M stored objects, this produces O(N × M) complexity.

For a fully indexed storage containing 100,000 regular files, this can result in approximately five billion path comparisons.

### Required changes

Build a lookup map once before processing observations:

```go
storedByPath := make(map[string]StoredObject, len(stored))

for _, object := range stored {
    storedByPath[object.Path] = object
}
```

Use direct map lookups instead of repeatedly iterating through the stored objects.

Preserve deterministic handling of object identities and lifecycle states.

### Acceptance criteria

- No repeated linear search through stored objects for checksum lookup.
- Average lookup complexity is O(1) per observation.
- Overall lookup preparation and processing complexity is O(N + M).
- Existing checksum behavior remains unchanged apart from the caching bug fix.

## 4. Quadratic move detection

**Priority:** High  
**Type:** Performance  
**Affected file:** `internal/storage/reconciliation.go`

### Problem

`BuildReconcilePlan()` searches through stored objects for every newly observed path when identifying potential move candidates.

This can produce quadratic complexity when large numbers of files are added or moved within an existing storage.

The final deletion detection also iterates through matched moves instead of using direct membership lookups.

### Required changes

- Build a lookup map of missing stored objects keyed by filesystem identity and object type.
- Store all matching candidates for each identity, not just one.
- Use direct lookups when identifying potential moves.
- Use a set of matched object IDs during deletion detection.
- Preserve existing one-to-one matching and ambiguity detection rules.

### Acceptance criteria

- Move detection does not repeatedly scan all stored objects.
- Ambiguous filesystem identities do not cause incorrect tag inheritance.
- Hardlinks and multiple move candidates are handled conservatively.
- Existing reconciliation correctness tests continue to pass.

## 5. Excessive SQL statement execution

**Priority:** High  
**Type:** Performance  
**Affected file:** `internal/storage/reconciliation.go`

### Problem

Creating a regular-file object with three technical tags can require:

- One object INSERT.
- Three tag SELECT statements.
- Up to three tag INSERT statements.
- Three assignment INSERT statements.

This results in approximately 7–10 SQL statements per regular file.

Indexing 100,000 files may therefore require between 700,000 and 1,000,000 SQL statements.

The existing single-transaction architecture is appropriate, but statement preparation and repeated tag resolution introduce unnecessary overhead.

### Required changes

- Reuse prepared SQL statements within the reconciliation transaction.
- Introduce a transaction-local cache mapping technical tag category/value pairs to database IDs.
- Avoid repeatedly resolving common tags such as MIME types and file extensions.
- Evaluate batch inserts where practical and beneficial.
- Profile SQL execution before and after optimization.
- Preserve transaction atomicity and rollback behavior.

### Acceptance criteria

- Common technical tags are resolved once per transaction where possible.
- SQL statements are prepared once and reused.
- No duplicate tag definitions or assignments are introduced.
- Failed reconciliation transactions roll back completely.
- Performance improvements are demonstrated through benchmarks.

## 6. Unnecessary updates of unchanged objects

**Priority:** High  
**Type:** Performance  
**Affected file:** `internal/storage/reconciliation.go`

### Problem

`BuildReconcilePlan()` currently generates an `ActionUpdate` for existing active objects with matching paths and identities, even when their metadata has not changed.

Every regular-file update also calls `refreshTechnicalTags()`, which deletes existing technical tag assignments and recreates them.

Consequently, loading an unchanged storage can generate a large number of unnecessary database writes.

### Required changes

- Compare stored and observed metadata before generating update actions.
- Do not generate update actions for unchanged objects.
- Refresh technical tags only when relevant attributes change or technical tags require repair.
- Preserve user-assigned tags.
- Ensure checksum policy changes and newly calculated checksums are persisted correctly.

### Acceptance criteria

- Loading an unchanged storage produces no unnecessary object updates.
- Unchanged technical tags are not deleted and recreated.
- Renamed or modified files receive appropriate metadata updates.
- User-assigned tags remain intact.

## 7. Misleading progress stage terminology

**Priority:** Medium  
**Type:** Usability

### Problem

The current CLI uses the following stages:

```text
Scanning storage
(125000/125000) — indexing
(0/132000) reconciliation items — applying
```

The indexing stage primarily calculates checksums and prepares observations. Actual database writes occur during reconciliation.

The reconciliation plan construction also has no dedicated progress stage.

### Required changes

Introduce clearer progress stages, for example:

```text
Scanning filesystem...
Calculating checksums (125000/125000)
Preparing database changes...
Writing database (48231/132000)
Committing transaction...
Done.
```

Consider displaying elapsed time, processing rate and estimated remaining time where reliable.

For large individual files, consider byte-level checksum progress so hashing a large file does not appear stalled.

## 8. Performance regression testing

Introduce repeatable benchmarks using synthetic filesystem trees.

Recommended dataset sizes:

- 1,000 objects
- 10,000 objects
- 100,000 objects
- 1,000,000 objects as an extended benchmark

Measure:

- Initial filesystem scanning time.
- Checksum calculation time.
- Reconciliation plan construction time.
- Database write time.
- Transaction commit time.
- Subsequent unchanged load time.
- Incremental load time.
- Peak memory consumption.
- Database size.
- Objects processed per second.

Test initial loads, unchanged loads, modified files, newly added files, renamed files and deleted files separately.

Include checksum-enabled and checksum-disabled scenarios.

Do not use arbitrary performance targets without establishing a baseline first.

## Implementation constraints

- ATE must remain non-invasive.
- Never modify, move or delete user files.
- Preserve existing tag assignments and object identities.
- Preserve conservative move detection.
- Preserve SQLite transaction atomicity.
- Do not introduce unsafe SQLite durability settings merely to improve benchmark results.
- Avoid unrelated architectural changes.
- Update documentation and tests where necessary.
- Run `go test ./...`, `go test -race ./...` and `go vet ./...` after implementation.

## Recommended implementation order

1. Fix reconciliation progress reporting.
2. Fix checksum caching.
3. Replace quadratic checksum lookups.
4. Eliminate unnecessary updates.
5. Optimize move detection.
6. Optimize SQL execution and technical tag resolution.
7. Improve progress stage terminology.
8. Establish and compare performance benchmarks.

## Review limitations

These findings originate from static inspection of the repository. No runtime profiling or performance benchmarks have been performed.

The missing progress reporting explains why reconciliation appears stuck. The actual cause of the prolonged CPU usage must be confirmed through profiling and measurements rather than assumed.