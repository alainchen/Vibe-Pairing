#!/bin/bash
# vibe-pairing Server Deployment Script
# Usage: chmod +x deploy.sh && ./deploy.sh
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
CERT_DIR="$SCRIPT_DIR/certs"
CONFIG_FILE="$SCRIPT_DIR/server.yaml"

echo "🚀 vibe-pairing Server Deployer"
echo "================================"
echo ""

# --- Step 1: Generate self-signed certificate ---
echo "📜 Step 1: Generating self-signed TLS certificate..."
mkdir -p "$CERT_DIR"

if [[ -f "$CERT_DIR/server.crt" && -f "$CERT_DIR/server.key" ]]; then
    echo "   Certificate already exists, skipping."
else
    openssl req -x509 -newkey ec -pkeyopt ec_paramgen_curve:prime256v1 \
        -keyout "$CERT_DIR/server.key" \
        -out "$CERT_DIR/server.crt" \
        -days 3650 -nodes \
        -subj "/CN=www.microsoft.com"
    echo "   �?Certificate generated (10-year validity)"
fi
echo ""

# --- Step 2: Generate random password if still default ---
CURRENT_PW=$(grep -oP 'password:\s*\K.*' "$CONFIG_FILE" | tr -d ' ')
if [[ "$CURRENT_PW" == "CHANGE_ME_TO_A_STRONG_PASSWORD" ]]; then
    echo "🔑 Step 2: Generating random password..."
    NEW_PW=$(openssl rand -base64 24)
    sed -i "s/CHANGE_ME_TO_A_STRONG_PASSWORD/$NEW_PW/" "$CONFIG_FILE"
    echo "   �?Password set to: $NEW_PW"
    echo "   ⚠️  Save this password! You won't see it again."
else
    NEW_PW="$CURRENT_PW"
    echo "🔑 Step 2: Password already configured, skipping."
fi
echo ""

# --- Step 3: Open firewall port ---
echo "🔥 Step 3: Opening firewall port 443 (TCP+UDP)..."
if command -v ufw &> /dev/null; then
    ufw allow 443/tcp
    ufw allow 443/udp
    echo "   �?ufw rules added"
elif command -v firewall-cmd &> /dev/null; then
    firewall-cmd --permanent --add-port=443/tcp
    firewall-cmd --permanent --add-port=443/udp
    firewall-cmd --reload
    echo "   �?firewalld rules added"
else
    echo "   ⚠️  No firewall manager found. Please manually open port 443."
fi
echo ""

# --- Step 4: Start Hysteria2 container ---
echo "🐳 Step 4: Starting Hysteria2 container..."
cd "$SCRIPT_DIR"

if command -v docker-compose &> /dev/null; then
    docker-compose up -d
elif docker compose version &> /dev/null; then
    docker compose up -d
else
    echo "   �?Docker Compose not found. Please install Docker first."
    exit 1
fi
echo "   �?Container started"
echo ""

# --- Step 5: Get server IP and generate VideLink info ---
echo "🔗 Step 5: Generating connection info..."
SERVER_IP=$(curl -s4 https://api.ipify.org || hostname -I | awk '{print $1}')
echo ""
echo "================================"
echo "🎉 Deployment Complete!"
echo "================================"
echo ""
echo "Server IP:    $SERVER_IP"
echo "Port:         443"
echo "Password:     $NEW_PW"
echo "Protocol:     hysteria2"
echo "SNI:          www.microsoft.com"
echo ""
echo "To connect, run on client:"
echo "  vibe link encode --server $SERVER_IP --port 443 --password \"$NEW_PW\""
echo ""
echo "Or add to your config.yaml:"
echo "  private_node:"
echo "    server: \"$SERVER_IP\""
echo "    port: 443"
echo "    password: \"$NEW_PW\""
echo "    protocol: \"hysteria2\""
echo "    sni: \"www.microsoft.com\""
echo "    insecure: true"
echo ""
