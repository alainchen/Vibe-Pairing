# Server Deployment Guide: Friend's Windows PC

> 如何在朋友家的 Windows 电脑上部署 Vibe-Pairing 服务端

## 前提条件

- 朋友家有公网 IP **或** 路由器支持端口映射
- Windows 10/11 电脑（长期开机）
- 管理员权限

---

## 当前痛点 (v0.6.x)

> [!WARNING]
> 以下步骤对非技术人员来说仍然很困难。v0.8.0 目标是做成一键安装包。

| 步骤 | 难度 | 说明 |
| --- | --- | --- |
| 下载 Hysteria2 | 🟢 简单 | `vibe server deploy` 自动下载 |
| 生成证书 | 🟢 简单 | 自动完成 |
| 开路由器端口 | 🔴 难 | 每个路由器界面不同 |
| 开 Windows 防火墙 | 🟡 中等 | 需要管理员 CMD |
| 配置 DDNS | 🔴 难 | 如果没有固定公网 IP |
| 开机自启 | 🟡 中等 | 可以用计划任务 |

---

## 步骤一：检查网络环境

### 确认公网 IP

在朋友电脑上打开浏览器访问 <https://ipinfo.io> ，记下 IP 地址。

或者直接用 Vibe-Pairing 自动检测（推荐）：

```bash
vibe server check --port 443
# 自动检测: 公网IP / NAT类型 / CGNAT / 防火墙 / STUN自检 / UPnP
```

然后在 CMD 中运行：

```cmd
ipconfig | findstr "IPv4"
```

**对比**：
- 如果 `ipinfo.io` 的 IP == `ipconfig` 的 IP → 有公网 IP ✅
- 如果不同 → 在 NAT 后面，需要端口映射 ⚠️

### 运营商 NAT 类型

| 情况 | 方案 |
| --- | --- |
| 有公网 IP | 直接用 |
| 运营商 NAT (100.x.x.x / 10.x.x.x) | 打电话给运营商要公网 IP，或用内网穿透 |
| 光猫桥接模式 | 路由器拨号后通常有公网 IP |

---

## 步骤二：部署 Hysteria2 服务端

```cmd
REM 在朋友电脑上运行
vibe.exe server deploy --mode native --port 443
```

输出会显示：

```text
Server:   x.x.x.x
Port:     443
Password: xxxxxxxxxx
SNI:      www.microsoft.com
```

**记住这三个值**：Server IP、Port、Password。

---

## 步骤三：开防火墙端口

```cmd
REM 以管理员身份运行 CMD
netsh advfirewall firewall add rule name="Vibe-Pairing Hysteria2" dir=in action=allow protocol=UDP localport=443
netsh advfirewall firewall add rule name="Vibe-Pairing Hysteria2 TCP" dir=in action=allow protocol=TCP localport=443
```

---

## 步骤四：路由器端口映射

1. 登录路由器管理界面（通常 192.168.1.1 或 192.168.0.1）
2. 找到 **端口映射** / **端口转发** / **Virtual Server**
3. 添加规则：
   - 外部端口: 443
   - 内部 IP: 朋友电脑的局域网 IP
   - 内部端口: 443
   - 协议: **UDP + TCP**

> [!IMPORTANT]
> **必须映射 UDP 端口**。Hysteria2 是 QUIC/UDP 协议，只映射 TCP 不行。

---

## 步骤五：配置 DDNS（如果 IP 会变）

如果朋友的公网 IP 不是固定的（大部分家庭宽带都不固定），需要 DDNS：

| 免费 DDNS 服务 | 说明 |
| --- | --- |
| [DuckDNS](https://www.duckdns.org/) | 最简单，支持自动更新 |
| [No-IP](https://www.noip.com/) | 需要每月手动确认 |
| 路由器内置 DDNS | 华硕/网件路由器自带 |

设置好 DDNS 后，把域名填入客户端配置替代 IP。

---

## 步骤六：开机自启

```cmd
REM 创建计划任务，开机自动启动 Hysteria2
schtasks /create /tn "VibePairingServer" /tr "C:\Users\<username>\.vibe-pairing\server\hysteria.exe server -c C:\Users\<username>\.vibe-pairing\server\config.yaml" /sc onstart /ru SYSTEM
```

---

## 步骤七：客户端配置

在你的电脑上编辑 `configs/my-config.yaml`：

```yaml
private_node:
  server: "朋友的公网IP或DDNS域名"
  port: 443
  password: "步骤二生成的密码"
  sni: "www.microsoft.com"
  insecure: true    # 自签证书需要
```

---

## 验证

```bash
# 1. 先检查连通性 (Debug 页面或 CLI)
vibe health --server 朋友IP --port 443

# 2. 如果通了，启动隧道
vibe run --config my-config.yaml

# 3. 检查 IP
curl ipinfo.io
# 应该显示朋友家的 IP
```

---

## 常见问题

| 症状 | 原因 | 解决 |
| --- | --- | --- |
| 连接超时 | UDP 端口没开 | 运行 `vibe server check --port 443` 自动诊断 |
| TLS 握手失败 | SNI 配错 | 确认 sni 是 www.microsoft.com |
| 连上但断线 | 运营商 QoS 限速 UDP | 换端口 (8443/50000) |
| IP 没变 | 隧道没走 L2 | 检查 sing-box 配置的 detour |
| DNS 泄漏 | DNS 走了本地 ISP | 确认 DNS 配置使用 DoH (v0.6.0 已默认) |

---

## v1.0 目标：一键安装包

```text
未来体验:
  1. 朋友下载 vibe-server-setup.exe
  2. 双击安装，自动配置防火墙 + 开机自启
  3. 弹出二维码 → 你用 GUI 扫码导入
  4. 结束
```
