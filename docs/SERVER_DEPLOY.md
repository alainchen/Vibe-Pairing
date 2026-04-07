# Vibe-Pairing v0.6.8 服务端部署指南

> 适用于：你朋友的 Linux VPS，需要一个公网 IP 和 root 权限

---

## 前提条件

- Linux VPS（Ubuntu 20.04+ / Debian 11+ 推荐）
- 公网 IP，**UDP 443 端口开放**
- 安装了 Docker

安装 Docker（如未安装）：
```bash
curl -fsSL https://get.docker.com | sh
```

---

## 第一步：下载 vibe CLI

从 GitHub Release 下载最新 v0.6.8：

```bash
# Linux x64
curl -fsSL https://github.com/AlainChen/Vibe-Pairing/releases/download/v0.6.8/vibe-linux-amd64 -o /usr/local/bin/vibe
chmod +x /usr/local/bin/vibe
vibe version
```

---

## 第二步：一键部署

```bash
vibe server deploy --port 443 --password "你设定的密码"
```

这会自动：
1. 下载 sing-box 1.13.4
2. 生成 Hysteria2 配置
3. 启动 Docker 容器（自动重启）

---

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
