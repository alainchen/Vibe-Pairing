# Agent Handoff Guide

> For AI coding agents picking up work on this project. Read this FIRST.

## Project Overview
**Vibe-Pairing** — nested proxy tunnel manager (L2/Hysteria2 over L1 gateway) with 5-dimension security audit.  
**Repo**: `github.com/AlainChen/Vibe-Pairing` (MIT) | **Go** 1.26.1 | **Wails** v3

## Current Status (v0.5.6-dev, 2026-04-01)

### ✅ Completed
- **CLI**: 12 commands (`generate`, `probe`, `check`, `health`, `run`, `launch`, `api`, `link`, `browser`, `fix-tz`, `server deploy`, `server check`)
- **Config**: sing-box JSON + Clash/Mihomo YAML + **Clash Merge mode** (auto-detect Clash Verge path)
- **Security**: 5-dim audit + Kill Switch FSM + OS process isolation (Win/Linux)
- **Tunnel**: 5-state FSM + exponential backoff auto-retry
- **GUI**: Wails v3 + Vue3, **6 pages** with KeepAlive (Dashboard, Security, Config, Logs, Debug, Settings)
- **Components**: Toast notifications + TrafficChart sparkline
- **Server deploy**: Docker + native + self-signed cert + **auto-firewall + NAT detection + STUN self-test + UPnP**
- **Debug page**: 6-step diagnostics, TCP Ping, DNS Lookup, HTTP Endpoint tester
- **Config page**: Format selector (sing-box/Clash/Merge) + Network Environment check + Firewall button
- **CI**: GitHub Actions (Win/Mac/Linux matrix) — all green
- **Tests**: 49+ tests across 7 packages
- **Docs**: README, CHANGELOG, Getting Started, Release Guide, Server Deploy Guide, Technical Roadmap

### ⚠️ Needs Home Machine
- `wails3 dev` + `wails3 build` verification

### ❌ Needs Real Server
- E2E: `vibe launch` full pipeline
- Claude Code 1-hour stability test (the "ship it" gate)

## Critical Rules
1. **sing-box is GPLv3** — NEVER import. External binary only.
2. **Dual go.mod** — CLI at root, GUI at `gui/vibe-pairing-gui/`.
3. **English-only source code**.
4. **Conventional Commits** — `feat:`, `fix:`, `docs:`.

## Quick Commands
```
go test ./...                     # All tests (49+, 7 packages)
go build -o vibe.exe ./cmd/vibe   # CLI
cd gui/vibe-pairing-gui && wails3 dev  # GUI
vibe server deploy --mode native --port 443  # Deploy
vibe server check --port 443      # Network self-test (STUN + NAT + UPnP)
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
