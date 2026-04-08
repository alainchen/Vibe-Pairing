# AGENTS.md — Vibe-Pairing Codebase Guide for AI Assistants

> This file provides key context for AI coding assistants (Claude, Gemini, Copilot, etc.) working on this codebase.

---

## Project Overview

**Vibe-Pairing** is a privacy tunnel tool that routes traffic through a friend's Hysteria2 node (QUIC/UDP).
Architecture: `App → sing-box (TUN or SOCKS5 proxy) → Hysteria2 → Friend's Server → Internet`

**Key goal**: Let users route specific apps (especially AI IDE clients like Claude Code CLI) through a trusted exit node to bypass corporate monitoring / IP-based rate limits.

---

## Repository Structure

```
cmd/vibe/          CLI entry point (main.go + subcommands)
internal/
  config/          Config types, sing-box JSON generator, Clash YAML generator, VideLink codec
  probe/           Health check (QUIC), MTU detection, outbound IP detection
  launch/          One-click pipeline (tunnel + audit + browser launch)
  security/        5-dimension security audit (IP, DNS, WebRTC, timezone, IPv6)
  singbox/         sing-box process lifecycle management
  sysutil/         OS utilities (hide window, kill switch, timezone)
gui/vibe-pairing-gui/
  app.go           Wails backend — all IPC methods exposed to Vue frontend
  frontend/src/
    views/         6 Vue pages: Dashboard, Config, Debug, Security, Settings, About
    i18n/locales/  en.json, zh.json, ja.json — ALL user-visible strings must use $t()
docs/              Markdown documentation
CHANGELOG.md       Keep up to date with every tagged release
TODO.md            Tracks what's done and what's pending
```

---

## Documentation Map

**When you change something, update these docs in sync:**

| Change Type | Required Doc Updates |
|-------------|---------------------|
| New feature / bug fix | `CHANGELOG.md` (add entry), `TODO.md` (mark done/add pending) |
| CLI command added/changed | `README.md` Quick Start, `README_ZH.md` Quick Start, `docs/GETTING_STARTED.md` |
| TUN/Proxy behavior or DNS logic | `README.md` Mode Security table, `README_ZH.md`, `AGENTS.md` Known Issues, `handoff.md` Known Issues |
| Server deploy flow changed | `docs/SERVER_DEPLOY.md`, `docs/SERVER_DEPLOY_ZH.md` |
| New known issue / unimplemented feature | `AGENTS.md` Known Issues table, `handoff.md` Known Issues table, `TODO.md` Pending |
| Tagged release (vX.Y.Z) | `CHANGELOG.md`, `TODO.md`, `handoff.md` Current Status version number |
| Security model change | `README.md` Security Design, `README_ZH.md`, `AGENTS.md` |

**Single source of truth for each topic:**

| Topic | Canonical File |
|-------|---------------|
| What's done / pending | `TODO.md` |
| Version history | `CHANGELOG.md` |
| Agent/AI onboarding | `AGENTS.md` (this file) + `handoff.md` |
| User-facing EN docs | `README.md`, `docs/SERVER_DEPLOY.md` |
| User-facing ZH docs | `README_ZH.md`, `docs/SERVER_DEPLOY_ZH.md` |
| Developer setup | `docs/GETTING_STARTED.md` |
| Release process | `docs/RELEASE_GUIDE.md` |


### TUN Mode vs Proxy Mode

| Aspect | TUN Mode | Proxy Mode |
|--------|----------|------------|
| How it works | sing-box creates virtual NIC, captures all traffic | sing-box listens on `127.0.0.1:7891` as SOCKS5/HTTP |
| DNS | fake-IP intercepts all DNS queries → remote DoH | **fake-IP DISABLED** — apps send domain names via SOCKS5 |
| Admin required | Yes (Windows: UAC, Linux: root) | No |
| Company network | May disconnect (hijacks default route) | Safe |
| Default in GUI | No (GUI defaults to proxy mode) | Yes (GUI default) |

> **Important**: Never re-enable fake-IP in proxy mode. It causes Hysteria2 to receive unresolvable fake IPs → 5s timeout. See `TestGenerateJSON_ProxyMode/no_fakeip_in_proxy_mode`.

