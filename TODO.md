# Vibe-Pairing TODO

## Legend
- `[ ]` Not started
- `[/]` In progress
- `[x]` Done
- `🏠` = Task suitable for high-performance machine at home
- `🌐` = Requires network/remote server access

---

## P0: Must Complete Before v1.0

### Build & Compile 🏠
- [x] 🏠 Fix `go mod tidy` in `gui/vibe-pairing-gui/` (may need proxy: `GOPROXY=https://goproxy.cn,direct`)
- [ ] 🏠 Run `wails3 dev` to verify GUI launches with Vue frontend
- [ ] 🏠 Cross-compile CLI: `GOOS=linux go build`, `GOOS=darwin go build`
- [ ] 🏠 Wails production build: `wails3 build` for Windows/Mac/Linux

### End-to-End Testing 🌐
- [x] 🌐 `vibe run` with real sing-box binary (auto-download + start tunnel)
- [ ] 🌐 `vibe launch` full pipeline (tunnel -> audit -> fix-tz -> app)
- [ ] 🌐 **Claude Code through tunnel**: connect via `vibe launch claude` and verify all API calls work
- [ ] 🌐 **Claude CLI through tunnel**: same test with `claude` CLI tool
- [ ] 🌐 Server deploy: test `deploy-multi.sh` on fresh Linux VPS
- [ ] 🌐 Server deploy: test `deploy-windows.ps1` on fresh Windows machine
- [ ] 🌐 Kill Switch: verify firewall rules actually block traffic on disconnect

### Code Quality
- [x] Audit all error handling (no panic, graceful failures)
- [x] Add test coverage for `internal/runtime/` package
- [x] Add test coverage for `internal/security/killswitch.go`
- [ ] Validate Clash YAML output against Mihomo parser
- [ ] Security review: VideLink AES-GCM encryption
- [ ] Update GitHub repo About: "Secure nested proxy tunneling solution with built-in security audit"

---

## P1: Required for Public Release

### Features
- [ ] `rule-provider` support (online rule sets with auto-update)
- [ ] GEOIP/GEOSITE rules in config generator
- [ ] Profile merge: prepend-rules / append-rules (Clash Verge style)
- [ ] `vibe server deploy` Go subcommand (replace shell scripts)
- [x] Connection auto-retry with exponential backoff
- [ ] Real-time traffic statistics in GUI

### Infrastructure
- [ ] GitHub Actions CI/CD (lint, test, cross-platform build, release)
- [ ] CHANGELOG.md
- [ ] Usage documentation / Getting Started guide
- [ ] Architecture diagram in README
- [ ] NSIS installer for Windows

### GUI Polish
- [ ] Wails Go bindings connected to all 5 pages
- [ ] i18n switching (EN/ZH/JA) working end-to-end
- [x] Connection pulse animation
- [ ] Toast notification system
- [ ] Traffic chart component

---

## P2: Post v1.0

- [ ] Multi-client server support (profile isolation)
- [ ] Residential proxy pool rotation
- [ ] Auto-failover between multiple nodes
- [ ] Light theme
- [ ] Rule hit statistics
- [ ] MSIX/DMG packaging
- [ ] Homebrew formula / Scoop manifest
- [ ] Chinese README (README_ZH.md)

---

## Key Milestone: Claude Code Validation

The ultimate test: run Claude Code through the Vibe-Pairing tunnel and verify:

1. All API requests pass through residential IP ✅
2. No DNS/WebRTC/IPv6 leaks detected ✅
3. Latency overhead < 50ms over baseline ✅
4. No timeout or disconnection over 1-hour session ✅
5. `vibe check` shows all 5 dimensions PASS ✅

This is the "ship it" gate.
