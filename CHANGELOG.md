# Changelog

All notable changes to this project will be documented in this file.
Format follows [Keep a Changelog](https://keepachangelog.com/).

## [0.5.0-dev] - 2026-03-31

### Added
- **`vibe server deploy`**: Go subcommand replacing shell scripts (Docker + native mode)
- **Self-signed cert generation**: Pure Go crypto (no openssl dependency)
- **Toast.vue**: Glassmorphism notification component with slide animations
- **TrafficChart.vue**: SVG sparkline with real-time up/down traffic stats
- **Windows manifest**: `requireAdministrator` for TUN mode
- **Windows ARM64**: Platform detection for server deploy

### Changed
- Version bumped to 0.5.0-dev

### Added
- **GitHub Actions CI**: Matrix testing across Windows, macOS, Linux
- **Validation test suite**: Clash YAML, sing-box JSON, VideLink edge cases
- **Launch pipeline tests**: Config loading, error handling, step callbacks
- **Browser safety tests**: Chrome flags, country profiles, timezone commands
- **`Taskfile.yml`**: Standardized build automation (5 tasks)
- **Chinese README** (`README_ZH.md`)

### Changed
- Renamed proxy node from `vibe-friend-node` to `vibe-private-node`
- Neutralized all "friend" references in source code to professional terminology
- Updated `.gitignore`: added `node_modules/`, `frontend/dist/`, `frontend/bindings/`
- Added `.gitattributes` to fix GitHub language detection (excluded Wails templates)

### Fixed
- macOS CI: Skip OS process binding test (macOS lacks `PR_SET_PDEATHSIG`)
- Removed stale `vide.exe` and `vibe.exe` binaries from repository
- Removed auto-generated Wails bindings from git tracking (Rule 2 compliance)

## [0.2.0] - 2026-03-31

### Added
- **OS process isolation**: Windows Job Object, Linux Pdeathsig (tested)
- **Kill Switch FSM**: disabled → armed → tripped with firewall rules
- **Tunnel FSM**: 5 states (stopped/starting/running/error/reconnecting)
- **Auto-retry**: Exponential backoff, max 5 attempts
- **Wails v3 bindings**: Auto-generated TypeScript from Go structs
- **Dashboard.vue**: Real IPC via `GetConnectionStatus`, `StartTunnel`, `StopTunnel`
- **Security.vue**: Real IPC via `RunSecurityAudit`
- Kill Switch test with mock injection
- OS process binding test (3-tier parent crash simulation)

## [0.1.0] - 2026-03-30

### Added
- **CLI** (`vibe`): 10 commands for tunnel management and security auditing
- **Config generators**: sing-box JSON + Clash/Mihomo YAML
- **VideLink**: AES-GCM encrypted shareable node configurations
- **5-dimension security audit**: IP type, DNS leak, WebRTC, timezone, IPv6
- **MTU detection**: ICMP binary search for optimal tunnel MTU
- **Health check**: TLS handshake probe with 3-state result
- **Anti-fingerprint browser**: Chrome safety flags + country profiles
- **Fake-IP DNS module**
- **Wails v3 GUI scaffold**: 5 Vue pages, dark glassmorphism CSS, i18n (en/zh/ja)
- **Server deploy scripts**: Hysteria2 setup for Linux/macOS/Windows
