# Vibe-Pairing

[English](README.md) | 中文

> **面向 AI 开发工作流的出口路由与网络诊断工具。** 为 AI IDE 与编程 Agent（Claude Code、Cursor、Antigravity、Gemini、ChatGPT、Grok）提供多跳链路矩阵体检、多出口 IP 一致性审计，以及独立的本地加密出口托管。

---

## 概述

主流 AI 开发平台和编程 Agent 对会话出口网络的一致性与信誉要求日益严格（ISP/ASN 归属、OAuth 登录与 API 调用出口 IP 是否一致、人机验证出口一致、IPv6/DNS 泄露等）。

Vibe-Pairing 提供**两种互补工作模式**：

1. **本地路由控制器伴侣模式（推荐）** — 直接配合你现有的本地代理/路由控制器运行（适配多中转、多传输层与双出口分流架构）：
   - 自动发现本地混合代理端口与控制器 IPC 端点（Windows 命名管道 / macOS & Linux Unix Socket / 本地 TCP，免手工配置）。
   - 并发探测全量「中转节点 × 传输协议」链路矩阵（`vibe probe matrix`），自动区分上游出口故障与单一传输通道降级。
   - 端到端核验 AI、人机校验与 OAuth 域名的真实出口 IP 一致性与 ISP 归属（`vibe probe audit`）。
   - 支持按配置幂等合并或还原自定义节点与分流规则（`vibe clash inject/remove`）。
2. **独立隧道模式** — 适合未安装本地路由控制器的环境：
   - 自动生成 JSON/YAML 配置并托管本地隧道子进程，支持 **代理模式**（`127.0.0.1:7891`，无需管理员权限）与 **TUN 模式**（系统级、直连优先分流）。

---

## 架构

```mermaid
graph LR
    subgraph Client["客户端"]
        IDE["AI IDE 与 Agent<br/>(Claude Code / Cursor / Antigravity)"]
        VP["Vibe-Pairing CLI / GUI<br/>(链路矩阵 · 出口审计 · 配置生成)"]
        Ctrl["本地路由控制器<br/>(双出口 / 多传输容灾)"]
        Engine["独立本地隧道<br/>(TUN 或 SOCKS5 :7891)"]
    end

    subgraph Relays["中转层"]
        Relay["多传输加密中转节点<br/>(TCP/TLS 与 UDP/QUIC)"]
    end

    subgraph Exits["出口层"]
        Res["专用静态 / ISP 出口<br/>(AI + OAuth + 验证域)"]
        Fast["标准大带宽出口<br/>(GitHub / 媒体 / 常规流量)"]
    end

    IDE -->|"伴侣模式"| Ctrl
    IDE -->|"独立模式"| Engine
    VP -.->|"Named Pipe / Unix Socket / TCP"| Ctrl
    VP -.->|"进程托管与 OS Job Object"| Engine
    Ctrl --> Relay
    Engine --> Relay
    Relay -->|"AI & OAuth"| Res --> Internet["互联网"]
    Relay -->|"常规流量"| Fast --> Internet
```

---

## 核心功能

### 1. 中转 × 传输链路矩阵体检（`vibe probe matrix`）
自动连接本机运行中的路由控制器（即使默认关闭外部 TCP 端口，也能通过 Windows Named Pipe / Unix Socket 直连），并发探测所有策略组的叶子路径：
- 直观展示每条路径的延迟柱状图、传输类型、当前选中节点（`★`）以及各策略组健康状态（`OK` / `DEGRADED` / `DOWN`）。
- **自动故障隔离**：
  - 专用 AI 出口组全部超时而常规中转组正常 → 提示**上游出口主机或回源链路异常**。
  - 某一种传输方式在全部中转节点上均失败而其他传输正常 → 提示**该传输通道链路受限或降级**。
  - 当前选中节点不可达但组内备线健康 → 提示切换节点或重新测速。

### 2. 多出口一致性与会话审计（`vibe probe audit`）
4 层联合核验你的 AI 流量出口无 IP 漂移、无数据中心误入、无登录/调用分裂：
- **实时出口 IP 实证（`/cdn-cgi/trace`）**：零鉴权直测 `claude.ai`、`challenges.cloudflare.com`、`chatgpt.com`、`grok.com`、`perplexity.ai`，获取边缘节点实际看到的**真实出口 IP、边缘机房（colo）与地区**。
- **核心 AI 端点连通性**：并发实测 `cursor.com`、`antigravity.google`、`gemini.google.com`、`aistudio.google.com`、`generativelanguage.googleapis.com`、`x.ai` 的可达性与延迟。
- **ASN 分类与双出口核验**：查询 AI 出口 IP 的 ASN/ISP 归属，并与默认出口 IP 对比，确认是否为干净 ISP 出口以及是否启用了 **Dual-Exit（AI 与常规大流量解耦）**。
- **OAuth 与 AI 路由对齐核验**：读取控制器实时规则表与策略组当前选中链路，确认所有 AI 域与认证/校验域（`accounts.google.com`、`oauth2.googleapis.com`、`challenges.cloudflare.com`、`auth0.com`、`clerk.com`）100% 收敛到同一叶子节点。
- **IPv6 防泄露检测**：确认非预期的直连 IPv6 已被阻断。

