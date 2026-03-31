# Agent Handoff Guide

> For AI coding agents picking up work on this project. Read this FIRST.

## Project Overview
**Vibe-Pairing** — nested proxy tunnel manager (L2/Hysteria2 over L1 gateway) with 5-dimension security audit.  
**Repo**: `github.com/AlainChen/Vibe-Pairing` (MIT) | **Go** 1.26.1 | **Wails** v3

## Current Status (v0.5.0-dev, 2026-03-31)

### ✅ Completed
- **CLI**: 11 commands (`generate`, `probe`, `check`, `health`, `run`, `launch`, `api`, `link`, `browser`, `fix-tz`, `server deploy`)
- **Config**: sing-box JSON + Clash/Mihomo YAML (validated)
- **Security**: 5-dim audit + Kill Switch FSM + OS process isolation (Win/Linux) + **No Console Popups**
- **Tunnel**: 5-state FSM + exponential backoff auto-retry
- **GUI**: Wails v3 + Vue3, **all 5 pages wired to real Go IPC** (zero mock data) + **Full `vue-i18n` Multi-language support**
- **Components**: Toast notifications + TrafficChart sparkline
- **Server deploy**: Go subcommand (Docker + native + pure Go self-signed cert)
- **CI**: GitHub Actions (Win/Mac/Linux matrix) — all green
- **Tests**: 45+ tests across 5 packages
- **Docs**: README (mermaid diagram), CHANGELOG, Getting Started, handoff

### ⚠️ Needs Home Machine
- `wails3 dev` + `wails3 build` verification

### ❌ Needs Real Server
- E2E: `vibe launch` full pipeline
- Claude Code 1-hour stability test (the "ship it" gate)
- CI/CD: Push pure code, test automated Wails Bitbucket Pipeline.

## Critical Rules
1. **sing-box is GPLv3** — NEVER import. External binary only.
2. **Dual go.mod** — CLI at root, GUI at `gui/vibe-pairing-gui/`.
3. **English-only source code**.
4. **Conventional Commits** — `feat:`, `fix:`, `docs:`.

## Quick Commands
```
go test ./internal/... -v    # All tests (49+, 6 packages)
go build -o vibe.exe ./cmd/vibe  # CLI
cd gui/vibe-pairing-gui && wails3 dev  # GUI
vibe server deploy --mode docker --port 443  # Server
```

## Release
```
git tag -a v0.5.0 -m "v0.5.0"
git push origin v0.5.0
# → GitHub Actions auto-builds 5 binaries and creates release
```
See `docs/RELEASE_GUIDE.md` for full instructions.

## Codebase
Go 69.5% | Vue 14.4% | CSS 5.5% | Shell 4.1% | TypeScript 4.1% | PowerShell 2.2%
