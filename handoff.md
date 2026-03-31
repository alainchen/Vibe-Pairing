# Agent Handoff Guide

> For AI coding agents picking up work on this project. Read this FIRST.

## Project Overview
**Vibe-Pairing** — nested proxy tunnel manager (L2/Hysteria2 over L1 gateway) with 5-dimension security audit.  
**Repo**: `github.com/AlainChen/Vibe-Pairing` (MIT) | **Go** 1.26.1 | **Wails** v3

## Current Status (2026-03-31)

### ✅ Completed
- **CLI core**: All commands working (`generate`, `probe`, `check`, `health`, `run`, `launch`, `api`, `link`)
- **Config generators**: sing-box JSON + Clash/Mihomo YAML (tested)
- **Security audit**: 5-dimension engine (IP type, DNS leak, WebRTC, timezone, IPv6)
- **Kill Switch**: FSM (disabled→armed→tripped) with firewall rules (tested)
- **OS process isolation**: Windows Job Object + Linux Pdeathsig (tested). macOS: TODO (`kqueue`)
- **Tunnel FSM**: 5 states + exponential backoff auto-retry (tested)
- **GUI scaffold**: Wails v3 + Vue3, 5 pages, dark glassmorphism CSS, i18n (en/zh/ja)
- **IPC bindings**: Dashboard.vue + Security.vue connected to real Go backend via Wails Events
- **CI/CD**: GitHub Actions (Win/Mac/Linux matrix) — all green
- **Test suite**: 45+ tests across 5 packages, all passing
- **VideLink**: AES-GCM encrypted shareable node configs (tested with edge cases)

### ⚠️ In Progress
- GUI: Config.vue / Logs.vue / Settings.vue still use mock data

### ❌ Not Started
- `wails3 dev` verification (needs high-perf machine)
- E2E: `vibe launch` full pipeline with real sing-box
- Claude Code tunnel validation (the "ship it" gate)
- macOS process binding (`kqueue EVFILT_PROC`)

## File Map
```
cmd/vibe/main.go          CLI entry (~570 lines, all commands)
internal/
  config/                  sing-box JSON + Clash YAML generators + VideLink AES-GCM
  probe/                   MTU detection, outbound IP, health check
  security/                5-dim audit, browser safety, kill switch FSM
  runtime/                 sing-box lifecycle, tunnel FSM, OS kill switch
  dns/                     Fake-IP module
gui/vibe-pairing-gui/      Wails v3 (SEPARATE go.mod with replace directive)
server/                    Hysteria2 deploy scripts
.github/workflows/ci.yml   CI matrix (Win/Mac/Linux)
Taskfile.yml               Build automation (5 tasks)
```

## Critical Rules
1. **sing-box is GPLv3** — NEVER import its packages. External binary only.
2. **Dual go.mod** — CLI at root, GUI at `gui/vibe-pairing-gui/` with `replace` directive.
3. **English-only source code** — comments, errors, variable names. i18n only in JSON/README_ZH.
4. **No panic** — always return `error`.
5. **Conventional Commits** — `feat:`, `fix:`, `docs:`, `refactor:`.

## Quick Commands
```powershell
go test ./internal/... -v       # Run all tests
go build -o vibe.exe ./cmd/vibe # Build CLI
cd gui/vibe-pairing-gui && wails3 dev  # GUI dev mode
task --list                     # See all Taskfile tasks
```
