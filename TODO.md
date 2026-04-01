# Vibe-Pairing TODO

## Legend
- `[x]` Done | `[ ]` Not started | `🏠` Needs home machine | `🌐` Needs server

---

## v0.6.0: Current Release (2026-04-01)

### Phase A: Code-Only ✅
- [x] `vibe server deploy` Go subcommand (Docker + native)
- [x] Toast notification component (glassmorphism + slide animation)
- [x] TrafficChart component (SVG sparkline + Events)
- [x] Windows manifest (requireAdministrator for TUN)
- [x] Debug/Diagnostics page (6-step suite + TCP Ping + DNS Lookup + HTTP test)
- [x] GUI: Clash Merge mode (Config page: singbox/clash/merge selector)
- [x] GUI: Network Environment check + Open Firewall button
- [x] Auto firewall: Windows `netsh` + Linux `firewalld`/`iptables`
- [x] NAT detection: public IP / NAT type / CGNAT check
- [x] STUN self-test: RFC 5389 pure Go, verify port forwarding
- [x] UPnP port mapping via miniupnpc
- [x] `vibe server check` subcommand (7-step diagnostics)
- [x] DNS anti-leak: Cloudflare DoH default + DoT backup + tunnel routing (7 TDD tests)
- [x] Fix `app.go` struct field mismatches (`hr.Online`, `hr.Version`, `status.TunnelPID`)
- [x] CI nightly artifacts: CLI binaries on every push to main (7-day retention)
- [x] i18n: Vue i18n (en/zh/ja)
- [x] sysutil: `HideCmdWindow` for Windows
- [ ] GUI: Server deploy management panel

### 🐛 GUI Bugs (Found 2026-04-01)

- [ ] 🏠 i18n: Vue 模板全部硬编码英文，`$t()` 没用上（6 个页面需要替换）
- [ ] 🏠 Debug 页: Ping/DNS 诊断行为异常，需确认前端调用的 Go 方法是否正确
- [ ] 🏠 Config 页: Health Check `context deadline exceeded` 需更友好错误提示
- [x] deploy-windows.ps1: 密码生成 `Substring` 越界（已修复）

### Phase B: 🏠 Build & Package

- [ ] 🏠 `wails3 dev` — verify 6 pages work (Dashboard, Security, Config, Logs, Debug, Settings)
- [ ] 🏠 `wails3 build` — production .exe / .app
- [ ] 🏠 Verify v0.6.1 GitHub Release artifacts (check Actions result)
- [ ] 🏠 NSIS installer (Windows) / DMG (macOS)

### Phase C: 🌐 E2E Launch Verification

> **Each level PASS before proceeding. Any FAIL = stop and fix.**

- [ ] **T-4**: `vibe run` → verify TUN interface + residential IP exit
- [ ] **T-3**: `vibe check` → 5/5 dimensions green (especially DNS leak)
- [ ] **T-2**: `curl` through tunnel → API reachability
- [ ] **T-1**: Browser leak test → zero WebRTC/DNS leaks
- [ ] **T-0**: Claude Code short session (5 min)
- [ ] **T+1**: Claude Code long session (1 hour) ← **SHIP GATE**

---

## v0.7.0: Planned

### Server-Side Hardening
- [ ] DDNS configuration guide
- [ ] Boot auto-start (Windows Task Scheduler / Linux systemd)
- [ ] Multi-node failover

### Client-Side
- [ ] sing-box `process_name` routing in config generator (for work env without Clash)
- [ ] Claude Code env var auto-setup (`DISABLE_TELEMETRY=1`, `DISABLE_NONESSENTIAL_TRAFFIC=1`)
- [ ] OAuth routing verification (ensure platform.claude.com goes through L2)

---

## v1.0.0: Release Goal
- [ ] NSIS / DMG installer
- [ ] Homebrew / Scoop packaging
- [ ] Non-technical user can follow docs to deploy independently
- [ ] One-click install script (`vibe-server-setup.exe`)

---

## Completed (v0.1.0 → v0.5.x)
- [x] CLI core (12 commands)
- [x] Config generators (sing-box + Clash + Merge) + validation tests
- [x] VideLink AES-GCM + edge case tests
- [x] 5-dim security audit + Kill Switch FSM
- [x] OS process isolation (Win Job Object + Linux Pdeathsig)
- [x] Tunnel FSM (5 states + auto-retry)
- [x] Wails v3 GUI (6 pages, KeepAlive state persistence, all real IPC)
- [x] GitHub Actions CI (Win/Mac/Linux) + Release workflow
- [x] 56+ tests across 7 packages, go vet clean
- [x] README mermaid diagram, CHANGELOG, Getting Started

---

## Release & Package

```bash
# Nightly (every push to main):
git push origin main
# → CI uploads CLI artifacts (3 platforms, 7-day retention)

# Formal release:
git tag -a v0.7.0 -m "v0.7.0: description"
git push origin v0.7.0
# → release.yml auto-builds CLI (5 platforms) + GUI (3 platforms) + creates GitHub Release
```

See `docs/RELEASE_GUIDE.md` for manual + automated options.

**Codebase**: Go 69.5% | Vue 14.4% | CSS 5.5% | Shell 4.1% | TS 4.1% | PS 2.2%
