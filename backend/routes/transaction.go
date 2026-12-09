package routes

import (
	"expense-tracker/middleware"
	"expense-tracker/services/transaction"

	"github.com/gofiber/fiber/v3"
)

func Transaction(
	app *fiber.App,
	transactionHandler *transaction.Handler,
	jwtSecret string,
) {
	api := app.Group("/api/v1")

	protected := api.Group("", middleware.Auth(jwtSecret))

	protected.Post(
		"/transaction",
		transactionHandler.ExtractTransaction,
	)
}
