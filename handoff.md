# Agent Handoff Guide

> For AI coding agents picking up work on this project. Read this FIRST before AGENTS.md.

## Project Overview

**Vibe-Pairing** — AI-native privacy tunnel built for Vibe Coding (Claude Code, Cursor, Windsurf).
Routes traffic through a trusted friend's Hysteria2 node (QUIC/UDP).
Architecture: `App → sing-box (TUN or SOCKS5 proxy) → Hysteria2 → Friend's Server → Internet`

**Repo**: `github.com/AlainChen/Vibe-Pairing` | **Go** 1.26.1 | **Wails** v3 | **Latest**: v0.7.0 (2026-04-08)

---

## Current Status (v0.7.0)

### ✅ Completed & Working

- **CLI**: 13 commands including `vibe probe ai` (AI reachability test with `--both` comparison mode)
- **GUI**: Wails v3 + Vue3, 6 pages, i18n (en/zh/ja), AI Services / General split connectivity test panel
- **Config**: sing-box JSON + Clash/Mihomo YAML + Clash Merge mode
- **Routing**: TUN **Rule mode** (`default_action: direct` + AI proxy_domains whitelist) — safe default, prevents full machine outage
- **Proxy Mode (default in GUI)**: SOCKS5/HTTP on `127.0.0.1:7891`, no admin, safe for company networks
- **TUN Mode**: System-wide with direct-first routing — only whitelisted domains (anthropic.com/claude.ai) go through tunnel
- **CI**: GitHub Actions matrix (Win/Mac/Linux) — CLI nightly + GUI release on tag push
- **Tests**: 60+ tests across 7 packages (all passing)

### ❌ Unimplemented / Known Issues

| Feature | Status | Notes |
|---------|--------|-------|
| Kill Switch | ❌ | Returns `disabled` state, no real firewall rules |
| TUN safe-restart | ❌ | If sing-box crashes with `strict_route`, routing stalls until reboot |
| Proxy DNS privacy | ⚠️ | fake-IP disabled in proxy mode (by design); ISP sees system DNS queries |
| Anti-fingerprint browser | ⚠️ | Only Chrome launch flags, no canvas/WebGL spoofing |
| `vibe fix-tz` | ⚠️ | Modifies system timezone globally; consider `TZ` env var injection |
| E2E connection verified | ⚠️ | company UDP 443 confirmed QUIC-handshake passes; sustained stream reliability TBD |

---

## Environment Notes

- **Work (公司)**: QUIC initial handshake on UDP 443 passes (`vibe health` succeeds). Sustained streams may be throttled by DPI. Try ports 8443/50000 if 443 is unstable.
- **Home (家里)**: Clash Verge as L1 proxy → use **Clash Merge mode** to avoid TUN conflict
- **Friend's server**: Windows PC or VPS — see `docs/SERVER_DEPLOY.md` (EN) / `docs/SERVER_DEPLOY_ZH.md` (ZH)
- **Real config**: `~/.vibe-pairing/config.yaml` (gitignored) — server `119.230.198.188:443`

## Architecture Notes

- **Never dual TUN**: Two TUN interfaces competing for default route doesn't work
- **Proxy mode DNS**: fake-IP disabled by design in proxy mode — apps send domain names via SOCKS5
- **sing-box is GPLv3** — NEVER import as Go package. External binary only.
- **Dual go.mod**: CLI at root, GUI at `gui/vibe-pairing-gui/`
- **i18n**: ALL user-visible strings in Vue files MUST use `$t()` — add keys to en/zh/ja JSON files
- **Routing modes** (Clash terminology):
  - `default_action: direct` + proxy_domains = **Rule mode** (whitelist)
  - `default_action: proxy` = **Global mode** (100% tunnel)
  - "Direct mode" in Clash = no proxy at all (not a config option here)
- **Wails bindings**: Vue TS errors about missing exports are expected until `wails dev` or `wails build` regenerates bindings from Go structs

---

## Quick Commands

```bash
go test ./...                          # All tests
go build -o vibe.exe ./cmd/vibe        # Build CLI
cd gui/vibe-pairing-gui && wails3 dev  # GUI dev

# Test AI service reachability
vibe probe ai                          # direct
vibe probe ai --via-tunnel             # via SOCKS5 :7891
vibe probe ai --both                   # side-by-side comparison table

# Test proxy connection
vibe run --config ~/.vibe-pairing/config.yaml --mode proxy
# Then: curl -x socks5://127.0.0.1:7891 http://ip-api.com/json
```

## Release

```bash
git add -A
git commit -m "feat: v0.7.0 — vibe probe ai, AI Services test panel, Clash routing mode labels"
git tag -a v0.7.0 -m "AI-native connectivity diagnostics"
git push origin main && git push origin v0.7.0
# → CI builds CLI (5 platforms) + GUI (3 platforms)
```

See `CHANGELOG.md` for full version history and `TODO.md` for pending items.
