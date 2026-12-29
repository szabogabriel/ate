# 32 - Implement tag parsing

## Goal

Parse comma-separated tags and optional categories.

## Implementation

- Split tags on commas and categories on the first colon.
- Trim approved surrounding whitespace according to G11.
- Deduplicate repeated tags.
- Reject empty categories or values and literal commas or colons in components.
- Preserve stored spelling and case-sensitive identity.

## Acceptance criteria

- [x] Plain and categorized tags parse from comma-separated expressions.
- [x] Surrounding whitespace is trimmed and internal whitespace is preserved.
- [x] Repeated exact identities are deduplicated without normalization.
- [x] Empty, malformed, and reserved-component forms are rejected.
- [x] Unicode and case differences are preserved.
- [x] Parsing is storage-independent and mutates nothing.
