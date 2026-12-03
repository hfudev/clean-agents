# clean-agents

A lightweight Go CLI for uninstalling AI coding agents **package-manager-first** and cleaning their residual files by risk tier.

## Features

- **Package-manager first**: detects installations across `brew`, `brew --cask`, `npm`, `pnpm`, `bun`, `uv`, `pipx`, `cargo`, standalone binaries, and macOS `.app` bundles, uninstalls via the package manager first, then re-scans for leftover files.
- **Renamed & legacy tracking**: handles renamed packages and legacy paths (e.g. `gemini-cli` across `@google/gemini-cli`, `gemini-cli`, `@google/gemini`, `@google-ai/gemini-cli`, `~/.gemini-cli`, etc.).
- **Tiered residual cleanup**: separates files into `cache`, `data` (sessions/history), and `config` (settings/credentials/skills).
- **Safe by default**: supports `--dry-run`, prompts before modifying, moves removed files to Trash instead of `rm -rf` (use `--permanent` to delete directly), and blocks protected system/home directories.
- **Declarative YAML rules**: built-in rules embedded into a single binary, extensible via `~/.config/clean-agents/rules/*.yaml`.

## Built-in Agents

`aider`, `claude-code`, `codex`, `cursor`, `gemini-cli`, `opencode`, `windsurf`

## Build & Install

```bash
go build -o clean-agents ./cmd/clean-agents
```

## Usage

```bash
# List supported agents and aliases
clean-agents list

# Scan installed agents, package sources, and residual disk usage
clean-agents scan
clean-agents scan gemini-cli --json

# Full check including shell rc lines, running processes, and repo worktrees
clean-agents doctor --repo .

# Clean cache only (keep the agent installed)
clean-agents clean --dry-run
clean-agents clean claude-code --include-data

# Uninstall via package manager first, then clean cache + data residuals
clean-agents uninstall gemini-cli --dry-run
clean-agents uninstall gemini-cli --yes

# Also remove config tier (settings/credentials)
clean-agents uninstall gemini-cli --purge --yes
```

## Custom Rules

Drop any `*.yaml` file into `~/.config/clean-agents/rules/` (matching an existing `id` overrides the built-in rule):

```yaml
id: my-agent
name: My Agent
aliases: [ma]
description: Example custom agent rule
packages:
  - manager: npm
    name: "@example/my-agent"
  - manager: npm
    name: "my-agent-old"
    legacy: true
paths:
  - path: "~/.cache/my-agent"
    tier: cache
  - path: "~/.local/share/my-agent"
    tier: data
  - path: "~/.config/my-agent"
    tier: config
```
