# Vibe-Pairing

English | [中文](README_ZH.md)

> **Built for Vibe Coding.** An AI-developer network companion for routing, verifying, and protecting AI coding traffic (Claude Code, Cursor, Antigravity, Gemini, ChatGPT, Grok) through clean residential exit IPs — with Clash/Mihomo relay-matrix diagnostics, multi-exit anti-risk audits, and standalone `sing-box` tunneling.

---

## Overview

Modern AI platforms and coding agents enforce strict IP reputation and consistency checks (ASN type, OAuth login vs. API exit IP alignment, Cloudflare Turnstile consistency, IPv6/DNS leak detection).

Vibe-Pairing supports **two complementary workflows**:

1. **Clash / Mihomo Companion Mode (Recommended)** — Works alongside your existing Clash Verge Rev / Mihomo setup (including multi-relay VLESS-Reality / AnyTLS / Hysteria2 + residential backhaul / dual-exit architectures):
   - Auto-discovers Clash Verge Rev's `mixed-port` and Mihomo controller (Windows Named Pipe, Unix Domain Socket, or TCP).
   - Probes every relay × protocol path (`vibe probe matrix`) and diagnoses backhaul outages vs. ISP protocol throttling.
   - Verifies live exit IP consistency across AI + Cloudflare + OAuth domains (`vibe probe audit`).
   - Optionally injects/removes a Hysteria2 node and routing rules idempotently (`vibe clash inject/remove`).
2. **Standalone `sing-box` Tunnel Mode** — For machines without Clash/Mihomo:
   - Generates `sing-box` JSON configs and manages the `sing-box` subprocess in **Proxy mode** (`127.0.0.1:7891`, no admin required) or **TUN mode** (system-wide, direct-first routing).

---

## Architecture

```mermaid
graph LR
    subgraph Client["Client Machine"]
        IDE["AI IDEs & Agents<br/>(Claude Code / Cursor / Antigravity)"]
        VP["Vibe-Pairing CLI / GUI<br/>(Matrix Probe · Exit Audit · Config Gen)"]
        Clash["Clash Verge Rev / Mihomo<br/>(Dual-Exit / Multi-Protocol)"]
        SB["sing-box (Standalone)<br/>(TUN or SOCKS5 :7891)"]
    end

    subgraph Relays["Transport / Relay Layer"]
        Relay["Multi-Protocol Relays<br/>(VLESS-Reality / AnyTLS / Hysteria2)"]
    end

    subgraph Exits["Exit Layer"]
        Res["Residential ISP Exit<br/>(AI + OAuth + Cloudflare)"]
        Fast["Relay Direct-Out<br/>(Streaming / GitHub / General)"]
    end

    IDE -->|"Companion mode"| Clash
    IDE -->|"Standalone mode"| SB
    VP -.->|"IPC Pipe / Socket / TCP"| Clash
    VP -.->|"Lifecycle & OS Job Object"| SB
    Clash --> Relay
    SB --> Relay
    Relay -->|"AI & OAuth"| Res --> Internet["Internet"]
    Relay -->|"General traffic"| Fast --> Internet
```

---

## Key Features

