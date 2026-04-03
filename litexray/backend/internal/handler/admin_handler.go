package handler

import (
	"strconv"
	"time"

	"github.com/litexray/panel/internal/middleware"
	"github.com/litexray/panel/internal/model"
	"github.com/litexray/panel/internal/service"

	"github.com/gofiber/fiber/v2"
)

// LoginHandler handles admin login
func LoginHandler(secret string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var req struct {
			Username string `json:"username"`
			Password string `json:"password"`
		}

		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "Invalid request body",
			})
		}

		// TODO: Get admin from DB and verify password
		// For now, return a demo token
		token, err := middleware.GenerateToken(1, req.Username, "admin", secret, 24*time.Hour)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "Failed to generate token",
			})
		}

		return c.JSON(fiber.Map{
			"token": token,
			"expires_in": 86400,
		})
	}
}

// RefreshTokenHandler handles token refresh
func RefreshTokenHandler() fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Implementation for token refresh
		return c.JSON(fiber.Map{
			"message": "Token refresh not yet implemented",
		})
	}
}

// ListNodes returns all nodes
func ListNodes(nodeService *service.NodeService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		nodes, err := nodeService.List()
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": err.Error(),
			})
		}

		stats, _ := nodeService.GetStats()

		return c.JSON(fiber.Map{
			"data":  nodes,
			"stats": stats,
		})
	}
}

// CreateNode creates a new node
func CreateNode(nodeService *service.NodeService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var req struct {
			Name    string `json:"name"`
			Address string `json:"address"`
			Port    int    `json:"port"`
			APIPort int    `json:"api_port"`
		}

		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "Invalid request body",
			})
		}

		node := &model.Node{
			Name:    req.Name,
			Address: req.Address,
			Port:    req.Port,
			APIPort: req.APIPort,
			Status:  "offline",
		}

		if err := nodeService.Create(node); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": err.Error(),
			})
		}

		return c.Status(fiber.StatusCreated).JSON(node)
	}
}

// GetNode returns a single node
func GetNode(nodeService *service.NodeService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		id, err := strconv.ParseUint(c.Params("id"), 10, 32)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "Invalid node ID",
			})
		}

		node, err := nodeService.GetByID(uint(id))
		if err != nil {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"error": "Node not found",
			})
		}

		return c.JSON(node)
	}
}

// UpdateNode updates a node
func UpdateNode(nodeService *service.NodeService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		id, err := strconv.ParseUint(c.Params("id"), 10, 32)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "Invalid node ID",
			})
		}

		node, err := nodeService.GetByID(uint(id))
		if err != nil {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"error": "Node not found",
			})
		}

		var req struct {
			Name    string `json:"name"`
			Address string `json:"address"`
			Port    int    `json:"port"`
			APIPort int    `json:"api_port"`
			Status  string `json:"status"`
		}

		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "Invalid request body",
			})
		}

		if req.Name != "" {
			node.Name = req.Name
		}
		if req.Address != "" {
			node.Address = req.Address
		}
		if req.Port > 0 {
			node.Port = req.Port
		}
		if req.APIPort > 0 {
			node.APIPort = req.APIPort
		}
		if req.Status != "" {
			node.Status = req.Status
		}

		if err := nodeService.Update(node); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": err.Error(),
			})
		}

		return c.JSON(node)
	}
}

// DeleteNode deletes a node
func DeleteNode(nodeService *service.NodeService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		id, err := strconv.ParseUint(c.Params("id"), 10, 32)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "Invalid node ID",
			})
		}

		if err := nodeService.Delete(uint(id)); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": err.Error(),
			})
		}

		return c.SendStatus(fiber.StatusNoContent)
	}
}

// GetNodeConfig returns Xray config for a node
func GetNodeConfig(nodeService *service.NodeService, userService *service.UserService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		id, err := strconv.ParseUint(c.Params("id"), 10, 32)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "Invalid node ID",
			})
		}

		node, err := nodeService.GetByID(uint(id))
		if err != nil {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"error": "Node not found",
			})
		}

		config, err := nodeService.GenerateConfig(node)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": err.Error(),
			})
		}

		return c.JSON(fiber.Map{
			"config": config,
		})
	}
}

