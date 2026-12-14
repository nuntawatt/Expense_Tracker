package routes

import (
	"expense-tracker/middleware"
	"expense-tracker/services/speech"

	"github.com/gofiber/fiber/v3"
)

func Speech(
	app *fiber.App,
	speechHandler *speech.Handler,
	jwtSecret string,
) {
	api := app.Group("/api/v1")

	protected := api.Group("", middleware.Auth(jwtSecret))

	protected.Post("/speech-to-text", speechHandler.Transcribe)
}