### 3. 配置合并与模板生成
- **幂等增强合并**（`vibe clash inject/remove/status`）：基于 `yaml.v3` 结构化合并增强文件，保留原有自定义节点/策略组/规则，重复执行不覆盖原始 `.bak` 备份，写入异常自动回滚。
- **独立配置生成**（`vibe generate`、`vibe clash generate`）：输出极简 JSON 或 YAML 路由配置。
- **三级路由组**（`vibe groups`）：`Claude Only ⊂ AI Services ⊂ Global Services` 包含层次，覆盖主流 AI 编程工具与 OAuth 关联域。

### 4. 加固版独立运行时与桌面 GUI
- **可靠子进程状态机**：单一 `monitor` goroutine 管理子进程退出、可随时取消的指数退避重连、`0600` 凭据文件权限，以及 OS 级进程隔离（Windows Job Object / Linux `Pdeathsig`）杜绝孤儿进程。
- **跨平台桌面 GUI**：基于 **Wails v3 + Vue 3**（支持中/英/日三语），支持代理模式出口状态自动检测与 TTL 缓存、审计面板与 `vide://` 链接导入导出。

---

## CLI 命令一览

| 命令 | 说明 |
| --- | --- |
| `vibe probe matrix` | 通过本地控制器探测全部中转 × 传输路径并自动归因诊断（支持 `--group`、`--json`） |
| `vibe probe audit` | 多出口一致性与会话审计：实时 trace IP、ASN、双出口、OAuth 对齐、IPv6（支持 `--json`） |
| `vibe probe ai` | 测试 12 个主流 AI 端点连通性（`--via-tunnel`、`--both`、`--proxy`） |
| `vibe probe` | 检测路径 MTU 与当前出口 IP |
| `vibe clash status\|inject\|remove\|generate` | 本地配置自动集成与独立 YAML 配置生成 |
| `vibe generate` | 生成独立 JSON 或 YAML 路由配置（`-f singbox\|clash`、`--merge`） |
| `vibe groups` | 查看三级路由组配置 |
| `vibe check` | 本地五维安全预检（IP / DNS / WebRTC / 时区 / IPv6） |
| `vibe health` | 通过 QUIC 握手检查远端出口节点可达性 |
| `vibe run` | 启动独立本地隧道（`--mode proxy` 或 `--mode tun`） |
| `vibe launch` | 一键流程：启动隧道 → 检测出口 → 安全审计 → 可选时区对齐 → 启动应用 |
| `vibe browser --country <CC>` | 启动禁用 WebRTC 的独立隔离 Chrome 会话 |
| `vibe fix-tz <CC>` | 将系统时区对齐至出口所在地区 |
| `vibe server deploy` | 通过 Docker 或原生二进制部署远端出口节点 |
| `vibe link encode\|decode` | 编解码 `vide://` 分享链接 |
| `vibe api` | 基于 stdin/stdout 的无头 JSON-RPC 接口 |

---

## 快速开始

### 方式一：本地路由控制器伴侣模式（零配置）

本机已运行本地路由控制器时，无需配置文件，直接运行即可自动发现混合代理端口与控制器 IPC 端点：

```bash
# 1. 扫描所有中转 × 传输路径，快速定位链路降级或上游回源异常
vibe probe matrix

# 2. 运行多出口一致性与会话审计
vibe probe audit

# 3. 直连 vs 本地代理对比测试 12 个主流 AI 端点
vibe probe ai --both

# 4. （可选）向当前配置幂等合并或还原自定义出口节点
vibe clash status
vibe clash inject --config ~/.vibe-pairing/config.yaml
vibe clash remove
```

> 提示：`vibe probe matrix` 和 `vibe probe audit` 均支持 `--json` 输出以便脚本或 Agent 调用；使用显式 TCP 控制器时可传 `--controller http://127.0.0.1:9090 --secret <secret>`。

### 方式二：独立隧道模式

#### 1. 部署远端出口节点（可选）
```bash
# Linux
vibe server deploy --port 443 --password "<your-secret-password>"

# Windows（管理员 PowerShell）
.\vibe.exe server deploy --port 443 --password "<your-secret-password>"
```
*完整端口映射、DDNS、防火墙与后台服务配置见 [docs/SERVER_DEPLOY_ZH.md](docs/SERVER_DEPLOY_ZH.md)。*

#### 2. 启动本地隧道
```bash
cp configs/example.yaml ~/.vibe-pairing/config.yaml

# 代理模式（127.0.0.1:7891 SOCKS5+HTTP，无需管理员权限）
vibe run --config ~/.vibe-pairing/config.yaml --mode proxy
export HTTPS_PROXY=socks5://127.0.0.1:7891

# 或 TUN 模式（系统级直连优先分流，需管理员权限，带加密 DNS）
vibe run --config ~/.vibe-pairing/config.yaml --mode tun

# 出口与 AI 连通性校验
vibe check
vibe probe ai --via-tunnel
```

