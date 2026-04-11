# Vibe-Pairing: Technical Roadmap & Future Architecture

> Prepared for external review. Current version: v0.7.2 (2026-04-11)

---

## Current Architecture

```mermaid
graph LR
    subgraph Client["Client Machine"]
        App["App / Browser / Claude Code"]
        TUN["TUN Interface"]
        SB["sing-box (External Binary, GPLv3)"]
        KS["Kill Switch FSM"]
        Audit["5-Dim Security Audit"]
    end

    subgraph L1["L1: Transparent Gateway"]
        GW["Clash Verge / Direct"]
    end

    subgraph L2["L2: Private Node"]
        HY2["Hysteria2 (QUIC/UDP)"]
        RES["Residential IP Exit"]
    end

    App --> TUN --> SB
    SB -->|"detour (UDP)"| HY2
    HY2 -->|"via L1"| GW
    GW --> RES --> Internet
    KS -.->|"monitor"| SB
    Audit -.->|"verify"| Internet
```

**Core Stack**: Go 1.26.1 | Wails v3 | Vue 3 | sing-box (subprocess) | Clash/Mihomo (optional)  
**License**: MIT (codebase) + GPLv3 (sing-box, external binary only)  
**New in v0.7.2**: Clash Verge auto-integration — `vibe clash inject` adds chain proxy support without running separate sing-box

---

## v1.x: Near-Term Technical Evolution

### 1. MCP Server (Model Context Protocol)

**Priority: Highest** — Strategic differentiator for AI-native infrastructure.

| Aspect | Detail |
|---|---|
| **What** | Expose Vibe-Pairing as an MCP Provider that AI agents can call directly |
| **Why** | Enables self-healing: agent detects unsafe network → auto-launches tunnel → verifies → resumes work |
| **How** | Wrap existing `vibe api` JSON-RPC as MCP tools: `check_security`, `start_tunnel`, `verify_audit` |
| **Effort** | ~2 days (JSON-RPC already exists, just protocol wrapping) |
| **Risk** | Low — MCP spec is stable, no core changes needed |

```
Current:  Human → manual `vibe launch` → Claude Code
Future:   Claude Code → MCP call → vibe launch → self-verify → start work
```

### 2. eBPF Process-Level Routing (Linux)

| Aspect | Detail |
|---|---|
| **What** | Route traffic per-process instead of global TUN hijack |
| **Why** | Only tunnel Claude Code traffic, leave browser/Slack on direct. Reduces latency for non-sensitive apps |
| **How** | eBPF `cgroup/connect4` + `cgroup/sendmsg4` hooks |
| **Effort** | ~1 week (requires eBPF toolchain + privileged container) |
| **Risk** | Medium — kernel version dependency (Linux 5.7+), not portable |

### 3. Multi-Node Failover

| Aspect | Detail |
|---|---|
| **What** | Heartbeat monitoring + automatic failover to backup nodes |
| **Why** | Single-node failure shouldn't kill a 1-hour Claude session |
| **How** | Health check goroutine → RTT ranking → hot-swap tunnel config |
| **Effort** | ~3 days |
| **Risk** | Low — health check infra already exists (`probe/health.go`) |

### 4. Traffic Fingerprint Hardening

| Aspect | Detail |
|---|---|
| **What** | Make tunnel traffic indistinguishable from normal HTTPS |
| **Why** | DPI (Deep Packet Inspection) at corporate gateways may flag QUIC patterns |
| **How** | Hysteria2 masquerade (already configured), add random padding + TLS mimicry |
| **Effort** | ~2 days |
| **Risk** | Low — Hysteria2 has built-in support, just needs config tuning |

---

## v2.x: Strategic Technical Directions

### 5. WireGuard Kernel-Mode Replacement

| Aspect | Detail |
|---|---|
| **What** | Replace sing-box userspace TUN with WireGuard kernel module |
| **Why** | 3-5x throughput improvement, lower CPU usage |
| **Trade-off** | Loses sing-box routing flexibility (detour chains, rule-based routing) |
| **License** | WireGuard is GPLv2 — same encapsulation strategy needed |
| **Effort** | ~2 weeks |
| **Risk** | High — significant architecture change |

### 6. QUIC 0-RTT Reconnection

| Aspect | Detail |
|---|---|
| **What** | Tunnel reconnect without full handshake |
| **Why** | Network switch (WiFi → cellular) causes 1-2s disconnect. 0-RTT makes it near-instant |
| **How** | QUIC session resumption + connection migration |
| **Effort** | Depends on upstream Hysteria2 support |
| **Risk** | Medium — security implications of 0-RTT replay attacks need analysis |

