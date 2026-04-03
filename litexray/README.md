# LiteXray - Lightweight Xray Panel

A high-performance, low-resource Xray management panel with Telegram bot integration for selling subscriptions.

## Features

- **User Management**: CRUD, bulk operations, traffic limits, expiration tracking
- **Node Management**: Multi-node support, health monitoring, dynamic config reload
- **Multi-Protocol**: VLESS, VMess, Trojan, Shadowsocks on same port
- **Telegram Bot**: Full shop experience with payment integration
- **Subscription Page**: Beautiful client page with config downloads
- **Traffic Statistics**: Real-time monitoring with historical data
- **Billing System**: Plans, orders, payment webhooks, promo codes
- **Webhooks**: Event notifications to external services
- **Prometheus Metrics**: Export for external monitoring

## Architecture

```
┌─────────────────┐     ┌─────────────────┐     ┌─────────────────┐
│   Web Panel     │────▶│   SQLite DB     │◀────│  Telegram Bot   │
│   (Go Fiber)    │     │   (WAL Mode)    │     │   (Go Telebot)  │
└────────┬────────┘     └─────────────────┘     └─────────────────┘
         │                       ▲
         │                       │
         ▼                       │
┌─────────────────┐             │
│   Caddy (TLS)   │             │
└────────┬────────┘             │
         │                       │
         ▼                       │
┌─────────────────┐             │
│  Xray Node(s)   │─────────────┘
│  (xray-core)    │  Traffic Reports
└─────────────────┘
```

## Resource Requirements

- **Minimum**: 1 CPU, 1GB RAM, 10GB SSD (single-threaded)
- **Recommended**: 2 CPU, 4GB RAM, 20GB SSD (for 1,000 users)
- **Actual Usage**: ~150-200MB RAM under normal load

## Quick Start

```bash
# Installation
curl -fsSL https://raw.githubusercontent.com/yourorg/litexray/main/deploy/install.sh | bash

# Or build from source
cd backend
go build -o litexray ./cmd/main.go

# Run
./litexray --config config.yaml
```

## Directory Structure

```
litexray/
├── backend/          # Go backend (panel + API)
│   ├── cmd/          # Main entry point
│   └── internal/     # Internal packages
├── bot/              # Telegram bot
│   ├── cmd/          # Bot entry point
│   └── internal/     # Bot logic
├── frontend/         # Svelte frontend
├── deploy/           # Installation scripts
└── docs/             # Documentation
```

## License

MIT License
