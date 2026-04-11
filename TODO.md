# Vibe-Pairing TODO & Strategic Roadmap

## Legend
- `[x]` Done | `[ ]` Not started | `[/]` In progress | `🏠` Needs home machine | `🌐` Needs server | `📢` Public Release Goal

---

## 🎯 Current Phase (v0.7.x): Clash Integration & Chain Proxy
*Focus: Seamless Clash Verge integration, chain proxy for ISP UDP bypass, real-world deployment.*

### Completed in v0.7.2
- [x] **Clash Verge auto-integration**: `vibe clash inject/remove/status` — auto-detect Clash Verge, inject VP proxy/group/rules into per-subscription enhancement files
- [x] **Clash Verge detection**: Parse `profiles.yaml`, locate active subscription and enhancement file UIDs
- [x] **Standalone Clash config**: `vibe clash generate` — create minimal Clash/Mihomo config for company environments without Clash Verge
- [x] **Chain proxy (dialer-proxy)**: Route Hy2 QUIC/UDP through existing Clash proxy group to bypass ISP-level UDP filtering
- [x] **Per-subscription enhancement files**: Correct injection point — not `Merge.yaml` but UID-based proxies/groups/rules YAML files
- [x] **Inject/Remove lifecycle**: Backup → inject → restore pattern with `.bak` files
- [x] **VP marker system**: `# Managed by Vibe-Pairing` marker to detect injection state
- [x] **Privacy cleanup**: Removed real server IPs from all tracked files
- [x] **10 new tests**: Enhancement generation, profiles parsing, inject/remove, standalone config
- [x] **handoff.md rewrite**: Updated architecture, commands, and environment notes

### Completed in v0.7.1
- [x] **ProxyGroup system**: 3-tier hierarchy (Claude Only ⊂ AI Services ⊂ Global Services) with containment
- [x] **Clash output simplified**: Single flat `vibe-pairing` group for chain proxy compatibility
- [x] **Dashboard redesign**: Clash-Verge-inspired 2-column grid, IP info card, quick probe, traffic chart
- [x] **IP Info card**: Country flag + IP/ISP/ASN/Location/Timezone/Coords from ipinfo.io
- [x] **OutboundInfo extended**: Added ASN, Region, Timezone, Loc fields to probe module
- [x] **Claude Desktop coverage**: Added `Claude.exe` process name to routing rules
- [x] **Cursor IDE coverage**: Added `Cursor.exe`/`cursor` process names
- [x] **Localhost exclusion**: Private IP direct rule before process rules
- [x] **README v0.7.x**: Updated both EN/ZH, added Clash Verge chain proxy guide

### Completed in v0.6.9
- [x] **TUN direct-first routing**: `DefaultAction: "direct"` — only listed domains/processes tunneled
- [x] **`DefaultAIProxyDomains` preset**: Built-in AI service domain list
- [x] **GUI Proxy Domains editor**: Config page textarea with reset-to-defaults
- [x] **`vibe probe ai`**: CLI tests AI service reachability (direct vs tunnel)

### Pending (v0.7.x follow-up)
- [ ] `wails3 generate bindings` — sync TypeScript with new Clash integration API
- [ ] GUI Clash integration page — frontend wiring for inject/remove/status
- [ ] Update `configs/example.yaml` with `dialer_proxy` and `bind_interface` examples
- [ ] Tag v0.7.2 and push

### Pending High-Priority
- [ ] **Kill Switch**: Unimplemented — needs real `netsh`/`iptables`/`pf` firewall rules
- [ ] **TUN safe-restart**: Auto-restore routing table if sing-box crashes with `strict_route`
- [ ] **Active health polling**: Periodic heartbeat during Running state

---

## 🏗 Next Phase (v0.8.0): Public Beta Polish
*Focus: Documentation, installer automation, Clash integration UI.*

### Documentation & Packaging
- [ ] **Docs Overhaul**: Full user-facing guides assuming zero networking background
- [ ] NSIS installer (Windows) / macOS DMG generation in Wails GitHub Action
- [ ] **Claude Code integration guide**: `HTTPS_PROXY` + auth flow for corporate users

### Advanced Features
- [ ] **`vibe probe ai --watch`**: Continuous polling with auto-alerts
- [ ] **Per-AI-service routing notes** in GUI: explain why each domain needs tunneling
- [ ] Multi-node failover handling
- [ ] Boot auto-start (Windows Task Scheduler / Linux systemd)
- [ ] **Clash Verge reload trigger**: Programmatic reload after inject/remove

---

## 📢 Public Release (v0.9.0)
- [ ] Homebrew / Scoop packaging
- [ ] Security audit: Go crypto integrity for self-signed certificates
- [ ] Clean up Taskfile.yml for external contributors
- [ ] GitHub issues template and contributing guide

---

## ✅ Completed Milestones (Cumulative)

- CLI core (14 commands including `vibe clash {inject|remove|status|generate}`)
- Wails v3 GUI (6 pages, dark glassmorphism, KeepAlive IPC)
- Clash Verge auto-integration (detect → inject → backup → restore)
- Chain proxy via `dialer-proxy` (Hy2 UDP through existing proxy)
- Standalone Clash config generation for company environments
- ProxyGroup system with 3-tier containment hierarchy
- IP info detection (ASN, timezone, coordinates via ipinfo.io)
- Dashboard redesign (Clash-Verge-inspired information density)
- Auto-reconnect tunnel with exponential backoff (5 retries)
- OS process isolation (Windows Job Object, Linux pdeathsig)
- 5-dimension security audit + VideLink AES-GCM
- GitHub Actions CI matrix (Windows/macOS/Linux)
- 70+ passing tests (config generator, ProxyGroups, Clash integration, VideLink)
