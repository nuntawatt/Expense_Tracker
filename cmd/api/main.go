package main

import (
	"context"
	"expense-tracker/config"
	"expense-tracker/database"
	"expense-tracker/routes"
	"fmt"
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

	// Connect database and set timeout 10 seconds
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	db, err := database.Connect(ctx, cfg)

	if err != nil {
		return fmt.Errorf("connect database: %w", err)
	}

	// Close database connection when the application exit
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("get database connection: %w", err)
	}
	defer sqlDB.Close()

	app := fiber.New(fiber.Config{
		AppName: "Expense Tracker API",
	})

	routes.Register(app)

	// Start server
	addr := ":" + cfg.AppPort

	slog.Info("Starting server", "address", addr)
	if err := app.Listen(addr); err != nil {
		return fmt.Errorf("start server: %w", err)
	}

	return nil
}
