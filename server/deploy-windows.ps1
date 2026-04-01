# Vibe-Pairing Windows Server Deployment
# Run in PowerShell as Administrator
# Usage: .\deploy-windows.ps1 [-Port 443] [-Password "auto"]

param(
    [int]$Port = 443,
    [string]$Password = "",
    [string]$Mode = "native"
)

$ErrorActionPreference = "Stop"

Write-Host "Vibe-Pairing Windows Server Deployment" -ForegroundColor Green
Write-Host ""

# Auto-generate password
if (-not $Password) {
    $bytes = New-Object byte[] 24
    [System.Security.Cryptography.RandomNumberGenerator]::Create().GetBytes($bytes)
    $Password = [Convert]::ToBase64String($bytes) -replace '[+/=]', ''
    $Password = $Password.Substring(0, [Math]::Min($Password.Length, 20))
}

# Setup directory
$InstallDir = Join-Path $env:USERPROFILE ".vibe-pairing\server"
New-Item -ItemType Directory -Force -Path $InstallDir | Out-Null

# Download Hysteria2
$HyVersion = "2.6.1"
$BinPath = Join-Path $InstallDir "hysteria.exe"

if (-not (Test-Path $BinPath)) {
    Write-Host "Downloading Hysteria2 v$HyVersion..." -ForegroundColor Yellow
    $url = "https://github.com/apernet/hysteria/releases/download/app%2Fv$HyVersion/hysteria-windows-amd64.exe"
    Invoke-WebRequest -Uri $url -OutFile $BinPath
    Write-Host "Downloaded!" -ForegroundColor Green
}

# Generate self-signed certificate
$CertPath = Join-Path $InstallDir "cert.pem"
$KeyPath = Join-Path $InstallDir "key.pem"

if (-not (Test-Path $CertPath)) {
    Write-Host "Generating self-signed certificate..." -ForegroundColor Yellow
    # Use openssl if available, otherwise use .NET
    if (Get-Command openssl -ErrorAction SilentlyContinue) {
        openssl req -x509 -nodes -newkey ec -pkeyopt ec_paramgen_curve:prime256v1 `
            -keyout $KeyPath -out $CertPath `
            -subj "/CN=www.microsoft.com" -days 3650 2>$null
    } else {
        Write-Host "OpenSSL not found. Install via: winget install ShiningLight.OpenSSL" -ForegroundColor Red
        Write-Host "Or install Git for Windows which includes OpenSSL." -ForegroundColor Yellow
        exit 1
    }
}

# Generate config
$ConfigPath = Join-Path $InstallDir "config.yaml"
$config = @"
listen: :$Port

tls:
  cert: $($CertPath -replace '\\', '/')
  key: $($KeyPath -replace '\\', '/')

auth:
  type: password
  password: $Password

masquerade:
  type: proxy
  proxy:
    url: https://www.microsoft.com
    rewriteHost: true

bandwidth:
  up: 100 mbps
  down: 100 mbps
"@

$config | Set-Content -Path $ConfigPath -NoNewline
Write-Host "Config written to $ConfigPath" -ForegroundColor Green

# Create Windows Service using NSSM or run directly
Write-Host ""
Write-Host "Starting Hysteria2 server..." -ForegroundColor Yellow

# Run as background process
$proc = Start-Process -FilePath $BinPath -ArgumentList "server", "-c", $ConfigPath `
    -WindowStyle Hidden -PassThru -RedirectStandardOutput (Join-Path $InstallDir "stdout.log") `
    -RedirectStandardError (Join-Path $InstallDir "stderr.log")

# Save PID
$proc.Id | Set-Content (Join-Path $InstallDir "hysteria.pid")

# Create start/stop scripts
@"
`$pid = Get-Content "$InstallDir\hysteria.pid"
Stop-Process -Id `$pid -Force -ErrorAction SilentlyContinue
Start-Process -FilePath "$BinPath" -ArgumentList "server", "-c", "$ConfigPath" -WindowStyle Hidden -PassThru | ForEach-Object { `$_.Id | Set-Content "$InstallDir\hysteria.pid" }
Write-Host "Hysteria2 restarted"
"@ | Set-Content (Join-Path $InstallDir "restart.ps1")

@"
`$pid = Get-Content "$InstallDir\hysteria.pid"
Stop-Process -Id `$pid -Force -ErrorAction SilentlyContinue
Write-Host "Hysteria2 stopped"
"@ | Set-Content (Join-Path $InstallDir "stop.ps1")

# Get public IP
try {
    $PublicIP = (Invoke-WebRequest -Uri "https://api.ipify.org" -UseBasicParsing -TimeoutSec 5).Content
} catch {
    $PublicIP = "<your-server-ip>"
}

# Open firewall port
try {
    New-NetFirewallRule -DisplayName "Vibe-Pairing Hysteria2" `
        -Direction Inbound -Protocol UDP -LocalPort $Port -Action Allow `
        -ErrorAction SilentlyContinue | Out-Null
    Write-Host "Firewall rule added for UDP port $Port" -ForegroundColor Green
} catch {
    Write-Host "Could not add firewall rule. Add manually for UDP port $Port" -ForegroundColor Yellow
}

Write-Host ""
Write-Host "========================================" -ForegroundColor Green
Write-Host "  Vibe-Pairing Server Ready!" -ForegroundColor Green
Write-Host "========================================" -ForegroundColor Green
Write-Host ""
Write-Host "Server:   $PublicIP"
Write-Host "Port:     $Port"
Write-Host "Password: $Password"
Write-Host "SNI:      www.microsoft.com"
Write-Host ""
Write-Host "Management:" -ForegroundColor Yellow
Write-Host "  Restart: powershell $InstallDir\restart.ps1"
Write-Host "  Stop:    powershell $InstallDir\stop.ps1"
Write-Host ""
Write-Host "Client config:" -ForegroundColor Yellow
Write-Host ""
Write-Host "  private_node:"
Write-Host "    server: `"$PublicIP`""
Write-Host "    port: $Port"
Write-Host "    password: `"$Password`""
Write-Host "    sni: `"www.microsoft.com`""
