# Vibe-Pairing

English | [中文](README_ZH.md)

> **Built for Vibe Coding.** Route your AI IDE (Claude Code, Cursor, Windsurf) through a trusted friend's residential node — bypassing geo-blocks and corporate IP-based rate limits. Layer a private residential proxy (L2) on top of an existing transparent gateway (L1) with zero-leak protection.


## Overview

Vibe-Pairing solves a specific problem: when you already have a transparent outbound gateway (L1), but need to nest a private residential IP node (L2) on top for services with strict IP reputation checks (ASN type, DNS consistency, device fingerprinting).

## Architecture

```mermaid
graph LR
    subgraph Client["Client Machine"]
        App["App / Browser / AI IDE"]
        TUN["TUN Interface (vibe-tun)"]
        SOCKS["SOCKS5+HTTP Proxy (:7891)"]
        SB["sing-box Engine"]
        KS["Kill Switch FSM"]
        Audit["5-Dim Security Audit"]
    end

    subgraph L1["L1: Gateway"]
        GW["Transparent Gateway (Direct)"]
    end

    subgraph L2["L2: Private Node"]
        HY2["Hysteria2 (QUIC/UDP)"]
        RES["Residential IP Exit"]
    end

    App -->|"TUN mode"| TUN --> SB
    App -->|"Proxy mode"| SOCKS --> SB
    SB -->|"detour (UDP)"| HY2
    HY2 -->|"via L1"| GW
    GW --> RES
    RES -->|"Clean IP"| Internet["Internet"]
    KS -.->|"monitor"| SB
    Audit -.->|"verify"| Internet
```

**Traffic Flow**: `App → TUN/Proxy → Hysteria2 (L2) --detour→ Direct (L1) → Internet`

- **L1 Layer (Transport)**: Existing transparent gateway (datacenter exit)
- **L2 Layer (Private)**: Remote private node (Hysteria2 over QUIC/UDP)
- **Dual Inbound**: TUN mode (system-wide, requires admin) or Proxy mode (SOCKS5+HTTP on localhost, no admin)
- **Core Constraint**: Inner layer forced UDP to prevent TCP-in-TCP retransmission storms
- **Kill Switch**: FSM auto-blocks all traffic if tunnel drops (Windows netsh / Linux iptables / macOS pf)

## Features

### Dual-Mode Config Generation

| Mode | Command | Output |
| --- | --- | --- |
| sing-box | `vibe generate -c config.yaml` | sing-box JSON with detour chain |
| Clash | `vibe generate -c config.yaml -f clash` | Clash/Mihomo YAML snippet |
| Clash Merge | `vibe generate -f clash -m existing.yaml` | Inject into existing Clash config |

### Security Audit (`vibe check`)

Pre-flight check covering multi-dimensional IP reputation:

```text
Vibe-Pairing Pre-flight Check
==================================

1. IP Type      [OK] Residential (ISP: <isp>, <city>)
2. DNS Leak     [OK] Clean (remote DNS via proxy)
3. WebRTC       [WARN] Browser detected - use 'vibe browser'
4. Timezone     [OK] System: <tz> | IP: <country>
5. IPv6 Leak    [OK] Blocked

Result: [PASS] Ready
```

### All Commands

| Command | Description |
| --- | --- |
| `vibe generate` | Generate sing-box / Clash config |
| `vibe groups` | List proxy groups (Claude Only / AI Services / Global Services) |
| `vibe probe` | Detect MTU and outbound IP |
| `vibe probe ai` | Test AI service reachability (direct vs tunnel) |
| `vibe check` | Pre-flight security audit (IP/DNS/WebRTC/TZ/IPv6) |
| `vibe health` | Check remote node online status |
| `vibe browser --country <CC>` | Launch anti-fingerprint browser (WebRTC disabled) |
| `vibe fix-tz <CC>` | Align system timezone (JP/US/KR/SG/HK etc.) |
| `vibe run` | Start sing-box tunnel (`--mode tun` or `--mode proxy`) |
| `vibe launch` | One-click: tunnel -> audit -> fix -> launch app |
| `vibe api` | JSON-RPC server for GUI (stdin/stdout) |
| `vibe link encode/decode` | Encrypted share codes (VibeLink) |

## GUI Client (v0.7.x)

Vibe-Pairing features a cross-platform native GUI built with **Wails v3 + Vue3**.

- **Real-time Dashboard**: Connection status, IP info (ISP/ASN/timezone), traffic chart, quick connectivity probe.
- **Headless Background**: Zero console popups, invisible execution.
- **VibeLink Import/Export**: One-click configuration sharing.
- **Proxy Groups**: Toggle Claude Only / AI Services / Global Services routing groups.

## Quick Start

### 1. Server Deployment (Remote Node)

SSH into your Linux VPS or Windows server and run:

```bash
# Linux
vibe server deploy --port 443 --password "your-secret-password"

# Windows (PowerShell, as Administrator)
.\vibe.exe server deploy --port 443 --password "your-secret-password"
```

> The command outputs the connection details (IP, port, password). Share them with your client via an encrypted channel, or use `vibe link encode` to generate a `vide://` share link.

*See [SERVER_DEPLOY.md](docs/SERVER_DEPLOY.md) / [SERVER_DEPLOY_ZH.md](docs/SERVER_DEPLOY_ZH.md) for port forwarding, DDNS, firewall, and auto-start instructions.*

### 2. Client Usage

