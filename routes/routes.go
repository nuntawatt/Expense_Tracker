package routes

import (
	"expense-tracker/services/auth"

	"github.com/gofiber/fiber/v3"
)

func Authen(app *fiber.App, authHandler *auth.Handler) {
	registerHealthRoutes(app)

	api := app.Group("/api/v1")

	api.Post("/signup", authHandler.Signup)
	api.Post("/signin", authHandler.Signin)
}


