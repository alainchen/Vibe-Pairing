# AGENTS.md — Vibe-Pairing Codebase Guide for AI Assistants

> This file provides key context for AI coding assistants (Claude, Gemini, Copilot, etc.) working on this codebase.
> **Last updated**: v0.7.2 (2026-04-11)

---

## Project Overview

**Vibe-Pairing** is a privacy tunnel tool that routes AI coding traffic through a friend's Hysteria2 node (QUIC/UDP).

**Two architectures:**
1. **Clash Verge mode**: `App → Clash TUN → vibe-pairing group → Hy2 (dialer-proxy) → Friend's Server → Internet`
2. **Standalone mode**: `App → sing-box (TUN or SOCKS5 proxy) → Hysteria2 → Friend's Server → Internet`

**Key goal**: Ensure IP stability for Claude Code / Cursor / AI IDEs by routing their traffic through a trusted residential exit node, bypassing corporate monitoring and geo-blocks.

**NOT a general-purpose proxy client** — Vibe-Pairing is a focused chain-proxy companion for AI developers.

---

## Repository Structure

```
cmd/vibe/           CLI entry point (main.go + 14 subcommands incl. `vibe clash`)
internal/
  config/           Config types, sing-box JSON generator, Clash YAML generator,
                    Clash Verge integration (detect/inject/remove),
                    ProxyGroup system, VideLink codec
  probe/            Health check (TLS), MTU detection, outbound IP detection (ipinfo.io)
  runtime/          sing-box process lifecycle, tunnel reconnect, OS kill switch
  security/         5-dimension security audit (IP, DNS, WebRTC, timezone, IPv6)
  sysutil/          OS utilities (hide window, timezone)
  dns/              Fake-IP module
gui/vibe-pairing-gui/
  app.go            Wails v3 backend — all IPC methods exposed to Vue frontend
  frontend/src/
    views/          6 Vue pages: Dashboard, Config, Debug, Security, Settings, Logs
    components/     TrafficChart.vue
    i18n/locales/   en.json, zh.json, ja.json — ALL user-visible strings must use $t()
server/             server.yaml (Hy2 config), server-diag.ps1 (Windows diagnostics)
docs/               Markdown documentation
configs/            example.yaml (3-tier proxy group template)
```

---

## Documentation Map

**When you change something, update these docs in sync:**

| Change Type | Required Doc Updates |
|-------------|---------------------|
| New feature / bug fix | `CHANGELOG.md`, `TODO.md` |
| CLI command added/changed | `README.md`, `README_ZH.md`, `docs/GETTING_STARTED.md` |
| TUN/Proxy behavior or DNS logic | `README.md` Mode Security table, `README_ZH.md`, this file |
| Proxy group changes | `configs/example.yaml`, this file (ProxyGroup section) |
| Server deploy flow changed | `docs/SERVER_DEPLOY.md`, `docs/SERVER_DEPLOY_ZH.md` |
| New known issue | This file (Known Issues table), `TODO.md` |
| Tagged release (vX.Y.Z) | `CHANGELOG.md`, `TODO.md` |
| Security model change | `README.md` Security Design, `README_ZH.md`, this file |

**Single source of truth:**

| Topic | Canonical File |
|-------|---------------|
| What's done / pending | `TODO.md` |
| Version history | `CHANGELOG.md` |
| Agent/AI onboarding | `AGENTS.md` (this file) |
| User-facing EN docs | `README.md`, `docs/SERVER_DEPLOY.md` |
| User-facing ZH docs | `README_ZH.md`, `docs/SERVER_DEPLOY_ZH.md` |
| Developer setup | `docs/GETTING_STARTED.md` |
| Release process | `docs/RELEASE_GUIDE.md` |

---

## TUN Mode vs Proxy Mode

| Aspect | TUN Mode | Proxy Mode |
|--------|----------|------------|
| How it works | Virtual NIC captures all traffic at L3 | SOCKS5/HTTP on `127.0.0.1:7891` |
| DNS | fake-IP + remote DoH (zero-leak) | **fake-IP DISABLED** — apps send domains via SOCKS5 |
| PROCESS-NAME rules | ✅ Captures ALL traffic from process | ❌ Not effective — apps must set `HTTPS_PROXY` |
| Admin required | Yes (UAC/root) | No |
| Company network | May disconnect (hijacks route) | Safe |
| Local services (LiteLLM etc.) | Safe — localhost/private IPs excluded via `ip_cidr` direct rule | Safe — only proxied apps affected |
| Default in GUI | No | Yes (safe default) |

> **Critical**: Never re-enable fake-IP in proxy mode. It causes Hysteria2 to receive unresolvable fake IPs → 5s timeout. See `TestGenerateJSON_ProxyMode/no_fakeip_in_proxy_mode`.

---

## Clash Verge Integration (v0.7.2+)

`internal/config/clash_verge.go` provides automatic Clash Verge integration:

