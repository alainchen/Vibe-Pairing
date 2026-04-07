# Vibe-Pairing v0.6.8 服务端部署指南

> 📌 **受众**：要帮 Alain 搭建服务器的朋友
> 📌 **效果**：帮 Alain 提供一个私人出口节点，供 `vibe run` 连接使用

---

## 第一步：确认你的网络环境

在你的电脑/服务器上打开浏览器访问 <https://ipinfo.io>，记下显示的 IP。

| 情况 | 你的网络类型 | 后续步骤 |
|------|-------------|---------|
| 有公网 IP（IP 和路由器一致） | 直连 ✅ | 跳到第二步 |
| IP 是 `100.x.x.x` / `10.x.x.x` | 运营商 NAT ⚠️ | 打电话给运营商申请公网 IP |
| 有路由器，IP 不同 | 家庭 NAT | 需要路由器端口映射（见下方） |

---

## 第二步：下载并运行服务端

### Windows（推荐）

从 [GitHub Releases v0.6.8](https://github.com/AlainChen/Vibe-Pairing/releases/tag/v0.6.8) 下载：
- `vibe-windows-amd64.exe` → 改名 `vibe.exe`
- `sing-box-windows-amd64.exe` → 改名 `sing-box.exe`

两个文件放同一目录（如 `C:\vibe\`），以 **管理员身份** 打开 PowerShell：

```powershell
cd C:\vibe
.\vibe.exe server deploy --port 443 --password "你自己设的密码"
```

输出中会显示：
```
Server:   你的公网IP
Port:     443
Password: 你自己设的密码
```

**把这三行发给 Alain**。

### Linux（有 Docker）

```bash
curl -fsSL https://github.com/AlainChen/Vibe-Pairing/releases/download/v0.6.8/vibe-linux-amd64 \
  -o /usr/local/bin/vibe && chmod +x /usr/local/bin/vibe

vibe server deploy --port 443 --password "你自己设的密码"
```

---

## 第三步：开放防火墙

### Windows 防火墙

```powershell
# 管理员 PowerShell 运行
netsh advfirewall firewall add rule name="Vibe UDP 443" dir=in action=allow protocol=UDP localport=443
netsh advfirewall firewall add rule name="Vibe TCP 443" dir=in action=allow protocol=TCP localport=443
```

### Linux（UFW）

```bash
ufw allow 443/udp && ufw allow 443/tcp && ufw reload
```

> ⚠️ 云服务器（腾讯云/阿里云/AWS）还需在**安全组**额外放行 UDP 443。

---

## 第四步：路由器端口映射（家庭宽带必须）

如果你是家庭宽带（IP 和 `ipconfig` 不一致）：

1. 登录路由器管理界面（通常 `192.168.1.1`）
2. 找"端口映射"/"端口转发"/"Virtual Server"
3. 添加规则：
   - 外部端口：`443`
   - 内部 IP：你电脑的局域网 IP（`ipconfig` 里的 IPv4）
   - 内部端口：`443`
   - 协议：**UDP + TCP**（必须选 UDP，Hysteria2 是 QUIC/UDP 协议）

> 如果 IP 不固定，建议配置路由器自带的 DDNS，或用 [DuckDNS](https://www.duckdns.org/)（免费）。

---

## 第五步：开机自启（Windows）

```powershell
# 下载 NSSM: https://nssm.cc/download，放到 C:\vibe\
.\nssm.exe install VibePairing "C:\vibe\sing-box.exe" "run -c C:\vibe\server-config.json"
Start-Service VibePairing
```

---

## 验证服务正常

```powershell
# Windows
netstat -ano | findstr ":443"
# 应该看到 UDP 0.0.0.0:443 LISTENING
```

```bash
# Linux
ss -ulnp | grep 443
docker logs vibe-server -f
```

---

## 故障排查

| 症状 | 原因 | 解决 |
|------|------|------|
| 连接超时 | UDP 没放行 | 检查防火墙 + 路由器端口映射 |
| 握手失败 | sing-box 没在跑 | `Get-Service VibePairing` 或重启 |
| 连上但立刻断 | 密码错误 | 确认密码和 Alain 配置一致 |
| IP 没变成你的 | 隧道没走 L2 | 让 Alain 检查 sing-box 路由配置 |