### 1. Relay × Protocol Matrix Probe (`vibe probe matrix`)
Connects directly to your running Mihomo core (auto-detecting Clash Verge Rev's Named Pipe on Windows, Unix socket on macOS/Linux, or TCP controller) and tests every leaf proxy path concurrently:
- Shows live latency bars, active (`★`) selection, protocol type (`VLESS`, `AnyTLS`, `Hysteria2`, etc.), and per-group health (`OK` / `DEGRADED` / `DOWN`).
- **Automated failure diagnosis**:
  - Dedicated residential/AI group all down while general relay groups are healthy → flags upstream residential exit / backhaul tunnel (e.g., WireGuard) outage.
  - One protocol fails across all nodes while others pass → flags ISP QoS/DPI throttling on that protocol.
  - Active node unreachable while backups are healthy → recommends switching or re-running `url-test`.

### 2. Multi-Exit Consistency & Anti-Risk Audit (`vibe probe audit`)
Verifies end-to-end that your AI traffic is safe against IP drift and hosting-ASN bans:
- **Live Exit IP Proof (`/cdn-cgi/trace`)**: Zero-auth, zero-ban-risk live check against `claude.ai`, `challenges.cloudflare.com`, `chatgpt.com`, `grok.com`, and `perplexity.ai` — proves the exact exit IP, Cloudflare colo, and country seen by each service.
- **Non-Cloudflare AI Reachability**: Concurrent HTTPS probes for `cursor.com`, `antigravity.google`, `gemini.google.com`, `aistudio.google.com`, `generativelanguage.googleapis.com`, and `x.ai`.
- **Residential ISP & Dual-Exit Separation**: Queries ASN/ISP metadata for the observed AI exit IP and compares it against the fallback/general exit IP to confirm residential quality and dual-exit decoupling.
- **OAuth & AI Route Alignment**: Inspects Mihomo's live rule table and active group selections to verify that AI domains and OAuth/anti-bot domains (`accounts.google.com`, `oauth2.googleapis.com`, `challenges.cloudflare.com`, `auth0.com`, `clerk.com`) converge on the exact same leaf node.
- **IPv6 Leak Check**: Confirms direct IPv6 traffic is blocked.

### 3. Clash Verge Integration & Config Generation
- **Idempotent Clash Verge injection** (`vibe clash inject/remove/status`): YAML-safe (`yaml.v3`) merge into per-subscription enhancement files — preserves your existing custom proxies/groups/rules, protects original `.bak` backups across re-injections, and rolls back on write errors.
- **Standalone Clash config** (`vibe clash generate`): Generates a minimal standalone Mihomo YAML config.
- **3-Tier Proxy Groups** (`vibe groups`): Containment hierarchy `Claude Only ⊂ AI Services ⊂ Global Services` with built-in coverage for Claude, OpenAI/ChatGPT, Grok/xAI, Gemini/Antigravity/AI Studio, Cursor, Copilot, and OAuth/Cloudflare domains.

### 4. Standalone `sing-box` Tunnel & Desktop GUI
- **Hardened Tunnel Lifecycle**: Single-owner subprocess monitor (no `cmd.Wait()` races), cancellable exponential-backoff reconnect, `0600` config permissions, and OS process isolation (Windows Job Object / Linux `Pdeathsig`) so `sing-box` never leaks as an orphan process.
- **Cross-Platform Desktop GUI**: Built with **Wails v3 + Vue 3** (`en` / `zh` / `ja` i18n), proxy-aware exit IP detection with TTL caching, security audit panel, and `vide://` link import/export.

---

## CLI Reference

| Command | Description |
| --- | --- |
| `vibe probe matrix` | Probe all Clash/Mihomo relay × protocol paths with automated diagnostics (`--group`, `--json`) |
| `vibe probe audit` | Multi-exit consistency & anti-risk audit: live trace IP, residential ASN, dual-exit, OAuth alignment, IPv6 (`--json`) |
| `vibe probe ai` | Test 12 AI services directly or via proxy (`--via-tunnel`, `--both`, `--proxy`) |
| `vibe probe` | Detect path MTU and outbound IP |
| `vibe clash status\|inject\|remove\|generate` | Clash Verge auto-integration and standalone Mihomo config generation |
| `vibe generate` | Generate `sing-box` JSON or Clash YAML (`-f singbox\|clash`, `--merge`) |
| `vibe groups` | List and inspect 3-tier proxy groups |
| `vibe check` | Local 5-dimension pre-flight security audit (IP, DNS, WebRTC, timezone, IPv6) |
| `vibe health` | Check remote Hysteria2 node reachability via QUIC handshake |
| `vibe run` | Start standalone `sing-box` tunnel (`--mode proxy` or `--mode tun`) |
| `vibe launch` | One-click pipeline: tunnel → exit IP detect → audit → optional TZ fix → launch app |
| `vibe browser --country <CC>` | Launch Chrome with WebRTC-safe flags and isolated profile |
| `vibe fix-tz <CC>` | Align system timezone with exit geolocation |
| `vibe server deploy` | Deploy a Hysteria2 server via Docker or native binary |
| `vibe link encode\|decode` | Encode/decode shareable `vide://` node links |
| `vibe api` | Headless JSON-RPC interface over stdin/stdout |

---

## Quick Start

### Option A: Using with Clash Verge Rev / Mihomo (Zero Config)

If you already run Clash Verge Rev (or Mihomo), no config file is required — Vibe-Pairing auto-discovers your active `mixed-port` and controller IPC pipe/socket:

```bash
# 1. Inspect every relay x protocol path and catch throttled protocols or dead backhauls
vibe probe matrix

# 2. Run the full multi-exit consistency & anti-risk audit
vibe probe audit

# 3. Compare AI reachability (Direct vs via Clash proxy)
vibe probe ai --both

# 4. (Optional) Inject a private Hysteria2 node into Clash Verge's active subscription
vibe clash status
vibe clash inject --config my-config.yaml
vibe clash remove
```

> Tip: Pass `--json` to `vibe probe matrix` or `vibe probe audit` for structured output in scripts or AI agent workflows, or `--controller http://127.0.0.1:9090 --secret <secret>` for remote/TCP Mihomo instances.

### Option B: Standalone `sing-box` Tunnel (No Clash Installed)

#### 1. Deploy a Remote Hysteria2 Node (Optional)
```bash
# Linux
vibe server deploy --port 443 --password "your-secret-password"

# Windows (PowerShell as Administrator)
.\vibe.exe server deploy --port 443 --password "your-secret-password"
```
*See [docs/SERVER_DEPLOY.md](docs/SERVER_DEPLOY.md) / [docs/SERVER_DEPLOY_ZH.md](docs/SERVER_DEPLOY_ZH.md) for port forwarding, DDNS, firewall, and service setup.*

#### 2. Start Local Tunnel
```bash
cp configs/example.yaml my-config.yaml

# Proxy mode (SOCKS5+HTTP on 127.0.0.1:7891, no admin required, safe for corporate networks)
vibe run --config my-config.yaml --mode proxy
export HTTPS_PROXY=socks5://127.0.0.1:7891

# Or TUN mode (system-wide, requires admin/root, direct-first routing + Fake-IP DNS)
vibe run --config my-config.yaml --mode tun

# Verify security & AI reachability
vibe check
vibe probe ai --via-tunnel
```

### TUN Mode vs. Proxy Mode

| Protection | TUN Mode | Proxy Mode (GUI Default) |
| --- | --- | --- |
| Traffic routing | System-wide (direct-first: only enabled groups tunneled) | Only apps honoring `HTTPS_PROXY` |
| Process-name rules | ✅ Full process capture (localhost/private IPs excluded) | ❌ Domain rules only |
| DNS leak prevention | ✅ Fake-IP + encrypted remote DoH | ⚠️ Fake-IP disabled by design; system DNS visible to ISP |
| IPv6 leak block | ✅ Route-level reject | ❌ System IPv6 bypasses proxy |
| Admin privileges | Required | Not required |
| Restricted networks | ⚠️ May conflict with existing TUN/VPN | ✅ Safe |

---

## Security Design & Current Boundaries

| Area | Status | Implementation |
| --- | --- | --- |
| Multi-exit & OAuth consistency | ✅ Active | Live `/cdn-cgi/trace` exit IP proof + Mihomo rule/leaf alignment (`vibe probe audit`) |
| Relay / protocol failure detection | ✅ Active | Concurrent Mihomo delay matrix + backhaul/protocol diagnostics (`vibe probe matrix`) |
| Orphan process prevention | ✅ Active | Windows Job Object (`KILL_ON_JOB_CLOSE`) & Linux `Pdeathsig` |
| Credential file permissions | ✅ Active | Generated runtime configs and Clash backups written with `0600` |
| DNS & IPv6 leak blocking (TUN) | ✅ Active | Fake-IP + remote DoH/DoT + route-level IPv6 reject |
| WebRTC protection | ⚠️ Basic | Isolated Chrome launcher flags (`vibe browser`); not deep canvas/WebGL spoofing |
| Firewall Kill Switch | 🚧 Planned | State machine exists in `internal/security/killswitch.go`; not yet wired into live tunnel/GUI |
| `vide://` share links | ⚠️ Obfuscation | Uses a shared AES-GCM key for UX convenience — share only over E2E encrypted channels |

---

## Building from Source

Requires **Go 1.26+** (and **Node 20+** / **Wails v3** only if building the GUI):

```bash
# CLI
go test ./... -count=1
go build -o vibe ./cmd/vibe/

# Desktop GUI (optional)
cd gui/vibe-pairing-gui
wails3 generate bindings -clean=true -ts
cd frontend && npm ci && npm run build
```

---

## Project Structure

```text
cmd/vibe/
  main.go                      CLI entry point & core subcommands
  probe_clash.go               `vibe probe matrix` and `vibe probe audit` commands
internal/
  config/
    types.go                   UserConfig, VideLink, 3-tier ProxyGroups
    generator.go               sing-box 1.12+ JSON generator (TUN / Proxy)
    clash.go                   Clash/Mihomo YAML generator & merger
    clash_verge.go             Clash Verge Rev auto-detect & idempotent enhancement injector
  probe/
    mihomo.go                  Mihomo REST client & Clash Verge runtime auto-discovery
    mihomo_dial_*.go           Windows overlapped Named Pipe & Unix socket IPC dialers
    matrix.go                  Multi-relay x multi-protocol matrix prober & diagnostics
    consistency.go             Multi-exit trace proof, residential ASN & OAuth alignment audit
    outbound.go                Outbound IP & geo/ASN detection (direct & SOCKS5)
    health.go                  Hysteria2 QUIC handshake health probe
    mtu.go                     Path MTU detection
  runtime/
    tunnel.go                  Hardened sing-box subprocess FSM & auto-reconnect
    runtime.go                 sing-box binary manager
    launch.go                  One-click launch pipeline
    api.go                     Headless JSON-RPC interface
    os_*.go                    OS process isolation (Windows Job Object / Linux Pdeathsig)
  security/
    audit.go                   Local 5-dimension security audit
    browser.go                 WebRTC-safe Chrome launcher & timezone helpers
    killswitch.go              Experimental kill switch FSM
  server/
    deploy.go                  Hysteria2 Docker/native deployment & STUN/NAT checks
gui/vibe-pairing-gui/          Wails v3 + Vue 3 desktop client
configs/example.yaml           Example configuration template
docs/                          Deployment guides & technical roadmap
```

---

## License

MIT License — see [LICENSE](LICENSE).

### Third-Party Attribution
- **[sing-box](https://github.com/SagerNet/sing-box)** — GPLv3, by SagerNet. Invoked strictly as an external binary; no GPL source code is imported or embedded.
- **[Hysteria2](https://github.com/apernet/hysteria)** — MIT, by Aperture Internet Laboratory.
- **[Mihomo (Clash.Meta)](https://github.com/MetaCubeX/mihomo)** — MIT, by MetaCubeX.
