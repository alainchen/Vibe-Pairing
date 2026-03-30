# Vibe-Pairing

[English](README.md) | 中文

> 安全的嵌套代理隧道方案，内置多维度安全审计。

## 概述

Vibe-Pairing 解决一个具体问题：当你已有透明出口网关 (L1)，需要在其上叠加一层私有住宅 IP 节点 (L2)，用于通过严格 IP 信誉检测的服务（如 Claude Code 的 ASN 类型、DNS 一致性、设备指纹检测）。

## 架构

```text
App -> TUN -> Hysteria2 (远端 L2 节点) --detour--> Direct (L1 网关) -> Internet
```

- **L1 层 (传输)**: 现有透明网关（数据中心出口）
- **L2 层 (私有)**: 远端私有节点 (Hysteria2 over QUIC/UDP)
- **核心约束**: 内层强制 UDP，避免 TCP-in-TCP 重传风暴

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
| `vibe run` | 启动 sing-box 隧道 |
| `vibe launch` | 一键流程: 隧道 -> 审计 -> 修复 -> 启动应用 |
| `vibe api` | JSON-RPC 服务 (供 GUI 调用) |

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

### GUI (开发中)

基于 Wails v3 + Vue3 的桌面客户端，支持：
- 连接/断开可视化
- 安全审计仪表盘
- Kill Switch 控制
- 多语言 (英/中/日)

## 快速开始

### 1. 部署远端节点

```bash
cd server && chmod +x deploy-multi.sh && ./deploy-multi.sh
```

### 2. 客户端使用

```bash
# 编辑配置
cp configs/example.yaml my-config.yaml

# 安全预检
vibe check

# 生成配置
vibe generate -c my-config.yaml -o singbox.json

# 一键启动
vibe launch --config my-config.yaml --app browser --country JP
```

## 安全设计

| 威胁 | 对策 |
| --- | --- |
| TCP-in-TCP 重传风暴 | 内层强制 UDP (Hysteria2) |
| DPI 协议检测 | 自签 TLS + SNI 伪装 |
| IPv6 泄露 | 路由级 IPv6 阻断 |
| DNS 泄露 | Fake-IP + 远端 DNS 解析 |
| WebRTC 真实 IP | 反指纹浏览器 |
| 时区/语言不一致 | 一键对齐 |
| 远端掉线 | Kill Switch 自动封锁 |

## 许可证

MIT License

### 第三方归属

- [sing-box](https://github.com/SagerNet/sing-box) - GPLv3, by SagerNet
- [Hysteria2](https://github.com/apernet/hysteria) - MIT, by Aperture Internet Laboratory
- [Mihomo](https://github.com/MetaCubeX/mihomo) - MIT, by MetaCubeX
