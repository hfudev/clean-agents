# clean-agents

A lightweight Go CLI & interactive TUI for uninstalling AI coding agents **package-manager-first** and cleaning their residual files by risk tier.

## Features

- **Interactive TUI**: run `clean-agents clean` or `clean-agents uninstall` in a terminal to multi-select agents (`Space`), then multi-select individual files, folders, and packages (`Space`) with live size calculation and running-process warnings.
- **Package-manager first**: detects installations across `brew`, `brew-cask`, `npm`, `pnpm`, `bun`, `uv`, `pipx`, `cargo`, standalone binaries, and macOS `.app` bundles, uninstalls via the package manager first, then cleans leftover files.
- **Renamed & legacy tracking**: handles renamed packages and legacy paths (e.g. `gemini-cli` across `@google/gemini-cli`, `gemini-cli`, `@google/gemini`, `@google-ai/gemini-cli`, `~/.gemini-cli`, etc.).
- **Tiered residual cleanup**: separates files into `cache`, `data` (sessions/history), and `config` (settings/credentials/skills).
- **Safe by default**: moves removed files to Trash instead of `rm -rf` (use `--permanent` to delete directly), supports `--dry-run`, warns when agent processes are still running, blocks protected system/home directories, and escalates via `sudo` on demand when removing protected system paths (such as `/usr/local/bin/*`) in an interactive terminal.
- **Declarative YAML rules**: built-in rules embedded into a single binary, extensible via `~/.config/clean-agents/rules/*.yaml`.

## What Is Supported

### Built-in Agents

