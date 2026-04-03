package model

import (
	"database/sql/driver"
	"encoding/json"
	"time"
)

// User represents a subscription user with HWID support
type User struct {
	ID                int64          `json:"id" db:"id"`
	UUID              string         `json:"uuid" db:"uuid"`
	Username          string         `json:"username" db:"username"`
	Email             sql.NullString `json:"email" db:"email"`
	TrafficLimitBytes int64          `json:"traffic_limit_bytes" db:"traffic_limit_bytes"`
	TrafficUsedBytes  int64          `json:"traffic_used_bytes" db:"traffic_used_bytes"`
	ExpireAt          int64          `json:"expire_at" db:"expire_at"` // Unix timestamp
	Status            string         `json:"status" db:"status"`         // active, disabled, expired
	CreatedAt         int64          `json:"created_at" db:"created_at"`
	UpdatedAt         int64          `json:"updated_at" db:"updated_at"`
	TelegramID        sql.NullInt64  `json:"telegram_id" db:"telegram_id"`
	
	// Squad & Grouping
	SquadID           sql.NullInt64  `json:"squad_id" db:"squad_id"`
	Tags              JSONField      `json:"tags" db:"tags"`
	
	// HWID Settings (override global)
	HWIDLimit         sql.NullInt32  `json:"hwid_limit" db:"hwid_limit"`
	HWIDEnabled       bool           `json:"hwid_enabled" db:"hwid_enabled"`
	
	// IP Restrictions
	AllowedIPs        JSONField      `json:"allowed_ips" db:"allowed_ips"`
}

// HWIDDevice represents a registered device for a user
type HWIDDevice struct {
	ID           int64     `json:"id" db:"id"`
	UserID       int64     `json:"user_id" db:"user_id"`
	HWIDHash     string    `json:"hwid_hash" db:"hwid_hash"`
	DeviceOS     string    `json:"device_os" db:"device_os"`
	DeviceModel  string    `json:"device_model" db:"device_model"`
	AppVersion   string    `json:"app_version" db:"app_version"`
	LastSeen     int64     `json:"last_seen" db:"last_seen"`
	IPAddress    string    `json:"ip_address" db:"ip_address"`
	UserAgent    string    `json:"user_agent" db:"user_agent"`
}

// Squad represents a group of users with shared policies
type Squad struct {
	ID                int64     `json:"id" db:"id"`
	Name              string    `json:"name" db:"name"`
	Type              string    `json:"type" db:"type"` // internal, external
	TrafficLimitBytes int64     `json:"traffic_limit_bytes" db:"traffic_limit_bytes"`
	HWIDLimit         int32     `json:"hwid_limit" db:"hwid_limit"`
	InboundIDs        JSONField `json:"inbound_ids" db:"inbound_ids"`
	CreatedAt         int64     `json:"created_at" db:"created_at"`
}

// Node represents an Xray node instance
type Node struct {
	ID            int64          `json:"id" db:"id"`
	Name          string         `json:"name" db:"name"`
	Address       string         `json:"address" db:"address"`
	Port          int            `json:"port" db:"port"`
	APIPort       int            `json:"api_port" db:"api_port"`
	Token         string         `json:"-" db:"token"` // Auth token for node
	Status        string         `json:"status" db:"status"` // online, offline
	LastSeen      sql.NullInt64  `json:"last_seen" db:"last_seen"`
	XrayVersion   string         `json:"xray_version" db:"xray_version"`
	CPUUsage      float64        `json:"cpu_usage" db:"cpu_usage"`
	MemoryUsage   float64        `json:"memory_usage" db:"memory_usage"`
	TrafficUp     int64          `json:"traffic_up" db:"traffic_up"`
	TrafficDown   int64          `json:"traffic_down" db:"traffic_down"`
	CostPerGB     float64        `json:"cost_per_gb" db:"cost_per_gb"`
	ConfigProfile JSONField      `json:"config_profile" db:"config_profile"`
}

// Plan represents a subscription plan for sale
type Plan struct {
	ID                int64     `json:"id" db:"id"`
	Name              string    `json:"name" db:"name"`
	Description       string    `json:"description" db:"description"`
	Price             float64   `json:"price" db:"price"`
	Currency          string    `json:"currency" db:"currency"`
	TrafficLimitBytes int64     `json:"traffic_limit_bytes" db:"traffic_limit_bytes"`
	DurationDays      int       `json:"duration_days" db:"duration_days"`
	HWIDLimit         int32     `json:"hwid_limit" db:"hwid_limit"`
	SquadID           sql.NullInt64 `json:"squad_id" db:"squad_id"`
	IsActive          bool      `json:"is_active" db:"is_active"`
	CreatedAt         int64     `json:"created_at" db:"created_at"`
}

