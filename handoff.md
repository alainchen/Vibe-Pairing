# Agent Handoff Guide

> For AI coding agents picking up work on this project. Read this FIRST.

## Project Overview
**Vibe-Pairing** — nested proxy tunnel manager (L2/Hysteria2 over L1 gateway) with 5-dimension security audit.  
**Repo**: `github.com/AlainChen/Vibe-Pairing` (MIT) | **Go** 1.26.1 | **Wails** v3

## Current Status (v0.6.0, 2026-04-01)

### ✅ Completed
- **CLI**: 12 commands (`generate`, `probe`, `check`, `health`, `run`, `launch`, `api`, `link`, `browser`, `fix-tz`, `server deploy`, `server check`)
- **Config**: sing-box JSON + Clash/Mihomo YAML + **Clash Merge mode** (auto-detect Clash Verge path)
- **DNS anti-leak**: Default Cloudflare DoH + DoT backup, all DNS routed through tunnel (7 TDD tests)
- **Security**: 5-dim audit + Kill Switch FSM + OS process isolation (Win/Linux)
- **Tunnel**: 5-state FSM + exponential backoff auto-retry
- **GUI**: Wails v3 + Vue3, **6 pages** with KeepAlive (Dashboard, Security, Config, Logs, Debug, Settings)
- **Components**: Toast notifications + TrafficChart sparkline
- **Server deploy**: Docker + native + self-signed cert + auto-firewall + NAT detection + **STUN self-test (RFC 5389 pure Go)** + UPnP
- **Debug page**: 6-step diagnostics, TCP Ping, DNS Lookup, HTTP Endpoint tester
- **Config page**: Format selector (sing-box/Clash/Merge) + Network Environment check + Firewall button
- **CI**: GitHub Actions (Win/Mac/Linux matrix) — **CLI nightly artifacts on every push to main**
- **Release**: `release.yml` auto-builds 5 CLI + 3 GUI platforms on tag push
- **Tests**: 56+ tests across 7 packages (including 7 DNS anti-leak tests)
- **i18n**: Vue i18n (en/zh/ja)
- **sysutil**: `HideCmdWindow` for Windows PowerShell popup suppression

### ⚠️ Needs Home Machine
- `wails3 dev` + `wails3 build` verification
- GUI release build may still fail (check GitHub Actions v0.6.0 result)

### ❌ Needs Real Server
- E2E: `vibe launch` full pipeline
- Claude Code 1-hour stability test (the "ship it" gate)

## Environment Notes (IMPORTANT)
- **Work (公司)**: Network gateway-level forwarding → exit IP is Zenlayer Japan (128.1.214.6) → sing-box TUN + process_name is ideal, no Clash needed
- **Home (家里)**: Clash Verge as L1 proxy → use **Clash Merge mode** to avoid TUN conflict
- **Friend's PC (server)**: Pure CLI, no GUI needed → `go build ./cmd/vibe/` or download from CI artifacts

## Architecture Decision: Never Dual TUN
Two TUN interfaces competing for default route doesn't work. Solutions:
1. **Work**: sing-box TUN with `process_name` routing (only Claude traffic → L2)
2. **Home**: Clash Merge mode (inject rules into existing Clash Verge config)
3. Process-level routing via sing-box is preferred over WFP (cross-platform, zero dev cost)

## Critical Rules
1. **sing-box is GPLv3** — NEVER import. External binary only.
2. **Dual go.mod** — CLI at root, GUI at `gui/vibe-pairing-gui/`.
3. **English-only source code**.
4. **Conventional Commits** — `feat:`, `fix:`, `docs:`.

## Quick Commands
```bash
go test ./...                     # All tests (56+, 7 packages)
go build -o vibe.exe ./cmd/vibe   # CLI
cd gui/vibe-pairing-gui && wails3 dev  # GUI
vibe server deploy --mode native --port 443  # Deploy
vibe server check --port 443      # Network self-test (STUN + NAT + UPnP)
```

## Release
```bash
# Nightly builds: just push to main, CI uploads artifacts (7-day retention)
# Formal release:
git tag -a vX.X.X -m "vX.X.X"
git push origin vX.X.X
# → GitHub Actions auto-builds CLI (5 platforms) + GUI (3 platforms) and creates release
```
See `docs/RELEASE_GUIDE.md` for full instructions.

## Known Issues
- `gui/vibe-pairing-gui/main.go` line 17: `//go:embed all:frontend/dist` errors if frontend not built — this is normal, use `wails3 dev` or `wails3 task build`
- DNS Leak Test shows ISP DNS leaking — fixed in generator.go (DoH through tunnel), but needs E2E verification
- Claude Code env vars recommended: `DISABLE_TELEMETRY=1`, `CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC=1`

## Codebase
Go 69.5% | Vue 14.4% | CSS 5.5% | Shell 4.1% | TypeScript 4.1% | PowerShell 2.2%
