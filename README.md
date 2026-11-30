# Vibe-Pairing

English | [中文](README_ZH.md)

> **Developer Egress Routing & Network Diagnostics for AI Coding Workflows.** Verify exit-IP consistency, monitor multi-hop relay health, and manage local encrypted egress tunnels for AI IDEs and agents (Claude Code, Cursor, Antigravity, Gemini, ChatGPT, Grok).

---

## Overview

AI developer APIs and coding agents increasingly apply strict IP reputation and session-consistency policies (ISP/ASN classification, OAuth login vs. API exit-IP alignment, verification challenge consistency, and IPv6/DNS leak sensitivity).

Vibe-Pairing provides **two complementary workflows**:

1. **Local Routing Controller Companion Mode (Recommended)** — Works alongside an existing local proxy/routing controller:
   - Auto-discovers the local mixed proxy port and controller IPC endpoint (Windows Named Pipe, Unix Domain Socket, or localhost TCP).
   - Probes every relay and transport path (`vibe probe matrix`) to separate upstream exit outages from single-transport degradation.
   - Verifies end-to-end exit-IP consistency across AI, verification, and OAuth endpoints (`vibe probe audit`).
   - Optionally merges or restores per-profile node and routing rules idempotently (`vibe clash inject/remove`).
2. **Standalone Tunnel Mode** — For environments without a local routing controller:
   - Generates JSON/YAML egress configs and manages a local tunnel subprocess in **Proxy mode** (`127.0.0.1:7891`, no admin privileges required) or **TUN mode** (system-wide, direct-first routing).

---

## Architecture

```mermaid
graph LR
    subgraph Client["Client Machine"]
        IDE["AI IDEs & Agents<br/>(Claude Code / Cursor / Antigravity)"]
        VP["Vibe-Pairing CLI / GUI<br/>(Matrix Probe · Exit Audit · Config Gen)"]
        Ctrl["Local Routing Controller<br/>(Dual-Exit / Multi-Transport)"]
        Engine["Standalone Local Tunnel<br/>(TUN or SOCKS5 :7891)"]
    end

    subgraph Relays["Relay Layer"]
        Relay["Multi-Transport Encrypted Relays<br/>(TCP/TLS & UDP/QUIC)"]
    end

    subgraph Exits["Egress Layer"]
        Res["Dedicated Static / ISP Egress<br/>(AI + OAuth + Verification)"]
        Fast["Standard High-Bandwidth Egress<br/>(GitHub / Media / General)"]
    end

    IDE -->|"Companion mode"| Ctrl
    IDE -->|"Standalone mode"| Engine
    VP -.->|"IPC Pipe / Socket / TCP"| Ctrl
    VP -.->|"Lifecycle & OS Job Object"| Engine
    Ctrl --> Relay
    Engine --> Relay
    Relay -->|"AI & OAuth"| Res --> Internet["Internet"]
    Relay -->|"General traffic"| Fast --> Internet
```

---

## Key Features

### 1. Relay × Transport Matrix Probe (`vibe probe matrix`)
Connects to your local routing controller (auto-detecting Windows Named Pipe, Unix socket, or TCP endpoint) and tests every leaf path concurrently:
- Displays live latency bars, active (`★`) selection, transport type, and per-group health (`OK` / `DEGRADED` / `DOWN`).
- **Automated fault isolation**:
  - Dedicated AI egress group fails while standard relay groups succeed → flags upstream exit host or backhaul link outage.
  - One transport type fails across all relays while other transports succeed → flags network path degradation on that transport.
  - Active node unreachable while backup paths are healthy → prompts switching or re-running latency selection.

### 2. Multi-Exit Consistency & Session Audit (`vibe probe audit`)
Verifies end-to-end that AI API calls and login flows share a clean, consistent egress identity:
- **Live Exit-IP Proof (`/cdn-cgi/trace`)**: Zero-auth live check across `claude.ai`, `challenges.cloudflare.com`, `chatgpt.com`, `grok.com`, and `perplexity.ai` to confirm exact observed exit IP, edge colo, and region.
- **Endpoint Reachability**: Concurrent HTTPS probes for `cursor.com`, `antigravity.google`, `gemini.google.com`, `aistudio.google.com`, `generativelanguage.googleapis.com`, and `x.ai`.
- **ASN Classification & Dual-Exit Check**: Resolves ASN/ISP metadata for the AI egress IP and compares it with the default egress IP to confirm clean ISP classification and traffic decoupling.
- **OAuth & AI Route Alignment**: Evaluates live routing rules and active group selections to verify that AI endpoints and OAuth/verification domains (`accounts.google.com`, `oauth2.googleapis.com`, `challenges.cloudflare.com`, `auth0.com`, `clerk.com`) converge on the same leaf node.
- **IPv6 Leak Check**: Confirms unintended direct IPv6 egress is blocked.

