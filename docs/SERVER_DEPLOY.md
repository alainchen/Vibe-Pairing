# Vibe-Pairing v0.6.8 服务端部署指南

> 适用于：你朋友的服务器（Windows 或 Linux），需要一个公网 IP

---

## Windows 部署（推荐，无需 Docker）

### 第一步：下载 vibe CLI 和 sing-box

从 [GitHub Releases v0.6.8](https://github.com/AlainChen/Vibe-Pairing/releases/tag/v0.6.8) 下载：
- `vibe-windows-amd64.exe` → 改名为 `vibe.exe`，放到 `C:\vibe\`
- `sing-box-windows-amd64.exe` → 改名为 `sing-box.exe`，放到 `C:\vibe\`

### 第二步：生成服务端配置

用管理员身份打开 PowerShell：

```powershell
cd C:\vibe
.\vibe.exe server deploy --port 443 --password "你设定的密码"
```

这会生成 `C:\vibe\server-config.json`，并尝试启动 sing-box。

### 第三步：作为 Windows 服务运行（开机自启）

下载 [NSSM](https://nssm.cc/download)（`nssm.exe` 放到 `C:\vibe\`）：

```powershell
# 注册为 Windows 服务
.\nssm.exe install VibePairing "C:\vibe\sing-box.exe" "run -c C:\vibe\server-config.json"
.\nssm.exe set VibePairing AppDirectory "C:\vibe"
Start-Service VibePairing
```

### 第四步：验证运行

```powershell
# 查看服务状态
Get-Service VibePairing

# 查看 UDP 端口是否在监听
netstat -ano | findstr ":443"
```

### 第五步：开放防火墙

```powershell
# 管理员身份运行
netsh advfirewall firewall add rule name="Vibe UDP 443" dir=in action=allow protocol=UDP localport=443
netsh advfirewall firewall add rule name="Vibe TCP 443" dir=in action=allow protocol=TCP localport=443
```

> ⚠️ 如果服务器是云服务商（腾讯云、阿里云等），还需在**安全组**里放行 UDP/TCP 443。

---

## Linux 部署（Docker 方式）

### 前提条件

- Ubuntu 20.04+ / Debian 11+
- 公网 IP，**UDP 443 端口开放**
- 安装了 Docker

安装 Docker（如未安装）：
```bash
curl -fsSL https://get.docker.com | sh
```

## 第三步：验证服务正常运行

```bash
# 查看容器状态（应显示 Up）
docker ps | grep vibe

# 查看实时日志
docker logs vibe-server -f

# 确认 UDP 443 在监听
ss -ulnp | grep 443
```

**正常输出示例：**
```
UNCONN 0  0  0.0.0.0:443  0.0.0.0:*  users:(("sing-box",pid=1234,...))
```

---

## 第四步：开放防火墙

```bash
# UFW（Ubuntu 默认）
ufw allow 443/udp
ufw allow 443/tcp
ufw reload

# iptables 方式
iptables -A INPUT -p udp --dport 443 -j ACCEPT
```

> ⚠️ 云服务商（腾讯云、阿里云、AWS）还需要在**安全组**里单独放行 UDP 443。

---

## 常见问题排查

| 问题 | 检查命令 |
|------|---------|
| 容器没起来 | `docker logs vibe-server` |
| UDP 没在监听 | `ss -ulnp \| grep 443` |
| 防火墙拦截 | `ufw status` 或云控制台安全组 |
| sing-box 崩溃 | `docker restart vibe-server` |

---

## 客户端连接信息

部署完成后，把以下信息发给 Alain：

```
服务器 IP:  <你的VPS公网IP>
端口:       443
密码:       <你设定的密码>
SNI:        www.microsoft.com
```

或者用 vibe link 生成加密分享链接：

```bash
# 在服务端生成分享链接
vibe link encode --server <IP> --port 443 --password "密码"
# 输出: vide://eyJz...

# Alain 在客户端导入
vibe link decode "vide://eyJz..."
```
