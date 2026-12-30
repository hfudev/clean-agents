# Changelog

## v0.6.0 (2026-12-30)

### Feat

- **rules**: replace cursor rule with unified grok-build rule

## v0.5.0 (2026-12-23)

### Feat

- **rules**: add built-in rule for Rex

## v0.4.0 (2026-12-07)

### Feat

- **rules**: add Hermes rule and complete Orca/Herdr uninstall coverage

## v0.3.0 (2026-12-03)

### Feat

- **cleaner**: escalate via sudo on demand for permission-denied removals

### Fix

- **cleaner**: pass -- before owner:group in sudo chown

## v0.2.0 (2026-12-03)

### Feat

- **rules**: add built-in rule for Superset
- **rules**: add built-in rule for Vibe Kanban
- **rules**: add built-in rule for Warp
- **rules**: add built-in rule for Conductor
- **rules**: add built-in rule for OpenAI Codex App
- **rules**: add built-in rule for Claude Desktop
- **rules**: add built-in rule for OpenClaw
- **rules**: add built-in rule for Void
- **rules**: add built-in rule for Qoder
- **rules**: add built-in rule for Trae
- **rules**: add built-in rule for Zed
- **rules**: add built-in rule for Kiro
- **rules**: add built-in rule for Antigravity
- **rules**: add built-in rule for Plandex
- **rules**: add built-in rule for OpenHands
- **rules**: add built-in rule for Continue CLI
- **rules**: add built-in rule for Cline CLI
- **rules**: add built-in rule for Kilo Code CLI
- **rules**: add built-in rule for Pi
- **rules**: add built-in rule for Crush
- **rules**: add built-in rule for Auggie
- **rules**: add built-in rule for Factory Droid
- **rules**: add built-in rule for Mistral Vibe
- **rules**: add built-in rule for Kimi Code CLI
- **rules**: add built-in rule for Qwen Code
- **rules**: add built-in rule for Kiro CLI
- **rules**: add built-in rule for Goose
- **rules**: add built-in rule for Amp

## v0.1.0 (2026-12-03)

### Feat

- **rules**: add built-in rule for Herdr
- **rules**: add built-in rule for Orca and document supported scope
- **rules**: add built-in rule for GitHub Copilot CLI
- **tui**: unify CLI and TUI styling with shared Lip Gloss layout
- **tui**: warn when agents have running processes
- **tui**: add interactive multi-select TUI for clean and uninstall
- initial clean-agents Go CLI with package-manager-first uninstall and tiered cleanup

### Fix

- **cleaner**: avoid filename collisions when moving paths to Trash

### Refactor

- **tui**: modularize TUI architecture and unify visual style
