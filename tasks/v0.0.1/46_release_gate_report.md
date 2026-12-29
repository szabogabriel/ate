# ATE stable-release gate report

Date: 2026-12-29

## Supported release target

- OS: Linux
- Architecture: amd64
- Filesystem: local writable filesystem with reliable SQLite locking
- Executable: `ate`
- License: Apache-2.0
- Artifact verification: SHA-256 checksum file

## Unsupported or deferred

- Cross-platform support is not claimed for stable release.
- Multi-host network filesystem writes have no guarantee.
- Signing and reproducible-build claims are deferred.
- JSON and TQL output remain deferred.
- No stable-release claim should be made until all G1-G12 acceptance evidence is complete.

## Verification commands

```bash
make test
make build
make release
make checksums
```