### 3. Profile Management & Config Generation
- **Idempotent Profile Injection** (`vibe clash inject/remove/status`): Structured `yaml.v3` merge that preserves existing custom nodes/groups/rules, protects original `.bak` backups across re-runs, and rolls back on write errors.
- **Standalone Config Generation** (`vibe generate`, `vibe clash generate`): Outputs minimal JSON or YAML egress configs.
- **3-Tier Routing Groups** (`vibe groups`): Containment hierarchy `Claude Only ⊂ AI Services ⊂ Global Services` covering major AI coding services and OAuth domains.

### 4. Hardened Standalone Runtime & Desktop GUI
- **Reliable Subprocess FSM**: Single-owner process monitor, cancellable exponential-backoff reconnect, `0600` config permissions, and OS process isolation (Windows Job Object / Linux `Pdeathsig`).
- **Desktop GUI**: Cross-platform **Wails v3 + Vue 3** client (`en` / `zh` / `ja`), proxy-aware egress status with TTL caching, audit view, and `vide://` link import/export.

---

## CLI Reference

| Command | Description |
| --- | --- |
| `vibe probe matrix` | Probe all relay × transport paths via local controller with automated diagnostics (`--group`, `--json`) |
| `vibe probe audit` | Multi-exit consistency & session audit: live trace IP, ASN, dual-exit, OAuth alignment, IPv6 (`--json`) |
| `vibe probe ai` | Test 12 AI endpoints directly or via local proxy (`--via-tunnel`, `--both`, `--proxy`) |
| `vibe probe` | Detect path MTU and outbound IP |
| `vibe clash status\|inject\|remove\|generate` | Local profile auto-integration and standalone YAML config generation |
| `vibe generate` | Generate standalone JSON or YAML routing config (`-f singbox\|clash`, `--merge`) |
| `vibe groups` | List and inspect 3-tier routing groups |
| `vibe check` | Local 5-dimension pre-flight check (IP, DNS, WebRTC, timezone, IPv6) |
| `vibe health` | Check remote egress endpoint reachability via QUIC handshake |
| `vibe run` | Start standalone local tunnel (`--mode proxy` or `--mode tun`) |
| `vibe launch` | One-click pipeline: tunnel → egress check → audit → optional TZ sync → launch app |
| `vibe browser --country <CC>` | Launch Chrome with WebRTC-safe flags and isolated profile |
| `vibe fix-tz <CC>` | Align system timezone with egress region |
| `vibe server deploy` | Deploy a remote egress node via Docker or native binary |
| `vibe link encode\|decode` | Encode/decode shareable `vide://` node links |
| `vibe api` | Headless JSON-RPC interface over stdin/stdout |

---

## Quick Start

### Option A: Companion Mode (Zero Config)

When a local routing controller is already running, no config file is required — Vibe-Pairing auto-discovers the active mixed port and controller IPC endpoint:

```bash
# 1. Inspect every relay x transport path and isolate degraded links
vibe probe matrix

# 2. Run multi-exit consistency & session audit
vibe probe audit

# 3. Compare AI endpoint reachability (Direct vs via local proxy)
vibe probe ai --both

# 4. (Optional) Merge or restore a custom egress node in your active profile
vibe clash status
vibe clash inject --config ~/.vibe-pairing/config.yaml
vibe clash remove
```

> Tip: Pass `--json` to `vibe probe matrix` or `vibe probe audit` for structured output in automation/agent workflows, or `--controller http://127.0.0.1:9090 --secret <secret>` for explicit TCP controllers.

### Option B: Standalone Tunnel Mode

#### 1. Deploy a Remote Egress Node (Optional)
```bash
# Linux
vibe server deploy --port 443 --password "<your-secret-password>"

# Windows (PowerShell as Administrator)
.\vibe.exe server deploy --port 443 --password "<your-secret-password>"
```
*See [docs/SERVER_DEPLOY.md](docs/SERVER_DEPLOY.md) / [docs/SERVER_DEPLOY_ZH.md](docs/SERVER_DEPLOY_ZH.md) for port forwarding, DDNS, firewall, and service setup.*