### TUN 模式 vs 代理模式对比

| 能力 | TUN 模式 | 代理模式（GUI 默认） |
| --- | --- | --- |
| 流量范围 | 系统级（直连优先：仅启用路由组走出口） | 仅读取 `HTTPS_PROXY` 的应用 |
| 进程名规则 | ✅ 完整捕获（自动排除本机与内网 IP） | ❌ 仅按域名规则 |
| DNS 隐私 | ✅ Fake-IP + 加密远端 DoH | ⚠️ 按设计禁用 Fake-IP，使用系统 DNS |
| IPv6 控制 | ✅ 路由层拦截 | ❌ 系统 IPv6 绕过代理 |
| 管理员权限 | 需要 | 不需要 |
| 已有 VPN 共存 | ⚠️ 可能与其他 TUN 网卡冲突 | ✅ 安全 |

---

## 安全设计与当前边界

| 能力 | 状态 | 说明 |
| --- | --- | --- |
| 多出口与 OAuth 一致性验证 | ✅ 已实现 | 实时 `/cdn-cgi/trace` 出口 IP 实证 + 控制器规则/叶子对齐（`vibe probe audit`） |
| 链路与传输故障自动隔离 | ✅ 已实现 | 并发延迟矩阵 + 上游出口/单传输通道诊断（`vibe probe matrix`） |
| 防孤儿进程 | ✅ 已实现 | Windows Job Object（`KILL_ON_JOB_CLOSE`）与 Linux `Pdeathsig` |
| 凭据配置文件权限 | ✅ 已实现 | 运行时生成的隧道配置与备份文件均使用 `0600` 权限 |
| DNS 与 IPv6 防泄露（TUN） | ✅ 已实现 | Fake-IP + 加密远端 DoH/DoT + 路由级 IPv6 阻断 |
| WebRTC 防护 | ⚠️ 基础 | 提供独立参数启动 Chrome（`vibe browser`），不含深度 Canvas/WebGL 伪装 |
| 防火墙级 Kill Switch | 🚧 规划中 | 状态机原型位于 `internal/security/killswitch.go`，尚未接入实时隧道与 GUI |
| `vide://` 分享链接 | ⚠️ 轻量混淆 | 为易用性使用内置 AES-GCM 密钥，请仅通过端到端加密聊天工具分享 |

---

## 从源码构建

需要 **Go 1.26+**（仅编译桌面 GUI 时额外需要 **Node 20+** 与 **Wails v3**）：

```bash
# CLI
go test ./... -count=1
go build -o vibe ./cmd/vibe/

# 桌面 GUI（可选）
cd gui/vibe-pairing-gui
wails3 generate bindings -clean=true -ts
cd frontend && npm ci && npm run build
```

---

## 项目结构

```text
cmd/vibe/
  main.go                      CLI 主入口与核心子命令
  probe_clash.go               `vibe probe matrix` 与 `vibe probe audit` 实现
internal/
  config/
    types.go                   UserConfig、VideLink、三级 ProxyGroups
    generator.go               独立 JSON 配置生成器（TUN / 代理模式）
    clash.go                   YAML 配置生成与合并
    clash_verge.go             本地控制器配置自动发现与幂等合并
  probe/
    mihomo.go                  控制器 REST 客户端与运行时自动发现
    mihomo_dial_*.go           Windows 重叠 I/O 命名管道与 Unix Socket 拨号器
    matrix.go                  多中转 × 多传输矩阵探测与自动诊断
    consistency.go             多出口 trace 实证、ASN 与 OAuth 对齐审计
    outbound.go                出口 IP 与地理/ASN 探测（直连 & SOCKS5）
    health.go                  QUIC 握手健康探测
    mtu.go                     路径 MTU 探测
  runtime/
    tunnel.go                  加固版子进程状态机与自动重连
    runtime.go                 外部运行时二进制管理
    launch.go                  一键启动流水线
    api.go                     无头 JSON-RPC 接口
    os_*.go                    OS 级进程隔离（Windows Job Object / Linux Pdeathsig）
  security/
    audit.go                   本地五维预检审计
    browser.go                 反 WebRTC Chrome 启动器与时区辅助
    killswitch.go              实验性 Kill Switch 状态机
  server/
    deploy.go                  远端节点 Docker/原生部署与 STUN/NAT 检测
gui/vibe-pairing-gui/          Wails v3 + Vue 3 桌面客户端
configs/example.yaml           脱敏配置模板
docs/                          部署指南与技术路线图
```

---

## 许可证

MIT License — 详见 [LICENSE](LICENSE)。

### 第三方组件声明
本项目仅通过配置文件、REST/IPC 接口或外部子进程方式与以下开源网络运行时协作，不导入或嵌入任何 GPL 源码：
- `sing-box`（GPLv3）— 独立模式下的外部运行时二进制。
- `Mihomo`（MIT）— 兼容的本地路由控制器 API 与 YAML 格式。
- `Hysteria`（MIT）— 可选远端 QUIC 服务端运行时。
