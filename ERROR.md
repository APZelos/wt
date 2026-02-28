# ERROR.md

## Purpose

This document defines error-handling patterns for `wt` so behavior is predictable,
testable, and easy to reason about.

## Core rules

1. Return errors; do not `panic` for expected runtime failures.
2. Add context when propagating errors with `%w`.
3. Keep non-fatal source absence explicit (for example missing optional config).
4. Fail fast on malformed or unreadable discovered inputs.
5. Use `errors.Is` / `errors.As` for semantic checks, never string matching.

## Wrapping and context

Wrap with operation context at package boundaries and important steps.

```go
if err != nil {
    return fmt.Errorf("read local config file %q: %w", path, err)
}
```

Guideline: context should explain **what operation failed**, not restate obvious
implementation details.

## Sentinel errors

Use sentinel errors only for meaningful control flow decisions.

```go
var errRepositoryRootNotFound = errors.New("repository root not found")
```

Use sentinels when a caller must distinguish one class of error from another,
for example:

- optional source should be skipped
- malformed source should fail startup

## `errors.Is` and `errors.As`

- Use `errors.Is(err, target)` for sentinel and standard-library class checks
  (for example `os.ErrNotExist`).
- Use `errors.As(err, &typedErr)` when behavior depends on a concrete error type.

### Important learning: flat checks are safe

`errors.Is(nil, target)` returns `false`, so nested checks are unnecessary.

Prefer this:

```go
if errors.Is(err, os.ErrNotExist) {
    return config.LayerConfig{}, nil
}
if err != nil {
    return config.LayerConfig{}, fmt.Errorf("read local config file %q: %w", path, err)
}
```

Instead of nesting:

```go
if err != nil {
    if errors.Is(err, os.ErrNotExist) {
        return config.LayerConfig{}, nil
    }
    return config.LayerConfig{}, fmt.Errorf("...")
}
```

Flat checks reduce branching and improve scanability without changing behavior.

## Context cancellation and deadlines

Treat cancellation as expected control flow, not exceptional failure.

### Rules

1. Context-aware functions must accept `ctx context.Context` as the first parameter.
2. Do not create `context.Background()` in internal/domain paths.
   - Allowed only at composition boundaries when no caller context exists.
3. For non-trivial work, check cancellation at function entry:

```go
if err := ctx.Err(); err != nil {
    return nil, err
}
```

4. Preserve cancellation identity:
   - return `ctx.Err()` directly, or wrap with `%w`
   - use `errors.Is(err, context.Canceled)` and
     `errors.Is(err, context.DeadlineExceeded)`
   - never use string matching for cancellation checks

### What "potentially large loops" means

A loop is potentially large when any of the following is true:

- iteration count scales with external input (arguments, files, git output,
  repository size, network data)
- per-iteration work is non-trivial (matching, parsing, allocations, regex,
  subprocess calls)
- the loop is nested and at least one dimension is unbounded

### Cancellation checks inside loops

- always check cancellation at function entry
- in potentially large loops, check at least once per outer iteration
- in nested loops, add inner-loop checks when inner work is non-trivial
- use "every N iterations" checks only for proven hot paths and document why

### Tradeoffs and guardrails

Loop cancellation checks can introduce overhead and clutter if overused.
Cancellation can also mask a more informative underlying error when both happen
around the same time.

Guardrails:

- keep checks at clear boundaries (entry + outer loop by default)
- optimize check frequency only with evidence (benchmarks/profiles)
- design side effects to be safe under partial progress

### CLI behavior

- treat `context.Canceled` as expected user control flow
- at CLI top-level, prefer exiting with status code `130` without noisy stderr
- keep `context.DeadlineExceeded` messages concise and actionable

## Optional source pattern

For optional inputs (like local/global config files):

- missing source (`os.ErrNotExist`) => non-fatal skip
- no repository context => non-fatal skip
- read/decode error on discovered source => fatal

This keeps startup policy deterministic.

## CLI-facing error style

Errors surfaced to CLI users should be concise, contextual, and safe.

- Keep messages actionable: include the failing operation and key identifier
  (for example file path, command, flag value).
- Keep style consistent: lowercase, no trailing period, no noisy prefixes.
- Avoid leaking sensitive data (tokens, secrets, full env dumps, private paths
  beyond what is needed to act).
- Preserve cause chains with `%w` internally so callers can inspect classes with
  `errors.Is` / `errors.As`.
- Do not expose implementation-only details unless they help users fix the issue.

Example pattern:

```go
if err != nil {
    return fmt.Errorf("resolve local config: %w", err)
}
```

When `err` already includes path context, the final output remains short and
useful while preserving the full cause chain.

## Testing expectations

For error-related changes, test at least:

- happy path
- skip path (optional missing source)
- unhappy path (malformed/input read failure)
- error context includes useful identifiers (for example file path)
