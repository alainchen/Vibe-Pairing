# Vibe-Pairing v0.7.2 — Server Deployment Guide

This guide walks you through deploying a Vibe-Pairing Hysteria2 server node. Once deployed, clients can connect using the `vibe run` command or the GUI.

---

## Prerequisites

| Requirement | Details |
|-------------|---------|
| Public IP | Required. See network check below. |
| Open ports | UDP 443 + TCP 443 (inbound) |
| OS | Windows 10/11, Ubuntu 20.04+, or Debian 11+ |
| Privileges | Administrator / root |

### Verify your network

Open <https://ipinfo.io> in a browser and note your IP address.

| IP comparison | Type | Action |
|---------------|------|--------|
| Same as your local IP | Public IP ✅ | Proceed directly |
| Different, local is `192.168.x.x` | Home NAT | Configure port forwarding (see Step 4) |
| Local IP starts with `100.x` / `10.x` | Carrier-grade NAT | Contact your ISP for a public IP |

---

## Step 1: Download Vibe CLI

Download the latest release from [GitHub Releases](https://github.com/AlainChen/Vibe-Pairing/releases/latest).

**Windows:** Download `vibe-windows-amd64.exe` and `sing-box-windows-amd64.exe`. Place both in `C:\vibe\`.

**Linux:**

```bash
curl -fsSL https://github.com/AlainChen/Vibe-Pairing/releases/latest/download/vibe-linux-amd64 \
  -o /usr/local/bin/vibe
chmod +x /usr/local/bin/vibe
```

---

## Step 2: Deploy the Server

Run the following command with administrator / root privileges.

**Windows (PowerShell as Administrator):**

```powershell
cd C:\vibe
.\vibe.exe server deploy --port 443 --password "your-chosen-password"
```

**Linux:**

```bash
vibe server deploy --port 443 --password "your-chosen-password"
```

The command outputs the connection details. **Share these with the client user:**

```
Server:   <your public IP>
Port:     443
Password: your-chosen-password
SNI:      www.microsoft.com
```

Or generate a shareable link:

```bash
vibe link encode --server <IP> --port 443 --password "your-chosen-password"
# Output: vide://eyJz...  (share this via an encrypted chat)
```

---

## Step 3: Configure the Firewall

**Windows:**

```powershell
# Run as Administrator
netsh advfirewall firewall add rule name="Vibe UDP 443" dir=in action=allow protocol=UDP localport=443
netsh advfirewall firewall add rule name="Vibe TCP 443" dir=in action=allow protocol=TCP localport=443
```

**Linux (UFW):**

```bash
ufw allow 443/udp && ufw allow 443/tcp && ufw reload
```

> **Cloud providers** (AWS, Alibaba Cloud, Tencent Cloud, etc.): You must also open UDP 443 in the **Security Group** settings, not just the OS firewall.

---

## Step 4: Port Forwarding (Home Networks Only)

If you are behind a home router:

1. Log in to your router admin panel (usually `http://192.168.1.1`)
2. Find **Port Forwarding** / **Virtual Server** settings
3. Add a rule:
   - **External port:** 443
   - **Internal IP:** your PC's local IP (run `ipconfig` on Windows to find it)
   - **Internal port:** 443
   - **Protocol:** UDP + TCP

> **Important:** Hysteria2 uses QUIC (UDP). TCP-only forwarding will not work.

**Dynamic IP:** If your public IP changes frequently, configure DDNS on your router or use [DuckDNS](https://www.duckdns.org/) (free). Share the DDNS hostname instead of the IP.

---

## Step 5: Enable Auto-Start (Windows)

To keep the server running after reboots, install it as a Windows service using [NSSM](https://nssm.cc/download):

```powershell
# Place nssm.exe in C:\vibe\
.\nssm.exe install VibePairing "C:\vibe\sing-box.exe" "run -c C:\vibe\server-config.json"
.\nssm.exe set VibePairing AppDirectory "C:\vibe"
Start-Service VibePairing
```

---

## Verify the Deployment

```powershell
# Windows: confirm UDP port is listening
netstat -ano | findstr ":443"
# Expected: UDP    0.0.0.0:443    *:*
```

```bash
# Linux: confirm UDP port is listening
ss -ulnp | grep 443
docker logs vibe-server -f   # if using Docker mode
```

---

## Troubleshooting

| Symptom | Likely Cause | Fix |
|---------|-------------|-----|
| Connection timeout | UDP 443 blocked | Check OS firewall and router port forwarding |
| Handshake fails | sing-box not running | `Get-Service VibePairing` or restart service |
| Connected but disconnects immediately | Wrong password | Verify password matches client config (check `user:password` format) |
| Client IP unchanged | Routing misconfigured | Check sing-box route config on server |
| High latency | ISP QoS on UDP 443 | Try port 8443 or 50000 instead |
| ISP blocks cross-border UDP | DPI filtering | Client: use `dialer-proxy` chain proxy via Clash |

### Server Diagnostics (Windows Only)

Run the diagnostic script on Windows servers to check all connectivity prerequisites:

```powershell
powershell -ExecutionPolicy Bypass -File server\server-diag.ps1
```

This checks: Hysteria2 process, UDP 443 listening, Windows Firewall, network interfaces, public IP, NAT topology, and UDP self-test.

> **Linux servers**: Use `ss -ulnp | grep 443` and `ufw status` to manually verify.
