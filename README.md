# 🚀 Vide-Pairing

> **高性能嵌套代理隧道方案** — 在公司透明网关 (L1) 之上，安全、低延迟地嵌套私有代理 (L2)。

## 终极目标

通过朋友家的**住宅 IP** 安全访问 Claude Code 等对 IP 信誉要求严格的服务，同时绕过公司网关的 DPI 审计。

## 架构

```
App → TUN → Hysteria2 (朋友家 L2) ──detour──→ Direct (公司网关 L1) → Internet
```

- **L1 层 (Transport)**: 公司透明网关（如 Zenlayer 东京节点）
- **L2 层 (Private)**: 朋友家住宅节点 (Hysteria2 over QUIC/UDP)
- **核心约束**: 内层强制 UDP 协议，禁止 TCP-in-TCP

## 功能

### 双模式配置生成
| 场景 | 命令 | 说明 |
|---|---|---|
| 公司 (sing-box) | `vide generate -c config.yaml` | sing-box JSON, detour 链式代理 |
| 家里 (Clash) | `vide generate -c config.yaml -f clash` | Clash/Mihomo YAML 片段 |
| 合并 Clash | `vide generate -f clash -m existing.yaml` | 注入到现有 Clash 配置 |

### 安全审计 (针对 Claude Code 检测)
```bash
$ vide check

🛫 Vide-Pairing Pre-flight Check
1. IP 类型      ✅ Residential (ISP: NTT, Osaka)
2. DNS 泄露     ✅ Clean
3. WebRTC       ⚠️ Chrome detected — use 'vide browser' for safe session
4. 时区匹配     ✅ System: Asia/Tokyo ↔ IP: Osaka, JP
5. IPv6 泄露    ✅ Blocked

结论: ✅ Ready for Claude Code
```

### 全部命令
| 命令 | 说明 |
|---|---|
| `vide generate` | 生成 sing-box / Clash 配置 |
| `vide probe` | 探测 MTU & 出口 IP |
| `vide check` | 起飞前安全审计 (IP/DNS/WebRTC/时区/IPv6) |
| `vide health` | 检测朋友节点在线状态 |
| `vide browser` | 启动防指纹 Chrome (WebRTC 禁用/时区伪装) |
| `vide fix-tz JP` | 一键对齐系统时区 |
| `vide link encode/decode` | VideLink 加密分享码 |

## 快速开始

### 1. 服务端部署 (朋友家)
```bash
cd server && chmod +x deploy.sh && ./deploy.sh
```

### 2. 客户端使用
```bash
# 编辑配置
cp configs/example.yaml my-config.yaml
# 填入朋友家服务器信息

# 安全检查
vide check

# 生成 sing-box 配置 (公司环境)
vide generate -c my-config.yaml -o singbox.json

# 或生成 Clash 配置 (家里环境)
vide generate -c my-config.yaml -f clash
```

## 技术栈

| 模块 | 技术 | 理由 |
|---|---|---|
| 内核 | [sing-box](https://github.com/SagerNet/sing-box) | 原生 `detour` 链式代理支持 |
| 协议 | [Hysteria2](https://v2.hysteria.network/) | 基于 QUIC/UDP，抗丢包抖动 |
| 服务端 | Docker + Hysteria2 | 一键部署 |
| GUI (计划中) | Tauri (Rust + Vue3) | 体积小、安全、系统级 API |

## 避坑指南

| 风险 | 对策 |
|---|---|
| TCP-in-TCP 重传风暴 | ✅ 强制内层 UDP (Hysteria2) |
| DPI 审计 | ✅ Self-signed + SNI 伪装 (www.microsoft.com) |
| IPv6 泄露 | ✅ 路由层 Block IPv6 |
| DNS 泄露 | ✅ Fake-IP + 远端解析 |
| WebRTC 泄露 | ✅ 防指纹浏览器启动器 |
| 时区不匹配 | ✅ 一键时区对齐 |

## 项目结构

```
├── cmd/vide/main.go              # CLI 入口
├── internal/
│   ├── config/
│   │   ├── generator.go          # sing-box 配置生成器
│   │   ├── clash.go              # Clash 配置生成器
│   │   └── types.go              # VideLink, UserConfig
│   ├── probe/
│   │   ├── mtu.go                # MTU 探测
│   │   ├── outbound.go           # 出口 IP 探测
│   │   └── health.go             # 节点在线检测
│   ├── security/
│   │   ├── audit.go              # 多维度安全审计
│   │   └── browser.go            # 防指纹浏览器
│   └── dns/
│       └── fakeip.go             # DNS Fake-IP 模块
├── server/                       # Hysteria2 一键部署
├── configs/example.yaml          # 示例配置
└── vide.exe                      # CLI 二进制
```

## 许可证 & 引用

本项目基于 **MIT License** 发布。

### 第三方依赖
- **[sing-box](https://github.com/SagerNet/sing-box)** — GPLv3 Licensed, by SagerNet. 本项目生成 sing-box 兼容的 JSON 配置，不直接嵌入 sing-box 代码。
- **[Hysteria2](https://github.com/apernet/hysteria)** — MIT Licensed, by Aperture Internet Laboratory. 用于服务端 Docker 部署。
- **[Clash.Meta / Mihomo](https://github.com/MetaCubeX/mihomo)** — MIT Licensed, by MetaCubeX. 用于 Clash 兼容配置生成。

---

*Built with ❤️ for safe, private networking.*
