# Getting Started

## Prerequisites

- **Go** 1.26+ installed
- A remote server (VPS) for Hysteria2 node
- sing-box binary (auto-downloaded by `vibe run`)

---

## Step 1: Deploy Server (Remote Node)

SSH into your VPS and run:

```bash
git clone https://github.com/AlainChen/Vibe-Pairing.git
cd Vibe-Pairing/server
chmod +x deploy-multi.sh
./deploy-multi.sh
```

This installs Hysteria2 in Docker and generates a config. Note the **server IP**, **port**, and **password** from the output.

**Windows server?** Use `deploy-windows.ps1` instead.

---

## Step 2: Install Client

```bash
git clone https://github.com/AlainChen/Vibe-Pairing.git
cd Vibe-Pairing
go build -o vibe ./cmd/vibe/
```

Or if you have the GUI build:
```bash
cd gui/vibe-pairing-gui
wails3 build
```

---

## Step 3: Configure

### Option A: Edit YAML

```bash
cp configs/example.yaml my-config.yaml
```

Edit `my-config.yaml` with your server info:

```yaml
private_node:
  server: "YOUR_SERVER_IP"
  port: 443
  password: "YOUR_PASSWORD"
  protocol: "hysteria2"
  sni: "www.microsoft.com"
```

### Option B: Import VideLink

If your friend shared a `vide://...` link:

```bash
vibe link decode "vide://ABC123..."
```

This auto-fills all server connection details.

---

## Step 4: Verify Security

```bash
vibe check
```

You should see:

```
1. IP Type      [OK] Residential
2. DNS Leak     [OK] Clean
3. WebRTC       [WARN] Use 'vibe browser' for safe browsing
4. Timezone     [OK] Matched
5. IPv6 Leak    [OK] Blocked

Result: [PASS] Ready
```

---

## Step 5: Connect

### One-Click Launch (Recommended)

```bash
vibe launch --config my-config.yaml --app browser --country JP
```

This runs the full pipeline:
1. ✅ Load config
2. ✅ Check sing-box binary (auto-download if missing)
3. ✅ Health check remote node
4. ✅ Start TUN tunnel
5. ✅ Security audit
6. ✅ Fix timezone (if mismatched)
7. ✅ Launch safe browser

### Manual Steps

```bash
# Just start the tunnel
vibe run --config my-config.yaml

# Check health
vibe health --server 1.2.3.4 --port 443

# Launch anti-fingerprint browser
vibe browser --country JP
```

---

## Step 6: Share Config (Optional)

Generate an encrypted link to share with friends:

```bash
vibe link encode --config my-config.yaml
# Output: vide://eyJz...
```

They can import it with:
```bash
vibe link decode "vide://eyJz..."
```

---

## GUI Mode

If you have the GUI build:

1. Open the app
2. Go to **Config** → fill in server details → **Save**
3. Go to **Dashboard** → click **Connect**
4. Check **Security** tab for audit results
5. View **Logs** for real-time tunnel output

---

## Alternative: Clash Verge Integration (Home Users)

If you already use **Clash Verge** as your proxy, VP can integrate directly — no separate sing-box needed:

```bash
# Check if Clash Verge is detected
vibe clash status

# Inject VP proxy/group/rules into Clash Verge
vibe clash inject --config my-config.yaml

# → Reload Clash Verge subscription to activate
# → All Claude/AI traffic now routes through your private node
```

To undo:
```bash
vibe clash remove
```

---

## Alternative: Standalone Clash (Company/No Clash Verge)

Generate a lightweight Clash/Mihomo config that routes only AI traffic:

```bash
vibe clash generate -o vibe-clash.yaml

# Run with mihomo/clash:
mihomo -f vibe-clash.yaml
# → SOCKS5+HTTP proxy on 127.0.0.1:7891
# → Set HTTPS_PROXY=socks5://127.0.0.1:7891 in Claude Code
```

---

## Troubleshooting

| Problem | Solution |
|---|---|
| `sing-box not found` | Run `vibe run` — it auto-downloads |
| `TUN requires elevation` | Run as Administrator / `sudo` |
| Health check: Offline | Check server firewall (UDP port must be open) |
| DNS leak detected | Ensure `dns.fake_ip: true` in config |
| IPv6 leak | Ensure `routing.block_ipv6: true` in config |
| ISP blocks UDP | Use `dialer-proxy` in config or Clash chain proxy |

