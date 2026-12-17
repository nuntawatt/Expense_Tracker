package transaction

import (
	"context"
	"errors"
	"time"

	http "expense-tracker/pkg/http"
	appvalidator "expense-tracker/pkg/validator"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

const (
	msgInternalServerError = "internal server error"
	requestTimeout         = 5 * time.Second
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

	ctx, cancel := context.WithTimeout(c.Context(), 35*time.Second)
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

func (h *Handler) CreateTransaction(c fiber.Ctx) error {
	// 1. Get User ID from JWT
	value, ok := c.Locals("userID").(string)
	if !ok || value == "" {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "unauthorized",
		})
	}

	userID, err := uuid.Parse(value)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "unauthorized",
		})
	}

	// 2. Bind and validate request
	var req CreateTransactionRequest

	if ok, err := http.BindAndValidate(c, h.validate, &req); !ok {
		return err
	}

	// 3. Create request context with timeout
	ctx, cancel := context.WithTimeout(
		c.Context(),
		requestTimeout,
	)
	defer cancel()

	// 4. Call service
	result, err := h.service.CreateTransaction(ctx, userID, req)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidTransactionType),
			errors.Is(err, ErrInvalidAmount),
			errors.Is(err, ErrInvalidTransactionDate),
			errors.Is(err, ErrInvalidCategory):

			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": err.Error(),
			})

		default:
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": msgInternalServerError,
			})
		}
	}

	// 5. Return response
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "transaction created successfully",
		"data":    result,
	})
}