| ID            | Name               | Aliases                                   | Description                                             |
| ------------- | ------------------ | ----------------------------------------- | ------------------------------------------------------- |
| `aider`       | Aider              | `aider-chat`                              | Aider AI pair programming CLI                           |
| `amp` | Amp | `ampcode`, `sourcegraph-amp` | Sourcegraph Amp CLI coding agent (incl. legacy `@sourcegraph/amp`) |
| `antigravity` | Antigravity | `agy`, `google-antigravity` | Google Antigravity AI IDE and `agy` CLI agent |
| `auggie` | Auggie | `augment`, `augment-cli` | Augment Code Auggie CLI coding agent |
| `claude-code` | Claude Code        | `claude`, `cc`                            | Anthropic Claude Code CLI agent                         |
| `claude-desktop` | Claude Desktop | `claude-app` | Anthropic Claude Desktop application (MCP host) |
| `cline` | Cline CLI | `cline-cli` | Cline autonomous coding agent CLI |
| `codex`       | OpenAI Codex CLI   | `openai-codex`, `codex-cli`               | OpenAI Codex terminal coding agent                      |
| `codex-app` | OpenAI Codex App | `openai-codex-app`, `codex-desktop` | OpenAI Codex macOS desktop application |
| `conductor` | Conductor | `conductor-app`, `conductor-build` | [Conductor](https://conductor.build/) macOS multi-agent worktree workspace |
| `continue` | Continue CLI | `cn`, `continue-cli` | Continue.dev terminal coding agent CLI and `~/.continue` config |
| `copilot-cli` | GitHub Copilot CLI | `copilot`, `github-copilot`, `gh-copilot` | GitHub Copilot CLI (incl. legacy `gh-copilot`)          |
| `crush` | Crush | `charm-crush`, `crush-cli` | Charmbracelet Crush terminal AI coding agent |
| `droid` | Factory Droid | `factory-droid`, `factory` | Factory AI Droid terminal coding agent |
| `gemini-cli`  | Gemini CLI         | `gemini`, `google-gemini-cli`             | Google Gemini CLI (incl. renamed/legacy packages)       |
| `goose` | Goose | `block-goose`, `goose-cli` | Block Goose open-source AI coding agent CLI and desktop app |
| `grok-build` | Grok Build | `grok-build-app`, `grok-build-cli`, `grok`, `cursor`, `cursor-ide`, `cursor-agent`, `cursor-cli` | Grok Build (formerly Cursor) AI IDE and CLI agent |
| `herdr`       | Herdr              | `herdr-app`, `herdr-dev`, `herdr-core`    | [Herdr](https://herdr.dev/) terminal agent workspace    |
| `hermes`      | Hermes Agent       | `hermes-agent`, `hermes-desktop`, `nous-hermes` | [Hermes Agent](https://hermes-agent.nousresearch.com/) CLI and Desktop app |
| `kilocode` | Kilo Code CLI | `kilo`, `kilo-cli` | Kilo Code terminal coding agent CLI |
| `kimi-cli` | Kimi Code CLI | `kimi`, `kimi-code` | Moonshot AI Kimi Code CLI agent (incl. legacy `kimi-cli`) |
| `kiro` | Kiro | `kiro-ide`, `aws-kiro` | AWS Kiro AI IDE |
| `kiro-cli` | Kiro CLI | `amazon-q`, `q-cli`, `amazon-q-cli` | AWS Kiro CLI agent (incl. legacy Amazon Q Developer CLI) |
| `openclaw` | OpenClaw | `clawdbot`, `moltbot` | OpenClaw personal & coding AI agent (incl. legacy Clawdbot/Moltbot) |
| `opencode`    | OpenCode           | `open-code`, `opencode-ai`                | OpenCode terminal coding agent                          |
| `openhands` | OpenHands | `opendevin`, `openhands-cli` | OpenHands AI software development agent CLI (formerly OpenDevin) |
| `orca`        | Orca               | `orca-ide`, `orca-dev`                    | [Orca](https://orca.dev/) Agent Development Environment |
| `pi` | Pi | `pi-coding-agent`, `pi-cli` | Pi terminal coding agent (incl. legacy `@mariozechner/pi-coding-agent`) |
| `plandex` | Plandex | `plandex-cli` | Plandex open-source terminal AI coding engine |
| `qoder` | Qoder | `qoder-ide`, `qoderwork` | Alibaba Qoder AI IDE and QoderWork companion |
| `qwen-code` | Qwen Code | `qwen`, `qwen-cli` | Alibaba Qwen Code terminal coding agent |
| `rex` | Rex | `rex-app`, `superlogical-rex`, `rex-terminal` | [Rex](https://www.superlogical.com/rex) persistent terminal multiplexer and AI agent workspace |
| `superset` | Superset | `superset-sh`, `paradev` | Superset (Paradev) parallel AI coding agent workspace manager |
| `trae` | Trae | `trae-ide`, `trae-cn` | ByteDance Trae AI IDE (international and China editions) |
| `vibe` | Mistral Vibe | `mistral-vibe`, `vibe-cli` | Mistral AI Vibe terminal coding agent |
| `vibe-kanban` | Vibe Kanban | `vibekanban`, `bloop-vibe-kanban` | Bloop Vibe Kanban multi-agent orchestration workspace |
| `void` | Void | `void-editor`, `void-ide` | Void open-source AI code editor |
| `warp` | Warp | `warp-terminal`, `warp-preview` | Warp Agentic Development Environment and AI terminal |
| `windsurf`    | Windsurf           | `codeium`, `codeium-windsurf`             | Windsurf (formerly Codeium) AI IDE                      |
| `zed` | Zed | `zed-editor`, `zed-ide` | Zed code editor with built-in AI coding agent |

Run `clean-agents list` to see all built-in and custom rules loaded on your machine.

### Package Managers & Cleanup Scope

- **Package managers**: `brew`, `brew-cask`, `npm`, `pnpm`, `bun`, `uv`, `pipx`, `cargo`, standalone binaries, and macOS `.app` bundles.
- **Cleanup tiers**: `cache` (logs/caches, default in `clean`), `data` (sessions/history/databases, `--include-data`), and `config` (settings/credentials/skills, `--purge`).
- **Diagnostics (`doctor`)**: shell RC entries (`~/.zshrc`, `~/.bashrc`, etc., read-only), running agent processes, and stale git worktrees / temporary repo artifacts.
- **Platforms**: macOS (`arm64`/`amd64`), Linux (`amd64`/`arm64`), and Windows (`amd64`/`arm64`).

## Installation

### Option 1: Prebuilt Binary (Recommended)

Download the archive for your OS and architecture from [GitHub Releases](https://github.com/hfudev/clean-agents/releases) (`darwin/arm64`, `darwin/amd64`, `linux/amd64`, `linux/arm64`, `windows/amd64`, `windows/arm64`).

For example, on macOS (Apple Silicon):

```bash
# Replace <version> with the latest release tag (without the leading "v"), e.g. 0.1.0
tar -xzf clean-agents_<version>_darwin_arm64.tar.gz
mv clean-agents /usr/local/bin/
clean-agents version
```

### Option 2: `go install`

Requires Go installed locally:

```bash
go install github.com/hfudev/clean-agents/cmd/clean-agents@latest
```

### Option 3: Build from Source

```bash
git clone https://github.com/hfudev/clean-agents.git
cd clean-agents
make build     # builds ./clean-agents
make install   # installs to GOPATH/bin
```

## Usage

### Interactive TUI (Recommended)

When run in a terminal without `--yes`, `--dry-run`, or `--json`, `clean` and `uninstall` open an interactive multi-select TUI:

```bash
# 1) Multi-select agents -> 2) Multi-select files/folders -> 3) Confirm
clean-agents clean

# Skip agent selection and go straight to file/folder multi-select for gemini-cli
clean-agents clean gemini-cli

# Multi-select agents -> Multi-select packages + residual files -> Confirm
clean-agents uninstall
```

#### TUI Keybindings

| Key                    | Action                                         |
| ---------------------- | ---------------------------------------------- |
| `↑` / `↓` or `k` / `j` | Move cursor                                    |
| `Space`                | Toggle selection (multi-select)                |
| `a`                    | Select all / deselect all                      |
| `Enter`                | Next step / confirm                            |
| `Backspace` / `Esc`    | Go back to previous step (or quit from step 1) |
| `q` / `Ctrl+C`         | Quit without making changes                    |

> **Tip**: In `clean` mode, `cache` paths are pre-checked by default while `data` and `config` paths are shown unchecked so you can toggle any of them with `Space`. Pass `--include-data` or `--purge` to pre-check additional tiers, or `--permanent` to delete directly instead of moving to Trash.

### Inspect & Diagnose

```bash
# List supported agents and aliases
clean-agents list

# Scan installed agents, package sources, and residual disk usage
clean-agents scan
clean-agents scan gemini-cli --json

# Full check including shell rc lines, running processes, and git repo worktrees
clean-agents doctor --repo .
```

### Non-Interactive / Script Mode

Use `--dry-run`, `--yes`, or `--json` for previews and automation:

```bash
# Preview cache cleanup without modifying anything
clean-agents clean --dry-run

# Clean cache + data for claude-code without prompts
clean-agents clean claude-code --include-data --yes

# Uninstall gemini-cli via package manager first, then clean cache + data
clean-agents uninstall gemini-cli --dry-run
clean-agents uninstall gemini-cli --yes

# Also remove config tier (settings/credentials)
clean-agents uninstall gemini-cli --purge --yes
```

## Custom Rules

Want to track an agent that isn't built in yet, or override an existing rule? Drop any `*.yaml` (or `*.yml`) file into `~/.config/clean-agents/rules/`:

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
  - path: "~/Library/Caches/MyAgent"
    tier: cache
    os: [darwin]
shell_patterns:
  - "MY_AGENT_API_KEY"
process_names:
  - my-agent
```

A custom rule with the same `id` as a built-in rule overrides the built-in one.

See [CONTRIBUTING.md](CONTRIBUTING.md) for the complete rule schema, supported package managers, and how to submit a new built-in rule via PR.

## Contributing

Contributions—especially new or updated agent rules—are welcome! Please read [CONTRIBUTING.md](CONTRIBUTING.md) to get started.

## License

[GNU General Public License v3.0](LICENSE)

