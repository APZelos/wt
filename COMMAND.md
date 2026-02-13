# COMMAND.md

## Purpose

This document is the implementation guide for creating and evolving CLI commands
in `zw`.

Use it when you add a new command or refactor an existing one.

## Source of Truth

- Command wiring lives in `cmd/zw`.
- Command behavior lives in handler structs under `internal/command`.
- Shared runtime config/logger resolution lives in `cmd/zw/runtime.go`.

If this document and code disagree, treat that as a bug and fix one of them
immediately.

## Architecture Boundaries

1. `cmd/zw` owns Cobra command definitions and CLI composition.
2. `internal/command` owns business behavior only (no Cobra command creation).
3. Handlers follow constructor pattern:
   - `New<Name>Handler(deps <Name>HandlerDeps) (*<Name>Handler, error)`
   - validate required deps in constructor
4. Handlers expose one execution entry point (`Handle`).
5. Runtime config/logger policy is centralized in `Runtime` and reused.
6. If debug logger initialization fails, command execution must fail.
7. Handlers receive narrow deps, never a broad config blob.
8. `buildCLI` creates one `rt := NewRuntime()` and reuses it across commands.
9. Command callbacks do not call `config.MergeLayerConfigs` directly; they use
   `rt` methods (`rt.Logger(cmd)`, `rt.Config(cmd)`, and future runtime methods).

## Current Command Pattern

Each command adapter in `cmd/zw` receives a single handler function.

Example shape:

```go
type rootCommandHandler func(ctx context.Context, cmd *cobra.Command, queryInput string) (string, error)

func newRootCommand(handle rootCommandHandler) (*cobra.Command, error) {
    if handle == nil {
        return nil, errors.New("root handler is required")
    }

    return &cobra.Command{
        Use: "zw [query]",
        RunE: func(cmd *cobra.Command, args []string) error {
            target, err := handle(cmd.Context(), cmd, args[0])
            if err != nil {
                return err
            }
            _, err = fmt.Fprintln(cmd.OutOrStdout(), target)
            return err
        },
    }, nil
}
```

The handler function receives `*cobra.Command` so it can resolve the runtime
logger through `Runtime.Logger(cmd)`.

Use callback signatures that match the command shape:

- include `ctx context.Context` when the handler execution is context-aware
- otherwise use `func(cmd *cobra.Command, args...) error`

## How To Add a New Command

Assume we are adding `zw foo`.

### 1) Create handler behavior in `internal/command`

Files:

- `internal/command/foo_handler.go`
- `internal/command/foo_handler_test.go`

Rules:

- No `cobra` import in `internal/command`
- Constructor validates required deps
- `Handle` contains behavior only

Template:

```go
package command

type FooHandler struct {
    logger zw.Logger
    service FooService
}

type FooHandlerDeps struct {
    Logger  zw.Logger
    Service FooService
}

func NewFooHandler(deps FooHandlerDeps) (*FooHandler, error) {
    if deps.Logger == nil {
        return nil, errors.New("logger is required")
    }
    if deps.Service == nil {
        return nil, errors.New("service is required")
    }

    return &FooHandler{logger: deps.Logger, service: deps.Service}, nil
}

func (handler *FooHandler) Handle(ctx context.Context, name string) (string, error) {
    // behavior only
}
```

### 2) Create Cobra adapter in `cmd/zw`

Files:

- `cmd/zw/command_foo.go`
- `cmd/zw/command_foo_test.go`

Responsibilities:

- define Cobra metadata (`Use`, `Short`, `Args`, etc)
- map args/output/errors between Cobra and handler
- do not implement business logic in adapter

Template:

```go
type fooCommandHandler func(ctx context.Context, cmd *cobra.Command, name string) (string, error)

func newFooCommand(handle fooCommandHandler) (*cobra.Command, error) {
    if handle == nil {
        return nil, errors.New("foo handler is required")
    }

    return &cobra.Command{
        Use: "foo <name>",
        Args: cobra.ExactArgs(1),
        SilenceErrors: true,
        SilenceUsage:  true,
        RunE: func(cmd *cobra.Command, args []string) error {
            output, err := handle(cmd.Context(), cmd, args[0])
            if err != nil {
                return err
            }
            _, err = fmt.Fprintln(cmd.OutOrStdout(), output)
            return err
        },
    }, nil
}
```

### 3) Wire concrete dependencies in `buildCLI`

File:

- `cmd/zw/cli.go`

Pattern:

1. Resolve runtime logger from `rt.Logger(cmd)`
2. Construct concrete collaborators
3. Construct handler with explicit deps
4. Execute handler

Template:

```go
rt := NewRuntime()

fooCommand, err := newFooCommand(func(ctx context.Context, cmd *cobra.Command, name string) (string, error) {
	runtimeLogger, err := rt.Logger(cmd)
	if err != nil {
		return "", err
	}

	service, err := foo.NewService(foo.ServiceDeps{Logger: runtimeLogger})
	if err != nil {
		return "", fmt.Errorf("create foo service: %w", err)
	}

	handler, err := command.NewFooHandler(command.FooHandlerDeps{
		Logger:  runtimeLogger,
		Service: service,
	})
	if err != nil {
		return "", fmt.Errorf("create foo handler: %w", err)
	}

	return handler.Handle(ctx, name)
})
if err != nil {
	return nil, fmt.Errorf("create foo command: %w", err)
}

rootCommand.AddCommand(fooCommand)
```

### 4) Extend runtime when shared deps grow

If a new cross-command dependency appears (for example telemetry client,
feature flag client, or config-derived policy object), add a new method to
`Runtime` instead of duplicating assembly in each command callback.

Rules:

- keep shared config precedence in `Runtime.Config(cmd)`
- keep shared construction and fail-fast behavior in `Runtime` methods
- keep command callbacks focused on wiring handlers and mapping I/O
- add unit tests for every new runtime method

## Testing Requirements

For every command:

1. Handler unit tests (`internal/command/*_handler_test.go`)
   - constructor missing deps
   - happy path
   - unhappy paths
2. Adapter tests (`cmd/zw/command_*_test.go`)
   - constructor nil handler
   - arg validation mapping
   - output mapping
   - error propagation
3. CLI composition tests (`cmd/zw/cli_test.go`)
   - command is attached to root
   - representative command execution works
4. Runtime unit tests (`cmd/zw/runtime_test.go`) when runtime behavior changes
   - config merge precedence where applicable
   - happy path and unhappy path for new runtime method(s)

## Validation Commands

Always run after changes:

- `make format`
- `make lint`
- `make build`
- `make test`

## Anti-Patterns

- Creating Cobra commands inside `internal/command`
- Importing `cobra` in handler packages
- Reading config files/flags directly in handlers
- Hidden dependency defaults in constructors
- Passing giant config structs through all handlers

## Existing Reference Implementations

Use these files as examples:

- `cmd/zw/command_root.go`
- `cmd/zw/command_init.go`
- `cmd/zw/command_version.go`
- `cmd/zw/runtime.go`
- `internal/command/root_handler.go`
- `internal/command/init_handler.go`
- `internal/command/version_handler.go`

## Maintenance

When command architecture changes, update this file in the same change set.

Update checklist:

1. Keep boundaries section aligned with code
2. Keep templates aligned with actual signatures
3. Keep reference file list current
4. Keep testing requirements aligned with repository policy
