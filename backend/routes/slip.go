package routes

import (
	"expense-tracker/middleware"
	"expense-tracker/services/slip"

	"github.com/gofiber/fiber/v3"
)

func Slip(
	app *fiber.App,
	slipHandler *slip.Handler,
	jwtSecret string,
) {
	api := app.Group("/api/v1")

	protected := api.Group("", middleware.Auth(jwtSecret))

	protected.Post("/slip", slipHandler.ParseSlip)
	protected.Get("/slip/:id", slipHandler.GetSlip)
}
