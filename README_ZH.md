# Vibe-Pairing

[English](README.md) | 中文

> **专为 Vibe Coding 打造。** 将你的 AI IDE（Claude Code、Cursor、Windsurf）的流量通过朋友的住宅节点路由，绕过地区封锁和企业级 IP 限速。在现有透明网关 (L1) 上叠加私有住宅 IP 节点 (L2)，实现零泄漏保护。


## 概述

Vibe-Pairing 解决一个具体问题：当你已有透明出口网关 (L1)，需要在其上叠加一层私有住宅 IP 节点 (L2)，用于通过严格 IP 信誉检测的服务（ASN 类型、DNS 一致性、设备指纹检测等）。

## 架构

```mermaid
graph LR
    subgraph Client["客户端"]
        App["应用 / 浏览器 / AI IDE"]
        TUN["TUN 虚拟网卡"]
        SOCKS["SOCKS5+HTTP 代理 (:7891)"]
        SB["sing-box 引擎"]
        KS["Kill Switch 状态机"]
        Audit["五维安全审计"]
    end

    subgraph L1["L1: 透明网关"]
        GW["Clash Verge / 直连"]
    end

    subgraph L2["L2: 私有节点"]
        HY2["Hysteria2 (QUIC/UDP)"]
        RES["住宅 IP 出口"]
    end

    App -->|"TUN 模式"| TUN --> SB
    App -->|"代理模式"| SOCKS --> SB
    SB -->|"detour (UDP)"| HY2
    HY2 -->|"经由 L1"| GW
    GW --> RES
    RES -->|"干净 IP"| Internet["互联网"]
    KS -.->|"监控"| SB
    Audit -.->|"验证"| Internet
```

**流量路径**: `应用 → TUN/代理 → Hysteria2 (L2) --detour→ 直连 (L1) → 互联网`

- **L1 层 (传输)**: 现有透明网关（数据中心出口）
- **L2 层 (私有)**: 远端私有节点 (Hysteria2 over QUIC/UDP)
- **双入口模式**: TUN（全局，需管理员）或 代理模式（SOCKS5+HTTP，无需管理员）
- **核心约束**: 内层强制 UDP，避免 TCP-in-TCP 重传风暴
- **Kill Switch**: 隧道断开时自动封锁所有流量 (Windows netsh / Linux iptables / macOS pf)

## 功能

### CLI 命令

| 命令 | 说明 |
| --- | --- |
| `vibe generate` | 生成 sing-box / Clash 配置 |
| `vibe groups` | 查看代理组（Claude Only / AI Services / Global Services） |
| `vibe probe` | 检测 MTU 和出口 IP |
| `vibe probe ai` | 测试 AI 服务连通性（直连 vs 隧道对比）|
| `vibe check` | 预检安全审计 (IP/DNS/WebRTC/时区/IPv6) |
| `vibe health` | 检查远端节点在线状态 |
| `vibe browser` | 启动反指纹浏览器 (禁用 WebRTC) |
| `vibe fix-tz` | 对齐系统时区 |
| `vibe run` | 启动 sing-box 隧道（`--mode tun` 或 `--mode proxy`） |
| `vibe launch` | 一键流程: 隧道 → 审计 → 修复 → 启动应用 |
| `vibe api` | JSON-RPC 服务 (无头模式 / MCP 集成) |
| `vibe server deploy` | 部署 Hysteria2 服务端 (Docker / 原生) |
| `vibe link` | 加密分享码 (AES-GCM) |


### 安全审计 (`vibe check`)

```text
Vibe-Pairing Pre-flight Check
==================================

1. IP Type      [OK] Residential (ISP: xxx, Tokyo)
2. DNS Leak     [OK] Clean
3. WebRTC       [WARN] Browser detected
4. Timezone     [OK] System: Asia/Tokyo | IP: JP
5. IPv6 Leak    [OK] Blocked

Result: [PASS] Ready
```

### 桌面 GUI (v0.7.x)

基于 Wails v3 + Vue3 的跨平台桌面原生客户端：

- **实时仪表板**: 连接状态、IP 信息（ISP/ASN/时区）、流量图、快速连通性测试。
- **无感静默后台**: 修复了所有命令行弹窗，纯净的后台执行体验。
- **配置**: 服务器设置，支持 VibeLink 一键导入/导出。
- **代理组**: Claude Only / AI Services / Global Services 路由组切换。

## 快速开始

### 1. 服务端部署 (远端节点)

SSH 连入你的 Linux VPS 或 Windows 服务器，运行：

```bash
# Linux
vibe server deploy --port 443 --password "你设定的密码"

# Windows（以管理员身份打开 PowerShell）
.\vibe.exe server deploy --port 443 --password "你设定的密码"
```

> 命令执行后会输出连接信息（IP、端口、密码）。通过端对端加密通道发给客户端，或用 `vibe link encode` 生成 `vide://` 分享链接。

*完整部署指南（端口映射、DDNS、防火墙、开机自启）请参阅 [SERVER_DEPLOY_ZH.md](docs/SERVER_DEPLOY_ZH.md)。*

### 2. 客户端使用

