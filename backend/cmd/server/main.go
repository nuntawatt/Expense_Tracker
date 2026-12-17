package main

import (
	"context"
	"expense-tracker/config"
	"expense-tracker/database"
	"expense-tracker/pkg/ai"
	"expense-tracker/pkg/storage"
	appvalidator "expense-tracker/pkg/validator"
	"expense-tracker/routes"
	"expense-tracker/service/auth"
	"expense-tracker/service/category"
	"expense-tracker/service/dashboard"
	"expense-tracker/service/slip"
	"expense-tracker/service/speech"
	"expense-tracker/service/transaction"
	"expense-tracker/service/user"
	"fmt"
	"log"
	"log/slog"
	"os"
	"time"

	"github.com/gofiber/fiber/v3"
)

func main() {
	if err := run(); err != nil {
		slog.Error("application stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	validate := appvalidator.New()

	if err := appvalidator.RegisterAuth(validate); err != nil {
		return fmt.Errorf("register auth validations: %w", err)
	}

	// สร้าง Context เวลา 10 วินาที เอาไว้จำกัดเวลาการทำงานของ db
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	db, err := database.Connect(ctx, cfg)
	if err != nil {
		return fmt.Errorf("connect database: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("get database connection: %w", err)
	}
	defer sqlDB.Close()

	// Initialize fiber app
	app := fiber.New(fiber.Config{
		AppName:   "Expense Tracker API",
		BodyLimit: 26 * 1024 * 1024,
	})

	// Initialize auth service and handler
	authService := auth.NewService(db, cfg.JWTSecret)
	authHandler := auth.NewHandler(authService, validate)

	userService := user.NewService(db)
	userHandler := user.NewHandler(userService, validate)

	categoryService := category.NewService(db)
	categoryHandler := category.NewHandler(categoryService, validate)

	// use ai service
	aiClient := ai.NewClient(cfg.AIServiceURL)

	transactionService := transaction.NewService(aiClient, db)
	transactionHandler := transaction.NewHandler(transactionService, validate)

	speechService := speech.NewService(aiClient)
	speechHandler := speech.NewHandler(speechService)

	slipProvider := slip.NewAIProvider(aiClient)

	dashboardService := dashboard.NewService(db)
	dashboardHandler := dashboard.NewHandler(dashboardService)

	minioStorage, err := storage.NewMinIO(
		ctx,
		cfg.MinIOEndpoint,
		cfg.MinIOAccessKey,
		cfg.MinIOSecretKey,
		cfg.MinIOBucket,
		cfg.MinIOUseSSL,
	)
	if err != nil {
		log.Fatal(err)
	}
	slipService := slip.NewService(db, slipProvider, minioStorage)
	slipHandler := slip.NewHandler(slipService)

	// API routes
	routes.Auth(app, authHandler)
	routes.User(app, userHandler, cfg.JWTSecret)
	routes.Category(app, categoryHandler, cfg.JWTSecret)
	routes.Transaction(app, transactionHandler, cfg.JWTSecret)
	routes.Speech(app, speechHandler, cfg.JWTSecret)
	routes.Slip(app, slipHandler, cfg.JWTSecret)
	routes.Dashboard(app, dashboardHandler, cfg.JWTSecret)

	addr := ":" + cfg.AppPort

	slog.Info("Starting server", "address", addr)

	if err := app.Listen(addr); err != nil {
		return fmt.Errorf("start server: %w", err)
	}

	return nil
}
