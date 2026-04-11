# Vibe-Pairing Server Diagnostic Script
# Run this on the remote Hysteria2 server to diagnose connectivity issues.
# Usage: powershell -ExecutionPolicy Bypass -File server-diag.ps1

$ErrorActionPreference = "SilentlyContinue"
Write-Host ""
Write-Host "============================================" -ForegroundColor Cyan
Write-Host "  Vibe-Pairing Server Diagnostic" -ForegroundColor Cyan
Write-Host "============================================" -ForegroundColor Cyan
Write-Host ""

# 1. Hysteria2 Process
Write-Host "[1/7] Hysteria2 Process" -ForegroundColor Yellow
$hy = Get-Process -Name "hysteria*" -ErrorAction SilentlyContinue
if ($hy) {
    Write-Host "  OK: hysteria running (PID: $($hy.Id))" -ForegroundColor Green
} else {
    Write-Host "  FAIL: hysteria process not found!" -ForegroundColor Red
    Write-Host "  -> Start Hysteria2 first" -ForegroundColor Red
}

# 2. UDP 443 Listening
Write-Host ""
Write-Host "[2/7] UDP Port 443 Listening" -ForegroundColor Yellow
$udp443 = netstat -an -p udp | Select-String ":443\s"
if ($udp443) {
    Write-Host "  OK: UDP 443 listening" -ForegroundColor Green
    Write-Host "  $($udp443.Line.Trim())" -ForegroundColor Gray
} else {
    Write-Host "  FAIL: Nothing listening on UDP 443" -ForegroundColor Red
}

# 3. Windows Firewall
Write-Host ""
Write-Host "[3/7] Windows Firewall (UDP 443 Inbound)" -ForegroundColor Yellow
$fw = Get-NetFirewallRule -Direction Inbound -Enabled True -ErrorAction SilentlyContinue |
    Get-NetFirewallPortFilter -ErrorAction SilentlyContinue |
    Where-Object { $_.LocalPort -eq 443 -and ($_.Protocol -eq "UDP" -or $_.Protocol -eq "Any") }
if ($fw) {
    Write-Host "  OK: Firewall allows UDP 443 inbound" -ForegroundColor Green
} else {
    Write-Host "  WARN: No explicit UDP 443 inbound rule found" -ForegroundColor Red
    Write-Host "  -> Run: New-NetFirewallRule -DisplayName 'Hysteria2 UDP' -Direction Inbound -Protocol UDP -LocalPort 443 -Action Allow" -ForegroundColor Yellow
}

# 4. Local IP Addresses
Write-Host ""
Write-Host "[4/7] Network Interfaces" -ForegroundColor Yellow
$ips = Get-NetIPAddress -AddressFamily IPv4 | Where-Object { $_.IPAddress -ne "127.0.0.1" }
foreach ($ip in $ips) {
    $label = if ($ip.IPAddress -match "^(10\.|172\.(1[6-9]|2|3[01])\.|192\.168\.)") { "(Private/LAN)" }
             elseif ($ip.IPAddress -match "^100\.(6[4-9]|[7-9]\d|1[01]\d|12[0-7])\.") { "(CGNAT/Tailscale)" }
             else { "(Public)" }
    Write-Host "  $($ip.InterfaceAlias): $($ip.IPAddress) $label" -ForegroundColor Gray
}

# 5. Public IP Check
Write-Host ""
Write-Host "[5/7] Public IP (as seen from internet)" -ForegroundColor Yellow
try {
    $pubIP = (Invoke-WebRequest -Uri "https://api.ipify.org" -TimeoutSec 5 -UseBasicParsing).Content.Trim()
    Write-Host "  Public IP: $pubIP" -ForegroundColor Green
    
    # Check if any local interface has this IP
    $directPublic = $ips | Where-Object { $_.IPAddress -eq $pubIP }
    if ($directPublic) {
        Write-Host "  OK: Public IP is directly on this machine (no NAT)" -ForegroundColor Green
    } else {
        Write-Host "  WARN: Public IP differs from all local IPs -> behind NAT" -ForegroundColor Yellow
        Write-Host "  -> Router must forward UDP 443 to this machine" -ForegroundColor Yellow
    }
} catch {
    Write-Host "  FAIL: Could not determine public IP" -ForegroundColor Red
}

# 6. Default Gateway / NAT Hops
Write-Host ""
Write-Host "[6/7] NAT Topology (first 3 hops)" -ForegroundColor Yellow
$trace = tracert -d -h 3 -w 2000 8.8.8.8 2>&1 | Select-String "\d+\.\d+\.\d+\.\d+"
foreach ($line in $trace) {
    Write-Host "  $($line.Line.Trim())" -ForegroundColor Gray
}
$gw = (Get-NetRoute -DestinationPrefix '0.0.0.0/0' -ErrorAction SilentlyContinue | Select-Object -First 1).NextHop
if ($gw) {
    Write-Host "  Default Gateway: $gw" -ForegroundColor Gray
}

# 7. UDP Self-Test (send to self via public IP)
Write-Host ""
Write-Host "[7/7] UDP 443 Self-Loopback Test" -ForegroundColor Yellow
if ($pubIP) {
    try {
        $u = New-Object System.Net.Sockets.UdpClient
        $u.Client.ReceiveTimeout = 3000
        $u.Connect($pubIP, 443)
        $data = [System.Text.Encoding]::ASCII.GetBytes("vibe-diag-test")
        $u.Send($data, $data.Length) | Out-Null
        try {
            $ep = New-Object System.Net.IPEndPoint([System.Net.IPAddress]::Any, 0)
            $r = $u.Receive([ref]$ep)
            Write-Host "  OK: UDP 443 reachable via public IP (got response)" -ForegroundColor Green
        } catch {
            Write-Host "  WARN: UDP 443 sent but no response (may be normal for QUIC)" -ForegroundColor Yellow
            Write-Host "  -> This doesn't confirm blockage. Ask client to test." -ForegroundColor Yellow
        }
        $u.Close()
    } catch {
        Write-Host "  FAIL: Could not send UDP to $pubIP`:443 - $($_.Exception.Message)" -ForegroundColor Red
    }
} else {
    Write-Host "  SKIP: No public IP detected" -ForegroundColor Yellow
}

# Summary
Write-Host ""
Write-Host "============================================" -ForegroundColor Cyan
Write-Host "  Diagnostic Complete" -ForegroundColor Cyan
Write-Host "============================================" -ForegroundColor Cyan
Write-Host ""
Write-Host "If all checks pass but clients still can't connect:" -ForegroundColor White
Write-Host "  1. Check router port forwarding: UDP 443 -> $(($ips | Where-Object { $_.IPAddress -match '^192\.168\.' } | Select-Object -First 1).IPAddress):443" -ForegroundColor White
Write-Host "  2. If behind ISP gateway (double NAT), also forward on the ISP device" -ForegroundColor White
Write-Host "  3. Softbank MAP-E users: port 443 may not be in your allocated range" -ForegroundColor White
Write-Host "     -> Try: hysteria2 on a high port (e.g. 51234) instead" -ForegroundColor White
Write-Host ""
Write-Host "Send this output to the Vibe-Pairing admin for troubleshooting." -ForegroundColor Gray
Write-Host ""
