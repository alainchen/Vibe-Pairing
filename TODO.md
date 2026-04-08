# Vibe-Pairing TODO & Strategic Roadmap

## Legend
- `[x]` Done | `[ ]` Not started | `🏠` Needs home machine | `🌐` Needs server | `📢` Public Release Goal

---

## 🎯 Current Phase (v0.6.x): Stabilization
*Focus: Locking down GUI stability, squashing critical bugs, establishing bulletproof CI/CD pipelines.*

### Completed in v0.6.9
- [x] **Dashboard status sync**: Optimistic `connected = true` on StartTunnel success; no longer waits for slow `DetectOutbound()` probe
- [x] **TUN direct-first routing**: `DefaultAction` changed from `"proxy"` to `"direct"` — TUN mode no longer routes 100% of traffic through tunnel (was killing Antigravity/Claude Code on failure)
- [x] **`DefaultAIProxyDomains` preset**: Built-in AI service domain list (Anthropic, OpenAI, Google AI, HuggingFace, Mistral, Groq, Perplexity) auto-populated in new configs
- [x] **GUI Proxy Domains editor**: Config page textarea for editing which domains go through tunnel, with Reset-to-defaults button and persistent save
- [x] **TUN mode warning banner**: Red warning banner in Config page when TUN selected, naming affected tools
- [x] **Domain connectivity test** (Clash Verge-style): Concurrent latency test panel for 10 common domains with color-coded bars
- [x] **`example.yaml` overhaul**: Replaced placeholder domains (Telegram/Discord) with real AI service domains, `default_action: direct`
- [x] **GUI Connection Mode selector**: TUN/Proxy toggle buttons added to Config.vue (this was previously listed as pending)
- [x] **4 new tests**: `TestDefaultUserConfig_DirectFirst`, `TestGenerateJSON_TUN_DirectFirst`, `TestDefaultAIProxyDomains`, `TestGenerateJSON_TUN_ProxyDomainsRule`
- [x] **`vibe probe ai`** command: CLI tests AI service reachability (Claude, ChatGPT, Gemini, Cursor, Copilot) — direct or via tunnel (`--via-tunnel`, `--both` for side-by-side comparison)
- [x] **Connectivity test panel** (GUI): Split AI Services / General sections with Direct ↔ Via Tunnel toggle; all strings i18n'd (en/zh/ja)
- [x] **Clash-correct routing mode labels**: GUI labels `default_action: direct` as "Rule mode" (not "Direct"), `default_action: proxy` as "Global mode" — matching Clash/Mihomo user expectations

### Completed in v0.6.8
- [x] **Config.vue TS2345**: Fixed missing `mode` field in `NodeConfig` literal objects (broke all GUI CI builds)
- [x] **Fake-IP in proxy mode**: Disabled fake-IP DNS when mode=proxy (prevented Hysteria2 timeout)
- [x] **Server deploy docs**: Wrote professional EN + ZH server deployment guides (Windows / Linux / home NAT)
- [x] **README Quick Start**: Corrected CLI commands, removed non-existent `--mode docker` flags
- [x] **TUN vs Proxy security boundary**: Documented in both READMEs

### Completed in v0.6.7
- [x] **GUI proxy mode default**: `StartTunnel` now defaults to proxy mode (no more network-wide disconnect on auth failure)
- [x] **Activity log ANSI stripping**: Fixed garbled text in Dashboard Recent Activity feed
- [x] **i18n**: Added `connected_proxy` / `connected_tun` status keys (en/zh/ja)

### Pending High-Priority
- [ ] 🌐 Verify Hysteria2 password on server (`~/.vibe-pairing/server/config.yaml`) — ask friend to check
- [ ] 🏠 E2E connection test from home network (company network blocks UDP 443)
- [ ] **Kill Switch**: Completely unimplemented — returns `disabled` state. Needs real `netsh`/`iptables`/`pf` integration
- [ ] **Proxy DNS privacy**: fake-IP disabled in proxy mode (by design); future: route DNS via SOCKS5 remote resolve to prevent ISP seeing domain queries
- [ ] **Anti-fingerprint browser**: `vibe browser` only sets Chrome launch flags — not deep fingerprint resistance (no canvas/WebGL spoofing)
- [ ] **`vibe fix-tz`**: Modifies system timezone (side effect risk); consider switching to `TZ` env var injection instead
- [ ] Debug Page: Investigate Ping/DNS diagnostic hanging issues
- [ ] **TUN safe-restart**: If sing-box crashes in TUN mode, auto-restore routing table before `strict_route` leaves machine with no internet

---

## 🏗 Next Phase (v0.7.0): Server & Autonomy
*Focus: Enhancing server-side deployment robustness and creating advanced networking failsafes.*

### Server-Side Hardening
- [ ] DDNS configuration synchronization UI.
- [ ] Boot auto-start setup via Go (Windows Task Scheduler / Linux systemd).
- [ ] Multi-node failover handling logic.

### Routing & Claude Code
- [ ] sing-box `process_name` direct routing via eBPF or Windows hooks.
- [ ] Setup Claude Code specific bypass env (`DISABLE_TELEMETRY=1`).
- [ ] OAuth domain routing verification (ensure platform.claude.com runs smoothly through L2).

### 🤖 AI-Native Features (Vibe Coding Focus)
- [ ] **`vibe probe ai --watch`**: Continuous polling mode — auto-alerts if an AI service drops through the tunnel
- [ ] **GUI Dashboard AI status**: Show live ✅/❌ status for Claude/Cursor/ChatGPT next to tunnel status card
- [ ] **Per-AI-service routing notes** in GUI: explain why each domain needs tunneling (geo-block, rate-limit, etc.)
- [ ] **Claude Code integration guide**: Docs explaining `HTTPS_PROXY` + `claudeai` auth flow for corporate users
- [ ] **AI provider domain auto-update**: Check for new Anthropic/OpenAI subdomains and prompt user to add to proxy list

---

## 📢 Public Release preparation (v0.8.0 - v0.9.0)
*Focus: Documentation, installer automation, and removing all tech-debt before opening to widespread public eyes.*

### Phase 1 (v0.8.0): Public Beta & Polish
- [ ] **Technical Roadmap**: Update logic diagrams and clean up any dirty code traces.
- [ ] **Docs Overhaul**: Draft full user-facing English and Chinese guides assuming zero networking background.
- [ ] NSIS installer (Windows) / macOS DMG generation automated in Wails GitHub Action matrix.

### Phase 2 (v0.9.0): Public Release Candidate
- [ ] Homebrew / Scoop packaging scripts.
- [ ] Security Code Audit: Verify pure Go cryptographic integrity for self-signed certificates.
- [ ] Clean up `Taskfile.yml` build verbosity for external contributors.
- [ ] Setup GitHub issues template and contributing guide.

---

## ✅ Completed Milestones

- CLI core operations (12 commands).
- Wails v3 GUI built (6 pages, dark glassmorphism, KeepAlive IPC).
- **Security**: 5-dim security audit + OS process isolation + Kill Switch FSM.
- **Protocols**: VideLink AES-GCM + sing-box JSON Hysteria2 implementation.
- GitHub Actions CI matrix builds for Windows, macOS, and Linux CLI + GUI binaries.
