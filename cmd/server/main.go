// Package main E-commerce API
//
// @title Golang E-commerce API
// @version 1.0
// @description A comprehensive e-commerce backend API with advanced features including authentication, order management, search with Elasticsearch, and more.
// @termsOfService http://swagger.io/terms/
//
// @contact.name API Support
// @contact.url http://www.swagger.io/support
// @contact.email support@swagger.io
//
// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html
//
// @host localhost:8090
// @BasePath /api/v1
// @schemes http https
//
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.
package main

import (
	"context"
	"fmt"
	"golang-ecomm/internal/config"
	"golang-ecomm/internal/database"
	"golang-ecomm/internal/handlers"
	"golang-ecomm/internal/middleware"
	"golang-ecomm/internal/repositories"
	"golang-ecomm/internal/services"
	"golang-ecomm/internal/utils"
	"golang-ecomm/pkg/auth"
	"golang-ecomm/pkg/cache"
	"golang-ecomm/pkg/search"
	"golang-ecomm/pkg/validation"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "golang-ecomm/docs"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/helmet"
	"github.com/gofiber/fiber/v2/middleware/recover"
	fiberSwagger "github.com/swaggo/fiber-swagger"
	"go.uber.org/zap"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		panic(fmt.Sprintf("Failed to load configuration: %v", err))
	}

	if err := utils.InitLogger(cfg); err != nil {
		panic(fmt.Sprintf("Failed to initialize logger: %v", err))
	}
	defer utils.Logger.Sync()

	utils.Info("Starting application", zap.String("env", cfg.Server.Env))

	shutdownTelemetry, err := utils.InitTelemetry(cfg)
	if err != nil {
		utils.Fatal("Failed to initialize telemetry", zap.Error(err))
	}
	defer shutdownTelemetry(context.Background())

	mongoDB, err := database.NewMongoDB(cfg)
	if err != nil {
		utils.Fatal("Failed to connect to MongoDB", zap.Error(err))
	}

	redisClient, err := cache.NewRedisClient(cfg)
	if err != nil {
		utils.Fatal("Failed to connect to Redis", zap.Error(err))
	}

	esClient, err := search.NewElasticsearchClient(cfg)
	if err != nil {
		utils.Fatal("Failed to connect to Elasticsearch", zap.Error(err))
	}

	jwtManager := auth.NewJWTManager(cfg, redisClient)

	userRepo := repositories.NewUserRepository(mongoDB.Database)
	productRepo := repositories.NewProductRepository(mongoDB.Database)
	cartRepo := repositories.NewCartRepository(mongoDB.Database)
	orderRepo := repositories.NewOrderRepository(mongoDB.Database)
	otpRepo := repositories.NewOTPRepository(mongoDB.Database)
	mfaRepo := repositories.NewMFARepository(mongoDB.Database)

	emailService := services.NewEmailService(cfg)
	otpService := services.NewOTPService(otpRepo, emailService)
	mfaService := services.NewMFAService(mfaRepo, userRepo, jwtManager)
	authService := services.NewAuthService(userRepo, jwtManager, redisClient, cfg, otpService)
	userService := services.NewUserService(userRepo)
	searchService := services.NewSearchService(esClient, productRepo)
	productService := services.NewProductService(productRepo)
	cartService := services.NewCartService(cartRepo, productRepo)
	orderService := services.NewOrderService(orderRepo, cartService, productRepo)

	// Initialize search index
	go func() {
		if err := searchService.InitializeIndex(context.Background()); err != nil {
			utils.Warn("Failed to initialize search index", zap.Error(err))
		}
	}()

	validator := validation.NewValidator()
	
	authHandler := handlers.NewAuthHandler(authService)
	userHandler := handlers.NewUserHandler(userService)
	productHandler := handlers.NewProductHandler(productService)
	cartHandler := handlers.NewCartHandler(cartService, validator)
	orderHandler := handlers.NewOrderHandler(orderService, validator)
	searchHandler := handlers.NewSearchHandler(searchService, validator)
	otpHandler := handlers.NewOTPHandler(otpService)
	mfaHandler := handlers.NewMFAHandler(mfaService, userRepo, jwtManager, redisClient)
	healthHandler := handlers.NewHealthHandler(mongoDB, redisClient)

	app := fiber.New(fiber.Config{
		ErrorHandler:          middleware.ErrorHandler(),
		DisableStartupMessage: true,
		ServerHeader:          "golang-ecomm",
		AppName:               "E-commerce API v1.0",
		ReadTimeout:           30 * time.Second,
		WriteTimeout:          30 * time.Second,
		IdleTimeout:           120 * time.Second,
		BodyLimit:             10 * 1024 * 1024, // 10MB
	})

	app.Use(recover.New())
	app.Use(middleware.Logger())
	app.Use(helmet.New(helmet.Config{
		XSSProtection:      "1; mode=block",
		ContentTypeNosniff: "nosniff",
		XFrameOptions:      "DENY",
		HSTSMaxAge:         31536000,
		ReferrerPolicy:     "no-referrer",
	}))
	app.Use(cors.New(cors.Config{
		AllowOrigins:     "http://localhost:3000,https://yourdomain.com",
		AllowMethods:     "GET,POST,PUT,DELETE,OPTIONS",
		AllowHeaders:     "Origin,Content-Type,Accept,Authorization,X-Request-ID",
		AllowCredentials: true,
		MaxAge:           300,
	}))

	app.Get("/health", healthHandler.Health)

	app.Get("/metrics", func(c *fiber.Ctx) error {
		// For now, return a simple metrics response
		// In production, use a Fiber-compatible metrics handler
		return c.SendString("# Metrics endpoint - implement with fiber-compatible handler\n")
	})

	// Swagger documentation
	app.Get("/swagger/*", fiberSwagger.WrapHandler)

	api := app.Group("/api/v1")
	api.Use(middleware.RateLimiter(redisClient, cfg))

	authGroup := api.Group("/auth")
	authGroup.Post("/register", authHandler.Register)
	authGroup.Post("/login", authHandler.Login)
	authGroup.Post("/mfa-login", mfaHandler.VerifyMFA)
	authGroup.Post("/refresh", authHandler.RefreshToken)
	authGroup.Post("/logout", authHandler.Logout)
	authGroup.Post("/forgot-password", authHandler.ForgotPassword)
	authGroup.Post("/reset-password", authHandler.ResetPassword)
	authGroup.Post("/verify-email", authHandler.VerifyEmail)

	otpGroup := api.Group("/otp")
	otpGroup.Post("/send", otpHandler.SendOTP)
	otpGroup.Post("/verify", otpHandler.VerifyOTP)
	otpGroup.Post("/resend", otpHandler.ResendOTP)

	mfaGroup := api.Group("/mfa")
	mfaGroup.Use(middleware.AuthRequired(jwtManager))
	mfaGroup.Post("/setup", mfaHandler.SetupTOTP)
	mfaGroup.Post("/verify-setup", mfaHandler.VerifySetup)
	mfaGroup.Get("/status", mfaHandler.GetStatus)
	mfaGroup.Delete("/disable", mfaHandler.Disable)
	mfaGroup.Post("/backup-codes", mfaHandler.GenerateBackupCodes)
	mfaGroup.Post("/verify-backup", mfaHandler.VerifyBackupCode)

	usersGroup := api.Group("/users")
	usersGroup.Use(middleware.AuthRequired(jwtManager))
	usersGroup.Get("/profile", userHandler.GetMe)

	productsGroup := api.Group("/products")
	productsGroup.Get("/", productHandler.ListProducts)
	productsGroup.Get("/:id", productHandler.GetProduct)
	
	protectedProductsGroup := productsGroup.Use(middleware.AuthRequired(jwtManager))
	protectedProductsGroup.Post("/", middleware.AdminRequired(), productHandler.CreateProduct)
	protectedProductsGroup.Put("/:id", middleware.AdminRequired(), productHandler.UpdateProduct)
	protectedProductsGroup.Delete("/:id", middleware.AdminRequired(), productHandler.DeleteProduct)

	// Cart routes
	cartGroup := api.Group("/cart")
	cartGroup.Use(middleware.AuthRequired(jwtManager))
	cartGroup.Get("/", cartHandler.GetCart)
	cartGroup.Post("/items", cartHandler.AddToCart)
	cartGroup.Put("/items/:productId", cartHandler.UpdateCartItem)
	cartGroup.Delete("/items/:productId", cartHandler.RemoveFromCart)
	cartGroup.Delete("/", cartHandler.ClearCart)
	cartGroup.Get("/count", cartHandler.GetItemCount)

	// Order routes
	orderGroup := api.Group("/orders")
	orderGroup.Use(middleware.AuthRequired(jwtManager))
	orderGroup.Post("/", orderHandler.CreateOrder)
	orderGroup.Get("/", orderHandler.GetUserOrders)
	orderGroup.Get("/:orderId", orderHandler.GetOrder)
	orderGroup.Get("/number/:orderNumber", orderHandler.GetOrderByNumber)
	orderGroup.Post("/:orderId/cancel", orderHandler.CancelOrder)
	orderGroup.Post("/:orderId/payment", orderHandler.ProcessPayment)

	// Admin order routes
	adminOrderGroup := api.Group("/admin/orders")
	adminOrderGroup.Use(middleware.AuthRequired(jwtManager))
	adminOrderGroup.Use(middleware.AdminRequired())
	adminOrderGroup.Get("/", orderHandler.GetAllOrders)
	adminOrderGroup.Put("/:orderId/status", orderHandler.UpdateOrderStatus)

	// Search routes
	searchGroup := api.Group("/search")
	searchGroup.Get("/products", searchHandler.SearchProducts)
	searchGroup.Get("/autocomplete", searchHandler.GetAutocomplete)
	searchGroup.Get("/filters", searchHandler.GetSearchFilters)
	searchGroup.Get("/trending", searchHandler.GetTrending)
	
	// Protected search routes
	protectedSearchGroup := searchGroup.Use(middleware.AuthRequired(jwtManager))
	protectedSearchGroup.Post("/track", searchHandler.TrackSearch)
	
	// Admin search routes
	adminSearchGroup := api.Group("/admin/search")
	adminSearchGroup.Use(middleware.AuthRequired(jwtManager))
	adminSearchGroup.Use(middleware.AdminRequired())
	adminSearchGroup.Post("/index/init", searchHandler.InitializeIndex)

	serverShutdown := make(chan struct{})
	
	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
		<-sigChan

		utils.Info("Shutting down server...")

		shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		if err := app.ShutdownWithContext(shutdownCtx); err != nil {
			utils.Error("Server forced to shutdown", zap.Error(err))
		}

		if err := mongoDB.Close(); err != nil {
			utils.Error("Error closing MongoDB connection", zap.Error(err))
		}

		if err := redisClient.Close(); err != nil {
			utils.Error("Error closing Redis connection", zap.Error(err))
		}

		if err := esClient.Close(); err != nil {
			utils.Error("Error closing Elasticsearch connection", zap.Error(err))
		}

		utils.Info("Server stopped gracefully")
		close(serverShutdown)
	}()

	address := fmt.Sprintf("%s:%s", cfg.Server.Host, cfg.Server.Port)
	utils.Info("Server starting", zap.String("address", address))

	if err := app.Listen(address); err != nil {
		utils.Fatal("Failed to start server", zap.Error(err))
	}

	<-serverShutdown
}