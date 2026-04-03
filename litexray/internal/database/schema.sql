-- Enable WAL mode for better performance
PRAGMA journal_mode = WAL;
PRAGMA synchronous = NORMAL;
PRAGMA cache_size = 10000;
PRAGMA temp_store = memory;
PRAGMA busy_timeout = 5000;

-- Users table with HWID and Squad support
CREATE TABLE IF NOT EXISTS users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    uuid TEXT UNIQUE NOT NULL,
    username TEXT UNIQUE NOT NULL,
    email TEXT,
    traffic_limit_bytes BIGINT NOT NULL DEFAULT 0,
    traffic_used_bytes BIGINT DEFAULT 0,
    expire_at INTEGER NOT NULL,
    status TEXT DEFAULT 'active' CHECK(status IN ('active', 'disabled', 'expired')),
    created_at INTEGER NOT NULL DEFAULT (strftime('%s', 'now')),
    updated_at INTEGER NOT NULL DEFAULT (strftime('%s', 'now')),
    telegram_id BIGINT UNIQUE,
    squad_id INTEGER,
    tags TEXT DEFAULT '[]',
    hwid_limit INTEGER,
    hwid_enabled BOOLEAN DEFAULT 1,
    allowed_ips TEXT DEFAULT '[]',
    FOREIGN KEY(squad_id) REFERENCES squads(id) ON DELETE SET NULL
);

-- HWID Devices table
CREATE TABLE IF NOT EXISTS hwid_devices (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL,
    hwid_hash TEXT NOT NULL,
    device_os TEXT,
    device_model TEXT,
    app_version TEXT,
    last_seen INTEGER NOT NULL DEFAULT (strftime('%s', 'now')),
    ip_address TEXT,
    user_agent TEXT,
    UNIQUE(user_id, hwid_hash),
    FOREIGN KEY(user_id) REFERENCES users(id) ON DELETE CASCADE
);

-- Squads for grouping users
CREATE TABLE IF NOT EXISTS squads (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL UNIQUE,
    type TEXT DEFAULT 'internal' CHECK(type IN ('internal', 'external')),
    traffic_limit_bytes BIGINT DEFAULT 0,
    hwid_limit INTEGER DEFAULT 2,
    inbound_ids TEXT DEFAULT '[]',
    created_at INTEGER NOT NULL DEFAULT (strftime('%s', 'now'))
);

-- Nodes (Xray instances)
CREATE TABLE IF NOT EXISTS nodes (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL UNIQUE,
    address TEXT NOT NULL,
    port INTEGER NOT NULL DEFAULT 443,
    api_port INTEGER NOT NULL DEFAULT 8081,
    token TEXT NOT NULL UNIQUE,
    status TEXT DEFAULT 'offline' CHECK(status IN ('online', 'offline', 'maintenance')),
    last_seen INTEGER,
    xray_version TEXT,
    cpu_usage REAL DEFAULT 0.0,
    memory_usage REAL DEFAULT 0.0,
    traffic_up BIGINT DEFAULT 0,
    traffic_down BIGINT DEFAULT 0,
    cost_per_gb REAL DEFAULT 0.0,
    config_profile TEXT DEFAULT '{}',
    created_at INTEGER NOT NULL DEFAULT (strftime('%s', 'now'))
);

-- Subscription Plans
CREATE TABLE IF NOT EXISTS plans (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    description TEXT,
    price REAL NOT NULL,
    currency TEXT DEFAULT 'USD',
    traffic_limit_bytes BIGINT NOT NULL,
    duration_days INTEGER NOT NULL,
    hwid_limit INTEGER DEFAULT 2,
    squad_id INTEGER,
    is_active BOOLEAN DEFAULT 1,
    created_at INTEGER NOT NULL DEFAULT (strftime('%s', 'now')),
    FOREIGN KEY(squad_id) REFERENCES squads(id) ON DELETE SET NULL
);

-- Orders/Payments
CREATE TABLE IF NOT EXISTS orders (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL,
    plan_id INTEGER NOT NULL,
    amount REAL NOT NULL,
    currency TEXT DEFAULT 'USD',
    status TEXT DEFAULT 'pending' CHECK(status IN ('pending', 'paid', 'failed', 'refunded')),
    payment_gateway TEXT,
    transaction_id TEXT,
    promo_code TEXT,
    discount_amount REAL DEFAULT 0.0,
    created_at INTEGER NOT NULL DEFAULT (strftime('%s', 'now')),
    paid_at INTEGER,
    FOREIGN KEY(user_id) REFERENCES users(id) ON DELETE CASCADE,
    FOREIGN KEY(plan_id) REFERENCES plans(id) ON DELETE RESTRICT
);

