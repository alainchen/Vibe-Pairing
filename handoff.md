# Agent Handoff Guide

> For AI coding agents picking up work on this project. Read this FIRST before AGENTS.md.

## Project Overview

**Vibe-Pairing** — privacy tunnel tool that routes traffic through a friend's Hysteria2 node (QUIC/UDP).
Architecture: `App → sing-box (TUN or SOCKS5 proxy) → Hysteria2 → Friend's Server → Internet`

**Repo**: `github.com/AlainChen/Vibe-Pairing` | **Go** 1.26.1 | **Wails** v3 | **Latest**: v0.6.8 (2026-04-07)

---

## Current Status (v0.6.8)

### ✅ Completed & Working

- **CLI**: 12 commands (generate, probe, check, health, run, launch, api, link, browser, fix-tz, server deploy, server check)
- **GUI**: Wails v3 + Vue3, 6 pages (Dashboard, Config, Debug, Security, Settings, About), i18n (en/zh/ja)
- **Config**: sing-box JSON + Clash/Mihomo YAML + Clash Merge mode
- **Proxy Mode (default in GUI)**: SOCKS5/HTTP on `127.0.0.1:7891`, no admin needed, safe for company networks
- **TUN Mode**: System-wide routing, requires admin, full DNS + IPv6 protection
- **CI**: GitHub Actions matrix (Win/Mac/Linux) — CLI nightly artifacts + GUI release on tag push
- **Tests**: 56+ tests across 7+ packages

### ❌ Unimplemented / Known Issues

| Feature | Status | Notes |
|---------|--------|-------|
| Kill Switch | ❌ | Returns `disabled` state, no real firewall rules written |
| GUI mode selector | ❌ | No dropdown in Config.vue; user must edit config.yaml manually |
| Proxy DNS privacy | ⚠️ | fake-IP disabled in proxy mode (by design); DNS leaks to ISP via system resolver |
| Anti-fingerprint browser | ⚠️ | Only Chrome launch flags, no canvas/WebGL spoofing |
| `vibe fix-tz` | ⚠️ | Modifies system timezone globally; consider `TZ` env var injection instead |
| E2E connection verified | ❌ | Not confirmed — company UDP 443 blocked; need home test + friend to confirm server password |

---

## Environment Notes

- **Work (公司)**: QUIC initial handshake on UDP 443 **passes** (`vibe health` succeeds). However, sustained Hysteria2 data streams fail — likely DPI-based QUIC throttling (gateway allows the initial ClientHello but drops/throttles subsequent QUIC streams). Try ports 8443 or 50000 if 443 is consistently unstable. Also possible: server-side Hysteria2 process issue after handshake.
- **Home (家里)**: Clash Verge as L1 proxy → use **Clash Merge mode** to avoid TUN conflict
- **Friend's server**: Windows PC or VPS — see `docs/SERVER_DEPLOY.md` (EN) / `docs/SERVER_DEPLOY_ZH.md` (ZH)

## Architecture Notes

- **Never dual TUN**: Two TUN interfaces competing for default route doesn't work
- **Proxy mode DNS**: fake-IP disabled by design in proxy mode — apps send domain names via SOCKS5, so no DNS interception is needed
- **sing-box is GPLv3** — NEVER import as Go package. External binary only.
- **Dual go.mod**: CLI at root, GUI at `gui/vibe-pairing-gui/`
- **i18n**: ALL user-visible strings in Vue files MUST use `$t()` — add keys to en/zh/ja JSON files

---

## Quick Commands

```bash
go test ./...                          # All tests
go build -o vibe.exe ./cmd/vibe        # Build CLI
cd gui/vibe-pairing-gui && wails3 dev  # GUI dev

# Test proxy mode connection
vibe generate -c configs/my-config.yaml -o /tmp/test.json
# Then run sing-box manually and test with:
# curl -x socks5://127.0.0.1:7891 http://ip-api.com/json
```

## Release

```bash
git tag -a vX.Y.Z -m "description"
git push origin vX.Y.Z
# → CI builds CLI (5 platforms) + GUI (3 platforms)
```

See `CHANGELOG.md` for full version history and `TODO.md` for pending items.