#### 2. Start Local Tunnel
```bash
cp configs/example.yaml ~/.vibe-pairing/config.yaml

# Proxy mode (SOCKS5+HTTP on 127.0.0.1:7891, no admin required)
vibe run --config ~/.vibe-pairing/config.yaml --mode proxy
export HTTPS_PROXY=socks5://127.0.0.1:7891

# Or TUN mode (system-wide, requires admin/root, direct-first routing + encrypted DNS)
vibe run --config ~/.vibe-pairing/config.yaml --mode tun

# Verify egress & AI reachability
vibe check
vibe probe ai --via-tunnel
```

### TUN Mode vs. Proxy Mode

| Capability | TUN Mode | Proxy Mode (GUI Default) |
| --- | --- | --- |
| Traffic scope | System-wide (direct-first: only enabled groups routed) | Only apps honoring `HTTPS_PROXY` |
| Process-name rules | ✅ Full process capture (localhost/private IPs excluded) | ❌ Domain rules only |
| DNS privacy | ✅ Fake-IP + encrypted remote DoH | ⚠️ Fake-IP disabled by design; uses system DNS |
| IPv6 handling | ✅ Route-level reject | ❌ System IPv6 bypasses proxy |
| Admin privileges | Required | Not required |
| Existing VPN compatibility | ⚠️ May conflict with another TUN interface | ✅ Safe |

---

## Security Design & Current Boundaries

| Area | Status | Implementation |
| --- | --- | --- |
| Multi-exit & OAuth consistency | ✅ Active | Live `/cdn-cgi/trace` exit-IP proof + controller rule/leaf alignment (`vibe probe audit`) |
| Relay / transport fault isolation | ✅ Active | Concurrent delay matrix + upstream/transport diagnostics (`vibe probe matrix`) |
| Orphan process prevention | ✅ Active | Windows Job Object (`KILL_ON_JOB_CLOSE`) & Linux `Pdeathsig` |
| Credential file permissions | ✅ Active | Generated runtime configs and profile backups written with `0600` |
| DNS & IPv6 leak blocking (TUN) | ✅ Active | Fake-IP + encrypted remote DoH/DoT + route-level IPv6 reject |
| WebRTC protection | ⚠️ Basic | Isolated Chrome launcher flags (`vibe browser`); not deep canvas/WebGL spoofing |
| Firewall Kill Switch | 🚧 Planned | Prototype FSM in `internal/security/killswitch.go`; not yet wired into live tunnel/GUI |
| `vide://` share links | ⚠️ Obfuscation | Shared AES-GCM key for convenience — share only over E2E encrypted channels |

---

## Building from Source

Requires **Go 1.26+** (and **Node 20+** / **Wails v3** only when building the desktop GUI):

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
    generator.go               Standalone JSON config generator (TUN / Proxy)
    clash.go                   YAML config generator & merger
    clash_verge.go             Local controller profile auto-detect & idempotent merger
  probe/
    mihomo.go                  Controller REST client & runtime auto-discovery
    mihomo_dial_*.go           Windows overlapped Named Pipe & Unix socket IPC dialers
    matrix.go                  Multi-relay x multi-transport matrix prober & diagnostics
    consistency.go             Multi-exit trace proof, ASN & OAuth alignment audit
    outbound.go                Outbound IP & geo/ASN detection (direct & SOCKS5)
    health.go                  QUIC handshake health probe
    mtu.go                     Path MTU detection
  runtime/
    tunnel.go                  Hardened subprocess FSM & auto-reconnect
    runtime.go                 External tunnel binary manager
    launch.go                  One-click launch pipeline
    api.go                     Headless JSON-RPC interface
    os_*.go                    OS process isolation (Windows Job Object / Linux Pdeathsig)
  security/
    audit.go                   Local 5-dimension pre-flight audit
    browser.go                 WebRTC-safe Chrome launcher & timezone helpers
    killswitch.go              Experimental kill switch FSM
  server/
    deploy.go                  Remote node Docker/native deployment & STUN/NAT checks
gui/vibe-pairing-gui/          Wails v3 + Vue 3 desktop client
configs/example.yaml           Sanitized configuration template
docs/                          Deployment guides & technical roadmap
```

---

## License

MIT License — see [LICENSE](LICENSE).

### Third-Party Notices
This project interoperates with external open-source networking runtimes strictly via configuration files, REST/IPC APIs, or subprocess execution (no GPL source code is imported or embedded):
- `sing-box` (GPLv3) — external runtime binary for standalone mode.
- `Mihomo` (MIT) — compatible local routing controller API & YAML format.
- `Hysteria` (MIT) — optional remote QUIC server runtime.
