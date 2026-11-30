# Vibe-Pairing

[English](README.md) | 中文

> **专为 Vibe Coding 打造。** 面向 AI 开发者的住宅 IP 分流、链路诊断与防风控伴侣——覆盖 Claude Code、Cursor、Antigravity、Gemini、ChatGPT、Grok 等主流 AI 服务，支持 Clash/Mihomo 中转矩阵体检、多出口防风控一致性审计，以及无 Clash 环境下的独立 `sing-box` 隧道。

---

## 概述

主流 AI 平台和编程 Agent 对出口 IP 的风控日益严格（住宅 vs 机房 ASN、OAuth 登录与 API 调用 IP 是否一致、Cloudflare 人机验证出口一致、IPv6/DNS 泄露等）。

Vibe-Pairing 支持**两种互补工作模式**：

1. **Clash / Mihomo 伴侣模式（推荐）** — 直接配合你现有的 Clash Verge Rev / Mihomo 体系工作（天然适配多跳板 VLESS-Reality / AnyTLS / Hysteria2 + 家宽回源 + 双出口分流架构）：
   - 自动发现 Clash Verge Rev 的 `mixed-port` 与 Mihomo 控制器（Windows 命名管道 / macOS & Linux Unix Socket / TCP，免手工配置）。
   - 并发探测全量「中转机 × 协议」链路矩阵（`vibe probe matrix`），自动区分家宽回源断流与单协议被限速。
   - 端到端核验 AI + Cloudflare + OAuth 真实出口 IP 一致性与住宅属性（`vibe probe audit`）。
   - 可选幂等注入/卸载私有 Hysteria2 节点与增强规则（`vibe clash inject/remove`）。
2. **独立 `sing-box` 隧道模式** — 适合未安装 Clash/Mihomo 的受限环境：
   - 自动生成 `sing-box` 配置并托管子进程，支持 **代理模式**（`127.0.0.1:7891`，无需管理员）与 **TUN 模式**（系统级、直连优先分流）。

---

## 架构

```mermaid
graph LR
    subgraph Client["客户端"]
        IDE["AI IDE 与 Agent<br/>(Claude Code / Cursor / Antigravity)"]
        VP["Vibe-Pairing CLI / GUI<br/>(链路矩阵 · 出口审计 · 配置生成)"]
        Clash["Clash Verge Rev / Mihomo<br/>(双出口 / 多协议容灾)"]
        SB["sing-box (独立模式)<br/>(TUN 或 SOCKS5 :7891)"]
    end

    subgraph Relays["传输 / 中转层"]
        Relay["多协议跳板节点<br/>(VLESS-Reality / AnyTLS / Hysteria2)"]
    end

    subgraph Exits["出口层"]
        Res["原生住宅 IP 出口<br/>(AI + OAuth + Cloudflare)"]
        Fast["跳板直出公网<br/>(流媒体 / GitHub / 常规流量)"]
    end

    IDE -->|"伴侣模式"| Clash
    IDE -->|"独立模式"| SB
    VP -.->|"Named Pipe / Unix Socket / TCP"| Clash
    VP -.->|"进程托管与 OS Job Object"| SB
    Clash --> Relay
    SB --> Relay
    Relay -->|"AI & OAuth"| Res --> Internet["互联网"]
    Relay -->|"常规大流量"| Fast --> Internet
```

---

## 核心功能

### 1. 中转 × 协议链路矩阵体检（`vibe probe matrix`）
自动连上本机运行中的 Mihomo 内核（即使 Clash Verge 默认关闭外部 TCP 控制器，也能通过 Windows Named Pipe / Unix Socket 直连），并发探测所有策略组的叶子节点：
- 直观展示每条路径的延迟柱状图、协议类型（`VLESS` / `AnyTLS` / `Hysteria2` 等）、当前选中节点（`★`）以及各策略组状态（`OK` / `DEGRADED` / `DOWN`）。
- **自动故障归因诊断**：
  - 住宅/AI 专属组全部超时而直出组正常 → 精准提示**上游家宽主机或回源隧道（如 WireGuard）中断**。
  - 某一协议在全部跳板上均失败而其他协议正常 → 提示**该协议遭遇运营商 QoS / DPI 干扰**。
  - 当前选中节点失效但组内备线健康 → 提示切换节点或触发测速。

### 2. 多出口一致性与防风控审计（`vibe probe audit`）
4 层联合验证你的 AI 出口不存在 IP 漂移、机房 IP 误入或登录/调用分裂：
- **实时出口 IP 实证（`/cdn-cgi/trace`）**：零鉴权、零封号风险直测 `claude.ai`、`challenges.cloudflare.com`、`chatgpt.com`、`grok.com`、`perplexity.ai`，直接获取对方边缘节点看到的**真实出口 IP、机房代号（colo）与国家**。
- **非 Cloudflare AI 端点连通性**：并发实测 `cursor.com`、`antigravity.google`、`gemini.google.com`、`aistudio.google.com`、`generativelanguage.googleapis.com`、`x.ai` 的可达性与延迟。
- **住宅 ISP 与双出口解耦核验**：查询 AI 出口 IP 的 ASN/ISP 判定是否为住宅宽带，并与兜底直出 IP 对比，确认是否处于 **Dual-Exit（AI 住宅与常规流量解耦）** 状态。
- **OAuth 与 AI 路由对齐核验**：读取 Mihomo 实时规则表与策略组当前选中链路，确认所有 AI 域与认证/校验域（`accounts.google.com`、`oauth2.googleapis.com`、`challenges.cloudflare.com`、`auth0.com`、`clerk.com`）100% 收敛到同一叶子节点。
- **IPv6 防泄露检测**：确认直连 IPv6 已被阻断。

