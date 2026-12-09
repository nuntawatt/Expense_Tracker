package routes

import (
	"expense-tracker/middleware"
	"expense-tracker/services/category"

	"github.com/gofiber/fiber/v3"
)

func Category(
	app *fiber.App,
	categoryHandler *category.Handler,
	jwtSecret string,
) {
	api := app.Group("/api/v1")

	protected := api.Group("", middleware.Auth(jwtSecret))

	protected.Get("/categories", categoryHandler.GetCategories)
	protected.Post("/categories", categoryHandler.CreateCategory)
	protected.Put("/categories/:id", categoryHandler.UpdateCategory)
	protected.Delete("/categories/:id", categoryHandler.DeleteCategory)
}
