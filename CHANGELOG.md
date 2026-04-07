# Changelog

All notable changes to this project will be documented in this file.
Format follows [Keep a Changelog](https://keepachangelog.com/).

## [Unreleased]

### TODO
- Kill Switch: currently unimplemented (returns `disabled` state) — needs `netsh`/`iptables`/`pf` integration
- GUI Connection Mode selector: backend supports TUN/proxy toggle but no UI dropdown yet
- Proxy mode DNS privacy: fake-IP disabled in proxy mode (by design); future work to route DNS via SOCKS5 remote resolve
- `vibe fix-tz`: modifies system timezone (side effect); consider switching to `TZ` env var injection
- Anti-fingerprint browser: currently only sets Chrome flags, not a deep fingerprint-resistant browser

---

## [0.6.8] - 2026-04-07

### Fixed
- **Config.vue TS2345**: `NodeConfig` objects in `SaveConfig`, `GenerateConfig`, and `ExportVideLink` calls were missing the required `mode` field, causing TypeScript compilation error that broke all GUI CI builds
- **Fake-IP DNS in proxy mode**: `generator.go` now disables fake-IP DNS when `mode=proxy`. In proxy mode, SOCKS5 clients forward domain names directly to the outbound — fake-IP addresses would be forwarded to the remote Hysteria2 server which cannot resolve them, causing 5-second connection timeouts

### Added
- **Regression test**: `TestGenerateJSON_ProxyMode/no_fakeip_in_proxy_mode` — guards against fake-IP re-enabling in proxy mode
- **TUN mode test**: `TestGenerateJSON_TUNMode_FakeIPEnabled` — confirms fake-IP is preserved in TUN mode
- **Server deploy docs**: `SERVER_DEPLOY.md` (EN) and `SERVER_DEPLOY_ZH.md` (ZH) — professional Windows + Linux deployment guide with NSSM service setup, port forwarding, DDNS, and troubleshooting

### Docs
- README Quick Start corrected to match actual CLI (removed non-existent `--mode docker/native` and `--domain` flags)
- README and README_ZH now include TUN vs Proxy mode security boundary comparison table
- Consolidated `SERVER_DEPLOY_HOME.md` into `SERVER_DEPLOY.md`; deleted old file

## [0.6.7] - 2026-04-07

### Added
- **GUI Proxy Mode**: `StartTunnel` now defaults to `proxy` mode (SOCKS5/HTTP on `:7891`) instead of TUN mode, preventing network-wide disconnects when authentication fails
- **i18n keys**: `connected_proxy` and `connected_tun` status messages added to `en.json`, `zh.json`, `ja.json`
- **go mod tidy**: Added `golang.org/x/net` dependency for proxy probe functionality

### Fixed
- **Activity log garbled text**: Enhanced ANSI escape sequence stripping in `Dashboard.vue` `tunnel_log` handler — added non-UTF-8 character filter (`\ufffd` removal) and garbage line filter (< 2 chars)
- **NodeConfig mode persistence**: `SaveConfig` and `LoadConfig` now include `mode` field for persistence to `~/.vibe-pairing/config.yaml`

## [0.6.6] - 2026-04-06

### Added
- **Dynamic Versioning (ldflags)**: App versions (CLI & GUI) are now strictly injected via GitHub Actions directly from Git tags, eliminating all hardcoded version discrepancies.
- **Privacy Hardening**: Strictly enforced `.gitignore` over `configs/` and `test*` files. Conducted heavy history scrub to erase accidentally tracked server passwords.

### Fixed
- **GUI HealthStatus Bug**: Fixed a critical Go parsing bug preventing the GUI from verifying successful connection state, eliminating the "Offline" false-positive.
- **Raw ANSI Stripping**: Added a real-time regex stream filter to the Vue Dashboard feed to prevent `sing-box` terminal color codes from corrupting the UI logs.
- CI Wails GitHub Action escaping syntax properly configured.

## [0.6.1] - 2026-04-01

### Fixed
- `deploy-windows.ps1`: Password generation `Substring` out-of-bounds error
- `app.go`: Struct field mismatches (`hr.Online`, `hr.Version`, `status.TunnelPID`)
- GUI i18n: All 6 Vue pages now use `$t()` for internationalization (was hardcoded English)
- Dashboard: `StartTunnel` now reads server config from backend instead of hardcoded demo values
- Settings: Version display now uses dynamic `appVersion` instead of hardcoded `v0.5.0`
- Config: Health Check `context deadline exceeded` now shows user-friendly timeout message

### Added
- CI nightly artifacts: CLI binaries on every push to main (7-day retention)

## [0.6.0] - 2026-04-01

### Added
- **Debug/Diagnostics page**: 6-step network diagnostic suite + TCP Ping + DNS Lookup + HTTP test
- **Clash Merge mode**: Config page now supports singbox/clash/merge format selector
- **Network Environment check**: Public IP, NAT type, CGNAT detection + Open Firewall button
- **Auto firewall**: Windows `netsh` + Linux `firewalld`/`iptables` auto-configuration
- **NAT detection**: Public IP / NAT type / CGNAT check
- **STUN self-test**: RFC 5389 pure Go implementation, verify port forwarding
- **UPnP port mapping** via miniupnpc
- **`vibe server check`**: 7-step server diagnostics subcommand
- **DNS anti-leak**: Cloudflare DoH default + DoT backup + tunnel routing (7 TDD tests)
- **sysutil**: `HideCmdWindow` for Windows (zero console popups)

### Changed
- GUI expanded from 5 to 6 pages (added Debug)
- KeepAlive state persistence across page switches
- Tests expanded to 56+ across 7 packages

## [0.5.0] - 2026-03-31

### Added
- **`vibe server deploy`**: Go subcommand replacing shell scripts (Docker + native mode)
- **Self-signed cert generation**: Pure Go crypto (no openssl dependency)
- **Toast.vue**: Glassmorphism notification component with slide animations
- **TrafficChart.vue**: SVG sparkline with real-time up/down traffic stats
- **Windows manifest**: `requireAdministrator` for TUN mode
- **Windows ARM64**: Platform detection for server deploy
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
