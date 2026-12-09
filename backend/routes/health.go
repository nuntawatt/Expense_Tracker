package routes

import "github.com/gofiber/fiber/v3"

func registerHealthRoutes(app *fiber.App) {
	app.Get("/health", healthCheck)
}

func healthCheck(c fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"status": "ok",
	})
}
