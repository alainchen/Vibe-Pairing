# Agent Handoff Guide

> For AI coding agents picking up work on this project. Read this FIRST before AGENTS.md.

## Project Overview

**Vibe-Pairing** — AI-native privacy tunnel built for Vibe Coding (Claude Code, Cursor, Windsurf).
Routes traffic through a trusted friend's Hysteria2 node (QUIC/UDP).

**Architecture (two modes):**
1. **Clash Verge mode**: `App → Clash TUN → vibe-pairing group → Hy2 (dialer-proxy) → Friend's Server → Internet`
2. **Standalone mode**: `App → sing-box (TUN or SOCKS5 proxy) → Hysteria2 → Friend's Server → Internet`

**Repo**: `github.com/alainchen/Vibe-Pairing` | **Go** 1.26.1 | **Wails** v3 | **Latest**: v0.7.2 (2026-04-11)

---

## Current Status (v0.7.2)

### ✅ Completed & Working

- **CLI**: 14 commands including `vibe clash {inject|remove|status|generate}` for Clash integration
- **Clash Verge Integration**: Auto-detect, inject/remove VP proxy/group/rules into per-subscription enhancement files
- **Chain Proxy**: `dialer-proxy` routes Hy2 UDP through existing Clash proxy groups (bypasses ISP UDP blocking)
- **Standalone Clash mode**: `vibe clash generate` creates a minimal Clash config for environments without Clash Verge
- **GUI**: Wails v3 + Vue3, 6 pages, i18n (en/zh/ja), AI Services / General split connectivity test panel
- **Config**: sing-box JSON + Clash/Mihomo YAML + Clash Verge enhancement files
- **Routing**: TUN **Rule mode** (`default_action: direct` + AI proxy_domains whitelist) — safe default
- **Proxy Mode (default in GUI)**: SOCKS5/HTTP on `127.0.0.1:7891`, no admin, safe for restricted networks
- **TUN Mode**: System-wide with direct-first routing — only whitelisted domains go through tunnel
- **CI**: GitHub Actions matrix (Win/Mac/Linux) — CLI nightly + GUI release on tag push
- **Tests**: 70+ tests across 7 packages (all passing)

### ❌ Unimplemented / Known Issues

| Feature | Status | Notes |
|---------|--------|-------|
| Kill Switch | ❌ | Returns `disabled` state, no real firewall rules |
| TUN safe-restart | ❌ | If sing-box crashes with `strict_route`, routing stalls until reboot |
| GUI Clash integration page | ⚠️ | Backend ready, frontend not yet wired |
| Proxy DNS privacy | ⚠️ | fake-IP disabled in proxy mode (by design); ISP sees system DNS queries |

---

## Environment Notes

- **Restricted networks** (no Clash): Two options: (a) `vibe run --mode proxy` (sing-box SOCKS5); (b) `vibe clash generate` for a standalone Clash/Mihomo instance
- **With Clash Verge**: `vibe clash inject` into existing Clash Verge — chain proxy via `dialer-proxy` to bypass UDP blocking
- **Friend's server**: Windows PC or VPS — see `docs/SERVER_DEPLOY.md`
- **Real config**: `~/.vibe-pairing/config.yaml` (gitignored) — server/password in private config only

## Architecture Notes

- **Chain Proxy pattern**: `dialer-proxy: "国外流量"` makes Hy2 's QUIC/UDP traffic go through an existing Clash proxy group first, bypassing ISP-level UDP filtering
- **Per-subscription enhancement files**: Clash Verge uses UIDs (e.g., `p4KAj0JVaTip`) to map proxies/groups/rules YAML files per subscription. `Merge.yaml` is for global overrides; subscription-specific rules go in these enhancement files
- **Never dual TUN**: Two TUN interfaces competing for default route doesn't work
- **Proxy mode DNS**: fake-IP disabled by design in proxy mode — apps send domain names via SOCKS5
- **sing-box is GPLv3** — NEVER import as Go package. External binary only.
- **Dual go.mod**: CLI at root, GUI at `gui/vibe-pairing-gui/`
- **i18n**: ALL user-visible strings in Vue files MUST use `$t()` — add keys to en/zh/ja JSON files

---

## Quick Commands

```bash
go test ./...                          # All tests
go build -o vibe.exe ./cmd/vibe        # Build CLI
cd gui/vibe-pairing-gui && wails3 dev  # GUI dev

# Clash Verge integration
vibe clash status                      # detect Clash Verge, show VP status
vibe clash inject                      # inject VP into Clash Verge
vibe clash remove                      # restore Clash Verge to pre-VP state
vibe clash generate -o vibe-clash.yaml # standalone Clash config

# Test AI service reachability
vibe probe ai                          # direct
vibe probe ai --via-tunnel             # via SOCKS5 :7891
vibe probe ai --both                   # side-by-side comparison table

# Test proxy connection (standalone mode)
vibe run --config ~/.vibe-pairing/config.yaml --mode proxy
# Then: curl -x socks5://127.0.0.1:7891 http://ip-api.com/json
```

## Release

```bash
git add -A
git commit -m "feat: v0.7.2 — Clash Verge integration, chain proxy"
git tag -a v0.7.2 -m "Clash Verge auto-integration"
git push origin main && git push origin v0.7.2
# → CI builds CLI (5 platforms) + GUI (3 platforms)
```

See `CHANGELOG.md` for full version history and `TODO.md` for pending items.
