# LiteXray Panel

A lightweight, production-ready Xray management panel with Telegram bot integration — designed for low-resource environments (2 CPU / 4 GB RAM for 1,000 users).

## Features

### ✅ Complete Remnawave Feature Parity

#### Core Management
- **User Management**: Full CRUD with traffic limits, expiration dates, status control
- **HWID Device Limiting**: Enforce device limits per user with header-based detection
- **Squad System**: Internal/External squads for grouping users with shared policies
- **Bulk Operations**: Enable/disable, reset traffic, delete users in bulk
- **Traffic Reset Strategies**: Monthly, on renewal, or custom schedules

#### Node Management
- **Multi-Node Support**: Register and monitor multiple Xray nodes
- **Health Monitoring**: Real-time status, CPU/RAM usage, traffic stats
- **Dynamic Config Reload**: Update node configs without restarting Xray
- **Prometheus Metrics**: Export `/metrics` endpoint for monitoring
- **Infrastructure Billing**: Track cost per GB per node

#### Security & Anti-Abuse
- **HWID Enforcement**: Compatible with Happ, v2RayTun, Koala, FlClash, Shadowrocket, etc.
- **Torrent Blocking**: nftables-based blocking with configurable duration
- **IP Filtering**: Ingress/Egress filters via nftables
- **Rate Limiting**: IP-based rate limiting on all endpoints
- **Admin Security**: JWT auth, TOTP MFA support, Telegram OAuth

#### Subscription Features
- **Multi-Format Support**: Clash, Sing-Box, Base64, Raw JSON
- **Auto-Detection**: Format selection based on User-Agent
- **Beautiful Subscription Page**: Dark/Light theme, multi-language (EN/RU/ZH)
- **QR Code Generation**: For each protocol link
- **Device Management**: View/revoke registered devices per user

#### Telegram Bot Shop
- **User Commands**: `/start`, `/buy`, `/my`, `/renew`, `/config`, `/support`
- **Admin Commands**: `/stats`, `/users`, `/create_user`, `/broadcast`, `/backup`
- **Payment Integration**: Inline payment flow with webhooks
- **Automated Notifications**: Traffic warnings, expiration alerts, node down alerts
- **Multi-Language**: English, Russian, Chinese

#### API & Webhooks
- **RESTful API**: Full API for user, node, and subscription management
- **Outgoing Webhooks**: Events for user.created, traffic_exceeded, expired, etc.
- **Incoming Webhooks**: Payment gateway callbacks
- **API Keys**: Fine-grained permissions for external integrations

## Architecture

```
┌─────────────────┐     ┌──────────────────┐     ┌─────────────────┐
│   Web Panel     │────▶│   SQLite (WAL)   │◀────│  Telegram Bot   │
│   (Go Fiber)    │     │   Database       │     │  (Go Telebot)   │
└────────┬────────┘     └──────────────────┘     └─────────────────┘
         │
         │ gRPC/REST
         ▼
┌─────────────────┐
│   Xray Node     │
│   (Xray-core)   │
│ + nftables FW   │
└─────────────────┘
```

## Resource Usage

| Component | RAM | CPU |
|-----------|-----|-----|
| Panel (Go) | ~60 MB | Low |
| Database (SQLite) | ~20 MB | Minimal |
| Xray-core | ~80 MB | Protocol-dependent |
| Telegram Bot | ~30 MB | Low |
| **Total** | **~190 MB** | **< 1 core @ 1k users** |

## Quick Start

### Installation

```bash
# Run as root
curl -fsSL https://raw.githubusercontent.com/litexray/litexray/main/scripts/install.sh | bash
```

### Manual Build

```bash
# Clone repository
git clone https://github.com/litexray/litexray.git
cd litexray

# Build panel
cd cmd/panel
go build -o ../../bin/panel

# Build bot
cd ../bot
go build -o ../../bin/bot

# Copy config
cp config.yaml /etc/litexray/config.yaml

# Start services
systemctl start litexray
systemctl start litexray-bot
```

### Configuration

Edit `/etc/litexray/config.yaml`:

```yaml
server:
  host: "0.0.0.0"
  port: 8080

jwt:
  secret: "your-secret-key-min-32-chars"

telegram:
  token: "YOUR_BOT_TOKEN_FROM_BOTFATHER"
  admin_ids: [123456789]

security:
  hwid_enabled: true
  hwid_fallback_limit: 2
  torrent_blocking: true
```

## API Endpoints

### Authentication
- `POST /api/v1/auth/login` - Admin login
- `POST /api/v1/auth/refresh` - Refresh JWT token

### Users
- `GET /api/v1/users` - List users (with filters)
- `POST /api/v1/users` - Create user
- `GET /api/v1/users/:id` - Get user details
- `PUT /api/v1/users/:id` - Update user
- `DELETE /api/v1/users/:id` - Delete user
- `POST /api/v1/users/bulk/delete` - Bulk delete
- `POST /api/v1/users/:id/reset_traffic` - Reset traffic
- `GET /api/v1/users/:id/devices` - Get HWID devices
- `DELETE /api/v1/users/:id/devices/:device_id` - Revoke device

### Nodes
- `GET /api/v1/nodes` - List nodes
- `POST /api/v1/nodes` - Register node
- `GET /api/v1/nodes/:id/config` - Get node config
- `POST /api/v1/nodes/:id/report_traffic` - Report traffic

### Subscriptions
- `GET /api/v1/sub/:uuid?format=clash` - Get subscription
- `GET /sub/:uuid` - HTML subscription page

### Stats
- `GET /api/v1/stats/bandwidth` - Bandwidth statistics
- `GET /api/v1/stats/overview` - Overview dashboard

## Supported Clients (HWID)

The HWID feature is compatible with clients that send `x-hwid` headers:
- Happ
- v2RayTun
- Koala Clash
- FlClashX
- Prizrak-Box
- Throne
- Shadowrocket
- Passwall (OpenWRT)
- Clash Mi
- Karing
- Incy

## Development

### Project Structure

```
litexray/
├── cmd/
│   ├── panel/          # Main panel binary
│   ├── node/           # Node agent (optional)
│   └── bot/            # Telegram bot
├── internal/
│   ├── config/         # Configuration loading
│   ├── database/       # SQLite database layer
│   ├── handler/        # HTTP handlers
│   ├── middleware/     # HWID, Auth, Rate limiting
│   ├── model/          # Data models
│   └── service/        # Business logic
├── web/
│   └── src/            # Svelte frontend
├── scripts/
│   └── install.sh      # Installation script
└── docs/               # Documentation
```

### Running Tests

```bash
go test ./...
```

### Load Testing

```bash
# Install k6
sudo apt install k6

# Run load test
k6 run tests/load_test.js
```

## Security Checklist

- [ ] Change default admin password
- [ ] Set strong JWT secret (32+ chars)
- [ ] Enable HTTPS (Caddy auto-certificates)
- [ ] Configure firewall (only 80, 443, 443/xray open)
- [ ] Set up regular database backups
- [ ] Enable rate limiting
- [ ] Configure Telegram bot webhook secret
- [ ] Review HWID settings for your use case

## License

MIT License - See LICENSE file for details

## Support

- Documentation: https://docs.litexray.com
- Issues: https://github.com/litexray/litexray/issues
- Telegram: @litexray_support

---

Built with ❤️ using Go, SQLite, and Svelte
