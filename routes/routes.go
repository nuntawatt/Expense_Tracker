package routes

import (
	"expense-tracker/services/auth"

	"github.com/gofiber/fiber/v3"
)

func Register(app *fiber.App, authHandler *auth.Handler) {
	registerHealthRoutes(app)

	api := app.Group("/api/v1")
	authRoutes := api.Group("/auth")

	authRoutes.Post("/register", authHandler.Register)
}
