# GitHub Release Guide

> How to create releases and distribute Vibe-Pairing binaries. Updated for v0.7.2.

## Prerequisites

- GitHub CLI (`gh`) installed: `winget install GitHub.cli`
- Logged in: `gh auth login`
- All tests passing: `go test ./...`
- Privacy audit clean: `task privacy:audit`

---

## Option 1: Manual Release (Simple)

### 1. Tag the version

```bash
git tag -a vX.X.X -m "vX.X.X: Distributable Release"
git push origin vX.X.X
```

### 2. Build binaries

```bash
# Windows
GOOS=windows GOARCH=amd64 go build -o dist/vibe-windows-amd64.exe ./cmd/vibe/
GOOS=windows GOARCH=arm64 go build -o dist/vibe-windows-arm64.exe ./cmd/vibe/

# Linux
GOOS=linux GOARCH=amd64 go build -o dist/vibe-linux-amd64 ./cmd/vibe/
GOOS=linux GOARCH=arm64 go build -o dist/vibe-linux-arm64 ./cmd/vibe/

# macOS
GOOS=darwin GOARCH=amd64 go build -o dist/vibe-darwin-amd64 ./cmd/vibe/
GOOS=darwin GOARCH=arm64 go build -o dist/vibe-darwin-arm64 ./cmd/vibe/
```

### 3. Create GitHub Release

```bash
gh release create vX.X.X \
  --title "vX.X.X - Distributable Release" \
  --notes-file CHANGELOG.md \
  dist/vibe-*
```

---

## Option 2: Automated Release (CI/CD)

Add to `.github/workflows/release.yml`:

```yaml
name: Release

on:
  push:
    tags:
      - 'v*'

permissions:
  contents: write

jobs:
  build:
    strategy:
      matrix:
        include:
          - os: ubuntu-latest
            goos: linux
            goarch: amd64
            ext: ""
          - os: ubuntu-latest
            goos: linux
            goarch: arm64
            ext: ""
          - os: windows-latest
            goos: windows
            goarch: amd64
            ext: ".exe"
          - os: macos-latest
            goos: darwin
            goarch: amd64
            ext: ""
          - os: macos-latest
            goos: darwin
            goarch: arm64
            ext: ""

    runs-on: ${{ matrix.os }}

    steps:
      - uses: actions/checkout@v4

      - uses: actions/setup-go@v5
        with:
          go-version: '1.26'

      - name: Build CLI
        env:
          GOOS: ${{ matrix.goos }}
          GOARCH: ${{ matrix.goarch }}
        run: |
          go build -ldflags="-s -w" -o vibe-${{ matrix.goos }}-${{ matrix.goarch }}${{ matrix.ext }} ./cmd/vibe/

      - name: Upload artifact
        uses: actions/upload-artifact@v4
        with:
          name: vibe-${{ matrix.goos }}-${{ matrix.goarch }}
          path: vibe-*

  release:
    needs: build
    runs-on: ubuntu-latest

    steps:
      - uses: actions/checkout@v4

      - name: Download all artifacts
        uses: actions/download-artifact@v4
        with:
          path: dist/
          merge-multiple: true

      - name: Create Release
        uses: softprops/action-gh-release@v2
        with:
          files: dist/vibe-*
          generate_release_notes: true
```

### Usage

```bash
# Just push a tag, CI does the rest
git tag -a vX.X.X -m "vX.X.X"
git push origin vX.X.X
# → GitHub Actions builds 5 binaries and creates release automatically
```

> **⚠️ Free GitHub accounts**: Actions minutes are limited. Build only on tagged releases, not every push. Consider building locally for patch releases.

### Pre-Release Checklist

```bash
# 1. Tests
go test ./... -count=1

# 2. Build
go build -o vibe.exe ./cmd/vibe

# 3. Privacy audit
task privacy:audit

# 4. Verify clash integration
vibe clash status

# 5. Update docs
# CHANGELOG.md, TODO.md, README.md, README_ZH.md, AGENTS.md
# docs/SERVER_DEPLOY.md, docs/SERVER_DEPLOY_ZH.md, docs/RELEASE_GUIDE.md
# docs/GETTING_STARTED.md, docs/TECHNICAL_ROADMAP.md
```

---

## GUI Release (Wails)

```bash
cd gui/vibe-pairing-gui

# Build for current platform
wails3 build

# Cross-compile (requires platform-specific dependencies)
# Windows → .exe in build/bin/
# macOS → .app in build/bin/
# Linux → binary in build/bin/
```

> **Note**: Wails v3 cross-compilation is limited. Best practice is to build on each target platform via CI matrix (similar to CLI release above).

---

## Installer Packaging (Post v0.8.0 / v0.9.0)

| Platform | Tool | Command |
| --- | --- | --- |
| Windows | NSIS | `makensis installer.nsi` |
| macOS | create-dmg | `create-dmg vibe-pairing.app` |
| Linux | AppImage | `linuxdeploy --appimage` |
