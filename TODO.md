# Vibe-Pairing TODO & Strategic Roadmap

## Legend
- `[x]` Done | `[ ]` Not started | `🏠` Needs home machine | `🌐` Needs server | `📢` Public Release Goal

---

## 🎯 Current Phase (v0.6.x): Stabilization
*Focus: Locking down GUI stability, squashing critical bugs, establishing bulletproof CI/CD pipelines.*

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
- [ ] **GUI Connection Mode selector**: Backend supports TUN/proxy toggle, no UI dropdown in Config.vue yet
- [ ] **Proxy DNS privacy**: fake-IP disabled in proxy mode (by design); future: route DNS via SOCKS5 remote resolve to prevent ISP seeing domain queries
- [ ] **Anti-fingerprint browser**: `vibe browser` only sets Chrome launch flags — not deep fingerprint resistance (no canvas/WebGL spoofing)
- [ ] **`vibe fix-tz`**: Modifies system timezone (side effect risk); consider switching to `TZ` env var injection instead
- [ ] Debug Page: Investigate Ping/DNS diagnostic hanging issues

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
