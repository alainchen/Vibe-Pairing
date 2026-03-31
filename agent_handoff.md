# Vibe-Pairing: Agent Handoff Guide

> This document is for AI coding agents (Cursor, Claude Code, Copilot, etc.) picking up work on this project. Read this FIRST before making any changes.

---

## Project Overview

**Vibe-Pairing** is a nested proxy tunnel manager written in Go. It layers a private residential proxy (L2/Hysteria2) on top of an existing transparent gateway (L1), with a built-in 5-dimension security audit. The project has a CLI (`vibe`) and a desktop GUI (Wails v3 + Vue3, work-in-progress).

**Repo**: `github.com/AlainChen/Vibe-Pairing`  
**License**: MIT  
**Go version**: 1.26.1  

---

## File Map

```text
f:\geminiAG\                           <- project root
  go.mod                                module: github.com/AlainChen/vibe-pairing
  go.sum
  README.md                             English README
  README_ZH.md                          Chinese README
  TODO.md                               Prioritized task list (P0/P1/P2)

  cmd/vibe/main.go                      CLI entry point (~570 lines)
                                        All commands: generate, probe, check, health,
                                        browser, fix-tz, run, launch, api, link

  internal/
    config/
      generator.go                      sing-box JSON config generator
      clash.go                          Clash/Mihomo YAML config generator
      types.go                          UserConfig, VideLink structs, AES-GCM codec
      types_test.go                     Unit tests for config types
      generator_test.go                 Unit tests for generators

    probe/
      mtu.go                            MTU detection (ICMP binary search)
      mtu_test.go                       MTU unit tests
      outbound.go                       Outbound IP detection via ipinfo.io
      health.go                         Remote node TLS handshake health check

    security/
      audit.go                          5-dimension security audit engine
      browser.go                        Anti-fingerprint browser launcher
      killswitch.go                     Kill Switch (Win/Linux/macOS firewall rules)

    runtime/
      runtime.go                        sing-box binary download + management
      tunnel.go                         Tunnel subprocess lifecycle
      launch.go                         One-click pipeline orchestrator
      api.go                            JSON-RPC API (for GUI)
      yaml.go                           YAML parsing utilities

    dns/
      fakeip.go                         DNS Fake-IP module

  gui/vibe-pairing-gui/                 Wails v3 desktop GUI (WIP)
    main.go                             Wails v3 app entry point
    app.go                              Go service bindings for frontend
    go.mod                              SEPARATE go.mod (has replace directive to ../..)
    frontend/
      src/
        App.vue                         Main layout (sidebar + page routing)
        style.css                       Design System CSS (dark glassmorphism)
        main.ts                         Vue3 entry point
        views/
          Dashboard.vue                 Connection status + toggle + stats
          Security.vue                  5-dimension audit cards
          Config.vue                    Server config form + VideLink import
          Logs.vue                      Color-coded log viewer
          Settings.vue                  Language/theme/kill switch settings
        i18n/locales/
          en.json                       English
          zh.json                       Chinese
          ja.json                       Japanese

  server/
    server.yaml                         Hysteria2 server config template
    deploy-multi.sh                     Linux/macOS one-click deploy
    deploy-windows.ps1                  Windows one-click deploy

  configs/
    example.yaml                        Example user config (PURE ENGLISH)
```

---

## Two Separate Go Modules