| Function | Purpose |
|----------|---------|
| `DetectClashVerge()` | Find Clash Verge installation, parse `profiles.yaml`, locate active subscription's enhancement files |
| `InjectVPConfig(info, cfg)` | Backup and inject VP proxy/group/rules into per-subscription enhancement files |
| `RemoveVPConfig(info)` | Restore `.bak` backups to undo injection |
| `GenerateStandaloneClashConfig(cfg)` | Create a complete standalone Clash/Mihomo config for company environments |

**Chain proxy pattern**: `dialer-proxy: "国外流量"` — makes Hy2 QUIC/UDP route through an existing Clash proxy group first, bypassing ISP-level UDP filtering. This is set via `TUNConfig.DialerProxy`.

**Per-subscription enhancement files**: Clash Verge uses UID-based YAML files (not `Merge.yaml`) for subscription-specific proxies/groups/rules. VP injects into these files with a `# Managed by Vibe-Pairing` marker.

CLI: `vibe clash status`, `vibe clash inject`, `vibe clash remove`, `vibe clash generate`

---

## ProxyGroup System (v0.7.1+)

Three hierarchical groups with containment: `Claude Only ⊂ AI Services ⊂ Global Services`

| Group | Enabled | Domains | Processes |
|-------|---------|---------|-----------|
| **Claude Only** | ✅ Default | `anthropic.com`, `claude.ai`, `console.anthropic.com` | `claude`, `claude.exe`, `Claude.exe` |
| **AI Services** | ✅ Default | Above + `openai.com`, `cursor.sh`, `api.github.com`, etc. | Above + `Code.exe`, `code`, `Cursor.exe`, `cursor` |
| **Global Services** | ❌ Off | Above + `google.com`, `youtube.com`, `github.com`, etc. | Above + `chrome`, `msedge.exe` |

**Routing coverage by mode:**
- **TUN + PROCESS-NAME**: Complete capture — all traffic from Claude/IDE processes goes through tunnel regardless of domain. CDN/edge endpoints are covered.
- **Proxy + DOMAIN-SUFFIX**: Best-effort — only known domains captured. Claude CLI honors `HTTPS_PROXY`, so this works for CLI users.

**Localhost exclusion**: `ip_cidr` direct rule for `127.0.0.0/8`, `10.0.0.0/8`, `172.16.0.0/12`, `192.168.0.0/16` is placed BEFORE process rules to prevent local service traffic (e.g., LiteLLM gateway) from being tunneled.

### Claude Client Coverage

| Client | Process | Proxy Mode | TUN Mode |
|--------|---------|------------|----------|
| Claude CLI | `claude`/`claude.exe` | ✅ honors `HTTPS_PROXY` | ✅ PROCESS-NAME |
| Claude Desktop | `Claude.exe` | ⚠️ needs system proxy | ✅ PROCESS-NAME |
| Claude Web | browser process | ⚠️ needs browser proxy | ✅ via browser process |
| VS Code + Claude ext | `Code.exe`/`code` | ✅ honors `http.proxy` | ✅ PROCESS-NAME |
| Cursor | `Cursor.exe`/`cursor` | ✅ honors `HTTPS_PROXY` | ✅ PROCESS-NAME |

---

## Config Generation

`internal/config/generator.go` → `GenerateSingboxConfig(cfg)`:
- `buildDNS(cfg, mode)` — disables fake-IP when `mode == "proxy"`
- `buildMixedInbound(cfg)` — SOCKS5/HTTP inbound for proxy mode
- `buildInbounds(cfg)` — TUN inbound (`vibe-tun`, MTU 1400, strict_route)
- `buildRoute(cfg)` — route rules with this order:
  1. `sniff` (protocol detection)
  2. `hijack-dns` (DNS interception)
  3. IPv6 reject (if enabled)
  4. **Localhost/private IP → direct** (prevents local service leak)
  5. PROCESS-NAME → proxy (from ProxyGroups)
  6. Direct processes → direct
  7. DOMAIN-SUFFIX → proxy (from ProxyGroups)
  8. Direct domains → direct
  9. Default final action (direct or proxy)

`internal/config/clash.go` → `GenerateClashConfig(cfg)`:
- Single flat `vibe-pairing` group (no sub-groups)
- All active domains/processes from ProxyGroups flattened into rules
- `dialer-proxy` support for chain proxy with Clash Verge/Mihomo

`internal/config/clash_verge.go` → Clash Verge enhancement file generators:
- `generateProxiesEnhancement(cfg)` — per-subscription proxies YAML with Hy2 node
- `generateGroupsEnhancement(cfg)` — per-subscription groups YAML with vibe-pairing select group
- `generateRulesEnhancement(cfg)` — per-subscription rules YAML with domain/process rules
- `GenerateStandaloneClashConfig(cfg)` — complete minimal Clash config for standalone use

### Direct-First Routing (v0.6.9+)

`DefaultAction: "direct"` means all unmatched traffic goes direct. Only explicitly listed domains/processes are tunneled.
- **Never revert to `DefaultAction: "proxy"` as TUN default** — it routes ALL traffic through tunnel
- Test guard: `TestDefaultUserConfig_DirectFirst`

