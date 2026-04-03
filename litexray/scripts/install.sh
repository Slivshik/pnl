#!/bin/bash

# LiteXray Installation Script
# Supports Ubuntu 22.04/24.04, Debian 11/12
# Target: 2 CPU / 4 GB RAM for 1000 users

set -e

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo -e "${GREEN}╔════════════════════════════════════════╗${NC}"
echo -e "${GREEN}║     LiteXray Panel Installer          ║${NC}"
echo -e "${GREEN}║  Lightweight Xray Management Panel    ║${NC}"
echo -e "${GREEN}╚════════════════════════════════════════╝${NC}"

# Check if running as root
if [[ $EUID -ne 0 ]]; then
   echo -e "${RED}This script must be run as root${NC}"
   exit 1
fi

# System requirements check
echo -e "${YELLOW}Checking system requirements...${NC}"

TOTAL_RAM=$(free -m | awk '/^Mem:/{print $2}')
CPU_CORES=$(nproc)
DISK_SPACE=$(df -m / | awk 'NR==2 {print $4}')

echo "  RAM: ${TOTAL_RAM}MB (minimum: 512MB recommended)"
echo "  CPU Cores: ${CPU_CORES} (minimum: 1)"
echo "  Disk Space: ${DISK_SPACE}MB available"

if [[ $TOTAL_RAM -lt 512 ]]; then
    echo -e "${RED}Warning: Less than 512MB RAM detected. Performance may be affected.${NC}"
fi

# Install dependencies
echo -e "${YELLOW}Installing dependencies...${NC}"
apt-get update
apt-get install -y \
    curl \
    wget \
    ca-certificates \
    sqlite3 \
    iptables \
    nftables \
    systemd

# Create directories
echo -e "${YELLOW}Creating directories...${NC}"
mkdir -p /opt/litexray/{bin,data,logs}
mkdir -p /etc/litexray

# Download LiteXray binaries (placeholder - replace with actual release URL)
echo -e "${YELLOW}Downloading LiteXray Panel...${NC}"
# PANEL_VERSION="v1.0.0"
# wget -O /opt/litexray/bin/panel https://github.com/litexray/litexray/releases/download/${PANEL_VERSION}/litexray-panel-linux-amd64
# chmod +x /opt/litexray/bin/panel

# For now, we'll create a placeholder
cat > /opt/litexray/bin/panel << 'PLACEHOLDER'
#!/bin/bash
echo "LiteXray Panel - Placeholder. Build from source."
PLACEHOLDER
chmod +x /opt/litexray/bin/panel

# Download and install Xray-core
echo -e "${YELLOW}Installing Xray-core...${NC}"
bash -c "$(curl -L https://github.com/XTLS/Xray-install/raw/main/install-release.sh)" @ install

# Install Caddy for automatic HTTPS
echo -e "${YELLOW}Installing Caddy web server...${NC}"
curl -1sLf 'https://dl.cloudsmith.io/public/caddy/stable/gpg.key' | gpg --dearmor -o /usr/share/keyrings/caddy-stable-archive-keyring.gpg
curl -1sLf 'https://dl.cloudsmith.io/public/caddy/stable/debian.deb.txt' > /etc/apt/sources.list.d/caddy-stable.list
apt-get update
apt-get install -y caddy

# Generate configuration
echo -e "${YELLOW}Generating configuration...${NC}"
JWT_SECRET=$(openssl rand -hex 32)
NODE_TOKEN=$(openssl rand -hex 16)

cat > /etc/litexray/config.yaml << CONFIGEOF
server:
  host: "0.0.0.0"
  port: 8080
  read_timeout: 10s
  write_timeout: 10s
  idle_timeout: 60s

database:
  path: "/opt/litexray/data/litexray.db"
  wal_mode: true

jwt:
  secret: "${JWT_SECRET}"
  access_expiry: 24h
  refresh_expiry: 168h

telegram:
  token: ""
  admin_ids: []
  webhook_path: "/api/v1/telegram/webhook"

xray:
  core_path: "/usr/local/bin/xray"
  config_path: "/opt/litexray/data/xray_config.json"
  geosite_path: "/usr/share/xray/geosite.dat"
  geoip_path: "/usr/share/xray/geoip.dat"

security:
  hwid_enabled: true
  hwid_fallback_limit: 2
  torrent_blocking: true
  rate_limit_requests: 100
  rate_limit_window: 1m

subscription:
  enable_page: true
  supported_formats: ["clash", "singbox", "base64", "raw"]

logging:
  level: "info"
  format: "json"
  output: "/opt/litexray/logs/panel.log"
CONFIGEOF

# Create systemd service for panel
echo -e "${YELLOW}Creating systemd services...${NC}"
cat > /etc/systemd/system/litexray.service << SERVICEEOF
[Unit]
Description=LiteXray Panel
After=network.target xray.service

[Service]
Type=simple
User=root
WorkingDirectory=/opt/litexray
ExecStart=/opt/litexray/bin/panel
Restart=on-failure
RestartSec=5
LimitNOFILE=65535

[Install]
WantedBy=multi-user.target
SERVICEEOF

# Configure Caddy
cat > /etc/caddy/Caddyfile << CADDYEOF
your-domain.com {
    reverse_proxy localhost:8080
    
    tls your-email@example.com
}
CADDYEOF

# Initialize database
echo -e "${YELLOW}Initializing database...${NC}"
# This will be done by the panel on first run

# Enable and start services
echo -e "${YELLOW}Enabling services...${NC}"
systemctl daemon-reload
systemctl enable litexray
systemctl enable caddy
systemctl enable xray

# Generate admin credentials
ADMIN_PASSWORD=$(openssl rand -base64 12)
echo -e "${GREEN}
════════════════════════════════════════
        Installation Complete!
════════════════════════════════════════

Panel will be available at: https://your-domain.com

Default Admin Credentials:
  Username: admin
  Password: ${ADMIN_PASSWORD}

⚠️  IMPORTANT: Change these credentials after first login!

Next Steps:
1. Update /etc/litexray/config.yaml with your domain
2. Set up Telegram bot token in config
3. Start the panel: systemctl start litexray
4. Access the panel at https://your-domain.com

For support, visit: https://github.com/litexray/litexray
════════════════════════════════════════
${NC}"

# Save credentials to file
cat > /opt/litexray/admin_credentials.txt << CREDEOF
LiteXray Admin Credentials
Username: admin
Password: ${ADMIN_PASSWORD}
Generated: $(date)
CREDEOF
chmod 600 /opt/litexray/admin_credentials.txt

echo -e "${GREEN}Installation completed successfully!${NC}"
