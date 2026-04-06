# Vibe-Pairing TODO & Strategic Roadmap

## Legend
- `[x]` Done | `[ ]` Not started | `🏠` Needs home machine | `🌐` Needs server | `📢` Public Release Goal

---

## 🎯 Current Phase (v0.6.x): Stabilization
*Focus: Locking down GUI stability, squashing critical bugs, establishing bulletproof CI/CD pipelines.*

### Recent Fixes (v0.6.6)
- [x] **Dynamic Versioning**: `ldflags` integration to automatically fetch versions from GitHub tags.
- [x] **Privacy Scrub**: Rewrote git history to purge accidentally pushed passwords and implemented rigorous `.gitignore`.
- [x] **GUI Polish**: Stripped ANSI color codes out of real-time logs and fixed false-negative Dashboard offline bugs.

### Pending High-Priority
- [ ] 🌐 Go onto the `119.*.*.*` server and verify the actual Hysteria2 generated password in `~/.vibe-pairing/server/config.yaml`.
- [ ] 🏠 Verify E2E connection after fixing the password mismatch.
- [ ] 🏠 i18n: Complete Vue template dictionary abstraction (6 pages).
- [ ] 🏠 GUI: Server deploy management panel natively in Wails.
- [ ] 🏠 Debug Page: Investigate Ping/DNS diagnostic hanging issues.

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