### 7. DNS-over-QUIC (DoQ)

| Aspect | Detail |
|---|---|
| **What** | Replace Fake-IP DNS with encrypted DoQ to remote node |
| **Why** | Fake-IP breaks some apps that cache DNS. DoQ is transparent and encrypted |
| **How** | RFC 9250 implementation, integrate with sing-box DNS module |
| **Effort** | ~1 week |
| **Risk** | Low — well-standardized protocol |

### 8. Pure Rust/Go Core (License Clean)

| Aspect | Detail |
|---|---|
| **What** | Remove sing-box dependency entirely, build TUN + routing in pure Go or Rust |
| **Why** | Eliminates GPLv3 encapsulation risk, full MIT codebase |
| **How** | `gvisor/netstack` for userspace TCP/IP + custom QUIC transport |
| **Effort** | ~2 months |
| **Risk** | Very high — essentially building a proxy core from scratch |

### 9. P2P Relay (Serverless Mode)

| Aspect | Detail |
|---|---|
| **What** | Two clients connect directly via STUN/TURN, no central server |
| **Why** | Zero infrastructure cost, pure peer-to-peer |
| **How** | WebRTC data channels or custom QUIC P2P with hole punching |
| **Effort** | ~3 weeks |
| **Risk** | High — NAT traversal is unreliable, needs TURN fallback |

---

## Priority Matrix

```mermaid
quadrantChart
    title Technical Investment vs Impact
    x-axis Low Effort --> High Effort
    y-axis Low Impact --> High Impact
    quadrant-1 Do First
    quadrant-2 Plan Carefully
    quadrant-3 Consider Later
    quadrant-4 Avoid

    MCP Server: [0.25, 0.9]
    Multi-Node Failover: [0.35, 0.7]
    Traffic Hardening: [0.3, 0.5]
    eBPF Routing: [0.55, 0.65]
    QUIC 0-RTT: [0.5, 0.55]
    DNS-over-QUIC: [0.45, 0.4]
    WireGuard Core: [0.7, 0.6]
    Pure Rust Core: [0.9, 0.75]
    P2P Relay: [0.75, 0.45]
```

## Recommendation

**Immediate (v1.0 → v1.1):** MCP Server → Multi-Node Failover  
**Short-term (v1.2):** eBPF process routing + Traffic hardening  
**Long-term (v2.0):** Evaluate WireGuard vs Pure Go core based on user scale

The MCP integration is the single highest-leverage investment: low effort, high strategic value, and positions Vibe-Pairing as the first AI-native secure tunnel solution.

---

## Appendix: Expert Review

> The following analysis was provided by an external technology consultant (2026-03-31).

### 1. MCP Server — "AI-Native" Core Differentiator

The highest-priority item in this roadmap, and the one that **fundamentally separates Vibe-Pairing from traditional proxy tools**. By wrapping the existing JSON-RPC as MCP tools, the workflow transforms from "human manually starts proxy → runs AI tool" to "AI detects network restriction → auto-launches tunnel → self-verifies → resumes work." This is **network self-healing** — a paradigm shift with extremely high leverage (≈2 days effort).

### 2. eBPF Process-Level Routing — Precision Over Brute Force

Global TUN hijacking has side effects. eBPF's `cgroup/connect4` hooks offer surgical precision: only Claude Code traffic enters the encrypted tunnel, while browser/Slack/etc stay on direct connection. **Best suited for Linux workstations or containerized environments** due to kernel 5.7+ requirement — not portable, but extremely effective where applicable.

### 3. Multi-Node + 0-RTT — Long Session Resilience

AI agent sessions run for hours. Single-point failure during a critical 1-hour Claude Code session is unacceptable. Heartbeat monitoring + RTT ranking + hot-swap provides the resilience layer. QUIC 0-RTT reduces network-switch reconnection from 1-2 seconds to near-instant — critical for mobile developers switching between WiFi and cellular.

### 4. Pure Core Rewrite — License Compliance for Enterprise

The current GPLv3 encapsulation strategy (external binary, no import) is legally sound for open-source use. However, **enterprise commercialization requires a cleaner path**. Rewriting the core with `gvisor/netstack` (Go) or Rust eliminates the viral license risk entirely, achieving full MIT codebase — essential for long-term IP protection and custom optimization.

### 5. P2P Relay — Zero Trust Networking Potential

Beyond the "zero infrastructure cost" angle, P2P opens a significant adjacent market: **enterprise-internal secure direct connections** between developer machines. This positions Vibe-Pairing not just as a proxy tool, but as a lightweight **Zero Trust Network** fabric. High imagination space for enterprise use cases like secure code transfer and cross-office collaboration.

