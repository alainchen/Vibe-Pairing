# Vibe-Pairing

[English](README.md) | 中文

> 安全的嵌套代理隧道方案，内置多维度安全审计。在现有透明网关 (L1) 上叠加私有住宅 IP 节点 (L2)，实现零泄漏保护。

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
| `vibe probe` | 检测 MTU 和出口 IP |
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

### 桌面 GUI (v0.6.x)

基于 Wails v3 + Vue3 的跨平台桌面原生客户端：

- **告别模拟数据**: 5 个页面 100% 真实接入 Go 后端 IPC。
- **无感静默后台**: 修复了所有命令行弹窗，纯净的后台执行体验。
- **配置**: 服务器设置，支持 VibeLink 一键导入/导出。
- **安全与监控**: 实时 SVG 流量图，融合系统级原生 Kill Switch。

## 快速开始

### 1. 服务端部署 (远端节点)

为了防护指纹识别，我们采用“无头隐蔽”架构，无任何公开面板。通过内置子命令一键部署：

**Docker 模式 (强烈推荐)**
```bash
# 启用 Microsoft SNI 伪装以防止主动探测
vibe server deploy --mode docker --port 443 --password "your-secret-password" --domain "www.microsoft.com"
```

**原生模式 (直接运行)**
```bash
vibe server deploy --mode native --port 443 --password "your-secret-password" --domain "www.microsoft.com"
```

*完整的多平台 (NAS/Linux/Windows) 部署规范，请参阅深入的 [Getting Started](docs/GETTING_STARTED.md)*。

### 2. 客户端使用

```bash
# 编辑配置
cp configs/example.yaml my-config.yaml

# 安全预检
vibe check

# TUN 模式（全局，需管理员）
vibe run --config my-config.yaml

# 代理模式（SOCKS5+HTTP，无需管理员）
vibe run --config my-config.yaml --mode proxy
# 然后设置: HTTPS_PROXY=socks5://127.0.0.1:7891

# 一键启动 (隧道 + 审计 + 时区修复 + 启动浏览器)
vibe launch --config my-config.yaml --app browser --country JP
```

详细指南: [Getting Started](docs/GETTING_STARTED.md)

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
