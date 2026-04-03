package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/litexray/panel/internal/config"
	"github.com/litexray/panel/internal/database"
	"github.com/litexray/panel/internal/handler"
	"github.com/litexray/panel/internal/middleware"
	"github.com/litexray/panel/internal/service"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

func main() {
	configPath := flag.String("config", "config.yaml", "path to configuration file")
	flag.Parse()

	// Load configuration
	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Initialize database
	db, err := database.Init(cfg.Database.Path)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	// Initialize services
	userService := service.NewUserService(db)
	nodeService := service.NewNodeService(db)
	statsService := service.NewStatsService(db)
	billingService := service.NewBillingService(db)
	webhookService := service.NewWebhookService(db)

	// Create Fiber app
	app := fiber.New(fiber.Config{
		AppName:      "LiteXray Panel",
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
		IdleTimeout:  cfg.Server.IdleTimeout,
	})

	// Middleware
	app.Use(recover.New())
	app.Use(logger.New())
	app.Use(cors.New())

	// Health check
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	// Prometheus metrics
	app.Get("/metrics", func(c *fiber.Ctx) error {
		c.Set("Content-Type", "text/plain; version=0.0.4")
		// Return simple metrics placeholder
		return c.SendString("# LiteXray metrics\n# Full Prometheus integration pending\nlitexray_up 1\n")
	})

	// Public subscription endpoint
	app.Get("/sub/:uuid", handler.SubscriptionHandler(userService))

	// API routes
	api := app.Group("/api/v1")

	// Auth routes
	auth := api.Group("/auth")
	auth.Post("/login", handler.LoginHandler(cfg.JWT.Secret))
	auth.Post("/refresh", handler.RefreshTokenHandler())

	// Protected routes
	protected := api.Use(middleware.JWTAuth(cfg.JWT.Secret))

	// User routes
	users := protected.Group("/users")
	users.Get("/", handler.ListUsers(userService))
	users.Post("/", handler.CreateUser(userService, webhookService))
	users.Get("/:id", handler.GetUser(userService))
	users.Put("/:id", handler.UpdateUser(userService, webhookService))
	users.Delete("/:id", handler.DeleteUser(userService, webhookService))
	users.Post("/bulk/delete", handler.BulkDeleteUsers(userService, webhookService))
	users.Get("/:id/traffic", handler.GetUserTraffic(statsService))
	users.Post("/:id/reset_traffic", handler.ResetUserTraffic(userService, statsService))

	// Node routes
	nodes := protected.Group("/nodes")
	nodes.Get("/", handler.ListNodes(nodeService))
	nodes.Post("/", handler.CreateNode(nodeService))
	nodes.Get("/:id", handler.GetNode(nodeService))
	nodes.Put("/:id", handler.UpdateNode(nodeService))
	nodes.Delete("/:id", handler.DeleteNode(nodeService))
	nodes.Get("/:id/config", handler.GetNodeConfig(nodeService, userService))
	nodes.Post("/:id/report_traffic", handler.ReportTraffic(statsService))
	nodes.Post("/:id/register", handler.RegisterNode(nodeService))

	// Stats routes
	stats := protected.Group("/stats")
	stats.Get("/bandwidth", handler.GetBandwidthStats(statsService))
	stats.Get("/overview", handler.GetOverviewStats(userService, nodeService, statsService))

	// Plan routes
	plans := protected.Group("/plans")
	plans.Get("/", handler.ListPlans(billingService))
	plans.Post("/", handler.CreatePlan(billingService))
	plans.Put("/:id", handler.UpdatePlan(billingService))
	plans.Delete("/:id", handler.DeletePlan(billingService))

	// Order routes
	orders := protected.Group("/orders")
	orders.Get("/", handler.ListOrders(billingService))
	orders.Get("/:id", handler.GetOrder(billingService))

	// Webhook routes for payments
	webhooks := api.Group("/webhook")
	webhooks.Post("/payment/:gateway", handler.PaymentWebhook(billingService, userService, webhookService))

	// Telegram webhook (if using webhook mode)
	webhooks.Post("/telegram", handler.TelegramWebhook())

	// Static files (subscription page, admin UI)
	app.Static("/", "./static")

	// Graceful shutdown
	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
		<-sigChan
		log.Println("Shutting down...")
		app.Shutdown()
	}()

	// Start server
	addr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
	log.Printf("Starting LiteXray Panel on %s", addr)
	if err := app.Listen(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
