# Changelog

All notable changes to this project will be documented in this file.
Format follows [Keep a Changelog](https://keepachangelog.com/).

## [Unreleased]

### TODO

- Kill Switch: currently unimplemented (returns `disabled` state) — needs `netsh`/`iptables`/`pf` integration
- Active health polling: no periodic heartbeat during Running state (sing-box handles QUIC reconnect internally)
- TUN safe-restart: auto-restore routing table if sing-box crashes with `strict_route: true`
- GUI Clash integration page: backend ready, frontend not yet wired

---

## [0.7.2] - 2026-04-11

### Added

- **Clash Verge auto-integration**: `vibe clash inject` auto-detects Clash Verge, injects VP proxy/group/rules into per-subscription enhancement files (proxies/groups/rules UIDs)
- **`vibe clash status`**: Displays Clash Verge installation, active subscription, enhancement file paths, and VP injection state
- **`vibe clash remove`**: Restores Clash Verge to pre-VP state from `.bak` backups
- **`vibe clash generate`**: Creates a complete standalone Clash/Mihomo config for restricted environments without Clash Verge (SOCKS5+HTTP proxy with AI-only routing)
- **Chain proxy (`dialer-proxy`)**: Routes Hysteria2 QUIC/UDP through existing Clash proxy groups to bypass ISP-level UDP filtering — critical discovery: direct cross-border UDP is blocked, but TCP-tunneled UDP works
- **VP marker system**: `# Managed by Vibe-Pairing` comment marker in enhancement files to detect injection state
- **ClashVergeInfo struct**: Holds detected installation paths, active subscription, enhancement file locations

### Changed

- **Per-subscription enhancement files**: Migrated from `Merge.yaml` global overrides to correct Clash Verge architecture (UID-based proxies/groups/rules YAML files)
- **Password format**: Hysteria2 now supports `user:password` auth format for servers using userdb authentication
- **BindInterface field**: `TUNConfig.BindInterface` for forcing outbound through specific NIC when coexisting with another TUN
- **DialerProxy field**: `TUNConfig.DialerProxy` for chain proxy configuration in Clash config generation

### Fixed

- **Privacy leak**: Removed real server IP `119.230.x.x` from `handoff.md` (was tracked by git)
- **Deleted `failed.log`**: 200KB debug log file removed from working directory

### Docs

- **handoff.md**: Complete rewrite — dual architecture (Clash Verge mode + standalone mode), updated commands, removed sensitive data
- **TODO.md**: Updated milestones, marked Clash integration done, reorganized roadmap

### Tests

- 10 new tests: `TestGenerateProxiesEnhancement`, `TestGenerateGroupsEnhancement`, `TestGenerateRulesEnhancement`, `TestGenerateStandaloneClashConfig`, `TestClashVergeProfilesParsing`, `TestIsVPInjected`, `TestInjectAndRemoveVPConfig`, and more
- 70+ tests across 7 packages, all PASS
- CLI build verified with `clash` subcommands

---

## [0.7.1] - 2026-04-11

### Added

- **ProxyGroup system**: 3-tier hierarchical routing groups (Claude Only ⊂ AI Services ⊂ Global Services) with containment — each larger group is a superset of smaller ones
- **`vibe groups` command**: List and display proxy group status, domain/process counts, active routing summary
- **Dashboard IP Info card**: Country flag + IP/ISP/ASN/Location/Timezone/Coordinates (via ipinfo.io), matching Clash Verge's IP information panel
- **OutboundInfo extended**: Added ASN, Region, Timezone, Loc fields to `probe.DetectOutbound()`
- **ConnectionStatus extended**: Backend now passes ASN/Region/Timezone/Loc to frontend
- **Localhost direct rule**: Private IP ranges (`127.0.0.0/8`, `10.0.0.0/8`, `172.16.0.0/12`, `192.168.0.0/16`) excluded from TUN process routing — prevents local services (LiteLLM, dev servers) from being tunneled
- **Claude Desktop coverage**: `Claude.exe` (Electron) added to process routing rules
- **Cursor IDE coverage**: `Cursor.exe`/`cursor` added to process routing rules
- **Chain Proxy guide**: README EN/ZH now include "Chain Proxy with Clash Verge" section

### Changed

- **Clash output simplified**: Removed sub-group hierarchy (vibe-claude-only, vibe-ai-services); all domains/processes routed via single flat `vibe-pairing` group for chain proxy compatibility
- **Dashboard redesign**: 2-column grid layout, compact connection card, mode badge, quick probe (Claude/GitHub/Google), always-visible traffic chart, activity log
- **Renamed `海外常用` → `Global Services`**: No Chinese in code, configs, or CLI output
- **Pre-flight check flow corrected**: `vibe check` now documented as post-connection step (not pre-connection), since it verifies exit IP and DNS leak through active tunnel
- **GUI version**: Updated from v0.6.x to v0.7.x in README descriptions

### Docs

- **AGENTS.md complete rewrite**: ProxyGroup system, Claude client coverage matrix, routing rule order, tunnel lifecycle, updated Known Issues
- **TODO.md rewrite**: Reflects v0.7.1 state with correct milestones
- **`.gitignore`**: Added `*.log` pattern

### Tests

- All 41 config tests pass
- Full test suite: 7 packages, all PASS (config, dns, probe, runtime, security, server)
- CLI build verified: `go build -o vibe.exe ./cmd/vibe`
- All CLI commands functional: `generate`, `groups`, `health`, `link`, `version`


---

## [0.7.0] - 2026-04-08

### Added

- **`vibe probe ai`** — new subcommand: concurrent HTTPS reachability test across 6 AI services (Claude, ChatGPT, Gemini, Cursor AI, GitHub Copilot). Three modes:
  - `vibe probe ai` — direct test (no proxy)
  - `vibe probe ai --via-tunnel` — test via SOCKS5 `:7891`
  - `vibe probe ai --both` — side-by-side table comparing direct vs tunnel, with `⚡ tunnel only` status markers
- **GUI Connectivity Test Panel** — Config page test panel split into two labelled sections: **🤖 AI SERVICES** (Claude, ChatGPT, Gemini, Cursor, Copilot) and **GENERAL** (Google, GitHub, Cloudflare, YouTube, X). Highlights which AI services are geo-blocked and which need tunneling.
- **Direct ↔ Via Tunnel toggle** — test panel toggle lets users compare connectivity before/after starting the tunnel proxy.
- **Clash-correct routing mode labels** — GUI now uses Clash/Mihomo standard terminology:
  - `default_action: direct` + proxy_domains = **Rule mode** (only listed domains go through tunnel)
  - `default_action: proxy` = **Global mode** (all traffic goes through tunnel)
  - TUN warning banner updated to explain this distinction clearly.

### Changed

- `TestDomains` backend API now accepts `useTunnel bool` parameter — routes requests via SOCKS5 `:7891` when true
- TUN mode warning banner text rewritten to clarify Global vs Rule mode distinction
- Proxy Domains card subtitle changed from `"TUN mode · direct-first routing"` → `"Rule mode · TUN"` (Clash-aligned)
- `README.md` tagline updated: **"Built for Vibe Coding"** — highlights Claude Code / Cursor use case
- `README.md` Quick Start: new **AI IDE Quick Start** section with `vibe probe ai --both` workflow
- `TODO.md` v0.7 roadmap: new **🤖 AI-Native Features** section (probe ai --watch, Dashboard AI status, per-service routing notes)

### i18n

- Added keys to en/zh/ja: `rule_mode`, `tunnel_mode_label`, `ai_services`, `general_sites`, `test_direct`, `test_via_tunnel`, `test_tunneled`, `test_timeout`, `test_click_to_start`, `test_running`, `test_run`, `test_testing_direct`, `test_testing_tunnel`, `connectivity_test`, `proxy_domains_title`, `proxy_domains_hint`, `proxy_domains_reset`, `tun_mode_warning`

---

## [0.6.9] - 2026-04-08

### Fixed
- **Dashboard status not syncing**: `connected` state in header was not updated after `StartTunnel` if `probe.DetectOutbound()` was slow/failed. Now uses optimistic update: `connected.value = true` immediately on success, then syncs IP details in background
- **TUN mode kills all system connectivity**: `DefaultUserConfig()` had `DefaultAction: "proxy"` which caused TUN to route 100% of traffic through the tunnel. If sing-box failed or crashed with `strict_route: true`, the entire machine lost network (including AI IDEs like Antigravity). Fixed to `DefaultAction: "direct"` — only explicitly listed AI domains go through the tunnel
- **`example.yaml` placeholder domains**: Config file had Telegram/Discord/WeChat as example domains with `default_action: proxy`. Updated to real AI service domains with `default_action: direct` and explanatory comments

### Added
- **`DefaultAIProxyDomains` preset**: Built-in list of AI service domains (anthropic.com, openai.com, generativelanguage.googleapis.com, huggingface.co, mistral.ai, groq.com, perplexity.ai, etc.) that are routed through the tunnel in TUN direct-first mode
- **GUI Proxy Domains editor**: Config page now shows an editable textarea of domains routed through the tunnel, with a "Reset to AI defaults" button and save/load from `~/.vibe-pairing/config.yaml`
- **TUN mode red warning banner**: Config page shows a prominent warning when TUN is selected, explicitly naming tools that will be affected (Antigravity, Claude Code, Cursor etc.) and linking to the Direct Processes workaround
- **Domain connectivity test panel** (Clash Verge-style): Config page has a concurrent latency test for 10 common domains (Google, GitHub, YouTube, Anthropic, OpenAI, Cloudflare etc.) with color-coded latency bars (green < 300ms, yellow < 1s, red > 1s)
- **`TestDomains([]string)`**: Backend method for concurrent HTTP latency testing
- **`GetDefaultProxyDomains()`**: Backend method returning the canonical AI domain list for frontend population
- **`NodeConfig.ProxyDomains`**: `SaveConfig`/`LoadConfig` now persist the proxy domain list

### Changed
- `SaveConfig` sets `DefaultAction: "direct"` when mode is TUN, `"proxy"` when mode is Proxy
- `example.yaml` rewritten: `default_action: direct`, AI service domains as proxy targets, TUN mode documented with safety notes

### Tests
- `TestDefaultUserConfig_DirectFirst`: Verifies `DefaultAction == "direct"` and `ProxyDomains` is populated
- `TestGenerateJSON_TUN_DirectFirst`: Verifies `route.final == "direct-out"` with AI domain proxy rules present
- `TestDefaultAIProxyDomains`: Verifies key AI providers (Anthropic, OpenAI, Google AI, HuggingFace) are in the built-in list
- `TestGenerateJSON_TUN_ProxyDomainsRule`: Verifies ProxyDomains generate a `domain_suffix` route rule pointing to `vibe-private`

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
