package handler

import (
	"strconv"
	"time"

	"github.com/litexray/panel/internal/model"
	"github.com/litexray/panel/internal/service"

	"github.com/gofiber/fiber/v2"
)

// ListUsers returns paginated list of users with filters
func ListUsers(userService *service.UserService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		status := c.Query("status")
		search := c.Query("search")
		page, _ := strconv.Atoi(c.Query("page", "1"))
		pageSize, _ := strconv.Atoi(c.Query("page_size", "20"))

		if pageSize > 100 {
			pageSize = 100
		}

		filters := service.UserFilters{
			Status:   status,
			Search:   search,
			Page:     page,
			PageSize: pageSize,
		}

		users, total, err := userService.List(filters)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": err.Error(),
			})
		}

		return c.JSON(fiber.Map{
			"data":  users,
			"total": total,
			"page":  page,
			"pages": (total + int64(pageSize) - 1) / int64(pageSize),
		})
	}
}

// CreateUser creates a new user
func CreateUser(userService *service.UserService, webhookService *service.WebhookService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var req struct {
			Username          string `json:"username"`
			Email             string `json:"email"`
			TrafficLimitBytes int64  `json:"traffic_limit_bytes"`
			TrafficLimitGB    int64  `json:"traffic_limit_gb"` // Alternative in GB
			ExpireAt          int64  `json:"expire_at"`
			ExpireDays        int    `json:"expire_days"` // Alternative in days
			Note              string `json:"note"`
			ResetDay          int    `json:"reset_day"`
		}

		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "Invalid request body",
			})
		}

		// Validate username
		if req.Username == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "Username is required",
			})
		}

		// Check if username exists
		existing, _ := userService.GetByUsername(req.Username)
		if existing != nil {
			return c.Status(fiber.StatusConflict).JSON(fiber.Map{
				"error": "Username already exists",
			})
		}

		user := &model.User{
			Username: req.Username,
			Email:    req.Email,
			Note:     req.Note,
			ResetDay: req.ResetDay,
		}

		// Set traffic limit
		if req.TrafficLimitGB > 0 {
			user.TrafficLimitBytes = req.TrafficLimitGB * 1024 * 1024 * 1024
		} else {
			user.TrafficLimitBytes = req.TrafficLimitBytes
		}

		// Set expiration
		if req.ExpireDays > 0 {
			user.ExpireAt = time.Now().AddDate(0, 0, req.ExpireDays).Unix()
		} else if req.ExpireAt > 0 {
			user.ExpireAt = req.ExpireAt
		} else {
			user.ExpireAt = time.Now().AddDate(1, 0, 0).Unix()
		}

		if err := userService.Create(user); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": err.Error(),
			})
		}

		// Trigger webhook
		go webhookService.Trigger("user.created", user)

		return c.Status(fiber.StatusCreated).JSON(user)
	}
}

// GetUser returns a single user by ID
func GetUser(userService *service.UserService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		id, err := strconv.ParseUint(c.Params("id"), 10, 32)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "Invalid user ID",
			})
		}

		user, err := userService.GetByID(uint(id))
		if err != nil {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"error": "User not found",
			})
		}

		return c.JSON(user)
	}
}

// UpdateUser updates an existing user
func UpdateUser(userService *service.UserService, webhookService *service.WebhookService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		id, err := strconv.ParseUint(c.Params("id"), 10, 32)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "Invalid user ID",
			})
		}

		user, err := userService.GetByID(uint(id))
		if err != nil {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"error": "User not found",
			})
		}

		var req struct {
			Username          string `json:"username"`
			Email             string `json:"email"`
			TrafficLimitBytes int64  `json:"traffic_limit_bytes"`
			TrafficLimitGB    int64  `json:"traffic_limit_gb"`
			ExpireAt          int64  `json:"expire_at"`
			ExpireDays        int    `json:"expire_days"`
			Status            string `json:"status"`
			Note              string `json:"note"`
			ResetDay          int    `json:"reset_day"`
		}

		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "Invalid request body",
			})
		}

		// Update fields
		if req.Username != "" {
			user.Username = req.Username
		}
		if req.Email != "" {
			user.Email = req.Email
		}
		if req.TrafficLimitGB > 0 {
			user.TrafficLimitBytes = req.TrafficLimitGB * 1024 * 1024 * 1024
		} else if req.TrafficLimitBytes >= 0 {
			user.TrafficLimitBytes = req.TrafficLimitBytes
		}
		if req.ExpireDays > 0 {
			user.ExpireAt = time.Now().AddDate(0, 0, req.ExpireDays).Unix()
		} else if req.ExpireAt > 0 {
			user.ExpireAt = req.ExpireAt
		}
		if req.Status != "" {
			user.Status = req.Status
		}
		if req.Note != "" {
			user.Note = req.Note
		}
		if req.ResetDay > 0 && req.ResetDay <= 31 {
			user.ResetDay = req.ResetDay
		}

		if err := userService.Update(user); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": err.Error(),
			})
		}

		go webhookService.Trigger("user.updated", user)

		return c.JSON(user)
	}
}