---

## Tunnel Lifecycle & Reconnection

`internal/runtime/tunnel.go` implements:

```
Stopped → Starting (3s warmup) → Running
                                    ↓ (process crash)
                              Reconnecting (exponential backoff: 2s, 4s, 8s, 16s, 32s)
                                    ↓ (5 retries exhausted)
                                  Error
```

- **Auto-reconnect**: Up to 5 attempts with exponential backoff
- **OS kill switch**: Windows Job Object (`JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE`) kills sing-box if parent crashes
- **Graceful shutdown**: 5s timeout before force kill
- **sing-box internal**: Hysteria2/QUIC has its own connection-level reconnect for transient packet loss

---

## GUI IPC (Wails v3)

`app.go` methods auto-exposed as TypeScript. Key APIs:

| Method | Purpose |
|--------|---------|
| `StartTunnel(server, port, password)` | Launch sing-box subprocess |
| `StopTunnel()` | Graceful shutdown |
| `GetConnectionStatus()` | IP, ISP, ASN, country, city, timezone, RTT, uptime, PID |
| `CheckHealth(server, port, sni)` | TLS handshake probe |
| `LoadConfig()` / `SaveConfig()` | Persist to `~/.vibe-pairing/config.yaml` |
| `RunSecurityAudit()` | 5-dimension audit |
| `RunDiagnostics()` | Comprehensive network test suite |

> After changing Go structs, run `wails3 generate bindings` to regenerate TypeScript types.

### i18n Rule

**All user-visible strings in Vue files MUST use `$t('key')` or `t('key')`**, never hardcoded. Add keys to all three locale files: `en.json`, `zh.json`, `ja.json`.

---

## Known Issues / Unimplemented Features

| Feature | Status | Notes |
|---------|--------|-------|
| Kill Switch (firewall) | ❌ Unimplemented | Returns `disabled` state. Needs `netsh`/`iptables`/`pf` rules |
| TUN safe-restart | ❌ Unimplemented | If sing-box crashes with `strict_route: true`, routing table may stall |
| Active health polling | ❌ Unimplemented | No periodic heartbeat during Running state (sing-box handles internally) |
| Wails TS bindings stale | ⚠️ Partially | `TestEndpoint`, `RunDiagnostics`, `GenerateConfig` etc. exist in Go but need `wails3 generate bindings` |
| Proxy DNS privacy | ⚠️ By design | fake-IP disabled in proxy mode; ISP can see DNS queries. Future: SOCKS5 remote DNS |
| Anti-fingerprint browser | ⚠️ Basic | Only Chrome flags, not deep canvas/WebGL spoofing |
| `vibe fix-tz` | ⚠️ Side effect | Modifies system timezone; consider `TZ` env injection |
| Debug page diagnostics | ⚠️ Hanging | Ping/DNS tests may hang in GUI; CLI `vibe probe` works fine |

---

## Testing

```bash
go test ./internal/config/ -count=1 -v   # Config + Clash integration tests (50+ tests, most critical)
go test ./... -count=1                    # All package tests (70+)
go build -o vibe.exe ./cmd/vibe           # Build CLI
go build ./...                            # Build everything including GUI backend
```

Key test files:
- `internal/config/generator_test.go` — sing-box JSON correctness (TUN/proxy/DNS/routing)
- `internal/config/proxygroup_test.go` — ProxyGroup hierarchy, Clash output, containment, dedup
- `internal/config/clash_verge_test.go` — Clash Verge detection, inject/remove, standalone config
- `internal/config/validation_test.go` — Clash YAML structure, merge
- `internal/config/types_test.go` — VideLink encode/decode

Test invariants to maintain:
- `TestDefaultUserConfig_DirectFirst` — DefaultAction must be "direct"
- `TestGenerateJSON_ProxyMode/no_fakeip_in_proxy_mode` — fake-IP disabled in proxy
- `TestClashProxyGroups_ThreeGroups/has_single_group` — Clash output is flat (1 group)

---

## Release Process

1. Ensure all tests pass: `go test ./... -count=1`
2. Ensure CLI builds: `go build -o vibe.exe ./cmd/vibe`
3. Update `CHANGELOG.md` with version entry
4. Update `TODO.md` to reflect completed items
5. Commit all changes to `main`
6. Tag: `git tag -a vX.Y.Z -m "description"` → `git push origin vX.Y.Z`
7. GitHub Actions builds CLI (all platforms) + GUI (macOS/Windows/Linux)

---

## Sensitive Info

- Never commit passwords, server configs, or `configs/*.yaml` files (gitignored)
- Never commit real server IPs — use `203.0.113.50` (RFC 5737 documentation range) in examples
- Default proxy port: `7891` (SOCKS5/HTTP mixed)
- Default tunnel port: `443` (Hysteria2/QUIC/UDP)
- `*.log` files and `test*` files are gitignored
- Run `task privacy:audit` before committing to verify no leaks
