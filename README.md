# wt

`wt` helps you jump between Git worktrees quickly.

You type a query, and `wt` prints the target directory path. With shell integration enabled, that also means your shell can `cd` there automatically.

## Install

Build from this repo:

```bash
make build
./bin/wt version
```

Or install with Go:

```bash
go install ./cmd/wt
wt version
```

## Quick Start (zsh)

1) Enable shell integration:

```bash
eval "$(wt init zsh)"
```

2) Navigate with queries:

```bash
wt main
wt feature/login
wt ma
```

3) If your query is also a command name, use `--` to force query mode:

```bash
wt -- version
```

If you prefer not to use shell integration, you can still use:

```bash
cd "$(wt main)"
```

## Commands

### `wt [query]`

Resolve a worktree target from a query.

Examples:

```bash
wt main
wt ma
wt --match-strategy exact main
```

### `wt init <shell>`

Print shell integration script.

Currently supported:

- `zsh`

Example:

```bash
eval "$(wt init zsh)"
```

### `wt config`

Print the effective configuration (after defaults, files, and flags are merged).

```bash
wt config
```

### `wt version`

Print the current CLI version.

```bash
wt version
```

### `wt completion [bash|fish|powershell|zsh]`

Generate shell completion scripts.

Examples:

```bash
wt completion zsh > "${fpath[1]}/_wt"
wt completion bash > "$(brew --prefix)/etc/bash_completion.d/wt"
```

## Flags

Global flags (work with all commands):

- `--debug` enable debug logging
- `--match-strategy <exact|hybrid|fuzzy>` override matching strategy (default: `hybrid`)
- `-h, --help` show help

Root query flag:

- `-c, --create` exact-or-create mode for `wt [query]`

Note: `--create` is for `wt [query]` only, not subcommands like `wt version`.

## Create Mode (`--create`)

`--create` is useful when you want one command that either reuses an existing worktree or starts a new one.

Behavior:

1. Search exact matches only.
2. If an exact worktree exists, return its path.
3. If an exact branch exists, return an error (to avoid accidental ambiguity).
4. If nothing matches exactly, prompt for:
   - worktree name (default: your query)
   - base branch (default: current branch)

Examples:

```bash
# exact worktree -> returns path
wt --create main

# exact branch -> explicit error
wt --create feature/login
```

## Configuration

`wt` uses TOML config files.

Priority (highest wins):

1. CLI flags
2. Local config (`.wt.toml`)
3. Global config (`config.toml`)
4. Built-in defaults

### Config file locations

Global config:

- `$XDG_CONFIG_HOME/wt/config.toml`
- fallback: `$HOME/.config/wt/config.toml`

Local config:

- `.wt.toml` in your repository/worktree

### Available options

`[debug]`

- `enabled = true|false`

`[match]`

- `strategy = "exact" | "hybrid" | "fuzzy"`

`[worktree]`

- `layout = "sibling" | "subdir"`
- `sibling_format = "..."` (must include `${WORKTREE}`; can also use `${REPO}`)
- `subdir_dir = "..."` (single relative directory name; default `.worktrees`)
- `slugify = true|false` (flatten names like `feature/login` -> `feature-login`)

### Example global config

```toml
[debug]
enabled = false

[match]
strategy = "hybrid"

[worktree]
layout = "sibling"
sibling_format = "${REPO}-${WORKTREE}"
slugify = false
```

### Example local config

```toml
[worktree]
layout = "subdir"
subdir_dir = ".wt"
slugify = true
```

### Configure quickly

Create/edit global config:

```bash
mkdir -p "${XDG_CONFIG_HOME:-$HOME/.config}/wt"
$EDITOR "${XDG_CONFIG_HOME:-$HOME/.config}/wt/config.toml"
```

Create/edit local config:

```bash
$EDITOR .wt.toml
```

Check what `wt` is actually using:

```bash
wt config
```

## Debug Logs

When debug is enabled (`--debug` or config), logs are written to:

- `$XDG_STATE_HOME/wt/debug.log`
- fallback: `$HOME/.local/state/wt/debug.log`

## Non-interactive Environments

Some flows need prompts (for example creating from a branch or `--create` with no exact match).

If the command runs without an interactive terminal, those prompt-based flows fail with an interactive prompt error.
