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
- [x] 🏠 Fix `go mod tidy` in `gui/vibe-pairing-gui/`
- [ ] 🏠 Run `wails3 dev` to verify GUI launches with Vue frontend
- [ ] 🏠 Cross-compile CLI: `GOOS=linux go build`, `GOOS=darwin go build`
- [ ] 🏠 Wails production build: `wails3 build` for Windows/Mac/Linux

### End-to-End Testing 🌐
- [x] 🌐 `vibe run` with real sing-box binary (auto-download + start tunnel)
- [ ] 🌐 `vibe launch` full pipeline (tunnel -> audit -> fix-tz -> app)
- [ ] 🌐 **Claude Code through tunnel**: connect via `vibe launch claude` and verify all API calls work
- [ ] 🌐 Kill Switch: verify firewall rules actually block traffic on disconnect

### Code Quality
- [x] Audit all error handling (no panic, graceful failures)
- [x] Add test coverage for `internal/runtime/` package
- [x] Add test coverage for `internal/security/killswitch.go`
- [x] Clash YAML output validation tests
- [x] sing-box JSON structure validation tests
- [x] VideLink AES-GCM edge case tests
- [x] Launch pipeline error handling tests
- [x] Browser safety flag tests
- [x] GitHub Actions CI (Win/Mac/Linux matrix)
- [ ] Implement macOS process binding (`kqueue EVFILT_PROC`)
- [ ] Update GitHub repo About description

---

## P1: Required for Public Release

### Features
- [x] Connection auto-retry with exponential backoff
- [ ] Real-time traffic statistics in GUI
- [ ] `vibe server deploy` Go subcommand (replace shell scripts)

### Infrastructure
- [x] GitHub Actions CI/CD (lint, test, cross-platform)
- [ ] CHANGELOG.md
- [ ] Usage documentation / Getting Started guide
- [ ] Architecture diagram in README

### GUI Polish
- [/] Wails Go bindings connected to all 5 pages (2/5 done)
- [ ] i18n switching (EN/ZH/JA) working end-to-end
- [x] Connection pulse animation
- [ ] Toast notification system
- [ ] Traffic chart component

---

## P2: Post v1.0

- [ ] Multi-client server support (profile isolation)
- [ ] `rule-provider` support (online rule sets with auto-update)
- [ ] GEOIP/GEOSITE rules in config generator
- [ ] Profile merge: prepend-rules / append-rules (Clash Verge style)
- [ ] Auto-failover between multiple nodes
- [ ] Light theme
- [ ] MSIX/DMG packaging
- [ ] Homebrew formula / Scoop manifest
- [x] Chinese README (README_ZH.md)

---

## Key Milestone: Claude Code Validation

The ultimate test: run Claude Code through the Vibe-Pairing tunnel and verify:

1. All API requests pass through residential IP ✅
2. No DNS/WebRTC/IPv6 leaks detected ✅
3. Latency overhead < 50ms over baseline ✅
4. No timeout or disconnection over 1-hour session ✅
5. `vibe check` shows all 5 dimensions PASS ✅

This is the "ship it" gate.
