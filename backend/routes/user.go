package routes

import (
	"expense-tracker/middleware"
	"expense-tracker/services/user"

	"github.com/gofiber/fiber/v3"
)

func User(
	app *fiber.App,
	userHandler *user.Handler,
	jwtSecret string,
) {
	api := app.Group("/api/v1")

	// Protected routes
	protected := api.Group("", middleware.Auth(jwtSecret))

	protected.Get("/profile", userHandler.GetProfile)
	protected.Put("/profile", userHandler.UpdateProfile)
	protected.Delete("/users/:id", userHandler.DeleteUser)
}