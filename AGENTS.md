# AGENTS.md

This is a greenfield, unreleased project without any users in the stage of local development. Breaking changes without any migration strategy or backwards compatibility support are totally fine.

## Validations

Your changes should be accompanied by the appropriate validations that ensure that the intended behavior/functionality behaves as expected both on happy and unhappy paths.
You should also always ensure that the rest of the functionality has not being broken after your changes.

Always run `make format`, `make lint`, `make build` and `make test` after you applied any changes as well as when your tasks is done and fix any errors.

## Go

### Command and handler workflow

- For creating or changing CLI commands and handlers, follow [COMMAND](COMMAND.md).
- Treat `COMMAND.md` as the source of truth for command boundaries and wiring patterns.

### Best practices

- In general interfaces should be declared at the consumer level and not the implementation level
- Do not use single letters for variable names. Use the smallest word that conveys the variable purpose.

### Input normalization

- Normalize external inputs as close to outer boundaries as possible (CLI args, flags, env vars, config parsing).
- Internal functionality should assume consumers provide normalized input.
- Internal functionality must still validate required invariants and return explicit errors.
- Avoid re-normalizing the same input across internal layers; keep normalization rules centralized at boundaries.
- Candidate contract: candidate producers (for example git candidate builders/listers) own normalization of `zw.Candidate` fields.
- Candidate consumers must treat `zw.Candidate` fields as already normalized/canonical and should not trim, re-normalize, or re-derive values (such as `Target`/`CollisionKey`) internally.
- Candidate consumers should only validate required invariants (for example non-empty required fields, supported type) and return explicit errors when the contract is violated.

### Function declaration order

Keep function order readable from top to bottom.

- Public functions first, private functions after public ones.
- Public functions should be ordered by usage/dependency (a public function used by another should appear first when practical).
- Private functions should be ordered to follow the flow of the public functions that call them.
- Keep business/logic private functions above small utility/helper private functions.
- Keep tiny helpers (for example conversions, simple predicates) near the bottom of the file.

### Constructor pattern

Use constructors to define component behavior and validate required collaborators.

#### Rules

- Constructors must not hide dependency wiring (no implicit defaults for core collaborators)
- Required collaborators must be passed explicitly through a deps struct
- Validate required dependencies in constructors and return an error when missing
- Keep constructors focused on behavior of the component being created
- Do not mix required dependencies and optional behavior in one struct
- If optional behavior is needed, use a separate options type (`Options` / `...Options`) or option funcs

#### Naming

- If a package exposes a single constructor, use:
    - `Deps` for required collaborators
    - `Options` for optional behavior
- If a package exposes multiple constructors, prefix names with the constructor context:
    - `RootCommandDeps`, `RootCommandOptions`
    - `InitCommandDeps`, `InitCommandOptions`
- Constructor functions should read naturally:
    - `New(deps Deps) (*Client, error)`
    - `NewRootCommand(deps RootCommandDeps) (*cobra.Command, error)`

#### Good examples

```go
// internal/git
type Deps struct {
    Runner Runner
}

func New(deps Deps) (*Client, error) {
    if deps.Runner == nil {
        return nil, errors.New("runner is required")
    }

    return &Client{runner: deps.Runner}, nil
}
```

```go
// internal/command
type RootCommandDeps struct {
    WorktreeLister WorktreeLister
    Matcher        Matcher
}

func NewRootCommand(deps RootCommandDeps) (*cobra.Command, error) {
    if deps.WorktreeLister == nil {
        return nil, errors.New("worktree lister is required")
    }
    if deps.Matcher == nil {
        return nil, errors.New("matcher is required")
    }

    // define root command behavior only
}
```

#### Bad examples

```go
// Hidden default dependency in constructor
func New(deps Deps) (*Client, error) {
    if deps.Runner == nil {
        deps.Runner = &ExecRunner{} // hidden wiring
    }
    return &Client{runner: deps.Runner}, nil
}
```

```go
// Ambiguous config struct mixing required and optional fields
type Config struct {
    Runner  Runner        // required
    Timeout time.Duration // optional
    Logger  Logger        // optional
}
```

#### Testing expectations

- Add constructor tests for missing required dependencies
- Command unit tests should validate command behavior, not application composition

### Composition root pattern

Use composition roots (`cmd/...`) to assemble concrete application variants.

#### Rules

- Keep composition (choosing concrete implementations, adding subcommands, env-based wiring) in `cmd/...`
- Composition roots may use constructors, factory funcs, adapters, or literals; composition is not constructor-only
- Keep business/domain behavior out of composition roots; put it in internal packages
- Keep command wiring explicit and local so variants are easy to evolve

#### Good examples

```go
// cmd/zw (composition root)
func buildCLI() (*cobra.Command, error) {
    gitClient, err := git.New(git.Deps{Runner: &git.ExecRunner{}})
    if err != nil {
        return nil, err
    }

    root, err := command.NewRootCommand(command.RootCommandDeps{
        WorktreeLister: gitClient,
        Matcher:        match.NewExactMatcher(),
    })
    if err != nil {
        return nil, err
    }

    root.AddCommand(command.NewInitCommand())
    root.AddCommand(command.NewVersionCommand())
    return root, nil
}
```

#### Bad examples

```go
// Composition leakage into command constructor
func NewRootCommand(deps RootCommandDeps) (*cobra.Command, error) {
    cmd := &cobra.Command{...}
    cmd.AddCommand(NewInitCommand())
    cmd.AddCommand(NewVersionCommand())
    return cmd, nil
}
```

#### Testing expectations

- Add composition-level tests in `cmd/...` to verify wiring (for example subcommands attached)
- Keep composition tests focused on wiring; avoid re-testing command behavior already covered by unit tests

### Testing

When you need create, modify or review tests refer to [TESTING](TESTING.md) for guides, best practises and anti-patterns

### Error handling

When you need create, modify or review error handling refer to [ERROR](ERROR.md) for patterns and conventions.

### Variable declarations

When you need create, modify or review variable and constant declarations refer to [VARIABLE](VARIABLE.md) for patterns and conventions.

## btca

When you need up-to-date information about technologies used in this project, use btca to query source repositories directly.

**Available resources**: cobra, testify, bubbleTea, bubbles, lipGloss, goToml, fuzzy

### Usage

```bash
btca ask -r <resource> -q "<question>"
```

Use multiple `-r` flags to query multiple resources at once:

```bash
btca ask -r bubbleTea -r bubbles -q "How do I integrate Bubble Tea with Bubbles components?"
```