// RegisterNode allows a node to register with the panel
func RegisterNode(nodeService *service.NodeService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var req struct {
			Token       string `json:"token"`
			XrayVersion string `json:"xray_version"`
		}

		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "Invalid request body",
			})
		}

		node, err := nodeService.GetByToken(req.Token)
		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Invalid token",
			})
		}

		now := time.Now()
		node.Status = "online"
		node.LastSeenAt = &now
		node.XrayVersion = req.XrayVersion

		if err := nodeService.Update(node); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": err.Error(),
			})
		}

		return c.JSON(fiber.Map{
			"message": "Registered successfully",
			"node_id": node.ID,
		})
	}
}

// ReportTraffic handles traffic reports from nodes
func ReportTraffic(statsService *service.StatsService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var req struct {
			NodeToken string `json:"node_token"`
			Reports   []struct {
				UserUUID  string `json:"user_uuid"`
				BytesUp   int64  `json:"bytes_up"`
				BytesDown int64  `json:"bytes_down"`
			} `json:"reports"`
		}

		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "Invalid request body",
			})
		}

		// Process reports asynchronously
		go func() {
			for range req.Reports {
				// Get user by UUID and update traffic
				// This is simplified - would need user service access
			}
		}()

		return c.JSON(fiber.Map{
			"message": "Traffic reported",
		})
	}
}

// ListPlans returns all subscription plans
func ListPlans(billingService *service.BillingService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		plans, err := billingService.ListPlans(true)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": err.Error(),
			})
		}

		return c.JSON(fiber.Map{
			"data": plans,
		})
	}
}

// CreatePlan creates a new subscription plan
func CreatePlan(billingService *service.BillingService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var req model.Plan
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "Invalid request body",
			})
		}

		if err := billingService.CreatePlan(&req); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": err.Error(),
			})
		}

		return c.Status(fiber.StatusCreated).JSON(req)
	}
}

// UpdatePlan updates a plan
func UpdatePlan(billingService *service.BillingService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		id, _ := strconv.ParseUint(c.Params("id"), 10, 32)
		
		var req model.Plan
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "Invalid request body",
			})
		}

		req.ID = uint(id)
		if err := billingService.UpdatePlan(&req); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": err.Error(),
			})
		}

		return c.JSON(req)
	}
}

// DeletePlan deletes a plan
func DeletePlan(billingService *service.BillingService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		id, _ := strconv.ParseUint(c.Params("id"), 10, 32)
		
		if err := billingService.DeletePlan(uint(id)); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": err.Error(),
			})
		}

		return c.SendStatus(fiber.StatusNoContent)
	}
}

// ListOrders returns all orders
func ListOrders(billingService *service.BillingService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		status := c.Query("status")
		orders, err := billingService.ListOrders(status)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": err.Error(),
			})
		}

		return c.JSON(fiber.Map{
			"data": orders,
		})
	}
}

// GetOrder returns a single order
func GetOrder(billingService *service.BillingService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		id, _ := strconv.ParseUint(c.Params("id"), 10, 32)
		
		order, err := billingService.GetOrder(uint(id))
		if err != nil {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"error": "Order not found",
			})
		}

		return c.JSON(order)
	}
}

// PaymentWebhook handles payment gateway callbacks
func PaymentWebhook(billingService *service.BillingService, userService *service.UserService, webhookService *service.WebhookService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		gateway := c.Params("gateway")
		
		// Parse payment webhook data based on gateway
		// This is a placeholder - actual implementation depends on payment gateway
		
		return c.JSON(fiber.Map{
			"message": "Webhook received",
			"gateway": gateway,
		})
	}
}

// TelegramWebhook handles Telegram bot webhooks
func TelegramWebhook() fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Forward to Telegram bot service
		return c.JSON(fiber.Map{
			"message": "Webhook received",
		})
	}
}

// GetBandwidthStats returns global bandwidth statistics
func GetBandwidthStats(statsService *service.StatsService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		days := c.QueryInt("days", 30)
		
		bandwidth, err := statsService.GetGlobalBandwidth(days)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": err.Error(),
			})
		}

		return c.JSON(bandwidth)
	}
}

// GetOverviewStats returns dashboard overview statistics
func GetOverviewStats(userService *service.UserService, nodeService *service.NodeService, statsService *service.StatsService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userStats, _ := userService.GetStats()
		nodeStats, _ := nodeService.GetStats()
		bandwidth, _ := statsService.GetGlobalBandwidth(1)

		return c.JSON(fiber.Map{
			"users":     userStats,
			"nodes":     nodeStats,
			"bandwidth": bandwidth,
		})
	}
}
