#!/bin/bash
# Vibe-Pairing Server Deployment Script
# Supports: Linux (Docker), Linux (Native), macOS (Docker)
# Usage: ./deploy-multi.sh [--mode docker|native] [--port 443] [--password auto]

set -e

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'

# Defaults
MODE="docker"
PORT=443
PASSWORD=""
DOMAIN=""
CERT_MODE="self-signed"

# Parse args
while [[ $# -gt 0 ]]; do
    case $1 in
        --mode) MODE="$2"; shift 2 ;;
        --port) PORT="$2"; shift 2 ;;
        --password) PASSWORD="$2"; shift 2 ;;
        --domain) DOMAIN="$2"; CERT_MODE="acme"; shift 2 ;;
        --help)
            echo "Usage: ./deploy-multi.sh [options]"
            echo "  --mode docker|native   Deployment mode (default: docker)"
            echo "  --port PORT            Listen port (default: 443)"
            echo "  --password PASS        Auth password (default: auto-generated)"
            echo "  --domain DOMAIN        Domain for ACME TLS cert"
            exit 0 ;;
        *) echo "Unknown: $1"; exit 1 ;;
    esac
done

# Auto-generate password
if [ -z "$PASSWORD" ]; then
    PASSWORD=$(openssl rand -base64 24 | tr -dc 'a-zA-Z0-9' | head -c 20)
fi

# Detect OS
OS=$(uname -s)
ARCH=$(uname -m)
echo -e "${GREEN}Vibe-Pairing Server Deployment${NC}"
echo "OS: $OS | Arch: $ARCH | Mode: $MODE | Port: $PORT"
echo ""

# Create dirs
INSTALL_DIR="$HOME/.vibe-pairing/server"
mkdir -p "$INSTALL_DIR"

generate_config() {
    if [ "$CERT_MODE" = "acme" ]; then
        cat > "$INSTALL_DIR/config.yaml" <<EOF
listen: :${PORT}

acme:
  domains:
    - ${DOMAIN}
  email: admin@${DOMAIN}

auth:
  type: password
  password: ${PASSWORD}

masquerade:
  type: proxy
  proxy:
    url: https://www.microsoft.com
    rewriteHost: true

bandwidth:
  up: 100 mbps
  down: 100 mbps
EOF
    else
        # Self-signed mode
        cat > "$INSTALL_DIR/config.yaml" <<EOF
listen: :${PORT}

tls:
  cert: /etc/hysteria/cert.pem
  key: /etc/hysteria/key.pem

auth:
  type: password
  password: ${PASSWORD}

masquerade:
  type: proxy
  proxy:
    url: https://www.microsoft.com
    rewriteHost: true

bandwidth:
  up: 100 mbps
  down: 100 mbps
EOF
        # Generate self-signed cert
        if [ ! -f "$INSTALL_DIR/cert.pem" ]; then
            echo "Generating self-signed certificate..."
            openssl req -x509 -nodes -newkey ec:<(openssl ecparam -name prime256v1) \
                -keyout "$INSTALL_DIR/key.pem" \
                -out "$INSTALL_DIR/cert.pem" \
                -subj "/CN=www.microsoft.com" \
                -days 3650 2>/dev/null
        fi
    fi
}

deploy_docker() {
    echo -e "${YELLOW}Deploying with Docker...${NC}"

    if ! command -v docker &> /dev/null; then
        echo -e "${RED}Docker not found. Install: https://docs.docker.com/get-docker/${NC}"
        exit 1
    fi

    generate_config

    cat > "$INSTALL_DIR/docker-compose.yml" <<EOF
version: '3'
services:
  hysteria:
    image: tobyxdd/hysteria:v2
    container_name: vibe-pairing-server
    restart: always
    network_mode: host
    volumes:
      - ./config.yaml:/etc/hysteria/config.yaml
      - ./cert.pem:/etc/hysteria/cert.pem
      - ./key.pem:/etc/hysteria/key.pem
    command: ["server", "-c", "/etc/hysteria/config.yaml"]
EOF

    cd "$INSTALL_DIR"
    docker compose down 2>/dev/null || true
    docker compose up -d

    echo -e "${GREEN}Docker deployment complete!${NC}"
}

deploy_native() {
    echo -e "${YELLOW}Deploying natively...${NC}"

    generate_config

    # Download hysteria2 binary
    HY_VERSION="2.6.1"
    case "$OS" in
        Linux)
            case "$ARCH" in
                x86_64|amd64) PLATFORM="linux-amd64" ;;
                aarch64|arm64) PLATFORM="linux-arm64" ;;
                *) echo "Unsupported arch: $ARCH"; exit 1 ;;
            esac ;;
        Darwin)
            case "$ARCH" in
                x86_64|amd64) PLATFORM="darwin-amd64" ;;
                arm64) PLATFORM="darwin-arm64" ;;
                *) echo "Unsupported arch: $ARCH"; exit 1 ;;
            esac ;;
        *) echo "Unsupported OS: $OS"; exit 1 ;;
    esac

    BIN_PATH="$INSTALL_DIR/hysteria"
    if [ ! -f "$BIN_PATH" ]; then
        echo "Downloading Hysteria2 v${HY_VERSION}..."
        curl -L -o "$BIN_PATH" \
            "https://github.com/apernet/hysteria/releases/download/app%2Fv${HY_VERSION}/hysteria-${PLATFORM}"
        chmod +x "$BIN_PATH"
    fi

    # Create systemd service (Linux only)
    if [ "$OS" = "Linux" ] && command -v systemctl &> /dev/null; then
        sudo tee /etc/systemd/system/vibe-pairing.service > /dev/null <<EOF
[Unit]
Description=Vibe-Pairing Hysteria2 Server
After=network.target

[Service]
Type=simple
ExecStart=$BIN_PATH server -c $INSTALL_DIR/config.yaml
Restart=always
RestartSec=5

[Install]
WantedBy=multi-user.target
EOF
        sudo systemctl daemon-reload
        sudo systemctl enable vibe-pairing
        sudo systemctl restart vibe-pairing
        echo -e "${GREEN}Systemd service created and started!${NC}"
    else
        # macOS or no systemd - run in background
        nohup "$BIN_PATH" server -c "$INSTALL_DIR/config.yaml" > "$INSTALL_DIR/hysteria.log" 2>&1 &
        echo $! > "$INSTALL_DIR/hysteria.pid"
        echo -e "${GREEN}Running in background (PID: $(cat $INSTALL_DIR/hysteria.pid))${NC}"
    fi
}

# Deploy
case "$MODE" in
    docker) deploy_docker ;;
    native) deploy_native ;;
    *) echo "Unknown mode: $MODE"; exit 1 ;;
esac

# Get public IP
PUBLIC_IP=$(curl -s https://api.ipify.org 2>/dev/null || echo "<your-server-ip>")

echo ""
echo -e "${GREEN}========================================${NC}"
echo -e "${GREEN}  Vibe-Pairing Server Ready!${NC}"
echo -e "${GREEN}========================================${NC}"
echo ""
echo "Server:   $PUBLIC_IP"
echo "Port:     $PORT"
echo "Password: $PASSWORD"
echo "SNI:      www.microsoft.com"
echo ""
echo "Client config (configs/example.yaml):"
echo ""
echo "  private_node:"
echo "    server: \"$PUBLIC_IP\""
echo "    port: $PORT"
echo "    password: \"$PASSWORD\""
echo "    sni: \"www.microsoft.com\""
echo ""
echo "Or share via VideLink:"
echo "  vibe link encode --server $PUBLIC_IP --port $PORT --password $PASSWORD"