// DeleteUser deletes a user
func DeleteUser(userService *service.UserService, webhookService *service.WebhookService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		id, err := strconv.ParseUint(c.Params("id"), 10, 32)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "Invalid user ID",
			})
		}

		user, err := userService.GetByID(uint(id))
		if err != nil {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"error": "User not found",
			})
		}

		if err := userService.Delete(uint(id)); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": err.Error(),
			})
		}

		go webhookService.Trigger("user.deleted", fiber.Map{"id": id, "uuid": user.UUID})

		return c.SendStatus(fiber.StatusNoContent)
	}
}

// BulkDeleteUsers deletes multiple users
func BulkDeleteUsers(userService *service.UserService, webhookService *service.WebhookService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var req struct {
			IDs    []uint `json:"ids"`
			Status string `json:"status"` // Delete by status if IDs not provided
		}

		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "Invalid request body",
			})
		}

		var count int64
		if len(req.IDs) > 0 {
			// Get users for webhook before deletion
			var users []model.User
			count = int64(len(req.IDs))
			userService.GetDB().Where("id IN ?", req.IDs).Find(&users)
			
			if err := userService.BulkDelete(req.IDs); err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
					"error": err.Error(),
				})
			}

			go webhookService.Trigger("user.bulk_deleted", fiber.Map{"count": count})
		} else if req.Status != "" {
			// Delete by status
			var users []model.User
			userService.GetDB().Where("status = ?", req.Status).Find(&users)
			count = int64(len(users))

			if err := userService.GetDB().Where("status = ?", req.Status).Delete(&model.User{}).Error; err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
					"error": err.Error(),
				})
			}

			go webhookService.Trigger("user.bulk_deleted", fiber.Map{"count": count, "status": req.Status})
		}

		return c.JSON(fiber.Map{
			"deleted_count": count,
		})
	}
}

// ResetUserTraffic resets a user's traffic usage
func ResetUserTraffic(userService *service.UserService, statsService *service.StatsService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		id, err := strconv.ParseUint(c.Params("id"), 10, 32)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "Invalid user ID",
			})
		}

		if err := userService.ResetTraffic(uint(id)); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": err.Error(),
			})
		}

		return c.JSON(fiber.Map{
			"message": "Traffic reset successfully",
		})
	}
}

// GetUserTraffic returns traffic statistics for a user
func GetUserTraffic(statsService *service.StatsService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		id, err := strconv.ParseUint(c.Params("id"), 10, 32)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "Invalid user ID",
			})
		}

		days := c.QueryInt("days", 30)
		traffic, err := statsService.GetUserTraffic(uint(id), days)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": err.Error(),
			})
		}

		return c.JSON(fiber.Map{
			"user_id": id,
			"traffic": traffic,
		})
	}
}

// SubscriptionHandler returns subscription config for a user
func SubscriptionHandler(userService *service.UserService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		uuid := c.Params("uuid")
		
		user, err := userService.GetByUUID(uuid)
		if err != nil {
			return c.Status(fiber.StatusNotFound).SendString("User not found")
		}

		// Check if user is active
		if user.Status != "active" {
			return c.Status(fiber.StatusForbidden).SendString("User is not active")
		}

		// Check expiration
		if time.Now().Unix() > user.ExpireAt {
			return c.Status(fiber.StatusForbidden).SendString("Subscription expired")
		}

		// Check traffic limit
		if user.TrafficLimitBytes > 0 && user.TrafficUsedBytes >= user.TrafficLimitBytes {
			return c.Status(fiber.StatusForbidden).SendString("Traffic limit exceeded")
		}

		// Generate subscription content (Sing-box format example)
		subContent := generateSubscriptionContent(user)

		c.Set("Content-Type", "text/plain")
		c.Set("Subscription-Userinfo", generateSubscriptionUserinfo(user))
		return c.SendString(subContent)
	}
}

func generateSubscriptionContent(user *model.User) string {
	// This would generate actual proxy configs based on user's assigned inbounds
	// For now, return a placeholder
	return "# LiteXray Subscription\n# User: " + user.Username + "\n# UUID: " + user.UUID
}

func generateSubscriptionUserinfo(user *model.User) string {
	remaining := user.TrafficLimitBytes - user.TrafficUsedBytes
	if user.TrafficLimitBytes == 0 {
		remaining = -1 // Unlimited
	}
	
	return "upload=" + strconv.FormatInt(user.TrafficUsedBytes, 10) + 
		"; download=" + strconv.FormatInt(remaining, 10) + 
		"; total=" + strconv.FormatInt(user.TrafficLimitBytes, 10) + 
		"; expire=" + strconv.FormatInt(user.ExpireAt, 10)
}