-- Traffic Logs (daily aggregates)
CREATE TABLE IF NOT EXISTS traffic_logs (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL,
    node_id INTEGER NOT NULL,
    bytes_up BIGINT NOT NULL,
    bytes_down BIGINT NOT NULL,
    logged_at INTEGER NOT NULL,
    UNIQUE(user_id, node_id, logged_at),
    FOREIGN KEY(user_id) REFERENCES users(id) ON DELETE CASCADE,
    FOREIGN KEY(node_id) REFERENCES nodes(id) ON DELETE CASCADE
);

-- Inbounds (Xray inbound configurations)
CREATE TABLE IF NOT EXISTS inbounds (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    tag TEXT NOT NULL UNIQUE,
    protocol TEXT NOT NULL,
    port INTEGER NOT NULL,
    settings TEXT NOT NULL DEFAULT '{}',
    stream_settings TEXT DEFAULT '{}',
    node_id INTEGER NOT NULL,
    squad_ids TEXT DEFAULT '[]',
    is_active BOOLEAN DEFAULT 1,
    FOREIGN KEY(node_id) REFERENCES nodes(id) ON DELETE CASCADE
);

-- Config Profiles
CREATE TABLE IF NOT EXISTS config_profiles (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL UNIQUE,
    inbounds TEXT DEFAULT '[]',
    routing TEXT DEFAULT '{}',
    policy TEXT DEFAULT '{}',
    log_config TEXT DEFAULT '{}',
    is_default BOOLEAN DEFAULT 0
);

-- Admin Users
CREATE TABLE IF NOT EXISTS admin_users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    username TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    role TEXT DEFAULT 'readonly' CHECK(role IN ('admin', 'operator', 'readonly')),
    totp_secret TEXT,
    telegram_id BIGINT UNIQUE,
    created_at INTEGER NOT NULL DEFAULT (strftime('%s', 'now')),
    last_login INTEGER
);

-- Webhook Configurations
CREATE TABLE IF NOT EXISTS webhooks (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    event_type TEXT NOT NULL,
    url TEXT NOT NULL,
    secret TEXT,
    is_active BOOLEAN DEFAULT 1,
    created_at INTEGER NOT NULL DEFAULT (strftime('%s', 'now'))
);

-- Webhook Logs
CREATE TABLE IF NOT EXISTS webhook_logs (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    event_type TEXT NOT NULL,
    url TEXT NOT NULL,
    payload TEXT,
    response TEXT,
    status_code INTEGER,
    success BOOLEAN DEFAULT 0,
    attempted_at INTEGER NOT NULL DEFAULT (strftime('%s', 'now'))
);

-- Promo Codes
CREATE TABLE IF NOT EXISTS promo_codes (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    code TEXT NOT NULL UNIQUE,
    discount_percent REAL DEFAULT 0.0,
    discount_fixed REAL DEFAULT 0.0,
    max_uses INTEGER,
    current_uses INTEGER DEFAULT 0,
    expires_at INTEGER,
    is_active BOOLEAN DEFAULT 1,
    applicable_plan_ids TEXT DEFAULT '[]',
    created_at INTEGER NOT NULL DEFAULT (strftime('%s', 'now'))
);

-- Blocked IPs (for torrent/abuse blocking)
CREATE TABLE IF NOT EXISTS blocked_ips (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL,
    ip_address TEXT NOT NULL,
    reason TEXT,
    block_until INTEGER,
    created_at INTEGER NOT NULL DEFAULT (strftime('%s', 'now')),
    FOREIGN KEY(user_id) REFERENCES users(id) ON DELETE CASCADE
);

-- Create indexes for performance
CREATE INDEX IF NOT EXISTS idx_users_uuid ON users(uuid);
CREATE INDEX IF NOT EXISTS idx_users_status ON users(status);
CREATE INDEX IF NOT EXISTS idx_users_expire_at ON users(expire_at);
CREATE INDEX IF NOT EXISTS idx_users_squad_id ON users(squad_id);
CREATE INDEX IF NOT EXISTS idx_hwid_devices_user_id ON hwid_devices(user_id);
CREATE INDEX IF NOT EXISTS idx_hwid_devices_hash ON hwid_devices(hwid_hash);
CREATE INDEX IF NOT EXISTS idx_traffic_logs_user_id ON traffic_logs(user_id);
CREATE INDEX IF NOT EXISTS idx_traffic_logs_logged_at ON traffic_logs(logged_at);
CREATE INDEX IF NOT EXISTS idx_orders_user_id ON orders(user_id);
CREATE INDEX IF NOT EXISTS idx_orders_status ON orders(status);
CREATE INDEX IF NOT EXISTS idx_nodes_status ON nodes(status);
CREATE INDEX IF NOT EXISTS idx_inbounds_node_id ON inbounds(node_id);
CREATE INDEX IF NOT EXISTS idx_webhook_logs_attempted_at ON webhook_logs(attempted_at);
