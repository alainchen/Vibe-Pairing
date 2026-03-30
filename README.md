# 🚀 vibe-pairing

> **高性能嵌套代理隧道方案** �?在现有透明网关 (L1) 之上，安全、低延迟地嵌套私有代�?(L2)，实现双层隧道的流量隔离与防泄露保护�?
## 项目定位

vibe-pairing 解决的核心问题：当你已有一层透明出海网关 (L1)，但仍需在其之上嵌套一层私有节�?(L2) 来获�?*干净的住�?IP** 时，如何做到安全、低延迟、零泄露�?
适用场景包括：对 IP 信誉有严格检测的服务（ASN 类型、DNS 一致性、设备指纹）、需要进程级流量分流、或需要绕�?DPI 审计的环境�?
## 架构

```
App �?TUN �?Hysteria2 (远端 L2 节点) ──detour──�?Direct (L1 网关) �?Internet
```

- **L1 �?(Transport)**: 现有透明网关（数据中心出口）
- **L2 �?(Private)**: 远端私有节点 (Hysteria2 over QUIC/UDP)
- **核心约束**: 内层强制 UDP 协议，杜�?TCP-in-TCP 重传风暴

## 功能

### 双模式配置生�?
| 场景 | 命令 | 说明 |
|---|---|---|
| sing-box 模式 | `vibe generate -c config.yaml` | sing-box JSON, detour 链式代理 |
| Clash 模式 | `vibe generate -c config.yaml -f clash` | Clash/Mihomo YAML 片段 |
| 合并已有 Clash | `vibe generate -f clash -m existing.yaml` | 注入到现�?Clash 配置 |

### 安全审计 (`vibe check`)

一键起飞前检查，覆盖多维�?IP 信誉检测体系：

```
$ vibe check

🛫 vibe-pairing Pre-flight Check
==================================

1. IP 类型      �?Residential (ISP: <your_isp>, <city>)
2. DNS 泄露     �?Clean (remote DNS via proxy)
3. WebRTC       ⚠️  Browser detected �?use 'vibe browser' for safe session
4. 时区匹配     �?System: <tz> �?IP: <country>
5. IPv6 泄露    �?Blocked

结论: �?Ready
```

### 全部命令

| 命令 | 说明 |
|---|---|
| `vibe generate` | 生成 sing-box / Clash 配置 |
| `vibe probe` | 探测 MTU & 出口 IP |
| `vibe check` | 起飞前安全审�?(IP/DNS/WebRTC/时区/IPv6) |
| `vibe health` | 检测远端节点在线状�?|
| `vibe browser --country <CC>` | 启动防指纹浏览器 (WebRTC 禁用 / 时区伪装) |
| `vibe fix-tz <CC>` | 一键对齐系统时�?(支持 JP/US/KR/SG/HK �? |
| `vibe link encode/decode` | VideLink 加密分享�?|

## 快速开�?
### 1. 服务端部�?(远端节点)

```bash
cd server && chmod +x deploy.sh && ./deploy.sh
```

部署完成后会输出连接信息（IP、密码、端口），可直接写入客户端配置�?
### 2. 客户端使�?
```bash
# 复制并编辑配�?cp configs/example.yaml my-config.yaml

# 安全检�?vibe check

# 生成 sing-box 配置
vibe generate -c my-config.yaml -o singbox.json

# 或生�?Clash 配置片段
vibe generate -c my-config.yaml -f clash

# 启动防指纹浏览器 (根据远端节点所在国�?
vibe browser --country JP
```

## 技术栈

| 模块 | 技�?| 理由 |
|---|---|---|
| 配置内核 | [sing-box](https://github.com/SagerNet/sing-box) | 原生 `detour` 链式代理，JSON 配置适合程序生成 |
| 传输协议 | [Hysteria2](https://v2.hysteria.network/) | 基于 QUIC/UDP，抗丢包抖动，嵌套场景最�?|
| 服务�?| Docker + Hysteria2 | 一键部署，`network_mode: host` 优化 UDP |
| 兼容�?| [Clash.Meta / Mihomo](https://github.com/MetaCubeX/mihomo) | 支持生成 Clash 兼容 YAML 配置 |
| GUI (规划�? | Tauri v2 (Rust + Vue3) | 体积小、安全、系统级 API |

## 安全设计

| 威胁 | 对策 |
|---|---|
| TCP-in-TCP 重传风暴 | 强制内层 UDP (Hysteria2) |
| DPI 协议审计 | Self-signed TLS + SNI 伪装 |
| IPv6 流量泄露 | 路由�?Block IPv6 (`block_ipv6: true`) |
| DNS 解析泄露 | Fake-IP 模式 + 远端 DNS 解析 |
| WebRTC 真实 IP 泄露 | 防指纹浏览器启动�?(`vibe browser`) |
| 设备指纹不一�?| 时区/语言一键对�?(`vibe fix-tz`) |
| 远端节点掉线 | Kill Switch 自动阻断 (规划�? |

## 项目结构

```
├── cmd/vide/main.go              # CLI 入口
├── internal/
�?  ├── config/
�?  �?  ├── generator.go          # sing-box 配置生成�?�?  �?  ├── clash.go              # Clash 配置生成�?�?  �?  └── types.go              # VideLink, UserConfig
�?  ├── probe/
�?  �?  ├── mtu.go                # MTU 探测 (ICMP + DF 二分搜索)
�?  �?  ├── outbound.go           # 出口 IP 探测
�?  �?  └── health.go             # 远端节点在线检�?�?  ├── security/
�?  �?  ├── audit.go              # 多维度安全审�?�?  �?  └── browser.go            # 防指纹浏览器启动�?�?  └── dns/
�?      └── fakeip.go             # DNS Fake-IP 模块
├── server/                       # Hysteria2 一键部�?├── configs/example.yaml          # 示例配置
└── go.mod
```

## 许可�?
本项目基�?**MIT License** 发布�?
### 第三方引�?
- **[sing-box](https://github.com/SagerNet/sing-box)** �?GPLv3, by SagerNet. 本项目生�?sing-box 兼容�?JSON 配置文件，不直接嵌入 sing-box 源码�?- **[Hysteria2](https://github.com/apernet/hysteria)** �?MIT, by Aperture Internet Laboratory. 用于服务�?Docker 部署镜像�?- **[Mihomo (Clash.Meta)](https://github.com/MetaCubeX/mihomo)** �?MIT, by MetaCubeX. 用于 Clash 兼容配置格式生成�?