# Vibe-Pairing v0.7.2 — 服务端部署指南

本指南适用于搭建 Vibe-Pairing Hysteria2 服务节点。部署完成后，对端用户可通过 `vibe run` 命令或 GUI 连接至该节点。

---

## 前提条件

| 要求 | 说明 |
|------|------|
| 公网 IP | 必须，见下方网络检测 |
| 开放端口 | UDP 443 + TCP 443（入站） |
| 操作系统 | Windows 10/11、Ubuntu 20.04+ 或 Debian 11+ |
| 权限 | 管理员 / root |

### 确认你的网络类型

在浏览器中访问 <https://ipinfo.io>，记录显示的 IP 地址。

| IP 对比 | 网络类型 | 操作 |
|---------|---------|------|
| 与本机 IP 相同 | 公网 IP ✅ | 直接进行第二步 |
| 不同，本机是 `192.168.x.x` | 家庭 NAT | 需配置路由器端口映射（见第四步） |
| 本机 IP 以 `100.x` / `10.x` 开头 | 运营商 NAT（CGNAT） | 联系运营商申请公网 IP |

---

## 第一步：下载 Vibe CLI

从 [GitHub Releases（最新版）](https://github.com/alainchen/Vibe-Pairing/releases/latest) 下载最新版本。

**Windows：** 下载 `vibe-windows-amd64.exe` 和 `sing-box-windows-amd64.exe`，将两个文件放入 `C:\vibe\` 目录。

**Linux：**

```bash
curl -fsSL https://github.com/alainchen/Vibe-Pairing/releases/latest/download/vibe-linux-amd64 \
  -o /usr/local/bin/vibe
chmod +x /usr/local/bin/vibe
```

---

## 第二步：部署服务端

以管理员 / root 身份运行以下命令。

**Windows（以管理员身份打开 PowerShell）：**

```powershell
cd C:\vibe
.\vibe.exe server deploy --port 443 --password "你设定的密码"
```

**Linux：**

```bash
vibe server deploy --port 443 --password "你设定的密码"
```

命令执行后会输出以下连接信息。**请将这些信息发给客户端用户：**

```
Server:   <你的公网 IP>
Port:     443
Password: 你设定的密码
SNI:      www.microsoft.com
```

也可以生成加密分享链接（通过端对端加密聊天发送）：

```bash
vibe link encode --server <IP> --port 443 --password "你设定的密码"
# 输出: vide://eyJz...
```

---

## 第三步：配置防火墙

**Windows：**

```powershell
# 以管理员身份运行
netsh advfirewall firewall add rule name="Vibe UDP 443" dir=in action=allow protocol=UDP localport=443
netsh advfirewall firewall add rule name="Vibe TCP 443" dir=in action=allow protocol=TCP localport=443
```

**Linux（UFW）：**

```bash
ufw allow 443/udp && ufw allow 443/tcp && ufw reload
```

> **云服务器用户**（腾讯云、阿里云、AWS 等）：除操作系统防火墙外，还需在云控制台的**安全组**中单独放行 UDP 443 入站规则。

---

## 第四步：路由器端口映射（家庭宽带必须）

如果你处于家用路由器后面：

1. 登录路由器管理界面（通常为 `http://192.168.1.1`）
2. 找到**端口映射** / **端口转发** / **Virtual Server** 功能
3. 添加规则：
   - **外部端口：** 443
   - **内部 IP：** 本机局域网 IP（Windows 运行 `ipconfig` 查看 IPv4 地址）
   - **内部端口：** 443
   - **协议：** UDP + TCP

> **重要：** Hysteria2 使用 QUIC（UDP）协议。仅映射 TCP 无法正常工作。

**动态 IP：** 如果你的公网 IP 会变动，建议在路由器上配置 DDNS，或使用 [DuckDNS](https://www.duckdns.org/)（免费）。将 DDNS 域名发给客户端用户即可。

---

## 第五步：配置开机自启（Windows）

为避免重启后服务中断，使用 [NSSM](https://nssm.cc/download) 将 sing-box 注册为 Windows 服务：

```powershell
# 将 nssm.exe 放入 C:\vibe\
.\nssm.exe install VibePairing "C:\vibe\sing-box.exe" "run -c C:\vibe\server-config.json"
.\nssm.exe set VibePairing AppDirectory "C:\vibe"
Start-Service VibePairing
```

---

## 验证部署结果

```powershell
# Windows：确认 UDP 端口正在监听
netstat -ano | findstr ":443"
# 正常输出：UDP    0.0.0.0:443    *:*
```

```bash
# Linux：确认 UDP 端口正在监听
ss -ulnp | grep 443
docker logs vibe-server -f   # 使用 Docker 模式时
```

---

## 常见问题排查

| 现象 | 可能原因 | 解决方案 |
|------|---------|---------|
| 连接超时 | UDP 443 被拦截 | 检查防火墙和路由器端口映射 |
| 握手失败 | sing-box 未运行 | 执行 `Get-Service VibePairing` 或重启服务 |
| 连接后立刻断开 | 密码错误 | 确认密码与客户端配置一致（注意 `user:password` 格式） |
| 客户端 IP 未变化 | 路由配置错误 | 检查服务端 sing-box 路由规则 |
| 延迟高或不稳定 | 运营商对 UDP 443 限速 | 尝试改用 8443 或 50000 端口 |
| 运营商封锁跨境 UDP | DPI 过滤 | 客户端使用 Clash 链式代理（`dialer-proxy`） |

### 服务端诊断脚本（仅 Windows）

在 Windows 服务器上运行诊断脚本，一键检查所有连接前提：

```powershell
powershell -ExecutionPolicy Bypass -File server\server-diag.ps1
```

检查项目：Hysteria2 进程、UDP 443 监听、Windows 防火墙、网络接口、公网 IP、NAT 拓扑、UDP 自测试。

> **注意：** 该脚本仅适用于 Windows 服务器。Linux 用户请使用 `ss -ulnp | grep 443` 和 `ufw status` 手动检查。