### Config Generation

`internal/config/generator.go` → `GenerateSingboxConfig(cfg, mode)` generates sing-box JSON.
- `buildDNS(cfg, mode)` — disables fake-IP when `mode == "proxy"`
- `buildMixedInbound(cfg)` — SOCKS5/HTTP inbound for proxy mode
- `buildInbounds(cfg)` — TUN inbound for TUN mode
- `buildRoute(cfg, mode)` — route rules; `DefaultAction: "direct"` sets `final: direct-out` (direct-first routing)

### TUN Direct-First Routing (v0.6.9+)

TUN mode now uses **direct-first routing**: `DefaultAction: "direct"` means all traffic goes direct except explicitly listed `ProxyDomains`.

- `DefaultAIProxyDomains` = `["anthropic.com", "claude.ai"]` (only geo-blocked services)
- Users add more domains in GUI (Config page → Proxy Domains editor)
- **Never revert to `DefaultAction: "proxy"` as TUN default** — it routes 100% of traffic through the tunnel, and if sing-box crashes with `strict_route: true`, the entire machine loses internet
- Test guard: `TestDefaultUserConfig_DirectFirst` ensures `DefaultAction == "direct"`

### Claude Code / Claude Desktop OAuth Domains

For Claude Code and Claude Desktop to work through the tunnel, these domains must be in `ProxyDomains`:
- `anthropic.com` — API + auth redirect (covered by default)
- `claude.ai` — OAuth login page (covered by default)
- `auth0.com` — OAuth provider (may be needed; typically bypassed by system auth cache)
- `statsig.anthropic.com` — feature flags (subdomain of anthropic.com, covered)

### GUI IPC (Wails)

`app.go` methods are auto-exposed as TypeScript in `frontend/bindings/`. After changing Go structs, Wails regenerates bindings. TypeScript types must match Go structs exactly — the `NodeConfig` struct requires a `mode` field as of v0.6.7.

### i18n Rule

**All user-visible strings in Vue files MUST use `$t('key')` or `t('key')`**, never hardcoded. Add keys to all three locale files: `en.json`, `zh.json`, `ja.json`.

---

## Known Issues / Unimplemented Features

| Feature | Status | Notes |
|---------|--------|-------|
| Kill Switch | ❌ Unimplemented | Returns `disabled` state, no real firewall rules |
| TUN safe-restart | ❌ Unimplemented | If sing-box crashes in TUN mode with `strict_route: true`, routing table may stall and cause full machine internet loss until reboot or manual `netsh interface delete` |
| Proxy DNS privacy | ⚠️ Leaks to ISP | By design (fake-IP disabled in proxy); future: SOCKS5 remote DNS |
| Anti-fingerprint browser | ⚠️ Basic | Only Chrome flags, not deep fingerprint resistance |
| `vibe fix-tz` | ⚠️ Side effect | Modifies system timezone; consider `TZ` env injection instead |

---

## Testing

```bash
go test ./...                          # All tests
go test ./internal/config/... -v       # Config generator tests (most critical)
go build -o vibe.exe ./cmd/vibe        # Build CLI
```

Key test files:
- `internal/config/generator_test.go` — sing-box JSON correctness (70+ tests including TUN direct-first routing)
- `internal/config/clash_test.go` — Clash YAML generation
- `internal/config/types_test.go` — VideLink encode/decode

---

## Release Process

1. Commit all changes to `main`
2. Update `CHANGELOG.md` with version entry
3. Update `TODO.md` to reflect completed items
4. Tag: `git tag -a vX.Y.Z -m "description"` + `git push origin vX.Y.Z`
5. GitHub Actions builds CLI (all platforms) + GUI (macOS/Windows/Linux)

---

## Sensitive Info

- Never commit passwords, server configs, or `configs/*.yaml` files (gitignored)
- Server IP range: `119.230.x.x` (friend's Hysteria2 node)
- Default proxy port: `7891` (SOCKS5/HTTP mixed)
- Default tunnel port: `443` (Hysteria2/QUIC/UDP)