```bash
# Edit your config with the node info provided by your server
cp configs/example.yaml my-config.yaml

# Start tunnel — choose a mode:

# TUN mode (system-wide, requires admin/root, full DNS + IPv6 protection)
vibe run --config my-config.yaml

# Proxy mode (SOCKS5+HTTP on 127.0.0.1:7891, no admin needed, safe for corporate networks)
vibe run --config my-config.yaml --mode proxy
# Then set in your terminal or AI IDE: HTTPS_PROXY=socks5://127.0.0.1:7891

# Once connected, run the pre-flight security audit (verifies exit IP, DNS leak, timezone)
vibe check
```

### Mode Security Comparison

| Protection | TUN Mode | Proxy Mode |
|------------|----------|------------|
| Traffic routing | All apps, system-wide | Only apps using the proxy |
| DNS leak prevention | ✅ (fake-IP + remote DoH) | ⚠️ System DNS may be visible to ISP |
| IPv6 leak block | ✅ Route-level | ❌ System IPv6 bypasses proxy |
| Admin privileges | Required | Not required |
| Corporate network safe | ⚠️ May disconnect | ✅ Safe |

### AI IDE Quick Start (Claude Code / Cursor)

```bash
# 1. Start tunnel in proxy mode (no admin needed)
vibe run --config my-config.yaml --mode proxy

# 2. Set env in your terminal (or AI IDE settings)
export HTTPS_PROXY=socks5://127.0.0.1:7891
export HTTP_PROXY=socks5://127.0.0.1:7891

# 3. Pre-flight security audit (verify exit IP is residential, no DNS leak)
vibe check

# 4. Verify AI services are reachable through the tunnel
vibe probe ai --both
# Shows side-by-side Direct vs Via Tunnel for:
#   Claude (Anthropic), ChatGPT (OpenAI), Gemini, Cursor AI, GitHub Copilot

# 5. Launch Claude Code (it will auto-use HTTPS_PROXY)
claude
```

> **Why only Anthropic/Claude by default?** In most environments, OpenAI/Gemini/Cursor are directly accessible — only Anthropic is geo-blocked in certain regions. The default `proxy_groups` enable Claude Only + AI Services. Toggle groups via `vibe groups` or the GUI.

### Chain Proxy with Clash Verge (Home Network)

If you already use Clash Verge / Mihomo at home, VP can generate a Clash config snippet to chain through your Hy2 node:

```bash
# Generate Clash snippet (single vibe-pairing group with AI domains)
vibe generate --config my-config.yaml --format clash

# Or merge directly into your Clash Verge config
vibe generate --config my-config.yaml -f clash --merge ~/.config/clash/config.yaml
```

The generated snippet adds:
- A `vibe-private-node` proxy (Hysteria2)
- A `vibe-pairing` selector group
- Domain rules for Claude/AI services → `vibe-pairing`

> **Note**: Mihomo natively supports Hysteria2, so no additional TUN layer is needed. Your Clash Verge handles system proxy/TUN; VP just provides the Hy2 node for IP stability.

## Tech Stack

| Module | Technology | Reason |
| --- | --- | --- |
| Config Engine | [sing-box](https://github.com/SagerNet/sing-box) | Native detour chain proxy, JSON config |
| Protocol | [Hysteria2](https://v2.hysteria.network/) | QUIC/UDP based, packet loss resistant |
| Server | Docker + Hysteria2 | Built-in CLI deployment, stealth SNI masquerade |
| Compatibility | [Mihomo (Clash.Meta)](https://github.com/MetaCubeX/mihomo) | Clash-compatible YAML generation |
| GUI Client | [Wails v3](https://wails.io) + Vue3 | Native binding, cross-platform, multi-language (i18n) |

## Security Design

| Threat | Countermeasure |
| --- | --- |
| TCP-in-TCP retransmission storm | Inner layer forced UDP (Hysteria2) |
| DPI protocol inspection | Self-signed TLS + SNI masquerade |
| IPv6 traffic leak | Route-level IPv6 block |
| DNS resolution leak | Fake-IP mode + remote DNS resolution |
| WebRTC real IP leak | Anti-fingerprint browser launcher |
| Device fingerprint mismatch | One-click timezone/language alignment |
| Remote node offline | Kill Switch auto-block (Windows netsh, Linux iptables, macOS pf) |

## Project Structure

```text
cmd/vibe/main.go              CLI entry point
internal/
  config/
    generator.go               sing-box config generator
    clash.go                   Clash config generator
    types.go                   VibeLink, UserConfig
  probe/
    mtu.go                     MTU detection (ICMP + DF binary search)
    outbound.go                Outbound IP detection
    health.go                  Remote node health check
  security/
    audit.go                   Multi-dimensional security audit
    browser.go                 Anti-fingerprint browser launcher
  runtime/
    runtime.go                 sing-box binary management
    tunnel.go                  Tunnel subprocess lifecycle
    launch.go                  One-click launch pipeline
    api.go                     JSON-RPC API for GUI
  dns/
    fakeip.go                  DNS Fake-IP module
  killswitch.go                Kill Switch (auto-block on disconnect)
server/                        Hysteria2 one-click deploy
gui/vibe-pairing-gui/          Wails v3 + Vue3 desktop GUI
configs/example.yaml           Example config
TODO.md                        Project roadmap and task tracking
```

## License

MIT License

### Third-Party Attribution

- **[sing-box](https://github.com/SagerNet/sing-box)** - GPLv3, by SagerNet. This project generates sing-box compatible JSON configs, does not embed sing-box source code.
- **[Hysteria2](https://github.com/apernet/hysteria)** - MIT, by Aperture Internet Laboratory. Used for server-side Docker deployment.
- **[Mihomo (Clash.Meta)](https://github.com/MetaCubeX/mihomo)** - MIT, by MetaCubeX. Used for Clash-compatible config generation.