### 3. Clash Verge 集成与配置生成
- **幂等增强注入**（`vibe clash inject/remove/status`）：基于 `yaml.v3` 结构化合并每订阅增强文件，保留用户原有自定义节点/策略组/规则，重复注入不覆盖原始 `.bak` 备份，写入失败自动回滚。
- **独立 Clash 配置**（`vibe clash generate`）：生成极简独立 Mihomo YAML 配置。
- **三级代理组**（`vibe groups`）：`Claude Only ⊂ AI Services ⊂ Global Services` 包含层次，内置 Claude、OpenAI/ChatGPT、Grok/xAI、Gemini/Antigravity/AI Studio、Cursor、Copilot 以及 OAuth/Cloudflare 关联域。

### 4. 独立 `sing-box` 隧道与桌面 GUI
- **加固的隧道状态机**：单一 `monitor` goroutine 管理子进程退出（消除双 `cmd.Wait()` 竞态）、可随时取消的指数退避重连、`0600` 密钥配置权限、以及 OS 级进程隔离（Windows Job Object / Linux `Pdeathsig`）杜绝孤儿进程。
- **跨平台桌面 GUI**：基于 **Wails v3 + Vue 3**（支持中/英/日三语），支持代理模式出口 IP 自动检测与 TTL 缓存、安全审计面板与 `vide://` 分享码导入导出。

---

## CLI 命令一览

| 命令 | 说明 |
| --- | --- |
| `vibe probe matrix` | 探测 Clash/Mihomo 全部中转 × 协议路径并自动诊断故障（支持 `--group`、`--json`） |
| `vibe probe audit` | 多出口一致性与防风控审计：实时 trace IP、住宅 ASN、双出口、OAuth 对齐、IPv6（支持 `--json`） |
| `vibe probe ai` | 测试 12 个主流 AI 服务连通性（`--via-tunnel`、`--both`、`--proxy`） |
| `vibe probe` | 检测路径 MTU 与当前出口 IP |
| `vibe clash status\|inject\|remove\|generate` | Clash Verge 自动集成与独立 Mihomo 配置生成 |
| `vibe generate` | 生成 `sing-box` JSON 或 Clash YAML（`-f singbox\|clash`、`--merge`） |
| `vibe groups` | 查看三级代理组配置 |
| `vibe check` | 本地五维安全预检（IP / DNS / WebRTC / 时区 / IPv6） |
| `vibe health` | 通过 QUIC 握手检查远端 Hysteria2 节点在线状态 |
| `vibe run` | 启动独立 `sing-box` 隧道（`--mode proxy` 或 `--mode tun`） |
| `vibe launch` | 一键流程：启动隧道 → 检测出口 → 安全审计 → 可选时区对齐 → 启动应用 |
| `vibe browser --country <CC>` | 启动禁用 WebRTC 的独立隔离 Chrome 会话 |
| `vibe fix-tz <CC>` | 将系统时区对齐至出口所在地区 |
| `vibe server deploy` | 一键部署 Hysteria2 服务端（Docker 或原生二进制） |
| `vibe link encode\|decode` | 编解码 `vide://` 分享链接 |
| `vibe api` | 基于 stdin/stdout 的无头 JSON-RPC 接口 |

---

## 快速开始

### 方式一：配合 Clash Verge Rev / Mihomo 使用（零配置）

本机已运行 Clash Verge Rev（或 Mihomo）时，无需任何配置文件，直接运行即可自动发现 `mixed-port` 与控制器管道/套接字：

```bash
# 1. 扫描所有中转机 × 协议路径，立刻定位协议限速或家宽回源异常
vibe probe matrix

# 2. 运行多出口一致性与防风控全量审计
vibe probe audit

# 3. 直连 vs 代理对比测试 12 个主流 AI 服务
vibe probe ai --both

# 4. （可选）向 Clash Verge 当前订阅幂等注入私有 Hysteria2 节点
vibe clash status
vibe clash inject --config my-config.yaml
vibe clash remove
```

> 提示：`vibe probe matrix` 和 `vibe probe audit` 均支持 `--json` 输出以便脚本或 MCP Agent 调用；使用远程/TCP 控制器时可传 `--controller http://127.0.0.1:9090 --secret <secret>`。

### 方式二：无 Clash 环境下的独立 `sing-box` 模式

