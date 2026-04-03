package middleware

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/litexray/internal/database"
	"github.com/litexray/internal/model"
)

// HWIDConfig holds HWID enforcement settings
type HWIDConfig struct {
	Enabled         bool
	FallbackLimit   int32
	StrictMode      bool // Return 404 if HWID header missing
}

// HWIDMiddleware enforces device limits based on HWID headers
func HWIDMiddleware(db *database.Database, config HWIDConfig) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Skip if HWID is disabled globally
		if !config.Enabled {
			return c.Next()
		}

		// Only enforce on subscription endpoints
		if !strings.HasPrefix(c.Path(), "/api/v1/sub/") {
			return c.Next()
		}

		// Extract UUID from path
		uuid := c.Params("uuid")
		if uuid == "" {
			return c.Next()
		}

		// Get user from database
		var user model.User
		err := db.DB.QueryRow(`
			SELECT id, uuid, hwid_limit, hwid_enabled 
			FROM users 
			WHERE uuid = ? AND status = 'active'
		`, uuid).Scan(&user.ID, &user.UUID, &user.HWIDLimit, &user.HWIDEnabled)

		if err != nil {
			// User not found or inactive
			return c.Status(fiber.StatusNotFound).SendString("Subscription not found")
		}

		// Check if HWID is enabled for this user
		if !user.HWIDEnabled {
			return c.Next()
		}

		// Determine HWID limit (user-specific or fallback)
		limit := config.FallbackLimit
		if user.HWIDLimit.Valid {
			limit = user.HWIDLimit.Int32
		}

		// Get HWID from headers
		hwid := c.Get("x-hwid")
		deviceOS := c.Get("x-device-os")
		deviceModel := c.Get("x-device-model")
		appVersion := c.Get("x-ver-os")
		userAgent := c.Get("User-Agent")
		clientIP := c.IP()

		// Set response headers for client compatibility
		c.Set("x-hwid-active", "true")

		if hwid == "" {
			c.Set("x-hwid-not-supported", "true")
			if config.StrictMode {
				return c.Status(fiber.StatusNotFound).SendString("HWID required")
			}
			// Allow without HWID if not strict mode
			return c.Next()
		}

		// Hash the HWID for privacy
		hwidHash := hashHWID(hwid)

		// Check if this HWID is already registered
		var existingID int64
		err = db.DB.QueryRow(`
			SELECT id FROM hwid_devices 
			WHERE user_id = ? AND hwid_hash = ?
		`, user.ID, hwidHash).Scan(&existingID)

		if err == sql.ErrNoRows {
			// New device - check limit
			var deviceCount int
			err = db.DB.QueryRow(`
				SELECT COUNT(*) FROM hwid_devices 
				WHERE user_id = ?
			`, user.ID).Scan(&deviceCount)

			if err != nil {
				return c.Status(fiber.StatusInternalServerError).SendString("Database error")
			}

			if int32(deviceCount) >= limit {
				c.Set("x-hwid-max-devices-reached", "true")
				c.Set("x-hwid-limit", fmt.Sprintf("%d", limit))
				return c.Status(fiber.StatusForbidden).SendString("Device limit reached")
			}

			// Register new device
			_, err = db.DB.Exec(`
				INSERT INTO hwid_devices (user_id, hwid_hash, device_os, device_model, app_version, ip_address, user_agent, last_seen)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?)
			`, user.ID, hwidHash, deviceOS, deviceModel, appVersion, clientIP, userAgent, time.Now().Unix())

			if err != nil {
				// Log error but don't block
				fmt.Printf("Failed to register HWID: %v\n", err)
			}
		} else if err == nil {
			// Update last seen for existing device
			_, _ = db.DB.Exec(`
				UPDATE hwid_devices 
				SET last_seen = ?, ip_address = ? 
				WHERE id = ?
			`, time.Now().Unix(), clientIP, existingID)
		}

		return c.Next()
	}
}

func hashHWID(hwid string) string {
	hash := sha256.Sum256([]byte(hwid))
	return hex.EncodeToString(hash[:])
}

// RateLimitMiddleware implements simple IP-based rate limiting
func RateLimitMiddleware(requestsPerMin int) fiber.Handler {
	type ClientRate struct {
		Count     int
		ResetTime time.Time
	}

	cache := make(map[string]*ClientRate)
	mu := sync.RWMutex{}

	return func(c *fiber.Ctx) error {
		ip := c.IP()
		now := time.Now()

		mu.Lock()
		client, exists := cache[ip]
		if !exists || now.After(client.ResetTime) {
			client = &ClientRate{
				Count:     0,
				ResetTime: now.Add(time.Minute),
			}
			cache[ip] = client
		}

		client.Count++
		count := client.Count
		mu.Unlock()

		if count > requestsPerMin {
			return c.Status(fiber.StatusTooManyRequests).SendString("Rate limit exceeded")
		}

		return c.Next()
	}
}
