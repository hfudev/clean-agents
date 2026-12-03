# Contributing to clean-agents

Thanks for your interest in contributing! The most common and valuable contribution is adding or updating YAML rules for AI coding agents.

## Adding Support for a New Agent

Built-in rules live in `internal/rule/rules/*.yaml` and are automatically embedded into the binary via `//go:embed rules/*.yaml` — no Go code changes are needed to add a new agent.

### 1. Create a Rule File

Add `internal/rule/rules/<agent-id>.yaml` (or test locally first in `~/.config/clean-agents/rules/<agent-id>.yaml`).

#### Full Schema Reference

```yaml
# Required: unique lowercase identifier (matches filename without .yaml)
id: my-agent

# Required: human-readable display name
name: My Agent

# Optional: alternative CLI names (case-insensitive)
aliases:
  - ma
  - my-agent-cli

# Required: short description shown in `clean-agents list`
description: Short description of the agent

# Optional: how the agent can be installed
packages:
  - manager: npm                  # see supported managers below
    name: "@org/my-agent"
  - manager: npm
    name: "my-agent-legacy"
    legacy: true                  # marks renamed/deprecated package names
    note: old unscoped npm name   # optional context
  - manager: binary
    name: "~/.local/bin/my-agent" # standalone binary path (~ supported)
  - manager: app
    name: "/Applications/MyAgent.app" # macOS .app bundle

# Optional: residual files and directories
paths:
  - path: "~/.cache/my-agent"     # supports ~/ expansion and glob patterns (*, ?, [...])
    tier: cache                   # cache | data | config
  - path: "~/Library/Caches/MyAgent*"
    tier: cache
    os: [darwin]                  # optional OS filter: darwin, linux, windows (omit for all)
  - path: "~/.local/share/my-agent"
    tier: data
  - path: "~/.config/my-agent"
    tier: config
  - path: "~/.my-agent-old"
    tier: config
    legacy: true
    note: legacy home directory

# Optional: read-only substrings checked in shell rc files by `doctor` / `scan --check-shell`
shell_patterns:
  - "MY_AGENT_API_KEY"
  - "my-agent"

# Optional: executable basenames checked by `doctor` and interactive clean warnings
process_names:
  - my-agent
```

#### Supported `packages[].manager` Values

| Manager | Detection | Uninstall Command |
| --- | --- | --- |
| `brew` | `brew list --formula --full-name -1` | `brew uninstall <name>` |
| `brew-cask` | `brew list --cask --full-name -1` | `brew uninstall --cask <name>` |
| `npm` | `npm list -g --depth=0 --json` | `npm uninstall -g <name>` |
| `pnpm` | `pnpm list -g --depth=0 --json` | `pnpm remove -g <name>` |
| `bun` | `bun pm ls -g` | `bun remove -g <name>` |
| `uv` | `uv tool list` | `uv tool uninstall <name>` |
| `pipx` | `pipx list --json` | `pipx uninstall <name>` |
| `cargo` | `cargo install --list` | `cargo uninstall <name>` |
| `binary` | `os.Lstat(path)` | Moved to Trash (or deleted with `--permanent`) |
| `app` | `os.Lstat(path)` | Moved to Trash (or deleted with `--permanent`) |

#### Choosing the Right `tier`

- **`cache`**: Safe to remove anytime without losing user state (caches, logs, temp files, compiled bytecode, telemetry). Pre-selected in `clean`.
- **`data`**: Session history, transcripts, local databases, installation IDs. Pre-selected in `uninstall` or `clean --include-data`.
- **`config`**: User settings, API keys/credentials, custom rules/skills, prompt instructions. Only pre-selected with `--purge` (still selectable manually in the TUI).

#### Path Safety Guidelines

- Never add shared parent directories (`~`, `~/.config`, `~/.cache`, `~/.local`, `~/Library`, `~/Library/Application Support`, `/Applications`, etc.) — `ValidateSafePath` will reject them.
- Keep glob patterns tight and specific to the agent (e.g. `~/Library/Caches/com.example.MyAgent*`, never `~/Library/Caches/*`).
- Always set `os: [darwin]` for macOS-only `~/Library/...` paths and `os: [linux]` for Linux-only XDG paths when they differ from macOS.

### 2. Test Your Rule Locally

```bash
# Build local binary
make build

# Verify the rule parses and shows up
./clean-agents list

# Check detection (packages, paths, shell rc, running processes)
./clean-agents doctor <agent-id> --all

# Preview cleanup safely
./clean-agents clean <agent-id> --purge --dry-run
./clean-agents uninstall <agent-id> --purge --dry-run
```

## Local Development

### Prerequisites

- Go (matching the version in `go.mod`)

### Common Commands

```bash
make help               # list all Makefile targets
make vet                # run go vet ./...
make test               # run go test -race -v ./...
make fmt                # format Go files with gofmt
make build              # build ./clean-agents for current OS/arch
make build-darwin-arm64 # cross-compile macOS arm64 binary to dist/
make build-all          # cross-compile all release platforms to dist/
make clean              # remove build artifacts
```

## Pull Request Guidelines

1. Use [Conventional Commits](https://www.conventionalcommits.org/) for commit messages (e.g. `feat(rules): add rule for <agent>`, `fix(cleaner): ...`, `docs: ...`).
2. Run `make vet && make test` before opening a PR — CI runs `vet`, race tests, and a `darwin/arm64` build on every PR.
3. For new agent rules, briefly note in the PR description where the package names and paths were verified (e.g. official docs or local install).
