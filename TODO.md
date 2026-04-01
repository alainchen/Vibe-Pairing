# Vibe-Pairing TODO

## Legend
- `[x]` Done | `[ ]` Not started | `🏠` Needs home machine | `🌐` Needs server

---

## v0.5.0-dev: Current Sprint

### Phase A: Code-Only ✅
- [x] `vibe server deploy` Go subcommand (Docker + native)
- [x] Toast notification component (glassmorphism + slide animation)
- [x] TrafficChart component (SVG sparkline + Events)
- [x] Windows manifest (requireAdministrator for TUN)
- [x] Debug/Diagnostics page (6-step suite + TCP Ping + DNS Lookup + HTTP test)
- [x] GUI: Clash merge 模式支持（Config 页面选 singbox/clash/merge）
- [x] GUI: Network Environment 检测 + Open Firewall 按钮
- [ ] GUI: Server 端简化部署面板

### Server-Side (朋友家 PC)

- [x] 自动开 Windows 防火墙 UDP 端口 (`netsh advfirewall`) + Linux (firewalld/iptables)
- [x] 自动检测公网 IP / NAT 类型 / CGNAT
- [x] STUN 自检 — 验证端口转发是否正确（RFC 5389 纯 Go 实现）
- [x] 路由器端口映射 (UPnP via miniupnpc)
- [x] `vibe server check` 子命令 (7 步诊断)
- [ ] DDNS 配置引导
- [ ] 开机自启 (计划任务 / 服务)
- [ ] 一键安装包 (vibe-server-setup.exe) ← v1.0 目标

详见 [docs/SERVER_DEPLOY_HOME.md](docs/SERVER_DEPLOY_HOME.md)

### Phase B: 🏠 Build & Package

- [ ] 🏠 `wails3 dev` — verify 6 pages work (Dashboard, Security, Config, Logs, Debug, Settings)
- [ ] 🏠 `wails3 build` — production .exe / .app
- [ ] 🏠 NSIS installer (Windows) / DMG (macOS)

### Phase C: 🌐 E2E Launch Verification

> **Each level PASS before proceeding. Any FAIL = stop and fix.**

- [ ] **T-4**: `vibe run` → verify TUN interface + residential IP exit
- [ ] **T-3**: `vibe check` → 5/5 dimensions green
- [ ] **T-2**: `curl` through tunnel → API reachability
- [ ] **T-1**: Browser leak test → zero WebRTC/DNS leaks
- [ ] **T-0**: Claude Code short session (5 min)
- [ ] **T+1**: Claude Code long session (1 hour) ← **SHIP GATE**

---

## Completed (v0.1.0 → v0.4.0)
- [x] CLI core (11 commands)
- [x] Config generators (sing-box + Clash) + validation tests
- [x] VideLink AES-GCM + edge case tests
- [x] 5-dim security audit + Kill Switch FSM
- [x] OS process isolation (Win Job Object + Linux Pdeathsig)
- [x] Tunnel FSM (5 states + auto-retry)
- [x] Wails v3 GUI (6 pages, KeepAlive state persistence, all real IPC)
- [x] GitHub Actions CI (Win/Mac/Linux)
- [x] 49+ tests across 7 packages, go vet clean
- [x] README mermaid diagram, CHANGELOG, Getting Started

---

## Post v1.0
- [ ] Multi-node failover
- [ ] eBPF process-level routing (Linux)
- [ ] MCP integration (headless mode)
- [ ] Light theme
- [ ] MSIX / Homebrew / Scoop packaging

---

## Release & Package

```bash
git tag -a v0.5.0 -m "v0.5.0"
git push origin v0.5.0
# → .github/workflows/release.yml auto-builds 5 binaries
```

See `docs/RELEASE_GUIDE.md` for manual + automated options.

**Codebase**: Go 69.5% | Vue 14.4% | CSS 5.5% | Shell 4.1% | TS 4.1% | PS 2.2%
