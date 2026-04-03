package model

import (
	"time"
)

// User represents a proxy user
type User struct {
	ID                uint      `gorm:"primaryKey" json:"id"`
	UUID              string    `gorm:"uniqueIndex;not null" json:"uuid"`
	Username          string    `gorm:"uniqueIndex;not null" json:"username"`
	Email             string    `json:"email"`
	TrafficLimitBytes int64     `gorm:"default:0" json:"traffic_limit_bytes"` // 0 = unlimited
	TrafficUsedBytes  int64     `gorm:"default:0" json:"traffic_used_bytes"`
	ExpireAt          int64     `gorm:"index" json:"expire_at"` // Unix timestamp
	Status            string    `gorm:"default:'active';index" json:"status"`   // active, disabled, expired
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
	TelegramID        *int64    `gorm:"uniqueIndex" json:"telegram_id,omitempty"`
	Note              string    `json:"note"`
	ResetDay          int       `gorm:"default:1" json:"reset_day"` // Day of month to reset traffic (1-31)
}

// Plan represents a subscription plan for sale
type Plan struct {
	ID                uint    `gorm:"primaryKey" json:"id"`
	Name              string  `gorm:"not null" json:"name"`
	Description       string  `json:"description"`
	Price             float64 `gorm:"type:decimal(10,2);not null" json:"price"`
	Currency          string  `gorm:"default:'USD'" json:"currency"`
	TrafficLimitBytes int64   `gorm:"not null" json:"traffic_limit_bytes"`
	DurationDays      int     `gorm:"not null" json:"duration_days"`
	IsActive          bool    `gorm:"default:true" json:"is_active"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

// Order represents a purchase order
type Order struct {
	ID              uint      `gorm:"primaryKey" json:"id"`
	UserID          uint      `gorm:"index;not null" json:"user_id"`
	PlanID          uint      `gorm:"index;not null" json:"plan_id"`
	Amount          float64   `gorm:"type:decimal(10,2);not null" json:"amount"`
	Currency        string    `json:"currency"`
	Status          string    `gorm:"default:'pending';index" json:"status"` // pending, paid, failed, cancelled
	PaymentGateway  string    `json:"payment_gateway"`
	TransactionID   string    `gorm:"index" json:"transaction_id"`
	CreatedAt       time.Time `json:"created_at"`
	PaidAt          *time.Time `json:"paid_at,omitempty"`
	User            User      `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Plan            Plan      `gorm:"foreignKey:PlanID" json:"plan,omitempty"`
}

// Node represents an Xray node
type Node struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	Name         string    `gorm:"not null" json:"name"`
	Address      string    `gorm:"not null" json:"address"` // IP or domain
	Port         int       `json:"port"`
	APIPort      int       `json:"api_port"`
	Token        string    `gorm:"uniqueIndex" json:"-"` // Authentication token
	Status       string    `gorm:"default:'offline';index" json:"status"` // online, offline
	LastSeenAt   *time.Time `json:"last_seen_at"`
	XrayVersion  string    `json:"xray_version"`
	Config       string    `gorm:"type:text" json:"config,omitempty"` // Custom node config
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// TrafficLog stores traffic usage data
type TrafficLog struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"index;not null" json:"user_id"`
	NodeID    uint      `gorm:"index;not null" json:"node_id"`
	BytesUp   int64     `gorm:"not null" json:"bytes_up"`
	BytesDown int64     `gorm:"not null" json:"bytes_down"`
	LoggedAt  int64     `gorm:"index;not null" json:"logged_at"` // Unix timestamp (daily aggregate)
	User      User      `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Node      Node      `gorm:"foreignKey:NodeID" json:"node,omitempty"`
}

// Inbound represents an Xray inbound configuration
type Inbound struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	NodeID      uint      `gorm:"index;not null" json:"node_id"`
	Tag         string    `gorm:"uniqueIndex;not null" json:"tag"`
	Protocol    string    `gorm:"not null" json:"protocol"` // vless, vmess, trojan, shadowsocks
	Port        int       `gorm:"not null" json:"port"`
	Settings    string    `gorm:"type:text" json:"settings"` // JSON settings
	StreamSettings string `gorm:"type:text" json:"stream_settings"` // JSON stream settings
	Sniffing    string    `gorm:"type:text" json:"sniffing"` // JSON sniffing settings
	IsActive    bool      `gorm:"default:true" json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	Node        Node      `gorm:"foreignKey:NodeID" json:"node,omitempty"`
}

// SubscriptionPlan links users to inbounds (squads)
type SubscriptionPlan struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Name      string    `gorm:"not null" json:"name"`
	InboundIDs []uint   `gorm:"serializer:json" json:"inbound_ids"` // Array of inbound IDs
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Webhook stores webhook configurations
type Webhook struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	URL         string    `gorm:"not null" json:"url"`
	Events      []string  `gorm:"serializer:json" json:"events"` // Events to trigger webhook
	IsActive    bool      `gorm:"default:true" json:"is_active"`
	Secret      string    `json:"secret"` // For signature verification
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Admin represents panel admin users
type Admin struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Username  string    `gorm:"uniqueIndex;not null" json:"username"`
	Password  string    `gorm:"not null" json:"-"` // bcrypt hashed
	Role      string    `gorm:"default:'admin'" json:"role"` // admin, readonly
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
