# 05 - Implement per-command flag parsing

## Goal

Replace placeholder argument handling with explicit `flag.FlagSet` parsing.

## Implementation

- Add one parser function per command or subcommand.
- Enforce options-before-positionals according to the approved G1 policy.
- Add `--` support once G1 defines its operands behavior.
- Reject unknown, repeated, conflicting, or misplaced flags according to G1.
- Keep parser state local to each command.

## Acceptance criteria

- [x] `init`, `load`, `tag`, `untag`, and `find` use `flag.FlagSet` parsing.
- [x] Known options and existing positional shapes are parsed predictably.
- [x] Parser tests cover known options and command-specific help.
- [ ] Final G1 conflict/repeat/arity/exit semantics remain pending owner approval.
