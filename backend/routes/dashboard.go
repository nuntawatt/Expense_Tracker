package routes

import (
	"expense-tracker/middleware"
	"expense-tracker/service/dashboard"

	"github.com/gofiber/fiber/v3"
)

func Dashboard(
	app *fiber.App,
	dashboardHandler *dashboard.Handler,
	jwtSecret string,
) {
	api := app.Group("/api/v1")

	protected := api.Group("/dashboard", middleware.Auth(jwtSecret))

	protected.Get("/summary", dashboardHandler.GetSummary)
}