// Order represents a purchase transaction
type Order struct {
	ID              int64          `json:"id" db:"id"`
	UserID          int64          `json:"user_id" db:"user_id"`
	PlanID          int64          `json:"plan_id" db:"plan_id"`
	Amount          float64        `json:"amount" db:"amount"`
	Currency        string         `json:"currency" db:"currency"`
	Status          string         `json:"status" db:"status"` // pending, paid, failed, refunded
	PaymentGateway  string         `json:"payment_gateway" db:"payment_gateway"`
	TransactionID   string         `json:"transaction_id" db:"transaction_id"`
	PromoCode       sql.NullString `json:"promo_code" db:"promo_code"`
	DiscountAmount  float64        `json:"discount_amount" db:"discount_amount"`
	CreatedAt       int64          `json:"created_at" db:"created_at"`
	PaidAt          sql.NullInt64  `json:"paid_at" db:"paid_at"`
}

// TrafficLog stores aggregated traffic data
type TrafficLog struct {
	ID        int64 `json:"id" db:"id"`
	UserID    int64 `json:"user_id" db:"user_id"`
	NodeID    int64 `json:"node_id" db:"node_id"`
	BytesUp   int64 `json:"bytes_up" db:"bytes_up"`
	BytesDown int64 `json:"bytes_down" db:"bytes_down"`
	LoggedAt  int64 `json:"logged_at" db:"logged_at"` // Daily aggregate timestamp
}

// Inbound represents an Xray inbound configuration
type Inbound struct {
	ID          int64     `json:"id" db:"id"`
	Tag         string    `json:"tag" db:"tag"`
	Protocol    string    `json:"protocol" db:"protocol"` // vless, vmess, trojan, shadowsocks
	Port        int       `json:"port" db:"port"`
	Settings    JSONField `json:"settings" db:"settings"`
	StreamSettings JSONField `json:"stream_settings" db:"stream_settings"`
	NodeID      int64     `json:"node_id" db:"node_id"`
	SquadIDs    JSONField `json:"squad_ids" db:"squad_ids"` // Squads that can access this inbound
	IsActive    bool      `json:"is_active" db:"is_active"`
}

// ConfigProfile reusable Xray configuration template
type ConfigProfile struct {
	ID             int64     `json:"id" db:"id"`
	Name           string    `json:"name" db:"name"`
	Inbounds       JSONField `json:"inbounds" db:"inbounds"`
	Routing        JSONField `json:"routing" db:"routing"`
	Policy         JSONField `json:"policy" db:"policy"`
	LogConfig      JSONField `json:"log_config" db:"log_config"`
	IsDefault      bool      `json:"is_default" db:"is_default"`
}

// WebhookLog stores outgoing webhook attempts
type WebhookLog struct {
	ID          int64     `json:"id" db:"id"`
	Event       string    `json:"event" db:"event"`
	URL         string    `json:"url" db:"url"`
	Payload     string    `json:"payload" db:"payload"`
	Response    string    `json:"response" db:"response"`
	StatusCode  int       `json:"status_code" db:"status_code"`
	Success     bool      `json:"success" db:"success"`
	AttemptedAt int64     `json:"attempted_at" db:"attempted_at"`
}

// AdminUser for panel authentication
type AdminUser struct {
	ID           int64     `json:"id" db:"id"`
	Username     string    `json:"username" db:"username"`
	PasswordHash string    `json:"-" db:"password_hash"`
	Role         string    `json:"role" db:"role"` // admin, operator, readonly
	TOTPSecret   string    `json:"-" db:"totp_secret"`
	TelegramID   sql.NullInt64 `json:"telegram_id" db:"telegram_id"`
	CreatedAt    int64     `json:"created_at" db:"created_at"`
	LastLogin    sql.NullInt64 `json:"last_login" db:"last_login"`
}

// JSONField helper for JSON columns in SQLite
type JSONField []byte

func (j JSONField) Value() (driver.Value, error) {
	return string(j), nil
}

func (j *JSONField) Scan(value interface{}) error {
	if value == nil {
		*j = nil
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return ErrInvalidJSON
	}
	*j = bytes
	return nil
}

func (j JSONField) MarshalJSON() ([]byte, error) {
	if j == nil {
		return []byte("null"), nil
	}
	return j, nil
}

func (j *JSONField) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		*j = nil
		return nil
	}
	*j = data
	return nil
}

var ErrInvalidJSON = fmt.Errorf("invalid JSON field type")