#### 1. 部署远端 Hysteria2 节点（可选）
```bash
# Linux
vibe server deploy --port 443 --password "你设定的密码"

# Windows（管理员 PowerShell）
.\vibe.exe server deploy --port 443 --password "你设定的密码"
```
*完整端口映射、DDNS、防火墙与后台服务配置见 [docs/SERVER_DEPLOY_ZH.md](docs/SERVER_DEPLOY_ZH.md)。*

#### 2. 启动本地隧道
```bash
cp configs/example.yaml my-config.yaml

# 代理模式（127.0.0.1:7891 SOCKS5+HTTP，无需管理员，适合受限网络）
vibe run --config my-config.yaml --mode proxy
export HTTPS_PROXY=socks5://127.0.0.1:7891

# 或 TUN 模式（系统级直连优先分流，需管理员权限，带 Fake-IP 防 DNS 泄露）
vibe run --config my-config.yaml --mode tun

# 安全预检与 AI 连通性测试
vibe check
vibe probe ai --via-tunnel
```

### TUN 模式 vs 代理模式对比

| 安全能力 | TUN 模式 | 代理模式（GUI 默认） |
| --- | --- | --- |
| 流量覆盖 | 系统级（直连优先：仅启用策略组走隧道） | 仅读取 `HTTPS_PROXY` 的应用 |
| 进程名分流 | ✅ 完整捕获（自动排除本机与内网 IP） | ❌ 仅按域名规则 |
| DNS 防泄露 | ✅ Fake-IP + 加密远端 DoH | ⚠️ 按设计禁用 Fake-IP，系统 DNS 对 ISP 可见 |
| IPv6 拦截 | ✅ 路由层拦截 | ❌ 系统 IPv6 绕过代理 |
| 管理员权限 | 需要 | 不需要 |
| 受限网络兼容性 | ⚠️ 可能与已有 TUN/VPN 冲突 | ✅ 安全 |

---

## 安全设计与当前边界

| 能力 | 状态 | 说明 |
| --- | --- | --- |
| 多出口与 OAuth 一致性验证 | ✅ 已实现 | 实时 `/cdn-cgi/trace` 出口 IP 实证 + Mihomo 规则/叶子对齐（`vibe probe audit`） |
| 跳板/协议故障自动诊断 | ✅ 已实现 | Mihomo 全路径并发测速 + 回源断流/单协议限速诊断（`vibe probe matrix`） |
| 防孤儿进程 | ✅ 已实现 | Windows Job Object（`KILL_ON_JOB_CLOSE`）与 Linux `Pdeathsig` |
| 敏感配置文件权限 | ✅ 已实现 | 运行时生成的隧道配置与 Clash 备份文件均使用 `0600` 权限 |
| DNS 与 IPv6 防泄露（TUN） | ✅ 已实现 | Fake-IP + 远端加密 DoH/DoT + 路由级 IPv6 阻断 |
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
    generator.go               sing-box 1.12+ JSON 生成器（TUN / 代理模式）
    clash.go                   Clash/Mihomo YAML 生成与合并
    clash_verge.go             Clash Verge Rev 自动发现与幂等增强注入
  probe/
    mihomo.go                  Mihomo REST 客户端与 Clash Verge 运行时自动发现
    mihomo_dial_*.go           Windows 重叠 I/O 命名管道与 Unix Socket 拨号器
    matrix.go                  多跳板 × 多协议矩阵探测与自动诊断
    consistency.go             多出口 trace 实证、住宅 ASN 与 OAuth 对齐审计
    outbound.go                出口 IP 与地理/ASN 探测（直连 & SOCKS5）
    health.go                  Hysteria2 QUIC 握手健康探测
    mtu.go                     路径 MTU 探测
  runtime/
    tunnel.go                  加固版 sing-box 子进程生命周期与自动重连
    runtime.go                 sing-box 二进制管理
    launch.go                  一键启动流水线
    api.go                     无头 JSON-RPC 接口
    os_*.go                    OS 级进程隔离（Windows Job Object / Linux Pdeathsig）
  security/
    audit.go                   本地五维安全审计
    browser.go                 反 WebRTC Chrome 启动器与时区辅助
    killswitch.go              实验性 Kill Switch 状态机
  server/
    deploy.go                  Hysteria2 Docker/原生一键部署与 STUN/NAT 检测
gui/vibe-pairing-gui/          Wails v3 + Vue 3 桌面客户端
configs/example.yaml           配置示例模板
docs/                          服务端部署文档与技术路线图
```

---

## 许可证

MIT License — 详见 [LICENSE](LICENSE)。

### 第三方致谢
- **[sing-box](https://github.com/SagerNet/sing-box)** — GPLv3，SagerNet 出品。本项目仅作为外部二进制调用，不导入或嵌入任何 GPL 源码。
- **[Hysteria2](https://github.com/apernet/hysteria)** — MIT，Aperture Internet Laboratory 出品。
- **[Mihomo (Clash.Meta)](https://github.com/MetaCubeX/mihomo)** — MIT，MetaCubeX 出品。
