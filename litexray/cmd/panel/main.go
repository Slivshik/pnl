package main

import (
"fmt"
"log"
"os"
"os/signal"
"syscall"
"time"

"github.com/gofiber/fiber/v2"
"github.com/gofiber/fiber/v2/middleware/cors"
"github.com/gofiber/fiber/v2/middleware/logger"
"github.com/gofiber/fiber/v2/middleware/recover"
"github.com/prometheus/client_golang/prometheus/promhttp"

"github.com/litexray/internal/config"
"github.com/litexray/internal/database"
"github.com/litexray/internal/handler"
"github.com/litexray/internal/middleware"
"github.com/litexray/internal/service"
)

func main() {
// Load configuration
cfg, err := config.Load("config.yaml")
if err != nil {
log.Fatalf("Failed to load config: %v", err)
}

// Initialize database
db, err := database.New(cfg.Database.Path)
if err != nil {
log.Fatalf("Failed to initialize database: %v", err)
}
defer db.Close()

// Initialize schema if needed
if err := db.InitSchema(); err != nil {
log.Fatalf("Failed to initialize schema: %v", err)
}

// Initialize services
subService := service.NewSubscriptionService(db)
userService := service.NewUserService(db)
nodeService := service.NewNodeService(db)

// Create Fiber app
app := fiber.New(fiber.Config{
ReadTimeout:  cfg.Server.ReadTimeout,
WriteTimeout: cfg.Server.WriteTimeout,
IdleTimeout:  cfg.Server.IdleTimeout,
ErrorHandler: customErrorHandler,
})

// Global middleware
app.Use(recover.New())
app.Use(logger.New())
app.Use(cors.New())
app.Use(middleware.RateLimitMiddleware(cfg.Security.RateLimitRequests))

// HWID enforcement middleware
hwidConfig := middleware.HWIDConfig{
Enabled:       cfg.Security.HWIDEnabled,
FallbackLimit: cfg.Security.HWIDFallbackLimit,
StrictMode:    true,
}
app.Use(middleware.HWIDMiddleware(db, hwidConfig))

// Public routes
app.Get("/health", healthHandler)
app.Get("/metrics", promhttp.Handler())

// Subscription endpoints (with HWID enforcement)
app.Get("/api/v1/sub/:uuid", subscriptionHandler(subService))

// Subscription page (HTML)
app.Get("/sub/:uuid", subscriptionPageHandler(db))

// API v1 routes
api := app.Group("/api/v1")

// Auth routes
auth := api.Group("/auth")
auth.Post("/login", loginHandler(db))
auth.Post("/refresh", refreshHandler)

// Protected routes
protected := api.Use(authMiddleware(cfg.JWT.Secret))

// User management
users := protected.Group("/users")
users.Get("/", listUsersHandler(userService))
users.Post("/", createUserHandler(userService))
users.Get("/:id", getUserHandler(userService))
users.Put("/:id", updateUserHandler(userService))
users.Delete("/:id", deleteUserHandler(userService))
users.Post("/bulk/delete", bulkDeleteUsersHandler(userService))
users.Post("/:id/reset_traffic", resetTrafficHandler(userService))
users.Get("/:id/traffic", getUserTrafficHandler(db))
users.Get("/:id/devices", getHWIDDevicesHandler(db))
users.Delete("/:id/devices/:device_id", deleteHWIDDeviceHandler(db))

// Node management
nodes := protected.Group("/nodes")
nodes.Get("/", listNodesHandler(nodeService))
nodes.Post("/", createNodeHandler(nodeService))
nodes.Get("/:id", getNodeHandler(nodeService))
nodes.Put("/:id", updateNodeHandler(nodeService))
nodes.Delete("/:id", deleteNodeHandler(nodeService))
nodes.Get("/:id/config", getNodeConfigHandler(nodeService))
nodes.Post("/:id/report_traffic", reportTrafficHandler(nodeService))

// Stats
stats := protected.Group("/stats")
stats.Get("/bandwidth", getBandwidthStatsHandler(db))
stats.Get("/overview", getOverviewStatsHandler(db))

// Plans
plans := protected.Group("/plans")
plans.Get("/", listPlansHandler(db))
plans.Post("/", createPlanHandler(db))
plans.Put("/:id", updatePlanHandler(db))
plans.Delete("/:id", deletePlanHandler(db))

// Webhooks (incoming)
webhooks := api.Group("/webhook")
webhooks.Post("/payment/:gateway", paymentWebhookHandler(db))

// Telegram webhook
api.Post("/telegram/webhook", telegramWebhookHandler(db))

// Start background jobs
go startBackgroundJobs(db)

// Graceful shutdown
go func() {
sigChan := make(chan os.Signal, 1)
signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
<-sigChan
log.Println("Shutting down...")
app.ShutdownWithTimeout(10 * time.Second)
}()

// Start server
addr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
log.Printf("Starting LiteXray Panel on %s", addr)
if err := app.Listen(addr); err != nil {
log.Fatalf("Failed to start server: %v", err)
}
}

func healthHandler(c *fiber.Ctx) error {
return c.JSON(fiber.Map{
"status": "healthy",
"time":   time.Now().Unix(),
})
}

func customErrorHandler(c *fiber.Ctx, err error) error {
code := fiber.StatusInternalServerError
if e, ok := err.(*fiber.Error); ok {
code = e.Code
}

return c.Status(code).JSON(fiber.Map{
"error":   true,
"message": err.Error(),
})
}
