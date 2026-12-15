package transaction

import (
	"context"
	"time"

	http "expense-tracker/pkg/http"
	appvalidator "expense-tracker/pkg/validator"

	"github.com/gofiber/fiber/v3"
)

type Handler struct {
	service  *Service
	validate *appvalidator.Validator
}

func NewHandler(
	service *Service,
	validate *appvalidator.Validator,
) *Handler {
	return &Handler{
		service:  service,
		validate: validate,
	}
}

func (h *Handler) ExtractTransaction(c fiber.Ctx) error {
	// ตรวจสอบ JWT User
	userID, ok := c.Locals("userID").(string)
	if !ok || userID == "" {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "unauthorized",
		})
	}

	var req ExtractTransactionRequest

	if ok, err := http.BindAndValidate(c, h.validate, &req); !ok {
		return err
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		35*time.Second,
	)
	defer cancel()

	result, err := h.service.ExtractTransaction(ctx, req)
	if err != nil {
		return c.Status(fiber.StatusBadGateway).JSON(fiber.Map{
			"error": "AI service unavailable",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "transaction extraction success",
		"data":    result,
	})
}
