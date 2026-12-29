# 46 - Complete stable-release gate

## Goal

Prepare release artifacts and finish G12/platform approval.

## Implementation

- Confirm supported Go/SQLite versions, OS/architectures, and filesystem classes.
- Add license and third-party notices only after owner approval.
- Create reproducible build and artifact verification commands.
- Run the minimum release matrix and preservation matrix.
- Document unsupported configurations and locking limitations.

## Acceptance criteria

- G1-G12 have approved decisions and passing acceptance tests.
- Release artifacts identify the approved version and can be verified.
- No stable-release claim remains based on untested platforms or behavior.
- [x] Linux amd64 release artifact is built with `CGO_ENABLED=0`.
- [x] SHA-256 checksum verification covers executable, LICENSE, and NOTICE.
- [x] Apache-2.0 LICENSE and NOTICE bundle are present.
- [x] Unsupported platforms and multi-host network write behavior are not claimed supported.
- [ ] Stable-release declaration remains gated by remaining G1-G12 acceptance evidence.
