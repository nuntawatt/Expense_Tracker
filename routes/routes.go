package routes

import "github.com/gofiber/fiber/v3"

func Register(app *fiber.App) {
	registerHealthRoutes(app)
}