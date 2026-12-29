# 42 - Run ignore-rule integration coverage

## Goal

Verify ignore behavior across every command family using G5/G23 rules.

## Implementation

- Test load, status, tag, untag, autoload, recursive operations, migrate, and nested storages.
- Compare key fixtures with Git-compatible behavior where applicable.
- Test unreadable parents, changing rules, negation, symlinks, and renamed directories.
- Record unsupported Git edge cases only after G5 approval.

## Acceptance criteria

- Ignored targets never receive or inherit assignments through an override.
- Ignored records retain tags and produce approved warnings.
- Any stable-release incompatibility is documented rather than claimed.
- [x] Load/status plans report ignored observations and active objects consistently.
- [x] Tag/untag and recursive/autoload behavior reject ignored targets.
- [x] Ignored records retain existing identity and assignments across rule changes.
- [x] Nested `.ate` metadata is treated as ordinary outer-storage content.
- [x] Symlinks are evaluated as link objects and never followed for ignore traversal.