```bash
# 编辑配置，填入服务端提供的连接信息
cp configs/example.yaml my-config.yaml

# 选择隧道模式并启动：

# TUN 模式（全局代理，需管理员权限，DNS + IPv6 全保护）
vibe run --config my-config.yaml

# 代理模式（SOCKS5+HTTP，无需管理员，适合受限网络环境）
vibe run --config my-config.yaml --mode proxy
# 然后在终端或 AI IDE 中设置: HTTPS_PROXY=socks5://127.0.0.1:7891

# 连接成功后，运行安全预检（验证出口 IP、DNS 泄漏、时区等）
vibe check
```

### 模式安全对比

| 安全保护 | TUN 模式 | 代理模式 |
|---------|---------|---------|
| 流量覆盖范围 | 全系统所有应用 | 仅设置了代理的应用 |
| DNS 防泄漏 | ✅（Fake-IP + 远端 DoH） | ⚠️ 系统 DNS 可能对 ISP 可见 |
| IPv6 防泄漏 | ✅ 路由层拦截 | ❌ 系统 IPv6 绕过代理 |
| 是否需要管理员 | 是 | 否 |
| 受限网络兼容性 | ⚠️ 可能断网 | ✅ 安全 |

### AI IDE 快速接入（Claude Code / Cursor）

```bash
# 1. 以代理模式启动隧道（无需管理员权限）
vibe run --config my-config.yaml --mode proxy

# 2. 在终端或 AI IDE 中设置环境变量
export HTTPS_PROXY=socks5://127.0.0.1:7891
export HTTP_PROXY=socks5://127.0.0.1:7891

# 3. 安全预检（验证出口 IP 是住宅 IP、DNS 无泄漏）
vibe check

# 4. 验证 AI 服务是否可通过隧道访问
vibe probe ai --both
# 输出直连 vs 隧道的对比表格，包含：
#   Claude (Anthropic)、ChatGPT (OpenAI)、Gemini、Cursor AI、GitHub Copilot

# 5. 启动 Claude Code（自动使用 HTTPS_PROXY）
claude
```

> **为什么默认只代理 Anthropic/Claude？** 大多数环境中 OpenAI/Gemini/Cursor 可以直连，只有 Anthropic 在部分地区被封锁。默认 `proxy_groups` 启用 Claude Only + AI Services。通过 `vibe groups` 或 GUI 切换组。

### 链式代理：配合 Clash Verge 使用

如果你已经使用 Clash Verge / Mihomo，VP 可以生成 Clash 配置片段，通过你的 Hy2 节点链式代理：

```bash
# 生成 Clash 片段（单组 vibe-pairing + AI 域名规则）
vibe generate --config my-config.yaml --format clash

# 或直接合并到你的 Clash Verge 配置
vibe generate --config my-config.yaml -f clash --merge ~/.config/clash/config.yaml
```

生成的片段包含：
- `vibe-private-node` 代理（Hysteria2）
- `vibe-pairing` 选择器组
- Claude/AI 服务域名规则 → `vibe-pairing`

> **注意**: Mihomo 原生支持 Hysteria2，不需要额外的 TUN 层。Clash Verge 负责系统代理/虚拟网卡，VP 只提供 Hy2 节点保证 IP 稳定性。


## 技术栈

| 模块 | 技术 | 说明 |
| --- | --- | --- |
| 配置引擎 | [sing-box](https://github.com/SagerNet/sing-box) | 原生 detour 链，JSON 配置 |
| 协议 | [Hysteria2](https://github.com/apernet/hysteria) | QUIC/UDP，抗丢包 |
| 服务端 | Docker + Hysteria2 | 内置命令行一键部署，原生 SNI 隐蔽伪装 |
| 兼容层 | [Mihomo](https://github.com/MetaCubeX/mihomo) | Clash 兼容 YAML 生成 |
| GUI 客户端 | [Wails v3](https://wails.io) + Vue3 | 原生全绑定，多语言化 (i18n)，全平台支持 |
| CI/CD | GitHub Actions | Win/Mac/Linux 矩阵测试 |

## 安全设计

| 威胁 | 对策 |
| --- | --- |
| TCP-in-TCP 重传风暴 | 内层强制 UDP (Hysteria2) |
| DPI 协议检测 | 自签 TLS + SNI 伪装 |
| IPv6 泄露 | 路由级 IPv6 阻断 |
| DNS 泄露 | Fake-IP + 远端 DNS 解析 |
| WebRTC 真实 IP | 反指纹浏览器 |
| 时区/语言不一致 | 一键对齐 |
| 远端掉线 | Kill Switch FSM 自动封锁 (OS 内核级) |
| 进程孤儿 | Windows Job Object / Linux Pdeathsig |

## 许可证

MIT License

### 第三方归属

- [sing-box](https://github.com/SagerNet/sing-box) - GPLv3, by SagerNet（仅生成兼容配置，不嵌入源码）
- [Hysteria2](https://github.com/apernet/hysteria) - MIT, by Aperture Internet Laboratory
- [Mihomo](https://github.com/MetaCubeX/mihomo) - MIT, by MetaCubeX
