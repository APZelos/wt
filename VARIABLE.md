# VARIABLE.md

## Purpose

This document defines variable and constant declaration practices for `zw`.
Use it when you create, rename, or refactor variables and constants.

## Goals

- improve readability and intent clarity
- reduce accidental shadowing and hidden state
- keep naming and declaration style consistent across packages

## Core rules

1. Use the smallest name that clearly conveys purpose.
2. Keep scope as narrow as possible.
3. Prefer immutable values (`const`) when possible.
4. Avoid single-letter variable names.
5. Avoid reusing ambiguous names across different meanings in the same scope.

## Constants

### What

Use `const` for compile-time literals such as:

- flag names
- environment variable names
- file names and directory names
- fixed messages and known identifiers

### Why

- communicates immutability
- avoids accidental reassignment
- centralizes repeated literals for easier maintenance

### When

- when a value is known at compile time and should not change at runtime
- when multiple call sites share the same literal

Do not use `const` for runtime-computed values.

## Const block organization

### What

Group related constants in one `const (...)` block.

### Why

- improves scanability
- reduces declaration noise
- keeps related configuration values together

### When

- use one block when constants belong to the same feature or file concern
- split into separate blocks when concerns are unrelated and grouping harms readability

Practical guideline:

- keep constants ordered by concern
- use blank lines between concern groups

## Variables

### What

Use `var` for runtime state and values that cannot be constants.

### Why

- makes mutability explicit
- avoids overusing package-level state

### When

- prefer local variables inside functions
- use package-level variables only when justified (for example sentinel errors)

## Naming guidance

- Names should express business meaning (`repositoryRoot`, `globalConfigPath`).
- Boolean names should read as conditions (`debugEnabled`, `gitMarkerAsFile`).
- Collections should use plural nouns (`layers`, `candidates`).
- Include units in duration and size names (`timeoutMilliseconds`).

## Declaration style

- Use `:=` when type is obvious and scope is local.
- Use `var` with explicit type when zero value setup or type clarity is needed.
- Declare values as close as possible to first use.
- Avoid variable shadowing, especially for `err`.

## Sentinel errors

Sentinel errors should be package-level variables:

```go
var errRepositoryRootNotFound = errors.New("repository root not found")
```

Use `errors.Is` to check sentinels at call sites.

## Checklist

Before finalizing a change:

- Can any `var` become a `const`?
- Are names clear without reading implementation details?
- Is scope minimal?
- Is there avoidable shadowing?
- Are related constants grouped coherently?