> [!CAUTION]
> The project has TWO [go.mod](file:///f:/geminiAG/go.mod) files. This is intentional.

| Module | Path | go.mod location |
| --- | --- | --- |
| CLI backend | `github.com/AlainChen/vibe-pairing` | [f:\geminiAG\go.mod](file:///f:/geminiAG/go.mod) |
| Wails GUI | `github.com/AlainChen/vibe-pairing/gui` | [f:\geminiAG\gui\vibe-pairing-gui\go.mod](file:///f:/geminiAG/gui/vibe-pairing-gui/go.mod) |

The GUI module uses `replace github.com/AlainChen/vibe-pairing => ../..` to reference the parent module's `internal/` packages. When working on the GUI, always `cd gui/vibe-pairing-gui/` before running [go](file:///f:/geminiAG/cmd/vide/main.go) commands.

---

## Build Instructions

### CLI Build

```powershell
cd f:\geminiAG
go build -o vibe.exe ./cmd/vibe/
```

Cross-compile:
```powershell
$env:GOOS = "linux";   go build -o vibe-linux ./cmd/vibe/
$env:GOOS = "darwin";  go build -o vibe-mac   ./cmd/vibe/
$env:GOOS = "windows"; go build -o vibe.exe   ./cmd/vibe/
```

### GUI Build (Wails v3)

```powershell
# Step 1: Install Wails CLI (if not done)
go install -v github.com/wailsapp/wails/v3/cmd/wails3@latest

# Step 2: Resolve Go dependencies (may need proxy in China)
cd f:\geminiAG\gui\vibe-pairing-gui
$env:GOPROXY = "https://goproxy.cn,direct"   # optional
go mod tidy

# Step 3: Dev mode (hot reload)
wails3 dev

# Step 4: Production build
wails3 build
```

### Run Tests

```powershell
cd f:\geminiAG
go test ./internal/... -v
```

---

## Known Issues (Must Fix)

### 1. `go mod tidy` in GUI hangs
**Symptom**: `go mod tidy` in `gui/vibe-pairing-gui/` runs indefinitely with no output.  
**Cause**: Network timeout downloading Wails v3 dependencies.  
**Fix**: Use `$env:GOPROXY = "https://goproxy.cn,direct"` or better network.

### 2. `frontend/dist` does not exist
**Symptom**: `main.go` line 17 `//go:embed all:frontend/dist` lints red.  
**Cause**: Frontend has never been built. Wails v3 needs to generate bindings first.  
**Fix**: Run `wails3 dev` (auto-generates bindings + builds frontend) OR `cd frontend && npm run build` after bindings exist.

### 3. Stale binaries in root
`vide.exe` (old project name) and `vibe.exe` are committed. Should be added to `.gitignore`.

### 4. GUI frontend uses mock data
All 5 Vue pages currently use hardcoded/simulated data. The real Go bindings in `app.go` exist but are not wired to the frontend yet. After `wails3 dev` runs and generates TypeScript bindings, replace setTimeout simulations with actual Go calls.

---

## Coding Conventions

| Rule | Detail |
| --- | --- |
| Language in source code | **English only** (comments, variable names, error messages) |
| Language in docs | English primary, Chinese/Japanese in i18n JSON and README_ZH.md only |
| Error handling | Return `error`, never `panic`. Provide user-friendly messages |
| Testing | Every new feature must have unit tests in `_test.go` files |
| Config format | `example.yaml` must stay pure ASCII English |
| Commit messages | Conventional Commits format: `feat:`, `fix:`, `docs:`, `refactor:` |

---

## Architecture Decisions

1. **Why Hysteria2?** UDP-based (QUIC), avoids TCP-in-TCP retransmission storm in nested tunnels
2. **Why Wails v3 over Tauri?** Backend is already Go; Wails v3 binds Go directly, no Rust layer needed
3. **Why separate GUI go.mod?** Keeps Wails v3's heavy dependency tree isolated from the lightweight CLI
4. **Why sing-box as binary (not library)?** sing-box uses GPLv3; embedding it would force our project to GPLv3. Running it as external binary keeps us MIT

---

## Priority Next Steps

See `TODO.md` for full list. Key immediate tasks:

1. **Fix GUI build**: `go mod tidy` + `wails3 dev` to verify GUI launches
2. **Wire Go bindings**: Replace mock data in Vue pages with actual `app.go` method calls
3. **E2E test**: `vibe run` + `vibe launch` with real sing-box binary
4. **Claude Code validation**: Run Claude Code through the tunnel and verify all audit checks pass
5. **CI/CD**: GitHub Actions for cross-platform builds and tests
